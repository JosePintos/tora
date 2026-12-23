# Tora on AWS

Terraform for the production site: CloudFront, a private bucket for the web files, API Gateway, three Lambda functions and a private Postgres database, all in `us-east-1`. The design and its cost (about $14 a month) are in [spec 0001](../docs/specs/_root/0001-deploy-to-aws/index.md).

- `bootstrap/`: the bucket for the Terraform state and the two image repositories. Its own state stays on your laptop, so keep the folder.
- `production/`: everything else, with its state in that bucket.

This guide covers the first setup. Deploying from GitHub, alerts, changing secrets, restoring a backup and tearing everything down come with the next slices of the spec.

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

Registration is closed, and there are no accounts yet. Wait to create yours until the login limit is live (slice 2 of the spec).
