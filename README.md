# go-framework-api

Simple api framework built with net/http. Its purpose is to provide a simple and minimalistic way to start a http listener.  
Nothing to use in productive code.

## Scope
- HTTPS listener
- middleware to log requests to provided `log/slog` logger
- [ListenerOptions](listener.go) to customize the listener

## Requirements
- `log/slog` logger

## Example
```go
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	
	"github.com/tbauriedel/go-framework-api"
)

func main() {
	muxFuncs := []go_framework_api.MuxFunctions{
		{
			Pattern: "GET /ping",
			Function: func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("pong"))
			},
		},
		{
			Pattern: "GET /hello",
			Function: func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hello, World!"))
			},
		},
	}

	ctx := context.TODO()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Listener erstellen
	listener := go_framework_api.NewListener(ctx, logger,
		go_framework_api.WithListenAddr(":8443"),
		go_framework_api.WithMuxFunctions(muxFuncs),
		go_framework_api.WithTLSConfig("server.crt", "server.key"),
	)

	_ = listener.RunSecure()
}
```

## License
This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

**Authors**
- Tobias Bauriedel