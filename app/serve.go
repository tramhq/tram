package app

import (
	"context"
	"net/http"

	"github.com/tramhq/tram/internal/serve"
)

func Serve(ctx context.Context, addr string, handler http.Handler) error {
	listener, err := serve.Listen(ctx, addr)
	if err != nil {
		return err
	}
	return serve.Run(ctx, listener, handler)
}
