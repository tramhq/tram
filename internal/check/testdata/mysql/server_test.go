package mysqltest

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// startMySQL never uses an installed service or an application connection string.
// The empty password is local to this test's private directory and Unix socket.
func startMySQL(t *testing.T) (*sql.DB, string) {
	t.Helper()
	if runtime.GOOS != "linux" || os.Geteuid() == 0 {
		t.Fatal("run as a non-root user on Linux")
	}
	server, err := exec.LookPath("mysqld")
	check(t, err)
	dir, err := filepath.Abs(t.TempDir())
	check(t, err)
	socket := filepath.Join(dir, "db.sock")
	if len(socket) >= 108 {
		t.Fatal("use a shorter TMPDIR for the MySQL Unix socket")
	}
	args := []string{
		"--no-defaults", "--skip-networking", "--mysqlx=OFF", "--secure-file-priv=NULL",
		"--datadir=" + filepath.Join(dir, "data"),
		"--socket=" + socket,
		"--pid-file=" + filepath.Join(dir, "db.pid"),
		"--tmpdir=" + dir,
	}
	if base := os.Getenv("MYSQL_BASEDIR"); base != "" {
		if !filepath.IsAbs(base) {
			t.Fatal("MYSQL_BASEDIR must be absolute")
		}
		args = append(args, "--basedir="+base)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	initDB := exec.CommandContext(ctx, server, append(args, "--initialize-insecure")...)
	initDB.Dir = dir
	if out, err := initDB.CombinedOutput(); err != nil {
		t.Fatalf("initialize MySQL: %v\n%s", err, out)
	}

	cmd := exec.Command(server, args...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	// Stop even if the test process dies before cleanup.
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	check(t, cmd.Start())
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		cmd.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("stop MySQL: %v", err)
			}
		case <-time.After(15 * time.Second):
			cmd.Process.Kill()
			<-done
			t.Error("MySQL did not shut down")
		}
	})

	cfg := mysql.NewConfig()
	cfg.User = "root"
	cfg.Net = "unix"
	cfg.Addr = socket
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.Timeout = time.Second
	cfg.ReadTimeout = 5 * time.Second
	cfg.WriteTimeout = 5 * time.Second
	check(t, cfg.Apply(mysql.Charset("utf8mb4", ""), mysql.AddParam("time_zone", "'+00:00'")))
	open := func() *sql.DB {
		connector, err := mysql.NewConnector(cfg)
		check(t, err)
		db := sql.OpenDB(connector)
		t.Cleanup(func() { db.Close() })
		return db
	}
	admin := open()
	for {
		err := admin.PingContext(ctx)
		if err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("MySQL exited before accepting connections: %v", err)
		case <-ctx.Done():
			t.Fatalf("MySQL not ready: %v", err)
		case <-time.After(100 * time.Millisecond):
		}
	}
	var version, engine string
	check(t, admin.QueryRow("SELECT VERSION(), @@default_storage_engine").Scan(&version, &engine))
	if !strings.HasPrefix(version, "8.4.") || engine != "InnoDB" {
		t.Fatalf("need MySQL 8.4 InnoDB, got %s %s", version, engine)
	}
	t.Log(version, engine)
	_, err = admin.Exec("CREATE DATABASE tram_test CHARACTER SET utf8mb4")
	check(t, err)
	cfg.DBName = "tram_test"
	return open(), socket
}
