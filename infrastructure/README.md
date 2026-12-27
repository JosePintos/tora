# Tora on AWS

Terraform for the production site: CloudFront, a private bucket for the web files, another for the dictionary files, API Gateway, three Lambda functions and a private Postgres database, all in `us-east-1`. The design and its cost (about $14 a month) are in [spec 0001](../docs/specs/_root/0001-deploy-to-aws/index.md).

- `bootstrap/`: the bucket for the Terraform state and the two image repositories. Its own state stays on your laptop, so keep the folder.
- `production/`: everything else, with its state in that bucket.

To start from nothing, follow **First setup**, **Connect GitHub**, **Deploy** and **Create your account**, in that order. The rest is for later: [the dictionary](#load-the-dictionary), [alerts](#alerts), [registration](#open-or-close-registration), [secrets](#change-a-secret), [a failed migration](#fix-a-failed-migration), [backups](#restore-a-backup) and [tearing it down](#tear-everything-down).

## Before you start

- An AWS account on the **Paid plan**, with multi factor sign in on the root user and a separate admin identity for daily work.
- Terraform, the AWS CLI (signed in: `aws sts get-caller-identity` shows your account) and Docker.
- The commands below are for **Git Bash**, from the root of the repository. Run this first in each new terminal. Without the first line, Git Bash rewrites names such as `/tora/production/...` into Windows paths:

  ```bash
  export MSYS_NO_PATHCONV=1
  export AWS_REGION=us-east-1
  ```

## First setup

1. **Create the four secrets.** Hex keeps them safe inside a connection string. Run this only once: without `--overwrite`, a second run fails instead of replacing them.

   ```bash
   for name in jwt-secret origin-secret db-owner-password db-app-password; do
     aws ssm put-parameter --type SecureString --name "/tora/production/$name" --value "$(openssl rand -hex 32)"
   done
   ```

2. **Create the state bucket and the image repositories**, then tell `production` where its state lives.

   ```bash
   terraform -chdir=infrastructure/bootstrap init
   terraform -chdir=infrastructure/bootstrap apply
   echo "bucket = \"$(terraform -chdir=infrastructure/bootstrap output -raw state_bucket)\"" > infrastructure/production/backend.hcl
   ```

3. **Build and push both images**, tagged with the commit. Commit and push your work first, so the tag names exactly what is inside.

   ```bash
   git status --short   # must print nothing
   TAG=$(git rev-parse HEAD)
   REGISTRY=$(aws sts get-caller-identity --query Account --output text).dkr.ecr.us-east-1.amazonaws.com
   aws ecr get-login-password | docker login --username AWS --password-stdin "$REGISTRY"
   for target in api migrate; do
     docker buildx build --platform linux/arm64 --provenance=false --target "$target" \
       -t "$REGISTRY/tora-$target:$TAG" --push apps/api
   done
   ```

4. **Create everything else.** Costs start here. The database takes about 10 minutes. Alarms go to the address you type, which stays out of git. AWS sends it a message: open **Confirm subscription** there, or no alarm will reach you.

   ```bash
   read -rp 'Email for alerts: ' EMAIL
   printf 'alert_email = "%s"\nimage_tag   = "%s"\n' "$EMAIL" "$TAG" > infrastructure/production/terraform.tfvars
   terraform -chdir=infrastructure/production init -backend-config=backend.hcl
   terraform -chdir=infrastructure/production apply
   ```

5. **Create the tables.** The reply must be `{"version":7}` or higher. An `errorMessage` means it failed, even though the command itself succeeds.

   ```bash
   aws lambda invoke --function-name tora-production-migrate --cli-binary-format raw-in-base64-out \
     --cli-read-timeout 310 --payload '{}' reply.json; cat reply.json; rm reply.json
   ```

6. **Upload the web app.** `index.html` goes last, so it never points to files that aren't there yet. `env -u` turns the path setting from above off for `corepack`, which can't start with it, and `&&` stops the upload if the build fails.

   ```bash
   BUCKET=$(terraform -chdir=infrastructure/production output -raw web_bucket)
   env -u MSYS_NO_PATHCONV corepack pnpm install --frozen-lockfile &&
   env -u MSYS_NO_PATHCONV corepack pnpm --filter web build &&
   aws s3 cp apps/web/dist/assets "s3://$BUCKET/assets" --recursive --cache-control "public,max-age=31536000,immutable" &&
   aws s3 cp apps/web/dist "s3://$BUCKET" --recursive --exclude "assets/*" --cache-control no-cache
   ```

7. **Check it.**

   ```bash
   SITE=$(terraform -chdir=infrastructure/production output -raw site_url)
   DIRECT=$(terraform -chdir=infrastructure/production output -raw api_gateway_url)
   LOGIN='{"query":"mutation { login(input: { username: \"nobody\", password: \"wrong-password\" }) { token } }"}'

   curl -sI "$SITE" | head -1                                                         # 200
   curl -sI "$SITE/decks" | head -1                                                   # 200: page addresses serve the app
   curl -sI "$SITE/assets/missing.js" | head -1                                       # 403: a missing file is not a page
   curl -s "$SITE/query" -H 'Content-Type: application/json' -d "$LOGIN"               # UNAUTHENTICATED: the whole path works
   curl -s -o /dev/null -w '%{http_code}\n' "$DIRECT/query" -H 'Content-Type: application/json' -d "$LOGIN"   # 403
   terraform -chdir=infrastructure/production plan                                     # No changes
   ```

Registration is closed, and there are no accounts yet. Deploy once from GitHub before you create yours, so the login limit is live first.

## Connect GitHub

Once, after the first setup. You need the GitHub CLI, signed in as the owner of the repository.

1. **Check that the role GitHub signs in with exists.** The first setup created it, so this must say "No changes". If it lists changes instead, read them, then run the same command with `apply`.

   ```bash
   terraform -chdir=infrastructure/production plan
   ```

2. **Create the `production` environment, open to `main` only.** The role trusts this environment, so this limit is what keeps other branches from deploying.

   ```bash
   echo '{"deployment_branch_policy":{"protected_branches":false,"custom_branch_policies":true}}' |
     gh api -X PUT repos/JosePintos/tora/environments/production --input - --silent
   gh api -X POST repos/JosePintos/tora/environments/production/deployment-branch-policies -f name=main --silent
   gh api repos/JosePintos/tora/environments/production/deployment-branch-policies --jq '.branch_policies[].name'   # main
   ```

3. **Save the settings as secrets.** The logs are public, and GitHub hides secrets in them.

   ```bash
   terraform -chdir=infrastructure/production output -raw deploy_secrets | gh secret set --env production --env-file -
   gh secret list --env production   # 8 names
   ```

## Deploy

On GitHub, open **Actions**, **Deploy**, **Run workflow**, and leave the version empty. Or:

```bash
gh workflow run deploy.yml
```

It runs the API and web checks, applies the migrations, switches users to the new API, checks the site, and uploads the web app. If something fails:

| Failed step | What users have | What to do |
|---|---|---|
| Before "Switch users to the new version" | The old version | Fix it and deploy again. A failed migration can leave the database marked as dirty: check with the operator's `status` |
| "Check the site" | The old version, put back by itself | Read the reply in the log, then `/aws/lambda/tora-production-api` in CloudWatch |
| "Upload the web app" | The new API with the old web app, which must keep working | Deploy again |

The old version keeps working only if each migration also suits it: the migrations run before the switch, and nothing here undoes them. So remove or rename a column in a later release than the code that stops using it.

**If the site was set up before the web app had page addresses** (`/decks`, `/study`), run `terraform -chdir=infrastructure/production apply` once before the next deploy. It adds the CloudFront function that serves the app at those addresses, and the web app that is live keeps working. Without it "Check the site" fails on `/decks`, the old API version comes back, and the web app isn't uploaded: apply, then deploy again. Going back to an earlier API version runs the same check. To undo the pages themselves, revert the merge and deploy, because going back moves only the API. The function can stay.

Changes to the functions' settings in Terraform reach users only after `terraform apply` **and** a deploy.

## Go back to an earlier API version

List the versions. The description is the commit:

```bash
aws lambda list-versions-by-function --function-name tora-production-api \
  --query 'Versions[].[Version,Description,LastModified]' --output table
```

Then run the workflow with that number, on GitHub or with:

```bash
gh workflow run deploy.yml -f rollback_to_version=7
```

- Only the API moves. The web files and the database stay as they are.
- The version brings back its old settings too, so check whether `register` is open or closed afterwards.
- If the check fails, the version you chose stays live. The run's summary names the one from before.
- Only the last 10 images are kept, so stay within the last few deploys. An older version may not start.

## Create your account

Only after a deploy has put the login limit live. The password goes through a file, because command lines are kept in history. It needs at least 8 characters, and can't contain `"` or `\` here.

```bash
read -rp 'Username: ' NAME; read -rsp 'Password: ' PASSWORD; echo
printf '{"action":"create_user","username":"%s","password":"%s"}' "$NAME" "$PASSWORD" > user.json
aws lambda invoke --function-name tora-production-operator --cli-binary-format raw-in-base64-out \
  --payload file://user.json reply.json; cat reply.json; rm user.json reply.json; unset PASSWORD
```

The reply holds the new user's ID. An `errorMessage` means nothing was created.

## Alerts

Each one is an email. The first three are CloudWatch alarms in `us-east-1`, the last one is a budget.

| Email about | What it means | Where to look |
|---|---|---|
| `tora-production-api-error-logs` | The API answered `INTERNAL_SERVER_ERROR`, or could not start | The command below. The line names the cause |
| `tora-production-api-failed-invocations` | The API crashed or ran out of its 20 seconds | The same log group, around that time: look for `Task timed out` or `panic` |
| `tora-production-database-disk` | Less than 2 GB is free. When the disk is full, nothing can be saved | The operator's `verify` shows which table grew. For more space, raise `allocated_storage` in `database.tf`. RDS can't make it smaller again |
| Budget `tora-production-monthly` | This month's spending passed $15, or is on its way to. It covers the whole AWS account and leaves credits out | Cost Explorer, grouped by service |

An alarm writes once, when it starts. It writes again only after it has gone back to normal.

The API's errors of the last day:

```bash
aws logs filter-log-events --log-group-name /aws/lambda/tora-production-api \
  --start-time "$(($(date +%s) - 86400))000" --filter-pattern '{ $.level = "ERROR" }' \
  --query 'events[].message' --output text
```

**Test that the emails arrive**, once after the setup. This pretends that each alarm went off. CloudWatch corrects the state by itself within a few minutes.

```bash
for alarm in api-error-logs api-failed-invocations database-disk; do
  aws cloudwatch set-alarm-state --alarm-name "tora-production-$alarm" --state-value ALARM --state-reason "Testing the email"
done
```

## Use the operator function

The private commands (`status`, `force`, `verify`, `create_user`, `load_dictionary`, `measure_dictionary`) live in one function that only you can call. The sections below use this helper. Paste it once in each terminal. It waits as long as the function needs: by default the AWS CLI gives up after 60 seconds, and then sends the command again.

```bash
operator() {
  aws lambda invoke --function-name tora-production-operator --cli-binary-format raw-in-base64-out \
    --cli-read-timeout 0 --payload "$1" reply.json >/dev/null && cat reply.json; echo; rm -f reply.json
}
operator '{"action":"status"}'   # {"version":8,"dirty":false}
```

An `errorMessage` in the reply means it failed. Don't create users this way: the password would stay in your history.

## Load the dictionary

"Find a word" searches JMdict in your own database. Until the first load, the page says that no dictionary is loaded. Its licence asks for regular updates, so repeat this about once a month. Your cards never change.

**The first time**, run `terraform -chdir=infrastructure/production apply`, and then deploy. The apply adds the bucket, the private route to it and the operator's rights. The deploy brings the tables and the new commands.

1. **Download `JMdict_e.gz`** (about 11 MB) from the [JMdict project](https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project).
2. **Upload it**, with the day in its name. Write the path as `C:/Users/...`: with the setting from [Before you start](#before-you-start), `/c/Users/...` doesn't work.

   ```bash
   read -rp 'Path to JMdict_e.gz: ' FILE
   NAME="JMdict_e-$(date +%F).gz"
   aws s3 cp "$FILE" "s3://$(terraform -chdir=infrastructure/production output -raw dictionary_bucket)/$NAME"
   ```

3. **Load it**, with the helper from [above](#use-the-operator-function). It may take a few minutes. Searches keep working with the old words until it ends.

   ```bash
   operator "{\"action\":\"load_dictionary\",\"file\":\"$NAME\"}"
   ```

   The reply has the date of the data, how many entries and search terms it stored, and the size of the tables in bytes. `skipped` counts what no search could ever find. A `warning` means that the new words are there, but cleaning up after the old ones failed: load the same file again.

4. **Measure it.** This runs 1,000 searches, and gives the time that 50 and 95 of 100 stay within. `p95Ms` should be under 100.

   ```bash
   operator '{"action":"measure_dictionary"}'
   ```

An `errorMessage` means that nothing changed, and the old words are still there:

| Message | What to do |
|---|---|
| `check that a file with this name is there` | Compare the name with `aws s3 ls` of the bucket. S3 says "Access Denied" for a missing file, so it is rarely about rights |
| `the file is older than the dictionary you have now` | You probably chose an old file. To load it anyway, add `"allowOlder":true` |
| `the file has fewer than 90% of the words you have now` | The file may be damaged, so download it again. If it really shrank, add `"allowSmaller":true` |
| `a load is already running` | Wait for the other one. If you closed the terminal, it still goes on |
| `Task timed out` | The load took more than 15 minutes, the most that Lambda allows. Nothing was saved. Raise `memory_size` in `functions.tf`, which also gives it more CPU |

A load needs free disk for a second copy of the words, about 200 MB. The [disk alert](#alerts) warns you long before that is a problem.

## Open or close registration

Before you open it to other people, build account deletion and limit `register` by IP address (both are follow ups in the spec).

1. In `infrastructure/production/terraform.tfvars`, set `registration_enabled = true`, or remove the line to close it.
2. Run `terraform -chdir=infrastructure/production apply`. Nothing changes for users yet.
3. Deploy.
4. Try to sign up on the site, to be sure.

Going back to an earlier API version brings back the setting it had, so check again after that.

## Change a secret

Pick the row first. For two of them the site is down until the deploy finishes, so go through the steps without a break.

| Secret | What users notice | Deploy afterwards? |
|---|---|---|
| `jwt-secret` | Everyone has to sign in again | Yes |
| `origin-secret` | The API answers 403 from the apply until the deploy finishes, about 10 minutes | Yes, right away |
| `db-app-password` | Errors for a minute or two during the deploy, between the migrate step and the switch | Yes, right away |
| `db-owner-password` | Nothing. Only migrate and operator use it | No |

1. Replace the value, and only that one:

   ```bash
   aws ssm put-parameter --overwrite --type SecureString \
     --name /tora/production/jwt-secret --value "$(openssl rand -hex 32)"
   ```

2. Run `terraform -chdir=infrastructure/production apply`.
3. Deploy, if the table says so. For `db-owner-password`, check with `operator '{"action":"status"}'` instead. RDS can take a few minutes to accept the new one.

Afterwards, **don't go back to a version from before the change**. It still holds the old value. After a change of `origin-secret` or `db-app-password` it would not work at all, and that includes the automatic undo: if the deploy's check fails, fix the cause and deploy again.

## Fix a failed migration

The deploy stops at "Apply the migrations", and users keep the old version. The run's log shows the error from Postgres.

1. Run `operator '{"action":"status"}'`. With `"dirty":false` there is nothing to repair: fix the cause and deploy again.
2. With `"dirty":true`, `version` is the migration that failed. Postgres runs each of our files as one transaction, so normally nothing of it was kept. That is not true for a file with its own `COMMIT`. Check what you can: `operator '{"action":"verify"}'` lists the tables that exist.
3. Record the version that matches the tables. If number 9 failed and left nothing behind, that is 8:

   ```bash
   operator '{"action":"force","version":8}'
   ```

   `force` runs no SQL. It only corrects the record, so a wrong number here makes the next deploy skip a migration or repeat one.
4. Correct the migration file and deploy again.

## Restore a backup

RDS keeps 7 days of backups and can go back to any moment in them. A restore always creates a **new** database and never touches the running one.

### Rehearse it

Worth repeating now and then, because a backup you never restored is only a hope. The copy costs about 2 cents an hour. Expect 10 to 20 minutes.

1. **Create the copy**, in the same private network, so that the operator can reach it.

   ```bash
   COPY=tora-restore-test
   GROUP=$(aws rds describe-db-instances --db-instance-identifier tora-production \
     --query 'DBInstances[0].VpcSecurityGroups[0].VpcSecurityGroupId' --output text)
   aws rds restore-db-instance-to-point-in-time --use-latest-restorable-time \
     --source-db-instance-identifier tora-production --target-db-instance-identifier "$COPY" \
     --db-instance-class db.t4g.micro --no-multi-az --no-publicly-accessible --no-deletion-protection \
     --db-subnet-group-name tora-production --vpc-security-group-ids "$GROUP" \
     --query 'DBInstance.DBInstanceStatus' --output text
   aws rds wait db-instance-available --db-instance-identifier "$COPY"
   ```

2. **Compare both.** The counts must match, except for what changed in the last few minutes and `login_attempts`, which cleans itself up.

   ```bash
   HOST=$(aws rds describe-db-instances --db-instance-identifier "$COPY" --query 'DBInstances[0].Endpoint.Address' --output text)
   operator '{"action":"verify"}'
   operator "{\"action\":\"verify\",\"host\":\"$HOST\"}"
   ```

3. **Delete the copy.** This can't be undone, so read the name before you press Enter. `tora-production` itself is safe from it, because it has deletion protection.

   ```bash
   aws rds delete-db-instance --db-instance-identifier "$COPY" --skip-final-snapshot --delete-automated-backups \
     --query 'DBInstance.[DBInstanceIdentifier,DBInstanceStatus]' --output text
   ```

### Restore for real

> These steps have not been tried. Only the rehearsal above can be practised without taking the site down.

The copy takes over the name `tora-production`, and with it the address, so no setting has to change.

1. Create the copy as above, with `COPY=tora-restored` and, in place of `--use-latest-restorable-time`, `--restore-time 2026-12-31T15:04:05Z` (UTC, just before the damage). Compare it with `verify`.
2. Swap the names. The site is down from here on. Wait for the old one to finish before you rename the second: each takes a few minutes.

   ```bash
   aws rds modify-db-instance --db-instance-identifier tora-production --new-db-instance-identifier tora-damaged --apply-immediately --query DBInstance.DBInstanceStatus
   aws rds modify-db-instance --db-instance-identifier tora-restored --new-db-instance-identifier tora-production --apply-immediately --query DBInstance.DBInstanceStatus
   ```

3. Terraform still follows the old database under its new name. Point it to the restored one, and read the plan: it must change the database in place, never replace or destroy it.

   ```bash
   terraform -chdir=infrastructure/production state rm aws_db_instance.main
   terraform -chdir=infrastructure/production import aws_db_instance.main tora-production
   terraform -chdir=infrastructure/production plan
   ```

4. Apply it, then deploy. That puts back both database passwords, in case the backup is older than a change of them.
5. Delete `tora-damaged` once you are sure you don't need it. It costs as much as the real one, and has deletion protection to turn off first.

## Tear everything down

This deletes the site and its data. Run it step by step and read each plan.

1. **Turn off the database's deletion protection and empty both buckets**, or Terraform can't delete them.

   ```bash
   aws rds modify-db-instance --db-instance-identifier tora-production --no-deletion-protection \
     --apply-immediately --query DBInstance.DBInstanceStatus
   aws s3 rm "s3://$(terraform -chdir=infrastructure/production output -raw web_bucket)" --recursive
   aws s3 rm "s3://$(terraform -chdir=infrastructure/production output -raw dictionary_bucket)" --recursive
   ```

2. **Delete production.** It can take 45 minutes, because AWS is slow to release the functions' network. The database leaves one last snapshot, `tora-production-final`. If one with that name exists from an earlier time, delete it first.

   ```bash
   terraform -chdir=infrastructure/production destroy
   ```

3. **Delete the images, the secrets and the GitHub environment.**

   ```bash
   for name in api migrate; do aws ecr delete-repository --repository-name "tora-$name" --force --query repository.repositoryName; done
   aws ssm delete-parameters --names /tora/production/{jwt-secret,origin-secret,db-owner-password,db-app-password}
   gh api -X DELETE repos/JosePintos/tora/environments/production
   ```

4. **Delete the state bucket, last.** It is protected in Terraform on purpose and keeps old versions, so use the S3 console: **Empty**, then **Delete**. Then delete `terraform.tfstate` in `infrastructure/bootstrap`.
5. **Decide about the snapshot.** It is the only copy of your data left, and costs a few cents a month. Once it is gone, nothing can bring the data back.

   ```bash
   aws rds delete-db-snapshot --db-snapshot-identifier tora-production-final
   ```
