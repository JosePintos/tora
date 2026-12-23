# Tora on AWS

Terraform for the production site: CloudFront, a private bucket for the web files, API Gateway, three Lambda functions and a private Postgres database, all in `us-east-1`. The design and its cost (about $14 a month) are in [spec 0001](../docs/specs/_root/0001-deploy-to-aws/index.md).

- `bootstrap/`: the bucket for the Terraform state and the two image repositories. Its own state stays on your laptop, so keep the folder.
- `production/`: everything else, with its state in that bucket.

This guide covers the first setup, deploying from GitHub and creating your account. Alerts, changing secrets, restoring a backup and tearing everything down come with the next slice of the spec.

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

4. **Create everything else.** Costs start here. The database takes about 10 minutes.

   ```bash
   echo "image_tag = \"$TAG\"" > infrastructure/production/terraform.tfvars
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
   curl -s "$SITE/query" -H 'Content-Type: application/json' -d "$LOGIN"               # UNAUTHENTICATED: the whole path works
   curl -s -o /dev/null -w '%{http_code}\n' "$DIRECT/query" -H 'Content-Type: application/json' -d "$LOGIN"   # 403
   terraform -chdir=infrastructure/production plan                                     # No changes
   ```

Registration is closed, and there are no accounts yet. Deploy once from GitHub before you create yours, so the login limit is live first.

## Connect GitHub

Once, after the first setup. You need the GitHub CLI, signed in as the owner of the repository.

1. **Create the role that GitHub signs in with.** The plan should only add things: an identity provider, a role and its policy.

   ```bash
   terraform -chdir=infrastructure/production apply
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
