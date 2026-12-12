package generate

import (
	"context"
	_ "embed"
	"errors"
	"io/fs"
	"os"
)

//go:embed seed/Dockerfile
var dockerfile string

// Dockerfile seeds an editable runtime recipe. Check for the app root
// without parsing Go or requiring an up-to-date schema.
func Dockerfile(ctx context.Context, dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	module, err := modulePath(root.FS())
	if err != nil {
		return err
	}
	plan := newSeedPlan(root)
	if _, err := plan.read("config/routes.go"); err != nil {
		return err
	}
	// Docker also looks for a lowercase dockerfile when Dockerfile is absent.
	// Adding our recipe would silently change which one gets built.
	if _, err := root.Lstat("dockerfile"); err == nil {
		return errors.New("refusing to replace Dockerfile or hide an existing dockerfile")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	plan.next["Dockerfile"] = dockerfile
	_, err = plan.apply(ctx, module)
	return err
}
