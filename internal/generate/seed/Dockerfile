# Rebuild from the app root with a fresh context each time.
# go tool tram generate --check &&
# ctx=$(mktemp -d) &&
# CGO_ENABLED=0 GOOS=linux go build -trimpath -o "$ctx/tram-server" . &&
# docker build -f Dockerfile -t myapp "$ctx" &&
# rm "$ctx/tram-server" && rmdir "$ctx"
#
# For a reader, skip migration and the volume. Export SOURCE_DATABASE_URL
# with a PostgreSQL reader URL reachable from the container, then run
# docker run --rm -p 127.0.0.1:3000:3000 -e SOURCE_DATABASE_URL myapp
#
# If this app owns its schema, migrate and serve with the same volume.
# docker run --rm -v myapp-data:/data myapp migrate
# docker run --rm -d --name myapp -p 127.0.0.1:3000:3000 -v myapp-data:/data myapp
# Run docker stop myapp, then repeat the second command with the same volume.
# SQLite defaults to /data/tram.sqlite3. Existing /data and its contents must
# be writable by UID 65532.
#
# Use HTTPS for authenticated traffic outside loopback. Docker may forward
# local connections through its gateway.
FROM golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f AS files
RUN install -d -m 0700 -o 65532 -g 65532 /rootfs/data /rootfs/tmp

FROM scratch
COPY --from=files /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=files /rootfs/ /
COPY --chmod=0555 tram-server /app
USER 65532:65532
WORKDIR /data
ENV ADDR=:3000
EXPOSE 3000
STOPSIGNAL SIGINT
ENTRYPOINT ["/app"]
