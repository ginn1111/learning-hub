# Official sources

Method: WebSearch and WebFetch (the gemini-notebookcli executable was not installed on the build machine).

- [gRPC Core Concepts](https://grpc.io/docs/what-is-grpc/core-concepts/), Service definition and RPC life cycle. Used for the four call shapes, half-close, and stream ordering.
- [gRPC Go Basics](https://grpc.io/docs/languages/go/basics/), Defining the service and Creating the server. Used for generated handlers and server register/send/receive operations.
- [gRPC Python Basics](https://grpc.io/docs/languages/python/basics/), Generating client/server code and Creating the client. Used for the channel, stub, and streaming iterators.
- [Protocol Buffers: Proto3 Language Guide](https://protobuf.dev/programming-guides/proto3/), Defining a Message Type and Assigning Field Numbers. Used for message schema and field tags.
- [gRPC Status Codes](https://grpc.io/docs/guides/status-codes/), Full list. Used for INVALID_ARGUMENT, DEADLINE_EXCEEDED, and CANCELLED.
- [gRPC Deadlines](https://grpc.io/docs/guides/deadlines/), Deadlines on the Client and Server. Used for Python call budgets and stopping Go work.
- [gRPC Cancellation](https://grpc.io/docs/guides/cancellation/), Overview. Used for explicit client cancellation and cooperative Go cleanup.

- **H** [Metadata](https://grpc.io/docs/guides/metadata/) — carry a request id across a unary call.
- **I** [Interceptors](https://grpc.io/docs/guides/interceptors/) — reject invalid metadata before dispatch.
- **J** [Error handling](https://grpc.io/docs/guides/error/) — read field violations in python from a go status.
- **K** [Authentication](https://grpc.io/docs/guides/auth/) — verify server identity and enforce trusted client certificates.
- **L** [Graceful shutdown](https://grpc.io/docs/guides/server-graceful-stop/) — drain active work after sigterm within a fixed budget.

_Updated: 2026-12-17_
