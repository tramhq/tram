"""Disposable PostgreSQL for Rails replays. No TCP, host database or shared roles."""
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
printf '%s\\n' 'local all postgres peer' 'local library reader,rails,editor scram-sha-256' >/tmp/cluster/pg_hba.conf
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

    def login(self, role, file):
        # Pass credentials only via stdin and per-role files outside the Ruby fixture.
        password = secrets.token_hex(32)
        path = self.work/file
        path.touch(mode=0o600)
        path.write_text(f"*:5432:library:{role}:{password}\n")
        return f"CREATE ROLE {role} LOGIN PASSWORD '{password}';\n"

    def setup(self):
        sql = self.login("rails", "rails") + self.login("reader", "reader.pass")
        sql += """
            CREATE DATABASE library OWNER rails;
            REVOKE ALL ON DATABASE library FROM PUBLIC;
            GRANT CONNECT ON DATABASE library TO reader;
        """
        subprocess.run(self.psql, input=sql, text=True, check=True, capture_output=True)

    def grant_editor(self):
        sql = self.login("editor", "editor.pass") + """
            REVOKE CREATE ON SCHEMA public FROM PUBLIC;
            GRANT CONNECT ON DATABASE library TO editor;
            GRANT SELECT (id, author_id, title, lock_version),
                  UPDATE (title, lock_version, updated_at) ON posts TO editor;
            GRANT INSERT (post_id, revision, author_id, old_title, new_title) ON title_changes TO editor;
            GRANT SELECT (id, title, created_at) ON posts TO reader;
            ALTER TABLE posts ENABLE ROW LEVEL SECURITY;
            CREATE POLICY published_only ON posts FOR SELECT TO reader USING (published);
            CREATE POLICY corrections ON posts TO editor USING (true);
        """
        subprocess.run([*self.psql, "-d", "library"], input=sql, text=True, check=True, capture_output=True)
        # The archive query has no publication filter. Exercise the reader policy
        # and inspect effective privileges before running either Go command.
        access = subprocess.check_output([*self.psql, "-q", "-d", "library"], text=True, input="""
            SET ROLE reader;
            SELECT array_agg(id ORDER BY id) FROM posts;
            RESET ROLE;
            SELECT rolname, relname FROM pg_roles CROSS JOIN pg_class
            WHERE rolname IN ('reader','editor') AND relnamespace = 'public'::regnamespace
              AND relkind IN ('r','p') AND has_table_privilege(rolname, pg_class.oid, 'DELETE,TRUNCATE,TRIGGER');
            SELECT grantee, table_name, privilege_type, array_agg(column_name ORDER BY column_name)
            FROM information_schema.column_privileges
            WHERE table_schema = 'public' AND grantee IN ('editor', 'reader', 'PUBLIC')
            GROUP BY 1, 2, 3 ORDER BY 1, 2, 3;
            SELECT rolname FROM pg_roles WHERE rolname IN ('reader','editor') AND (
                has_database_privilege(rolname, 'library', 'CREATE,TEMP') OR
                has_schema_privilege(rolname, 'public', 'CREATE'));
        """)
        if access.splitlines() != ["{1,3}", "editor|posts|SELECT|{author_id,id,lock_version,title}",
                                   "editor|posts|UPDATE|{lock_version,title,updated_at}",
                                   "editor|title_changes|INSERT|{author_id,new_title,old_title,post_id,revision}",
                                   "reader|posts|SELECT|{created_at,id,title}"]:
            raise SystemExit("Unexpected PostgreSQL access: " + access)
        return dict(TRAM_EDITOR_DB=f"postgres://editor@/library?host={self.work}/socket&sslmode=disable",
                    PGPASSFILE=str(self.work/"editor.pass"))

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
        # U+2028 is valid inside a JSON string. Only the psql newline ends a record.
        for line in rows.removesuffix("\n").split("\n"):
            result.update(json.loads(line))
        return result
