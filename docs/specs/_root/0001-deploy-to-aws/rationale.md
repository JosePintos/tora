# 0001. Rationale: deploy Tora to AWS

The build spec is in [index.md](index.md). This file records why.

## Context

Tora works end to end on a laptop, but nowhere else. The project also exists to teach AWS, Terraform and CI/CD, so the deploy should use them for real, not hide them. (basis: `docs/vision.md`, `docs/scope/_root/scope.md`)

These forces shape the choice:

- **Cost.** One user, and a limit of about $15 a month. A managed Postgres alone takes most of that.
- **One origin.** The web client calls `/query` on its own address. (basis: `apps/web/AGENTS.md`)
- **First exposure to the internet.** `login` has no attempt limit and `register` is open. The scope wants account deletion before anyone else is invited. (basis: `docs/known-gaps.md`)
- **Fixed rules.** One deployable monolith, and a server that never applies migrations. (basis: `docs/adrs/monolith.md`, `.claude/rules/database.md`)
- **A public repository.** Code, workflow files and workflow logs are visible to everyone.

This spec covers several choices because none of them ships alone: together they are one deploy.

## Options considered

Monthly costs are for `us-east-1` on demand. They are estimates added up from the prices below.

### Option 1: Lambda with RDS (about $14)

The Go server runs in a container on Lambda, behind API Gateway and CloudFront. Postgres is managed by RDS.

**Pros**:
- Managed database with backups inside the limit.
- No idle compute cost and nothing to patch.

**Cons**:
- Slow first request after a quiet spell.
- More moving parts than one server, and no free internet access from the private network.

### Option 2: One small server running everything (about $7 to $12)

The API and Postgres run in Docker on one EC2 or Lightsail machine.

**Pros**:
- Cheapest on AWS, always warm, and easy to picture.

**Cons**:
- You own patching, backups and recovery of the database.
- One disk or machine failure takes the app and its data together.

### Option 3: Lambda with Neon (close to $0)

The same compute, with a free managed Postgres outside AWS.

**Pros**:
- Almost free, and no private network to build.

**Cons**:
- Study data depends on another company's free plan.
- Skips RDS and networking, which are part of the learning goal.

### Option 4: Containers with a load balancer and RDS (about $45 or more)

ECS on Fargate, the setup most job descriptions name.

**Pros**:
- Always warm, standard, and grows well.

**Cons**:
- About three times the limit, and idle nearly all day.

**Ruled out early:** App Runner closed to new customers on 2026-04-30. Lambda Web Functions, launched in October 2026, run Node.js and Python only.

## Rationale

Cost and a managed database decide this together. A small server plus RDS costs about $25, so the only ways to stay under $15 are to stop paying for idle compute or to run Postgres yourself. The study history can't be recreated, so running Postgres yourself is the wrong place to save. The slow first request is acceptable for one learner. The image stays a normal HTTP server, so Option 4 remains open if Tora grows.

Smaller choices, each with the runner up:

- **API Gateway, not a Lambda URL.** The usual way to lock a Lambda URL to CloudFront signs requests in the `Authorization` header, which already carries the JWT, and makes the browser hash every POST body. API Gateway avoids both and adds throttling. The price is a shared origin secret.
- **Limits in Postgres, not memory.** Lambda runs several copies and drops idle ones, so counts in memory would be split and lost. DynamoDB would mean a second database for one table. (basis: shared state for rate limits)
- **IP address and username.** Either one alone leaves a gap: many addresses against one account, or one address against many accounts. Blocking a username lets others lock you out for a while, accepted because the block is short. (basis: OWASP guidance on credential stuffing)
- **A fixed window, not a sliding one.** Up to 20 guesses can fall close together around a window's edge, but the daily total is the same and the SQL is one statement.
- **Migrations in their own function.** The database is private, so GitHub can't reach it. Running migrations at server start would race between copies and break a project rule.
- **A private command for your account.** Opening registration for a few minutes was the runner up. It needs two extra deploys, and an automatic undo could reopen it.
- **A separate operator function.** AWS permissions can't tell one action from another inside a function, so private actions need their own.
- **Secrets copied by Terraform.** Reading them at startup needs a network endpoint of about $7 a month, which breaks the limit. An encrypted, private state bucket is the accepted trade. IAM login was the runner up for the database password.
- **Terraform from your laptop.** GitHub would need near admin rights to apply it. The deploy role stays narrow. (basis: least privilege)
- **Budget alert at 100%, not 80%.** The normal bill is already above 80% of $15, so an earlier alert would fire every month and you would learn to ignore it.

## Cost estimate

| Item | Monthly | Basis |
|---|---|---|
| RDS `db.t4g.micro` | $11.68 | $0.016 an hour for 730 hours |
| RDS storage, 20 GB | about $2.30 | From memory, not confirmed on an AWS page |
| Lambda | $0 | Always free allowance: 1 million requests and 400,000 GB seconds |
| API Gateway | under $0.01 | About $1 per million requests |
| Parameter Store | $0 | Standard values have no charge |
| CloudFront, S3, images, logs, alarms | under $0.50 | Expected at this volume, not itemised |
| **Total** | **about $14** | Before tax and before starting credits |

Before the first `terraform apply`, check the storage price and the total in the AWS pricing calculator.

**Not confirmed:** whether the AWS Free plan limits RDS backup days, and how low a new account's Lambda quota starts. The spec avoids depending on either: it uses the Paid plan and leaves reserved concurrency unset.

## References

**Project sources**:
- `docs/scope/_root/scope.md` (feature 7), `docs/vision.md`, `docs/known-gaps.md`, `docs/adrs/monolith.md`, `docs/adrs/error-kinds.md`
- `AGENTS.md`, `apps/web/AGENTS.md`, `.claude/rules/database.md`, `.claude/rules/ci.md`

**Practices & standards**:
- Least privilege · expand and contract migrations · failing closed · shared state for rate limits · OWASP credential stuffing guidance

**Links** (read on 2026-12-23):
- App Runner availability change: https://docs.aws.amazon.com/apprunner/latest/dg/apprunner-availability-change.html (seen in search results, page not opened)
- Lambda pricing: https://aws.amazon.com/lambda/pricing/
- API Gateway pricing: https://aws.amazon.com/api-gateway/pricing/
- Parameter Store pricing: https://aws.amazon.com/systems-manager/pricing/
- RDS `db.t4g.micro` price (not an AWS page): https://www.bytebase.com/dbcost/rds/instance/db.t4g.micro.md
- Lightsail pricing: https://aws.amazon.com/lightsail/pricing/
- AWS Free Tier questions: https://aws.amazon.com/free/free-tier-faqs/
- CloudFront flat rate plans: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/flat-rate-pricing-plan.html
- CloudFront access to Lambda URLs: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/private-content-restricting-access-to-lambda.html
- CloudFront managed origin request policies: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-origin-request-policies.html
- Lambda Web Adapter: https://github.com/aws/aws-lambda-web-adapter
- Go container images on Lambda: https://docs.aws.amazon.com/lambda/latest/dg/go-image.html
- Lambda reserved concurrency: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
- Lambda quotas: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
- RDS certificates: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/UsingWithRDS.SSL.html
- Terraform S3 state: https://developer.hashicorp.com/terraform/language/backend/s3
