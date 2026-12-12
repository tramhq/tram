package main

import (
	"context"
	"fmt"
)

func phase3(ctx context.Context) error {
	liveDatabase := func(ctx context.Context, dir string) error {
		return liveWithCache(ctx, dir, "BLOG_CACHE=database")
	}
	// Each journey needs its own deployment, accounts and empty cache.
	for _, step := range []struct {
		name  string
		check func(context.Context, string) error
	}{
		{"live (default memory cache)", live},
		{"live (database cache)", liveDatabase},
		{"cache", checkCache},
		{"container", checkContainer},
	} {
		fmt.Println("==>", step.name)
		if err := inBlog(ctx, step.check); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}
	return nil
}
