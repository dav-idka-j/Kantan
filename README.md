# Kantan

Requirements:
- [golang](https://go.dev/)
- [gcc](https://gcc.gnu.org/)

Run:
```bash
CGO_ENABLED=1 go run cmd/kantan/main.go
```

`CGO_ENABLED=1` is required for the sqlite driver.

Run tests via:
```bash
CGO_ENABLED=1 go test ./...
```

## Running with Podman Compose

```bash
# Get the app user’s numeric IDs
podman compose run --rm --entrypoint sh kantan -c 'id'
```

```bash
# Then use those IDs to change ownership of the host directory in Podman's user namespace
podman unshare chown -R <uid>:<gid> ./data
```
