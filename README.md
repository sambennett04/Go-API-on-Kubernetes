This is going to be sick!

## API Archtiecture
- Clean Layered Architecture
- Transport(http/grpc handlers and routing) -depends-on-> Service(business logic) -depends-on-> Repository(data management layer)
- each layer does not care about the implementation of the other layers (loosely coupled)
- can inject everything as dependencies
