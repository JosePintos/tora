# syntax=docker/dockerfile:1

# Two images from one commit (docs/specs/_root/0001-deploy-to-aws):
#
#   api      the HTTP server, plus the adapter that lets it run on Lambda
#   migrate  the other Lambda functions: migrate, operator, dictionary, and
#            download, which starts /download instead of /migrate
#
# They are separate because the adapter would also take over the migrate function.
#
#   docker buildx build --platform linux/arm64 --provenance=false --target api .
#
# Lambda rejects images with provenance attestations, hence --provenance=false.
# Base images are pinned by digest: a tag can be moved, a digest can't.

# The compiler runs on the machine's own architecture and cross compiles, which
# is much faster than emulating arm64.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/server ./cmd/migrate ./cmd/download

# No shell and no package manager, and it runs as a user without root rights.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5 AS base
# The base image starts in /home/nonroot, which only its own user can open.
# Lambda ignores that user and runs as another one, so it couldn't start there.
WORKDIR /
# AWS's public certificates for RDS in us-east-1, for sslmode=verify-full.
COPY certs/rds.pem /certs/rds.pem

FROM base AS api
# The AWS Lambda Web Adapter turns Lambda events into plain HTTP requests to the
# server. Outside Lambda nothing starts it, so the image also runs as is.
COPY --from=public.ecr.aws/awsguru/aws-lambda-adapter:1.1.0@sha256:17cfd08eff1dfea3f6a9a1e9c65fdac80aa4919b6085e746615530f43f57d2f1 /lambda-adapter /opt/extensions/lambda-adapter
ENV PORT=8080 \
    AWS_LWA_PORT=8080 \
    AWS_LWA_READINESS_CHECK_PATH=/health
COPY --from=build /out/server /server
ENTRYPOINT ["/server"]

FROM base AS migrate
COPY --from=build /out/migrate /migrate
COPY --from=build /out/download /download
ENTRYPOINT ["/migrate"]
