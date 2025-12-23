# go-grpc

start

```bash
go run cmd/compute.svc/main.go
```

build

```bash
go build -ldflags "-s -w" -o app_name main.go
```

or

```bash
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o app_name main.go
```

> hapus `-ldflags "-s -w"` untuk membiarkan informasi debug
> GOOS=linux GOARCH=amd64
> GOOS=linux GOARCH=arm64
> GOOS=darwin GOARCH=arm64
> GOOS=darwin GOARCH=amd64
> GOOS=windows GOARCH=amd64
> GOOS=linux GOARCH=arm

or

```bash
air
```

buf (generate proto)
```bash
buf generate
```
