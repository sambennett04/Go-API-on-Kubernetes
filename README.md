This is going to be sick!

## API Architecture

```mermaid
flowchart TD
    Handler[HTTP handler] -->|depends on| Service[Service interface]
    Service -->|implemented by| Svc[svc]
    Svc -->|depends on| Querier[repo.Querier]
    Querier -->|implemented by| Repository[SQLC-generated repository]
```

- Clean Layered Architecture
- Transport(http/grpc handlers and routing) -depends-on-> Service(business logic) -depends-on-> Repository(data management layer)
- each layer does not care about the implementation of the other layers (loosely coupled)
- can inject everything as dependencies
