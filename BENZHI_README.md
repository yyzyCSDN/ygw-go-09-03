# Container verification

Build with `docker build -f benzhi.Dockerfile -t ygw-go-09-03 .`, run tests
with `docker run --rm ygw-go-09-03 go test ./...`, or open an interactive model
shell with `docker run --rm -it ygw-go-09-03 bash`. Dependencies are preloaded
and runtime module access is disabled. The script checks amd64 and arm64.
