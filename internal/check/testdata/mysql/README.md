# Can the blog keep its guarantees on MySQL?

These optional tests exercise MySQL itself. Tram currently supports SQLite and PostgreSQL. [D147](../../../../DECISIONS.md#d147-keep-mysql-in-production) describes what the applications still need.

## Interrupt a migration and save a reply

Use Linux, including WSL2, as an ordinary user with Go 1.26+ and MySQL Community Server 8.4. Put `mysqld` on PATH. For a relocated distribution set `MYSQL_BASEDIR` to its absolute installation directory. From the repository root run

```sh
GOWORK=off CGO_ENABLED=0 go -C internal/check/testdata/mysql test -count=1 -v -run Native .
```

The [test server](server_test.go) creates a private data directory under the system temporary directory and listens only on its own Unix socket. Use a short `TMPDIR` if the socket path is too long. Leave application databases alone. The test takes no connection string and removes the server and data on normal exit. The driver belongs to [this module](go.mod) alone.

Look for both `TestNative/migration` and `TestNative/reply` to pass. [The test](native_test.go) deliberately checks the failures too.

* Disconnect after creating a table. Compare its definition and empty history with those of a table created separately. Retry and get a collision. Record a version first and the failed creation leaves that version committed. Compare an ordinary rollback with one after adding a column. Read the earlier row and a later write back too.
* Insert a reply to a missing post. The inline reference accepts it. A table constraint must reject it even if that ID exists in another table. Save a post and reply together and check both values, IDs and timestamps on a second connection. Block deletion of the parent. Fail a read after another insert, roll back and require exactly the first pair.

Changing the foreign key target from `posts` to `notes` should fail. So should changing the recorded version before `ALTER` without changing the number of versions. Both mistakes passed an earlier check.

This is hand-written SQL for two parts of the blog. A full trial still needs the [generated app](../../../../REFERENCE.md#start-from-an-empty-directory), an interrupted upgrade with existing data and a verified recovery path. The test does not exercise Aurora MySQL.
