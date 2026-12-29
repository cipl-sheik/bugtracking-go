<p align="center">
  <a href="https://bugtrack.local" target="_blank" align="center">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
  <br />
</p>

# Official BugTrack gRPC Interceptor for BugTrack-go SDK

**go.dev:** [https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go/grpc](https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go/grpc)

**Example:** https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/grpc


## Installation

```sh
go get github.com/cipl-sheik/bugtracking-go/grpc
```

## Server-Side Usage

```go
import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackgrpc "github.com/cipl-sheik/bugtracking-go/grpc"
)

func main() {
	// Initialize BugTrack
	if err := bugtrack.Init(bugtrack.ClientOptions{
		Dsn: "your-public-dsn",
	}); err != nil {
		fmt.Printf("BugTrack initialization failed: %v\n", err)
	}

	// Create gRPC server with BugTrack interceptors
	server := grpc.NewServer(
		grpc.UnaryInterceptor(bugtrackgrpc.UnaryServerInterceptor(bugtrackgrpc.ServerOptions{
			Repanic: true,
		})),
		grpc.StreamInterceptor(bugtrackgrpc.StreamServerInterceptor(bugtrackgrpc.ServerOptions{
			Repanic: true,
		})),
	)

	// Register reflection for debugging
	reflection.Register(server)

	// Start the server
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		bugtrack.CaptureException(context.Background(), err)
		fmt.Printf("Failed to listen: %v\n", err)
		return
	}

	fmt.Println("Server running...")
	if err := server.Serve(listener); err != nil {
		bugtrack.CaptureException(context.Background(), err)
	}
}
```


## Client-Side Usage

```go
import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackgrpc "github.com/cipl-sheik/bugtracking-go/grpc"
)

func main() {
	// Initialize BugTrack
	if err := bugtrack.Init(bugtrack.ClientOptions{
		Dsn: "your-public-dsn",
	}); err != nil {
		fmt.Printf("BugTrack initialization failed: %v\n", err)
	}

	// Create gRPC client with BugTrack interceptors
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(bugtrackgrpc.UnaryClientInterceptor()),
		grpc.WithStreamInterceptor(bugtrackgrpc.StreamClientInterceptor()),
	)
	if err != nil {
		bugtrack.CaptureException(context.Background(), err)
		fmt.Printf("Failed to connect: %v\n", err)
		return
	}
	defer conn.Close()

	client := NewYourServiceClient(conn)

	// Make a request
	_, err = client.YourMethod(context.Background(), &YourRequest{})
	if err != nil {
		bugtrack.CaptureException(context.Background(), err)
		fmt.Printf("Error calling method: %v\n", err)
	}
}
```

## Configuration

Both the server and client interceptors accept options for customization:

### Server Options

```go
type ServerOptions struct {
	// Repanic determines whether the application should re-panic after recovery.
	Repanic bool

	// WaitForDelivery determines if the interceptor should block until events are sent to BugTrack.
	WaitForDelivery bool

	// Timeout sets the maximum duration for BugTrack event delivery.
	Timeout time.Duration
}
```

## Notes

- The interceptors create an isolated BugTrack scope for each gRPC request or stream.
- Use the BugTrack SDK’s context-based APIs to capture exceptions and add additional context.
- Ensure you handle the context correctly to propagate tracing information across requests.
