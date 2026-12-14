# Check the blog against a private S3 bucket

From the repository root on Linux, with Go, Chrome or Chromium, Python 3,
local Docker and curl with `--aws-sigv4` available, run

```sh
python3 internal/check/testdata/s3/check.py
```

Set `CHROME_BIN` if needed. The check runs on SQLite and repeats on a
[dedicated PostgreSQL test database](../../../../REFERENCE.md#checks) when
`TRAM_TEST_POSTGRES_URL` is set.

The script starts a pinned RustFS container on a random loopback port.
It generates temporary credentials and ignores existing blog storage settings.
The [browser check](../../attachments.go) signs in, publishes a post, uploads
a file and tries to replace it. After restarting the app in a new directory,
a reader without cookies downloads the original bytes.

The script counts the objects left in the bucket and expects one per database.
It checks that anonymous reads fail, a conditional write to each existing
key returns HTTP 412 and a signed read still returns the original file.
Cleanup removes the container and its data. The Docker image stays cached.
This checks RustFS locally. It does not exercise a hosted provider or its access policies.
