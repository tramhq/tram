"""Disposable PostgreSQL for the chapter replay. No TCP, host database or shared roles."""
import contextlib
import json
import os
from pathlib import Path
import secrets
import shutil
import signal
import subprocess
import time

# postgres:17.12-alpine
IMAGE = "postgres@sha256:69bacad2d537e24ac7f3e54cf875c3f0c2e8a985a40db3f63d27ab777748cd67"
START = """
initdb -D /tmp/cluster --auth-local=peer --auth-host=reject >/dev/null
printf '%s\\n' 'local all postgres peer' 'local library reader,rails scram-sha-256' >/tmp/cluster/pg_hba.conf
exec postgres -D /tmp/cluster -c listen_addresses= -k /sock
"""


@contextlib.contextmanager
def start(work):
    sock = work/"socket"
    sock.mkdir()
    sock.chmod(0o777)  # Different container uid. The parent stays private (0700).
    # Deliver a shutdown signal only once we have the ID needed for cleanup.
    container = None
    previous = signal.signal(signal.SIGTERM, signal.default_int_handler)
    try:
        mask = signal.pthread_sigmask(signal.SIG_BLOCK, {signal.SIGINT, signal.SIGTERM})
        try:
            container = subprocess.check_output([
                "docker", "run", "--rm", "--network=none", "-d", "-u", "postgres",
                "-v", f"{sock}:/sock", "--entrypoint", "sh", IMAGE, "-ec", START
            ], text=True).strip()
        finally:
            signal.pthread_sigmask(signal.SIG_SETMASK, mask)
        pg = Postgres(container, work)
        for _ in range(100):
            if subprocess.run([*pg.psql, "-c", "SELECT 1"], capture_output=True).returncode == 0:
                break
            time.sleep(.1)
        else:
            raise SystemExit("PostgreSQL startup timed out")
        pg.setup()
        yield pg
    finally:
        try:
            if container:
                subprocess.run(["docker", "stop", "-t", "5", container], check=True, stdout=subprocess.DEVNULL)
        finally:
            signal.signal(signal.SIGTERM, previous)


class Postgres:
    def __init__(self, container, work):
        self.work = work
        self.command = ["docker", "exec", "-iu", "postgres", container]
        self.psql = [*self.command, "psql", "-XAt", "-v", "ON_ERROR_STOP=1", "-h", "/sock"]
        self.rails_args = ["-v", f"{work}/socket:/sock:ro", "-v", f"{work}/rails:/rails:ro", "-e", "PGPASSFILE=/rails"]
        self.reader_env = dict(LIBRARY_DB=f"postgres://reader@/library?host={work}/socket&sslmode=disable",
                               PGPASSFILE=str(work/"reader.pass"))
        self.dump_key = secrets.token_hex(16)

    def setup(self):
        # Pass credentials only via stdin and per-role files outside the Ruby fixture.
        sql = ""
        for role, file in (("rails", "rails"), ("reader", "reader.pass")):
            password = secrets.token_hex(32)
            path = self.work/file
            path.touch(mode=0o600)
            path.write_text(f"*:5432:library:{role}:{password}\n")
            sql += f"CREATE ROLE {role} LOGIN PASSWORD '{password}';\n"
        sql += """
            CREATE DATABASE library OWNER rails;
            REVOKE ALL ON DATABASE library FROM PUBLIC;
            GRANT CONNECT ON DATABASE library TO reader;
        """
        subprocess.run(self.psql, input=sql, text=True, check=True, capture_output=True)

    def grant(self, src):
        subprocess.run([*self.psql, "-d", "library"], input="""
            REVOKE CREATE ON SCHEMA public FROM PUBLIC;
            GRANT SELECT ON books, chapters TO reader;
        """, text=True, check=True)
        self.check_permissions(src)

    def check_permissions(self, src):
        shutil.copy(Path(__file__).with_name("permissions_test.go"), src)
        test = subprocess.run(["go", "test", "-count=1", "-v", "-run", "^TestReaderPermissions$", "."],
                              cwd=src, env=dict(os.environ, **self.reader_env), text=True, stdout=subprocess.PIPE)
        if test.returncode or "--- PASS: TestReaderPermissions (" not in test.stdout:
            raise SystemExit("Expected TestReaderPermissions to pass, got " + test.stdout)
        print("Reader denied unrelated reads, writes and table creation.", flush=True)

    def snapshot(self):
        schema = subprocess.check_output([*self.command, "pg_dump", "-h", "/sock", "-s",
                                          "--restrict-key="+self.dump_key, "library"], text=True)
        # Include Rails metadata and full sequence state (including is_called).
        rows = subprocess.check_output([*self.psql, "-d", "library"], text=True, input=r"""
            SELECT format('SELECT jsonb_build_object(%L, jsonb_agg(t)) FROM (SELECT * FROM public.%I ORDER BY 1) t', relname, relname)
            FROM pg_class WHERE relnamespace = 'public'::regnamespace AND relkind IN ('r', 'S')
            \gexec
        """)
        result = {"schema": schema}
        for line in rows.splitlines():
            result.update(json.loads(line))
        return result
