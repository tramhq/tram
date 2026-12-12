package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const postgresImage = "postgres:17-alpine@sha256:69bacad2d537e24ac7f3e54cf875c3f0c2e8a985a40db3f63d27ab777748cd67"

func docker(ctx context.Context, input string, args ...string) (string, error) {
	// Finish acquiring resource IDs before honoring an interrupt so their
	// cleanup can be registered. Each cleanup gets its own deadline.
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if args[0] == "create" || args[0] == "build" || (args[0] == "volume" && args[1] == "create") {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.WithoutCancel(ctx), 3*time.Minute)
		defer cancel()
	}
	cmd := command(ctx, ".", append([]string{"docker"}, args...)...)
	cmd.Stdout = nil
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("docker %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

func cleanupDocker(err *error, args ...string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, failure := docker(ctx, "", args...)
	*err = errors.Join(*err, failure)
}

func checkLocalDocker(ctx context.Context) error {
	if host := os.Getenv("DOCKER_HOST"); host != "" && !strings.HasPrefix(host, "unix:///") {
		return errors.New("container requires a local Docker socket")
	}
	if os.Getenv("BUILDX_BUILDER") != "" || os.Getenv("BUILDKIT_HOST") != "" {
		return errors.New("container requires the local Docker builder without BUILDX_BUILDER or BUILDKIT_HOST")
	}
	endpoint, err := docker(ctx, "", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
	if err != nil {
		return err
	}
	if !strings.HasPrefix(endpoint, "unix:///") {
		return errors.New("container requires a local Docker socket")
	}
	platform, err := docker(ctx, "", "version", "--format", "{{.Server.Os}}")
	if err != nil {
		return err
	}
	if platform != "linux" {
		return errors.New("container requires Linux containers")
	}
	return nil
}

func regenerateDockerfile(ctx context.Context, dir string) error {
	// Remove only the temporary copy so the generator can create its file.
	file := filepath.Join(dir, "Dockerfile")
	recipe, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if err := os.Remove(file); err != nil {
		return err
	}
	if err := command(ctx, dir, "go", "tool", "tram", "generate", "dockerfile").Run(); err != nil {
		return err
	}
	generated, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if !bytes.Equal(generated, recipe) {
		return errors.New("blog/Dockerfile differs from go tool tram generate dockerfile")
	}
	_, final, ok := bytes.Cut(recipe, []byte("\nFROM scratch\n"))
	if !ok || bytes.Contains(bytes.ToUpper(final), []byte("\nFROM ")) {
		return errors.New("expected a scratch final stage")
	}
	return nil
}

func checkContainer(ctx context.Context, dir string) (err error) {
	if err := checkLocalDocker(ctx); err != nil {
		return err
	}
	if err := regenerateDockerfile(ctx, dir); err != nil {
		return err
	}
	buildDir := filepath.Join(dir, "image")
	if err := os.Mkdir(buildDir, 0700); err != nil {
		return err
	}
	build := func(root, binary, target string) error {
		cmd := command(ctx, root, "go", "build", "-trimpath", "-o", binary, target)
		cmd.Env = append(cmd.Env, "GOOS=linux")
		if err := cmd.Run(); err != nil {
			return err
		}
		return verifyBinary(binary)
	}
	binary := filepath.Join(buildDir, "tram-server")
	if err := build(dir, binary, "."); err != nil {
		return err
	}
	probe := filepath.Join(dir, "probe")
	if err := build(".", probe, "./internal/check"); err != nil {
		return err
	}
	image := "tram-check-" + strings.ToLower(rand.Text())
	if _, err := docker(ctx, "", "build", "--network=none", "-f", filepath.Join(dir, "Dockerfile"), "-t", image, buildDir); err != nil {
		return err
	}
	defer cleanupDocker(&err, "image", "rm", image)
	user, err := docker(ctx, "", "image", "inspect", "--format", "{{.Config.User}}", image)
	if err != nil {
		return err
	}
	if user != "65532:65532" {
		return fmt.Errorf("unexpected image user %q", user)
	}
	if err := verifyPackagedApp(ctx, image, binary, dir); err != nil {
		return err
	}

	// No published ports, external network or host database. The probe and
	// blog share loopback so deployed login exercises the real cookie policy.
	db, err := docker(ctx, "", "create", "--network=none", "--tmpfs=/var/lib/postgresql/data",
		"-e", "POSTGRES_HOST_AUTH_METHOD=trust", postgresImage)
	if err != nil {
		return err
	}
	defer cleanupDocker(&err, "rm", "-fv", db)
	if err := os.Chmod(probe, 0555); err != nil {
		return err
	}
	if _, err := docker(ctx, "", "cp", probe, db+":/probe"); err != nil {
		return err
	}
	if _, err := docker(ctx, "", "start", db); err != nil {
		return err
	}
	ready, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for {
		if _, err := docker(ready, "", "exec", db, "pg_isready", "-h", "127.0.0.1", "-U", "postgres"); err == nil {
			break
		}
		if ready.Err() != nil {
			return fmt.Errorf("waiting for PostgreSQL: %w", ready.Err())
		}
		time.Sleep(200 * time.Millisecond)
	}
	for _, driver := range []string{"SQLite", "PostgreSQL"} {
		if err := replaceBlog(ctx, image, db, driver); err != nil {
			return fmt.Errorf("%s: %w", driver, err)
		}
		fmt.Println(driver, "verified post, assets and attachment across replacement and checked empty storage")
	}
	return nil
}

func verifyPackagedApp(ctx context.Context, image, binary, dir string) (err error) {
	id, err := docker(ctx, "", "create", "--pull=never", "--network=none", image)
	if err != nil {
		return err
	}
	defer cleanupDocker(&err, "rm", "-fv", id)
	packaged := filepath.Join(dir, "packaged")
	if _, err := docker(ctx, "", "cp", id+":/app", packaged); err != nil {
		return err
	}
	want, err := os.ReadFile(binary)
	if err != nil {
		return err
	}
	got, err := os.ReadFile(packaged)
	if err != nil {
		return err
	}
	if !bytes.Equal(want, got) {
		return errors.New("/app differs from the static blog binary")
	}
	return nil
}

func replaceBlog(ctx context.Context, image, db, driver string) (err error) {
	volume, err := docker(ctx, "", "volume", "create", image+"-"+strings.ToLower(driver))
	if err != nil {
		return err
	}
	defer cleanupDocker(&err, "volume", "rm", volume)
	create := func(args ...string) (string, error) {
		flags := []string{"create", "--pull=never", "-i", "--network=container:" + db, "-v", volume + ":/data", "-e", "BLOG_DIGEST_CRON=@every 24h"}
		if driver == "PostgreSQL" {
			flags = append(flags, "-e", "DATABASE_URL=postgres://postgres@127.0.0.1/postgres?sslmode=disable")
		}
		return docker(ctx, "", append(append(flags, image), args...)...)
	}
	task := func(action, input string) (err error) {
		id, err := create(action)
		if err != nil {
			return err
		}
		defer cleanupDocker(&err, "rm", "-fv", id)
		if _, err := docker(ctx, input, "start", "-ai", id); err != nil {
			return fmt.Errorf("%s: %w", action, err)
		}
		return nil
	}
	if err := task("migrate", ""); err != nil {
		return err
	}
	password := rand.Text()
	if err := task("author:add", authorEmail+"\n"+password+"\n"); err != nil {
		return err
	}

	path := ""
	serve := func(mode, input string) (err error) {
		id, err := create()
		if err != nil {
			return err
		}
		defer cleanupDocker(&err, "rm", "-fv", id)
		if _, err := docker(ctx, "", "start", id); err != nil {
			return err
		}
		out, err := docker(ctx, input, "exec", "-i", "-u", "postgres", db, "/probe", "_container-probe", mode, path)
		if err != nil {
			return fmt.Errorf("%s: %w", mode, err)
		}
		if mode == "publish" {
			path = out
		}
		if _, err := docker(ctx, "", "stop", id); err != nil {
			return err
		}
		status, err := docker(ctx, "", "inspect", "--format", "{{.State.ExitCode}}", id)
		if err != nil {
			return err
		}
		if status != "0" {
			return fmt.Errorf("%s: shutdown exit %s", mode, status)
		}
		return nil
	}
	if err := serve("publish", password); err != nil {
		return err
	}
	if err := serve("replace", ""); err != nil {
		return err
	}
	volume, err = docker(ctx, "", "volume", "create", volume+"-empty")
	if err != nil {
		return err
	}
	defer cleanupDocker(&err, "volume", "rm", volume)
	if driver == "SQLite" {
		if err := task("migrate", ""); err != nil {
			return err
		}
	}
	return serve("empty-"+driver, "")
}
