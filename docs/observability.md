# Observability

Both implementations expose Prometheus-compatible metrics for performance comparison.

Endpoints:

- Java: `http://localhost:8080/actuator/prometheus`
- Go: `http://localhost:8081/metrics`
- Prometheus UI: `http://localhost:9090`

If Docker is running with alternate ports:

```powershell
$env:JAVA_HOST_PORT = "18080"
$env:GO_HOST_PORT = "18081"
$env:PROMETHEUS_HOST_PORT = "19090"
docker compose up --build
```

Then use:

- Java: `http://localhost:18080/actuator/prometheus`
- Go: `http://localhost:18081/metrics`
- Prometheus UI: `http://localhost:19090`

Prometheus jobs:

- `java-banking` scrapes `/actuator/prometheus`
- `go-banking` scrapes `/metrics`

Important metrics for thesis comparison:

- `http_server_requests_seconds_count` and `http_server_requests_seconds_sum` for Java HTTP traffic
- `banking_go_http_requests_total` for Go HTTP traffic
- `banking_go_http_request_duration_seconds_bucket` for Go latency percentiles
- JVM metrics such as memory, threads, and GC from Java Actuator
- Go runtime metrics such as goroutines, memory, and GC from the Go Prometheus client

Suggested Prometheus queries:

```promql
rate(banking_go_http_requests_total[1m])
histogram_quantile(0.95, rate(banking_go_http_request_duration_seconds_bucket[1m]))
rate(http_server_requests_seconds_count[1m])
histogram_quantile(0.95, rate(http_server_requests_seconds_bucket[1m]))
```

Use these together with the k6 JSON summaries to compare throughput, latency, and error rate.

For a complete run that captures metrics before and after k6 traffic, use:

```powershell
.\scripts\run-performance-experiment.ps1
```
