"""Run the blog attachment journey against a fresh, private RustFS bucket."""

import os
from pathlib import Path
import re
import secrets
import subprocess
import xml.etree.ElementTree as ET

# rustfs/rustfs:1.0.7
IMAGE = "rustfs/rustfs@sha256:69bd3c4d8d79b74723bfd68c9fbd9085155d4d4b44a5a136d87502f3075cc68c"
REGION = "us-east-1"
BUCKET = "tram-blog"


def check(endpoint, access, secret):
    def request(method, path="", *options, signed=True, want=200):
        args = ["curl", "-q", "--silent", "--show-error", "--noproxy", "*",
                "--max-time", "10", "--request", method, "--write-out", "%{http_code}"]
        config = b""
        if signed:
            args.extend(["--aws-sigv4", f"aws:amz:{REGION}:s3", "--config", "-"])
            config = f'user = "{access}:{secret}"\n'.encode()
        data = subprocess.check_output([*args, *options, f"{endpoint}/{BUCKET}{path}"], input=config)
        status = int(data[-3:])
        if status != want:
            raise SystemExit(f"RustFS {method} {path}: expected {want}, got {status}")
        return data[:-3]

    # Docker can accept a connection before the service is listening inside.
    request("PUT", "", "--retry", "10", "--retry-all-errors", "--retry-delay", "1")
    env = {k: v for k, v in os.environ.items()
           if not k.startswith("BLOG_S3_") and k != "BLOG_STORAGE_ROOT"}
    env.update(BLOG_S3_ENDPOINT=endpoint, BLOG_S3_BUCKET=BUCKET, BLOG_S3_REGION=REGION,
               BLOG_S3_ACCESS_KEY=access, BLOG_S3_SECRET_KEY=secret)
    result = subprocess.run(["go", "run", "./internal/check", "attachments-s3"], env=env)
    if result.returncode:
        raise SystemExit(result.returncode)

    listing = ET.fromstring(request("GET", "?list-type=2"))
    keys = listing.findall("{*}Contents/{*}Key")
    expected = 2 if env.get("TRAM_TEST_POSTGRES_URL") else 1
    if len(keys) != expected or listing.findtext("{*}IsTruncated") != "false":
        raise SystemExit(f"Expected one stored file per database, found {len(keys)}")
    notes = Path("blog/app/controllers/testdata/notes.txt").read_bytes()
    for key in keys:
        if not re.fullmatch("[a-f0-9]{32}", key.text or ""):
            raise SystemExit("Expected a private object with a random storage key")
        path = "/" + key.text
        request("GET", path, signed=False, want=403)
        request("PUT", path, "--header", "If-None-Match: *", "--data", "replacement", want=412)
        if request("GET", path) != notes:
            raise SystemExit("Stored bytes differ from notes.txt")
    print("Verified private reads, conditional creation and one unchanged object per database")


def main():
    access, secret = secrets.token_hex(10), secrets.token_hex(20)
    env = dict(os.environ, RUSTFS_ACCESS_KEY=access, RUSTFS_SECRET_KEY=secret)
    container = subprocess.check_output([
        "docker", "run", "--detach", "--rm", "--log-driver=none",
        "--publish", "127.0.0.1::9000", "--env", "RUSTFS_ACCESS_KEY",
        "--env", "RUSTFS_SECRET_KEY", "--env", "RUSTFS_CONSOLE_ENABLE=false", IMAGE,
    ], text=True, env=env).strip()
    try:
        addr = subprocess.check_output(["docker", "port", container, "9000/tcp"], text=True).strip()
        host, port = addr.split(":")
        if host != "127.0.0.1" or not port.isdecimal():
            raise SystemExit("Expected a local Docker port")
        check("http://" + addr, access, secret)
    finally:
        subprocess.run(["docker", "rm", "-fv", container], check=True, stdout=subprocess.DEVNULL)


if __name__ == "__main__":
    main()
