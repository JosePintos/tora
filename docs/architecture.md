# Architecture

## High-Level Diagram

```mermaid
flowchart LR
    browser[Browser] -->|HTTPS| cf[CloudFront]
    cf -->|"web files"| s3[Private S3 bucket]
    cf -->|"/query"| gw[API Gateway]
    gw --> api[API on Lambda]
    api --> rds[(RDS PostgreSQL, private network)]
    gh[GitHub Actions] -->|migrations| migrate[Migrate Lambda]
    migrate --> rds
```

Notice there's only **one deployable backend**. The migrate function only applies database migrations during a deploy.

GraphQL is just another adapter.

The full production design is in [spec 0001](specs/_root/0001-deploy-to-aws/index.md).

## Hexagonal Architecture

The backend has six bounded contexts: `user`, `deck`, `card`, `dictionary`, `review` and `story`. Each one follows this shape. Solid arrows are calls, and dotted arrows mean "implements".

```mermaid
flowchart LR
    client[GraphQL resolvers] --> services
    subgraph context[One bounded context]
        services[Application services] --> domain[Domain]
        services --> ports[Ports]
        adapters[Adapters] -. implement .-> ports
    end
    adapters --> db[(PostgreSQL)]
    adapters --> fsrs[FSRS library]
    adapters --> other[Another context's service]
```

No business logic should know GraphQL exists.

No business logic should know PostgreSQL exists.

Contexts reach each other only through ports: see [context-integration](adrs/context-integration.md).
