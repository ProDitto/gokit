# Goship Service Runbook

This document provides operational guidance for running, monitoring, and debugging services built with the Goship framework.

## 1. Monitoring

### Health Checks

Goship exposes two standard health check endpoints, designed for use with orchestrators like Kubernetes.

- **Liveness Probe (`/healthz`):**
    - **Purpose:** Indicates if the application process is running and responsive. It does not check external dependencies.
    - **Expected Response:** `HTTP 200 OK` with `{"status":"ok"}`.
    - **Action:** If this endpoint fails, the orchestrator should restart the container.

- **Readiness Probe (`/readyz`):**
    - **Purpose:** Indicates if the application is ready to accept traffic. It runs all registered health checks against external dependencies (e.g., databases, message queues).
    - **Expected Response (Success):** `HTTP 200 OK` with a detailed JSON body showing all checks passed.
    - **Expected Response (Failure):** `HTTP 503 Service Unavailable` with a detailed JSON body showing which check(s) failed.
    - **Action:** If this endpoint fails, the orchestrator should remove the instance from the load balancer's pool until it becomes ready again.

### Metrics

If enabled, Goship exposes Prometheus-compatible metrics at the `/metrics` endpoint.

- **Scraping:** Configure your Prometheus instance to scrape the `/metrics` endpoint on your application's port.
- **Key Metrics:**
    - `http_requests_total`: A counter for the total number of HTTP requests processed.
        - **Labels:** `app`, `method`, `path`, `code`
        - **Example Query:** `sum(rate(http_requests_total{app="my-service", code=~"5.."}[5m]))` to alert on high error rates.
    - `http_request_duration_seconds`: A histogram of HTTP request latency.
        - **Labels:** `app`, `method`, `path`
        - **Example Query:** `histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket{app="my-service"}[5m])) by (le))` to track p99 latency.

### Logging

Goship services produce structured JSON logs to `stdout`.

- **Format:** Logs are in JSON format, making them easy to parse and index by log aggregation systems (e.g., ELK Stack, Splunk, Loki).
- **Key Fields:**
    - `level`: Log level (e.g., "info", "warn", "error").
    - `ts`: Timestamp.
    - `msg`: The log message.
    - `req_id`: A unique ID for each HTTP request, allowing you to trace a request's entire lifecycle through the logs.
    - `method`: HTTP request method (e.g., "GET").
    - `path`: HTTP request path.
    - `status`: HTTP response status code.
    - `duration_ms`: Request processing time in milliseconds.
    - `remote_addr`: Client IP address.

## 2. Debugging

### Pprof Profiling

If enabled in the configuration, Go's pprof debugging endpoints are available under `/debug/pprof/`.

- **Security:** These endpoints are **disabled by default in production** and should be protected by IP whitelisting or other authentication mechanisms if enabled. See `SECURITY.md`.
- **Usage:** Use the `go tool pprof` command to analyze runtime data.
    - **CPU Profile:** `go tool pprof "http://<host>:<port>/debug/pprof/profile?seconds=30"`
    - **Heap Profile:** `go tool pprof "http://<host>:<port>/debug/pprof/heap"`

## 3. Configuration

Configuration is managed via a YAML file and can be overridden by environment variables.

- **File:** By default, the application looks for a `config.yaml` file.
- **Environment Variables:**
    - Any configuration key can be overridden with an environment variable.
    - The variable name must be prefixed with `GOSHIP_`, be in uppercase, and use underscores (`_`) as separators.
    - **Example:** To override `server.port`, set the environment variable `GOSHIP_SERVER_PORT=8081`.

## 4. Shutdown

The application performs a graceful shutdown when it receives a `SIGINT` (Ctrl+C) or `SIGTERM` signal.

- **Process:**
    1. The HTTP server stops accepting new connections.
    2. It waits for active requests to complete, up to the `shutdownTimeout` duration.
    3. Registered `OnStop` hooks are executed (e.g., to close database connections).
    4. The application exits.
- **Forced Shutdown:** If a second signal is received, the application will exit immediately.

