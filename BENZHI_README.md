# Docker verification

The image retains the complete Go toolchain for metric validation, normalization, label filtering, concurrent sink fanout, retry, health summaries, and OpenMetrics encoding.

```bash
./build_benzhi_docker.sh ygw-go-07-02:amd64 linux/amd64
./build_benzhi_docker.sh ygw-go-07-02:arm64 linux/arm64
docker run --rm -it ygw-go-07-02:amd64
go test ./...
go build ./...
go vet ./...
go run ./cmd/metric-demo
```
