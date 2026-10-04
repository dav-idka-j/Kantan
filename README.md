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
go test ./...
```
