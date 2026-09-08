This prototype addresses the problem of agent servers not initializing correctly or receiving requests before they are fully ready, leading to errors and unexpected behavior. This affects the reliability and stability of agent deployments, particularly in streaming or embedded contexts. Developers need a robust way to ensure their agent instances are genuinely "ready" before traffic is routed to them.

**Why this project shape/stack was chosen:**
A Go service is an excellent fit for this problem. Go's strong concurrency primitives, fast startup times, and efficient networking make it ideal for building lightweight, reliable health-check and readiness probes. A simple HTTP server can expose readiness endpoints that agent orchestrators or load balancers can poll, providing a clear signal of an agent's operational status. The `net/http` package is mature and robust for this kind of service.

**Setup and usage instructions (zero API keys):**

1.  **Save the files:** Save the `main.go` and `go.mod` files into a directory (e.g., `agent-readiness-probe`).
2.  **Navigate to the directory:** `cd agent-readiness-probe`
3.  **Run the service:** `go run .`
    The service will start on `http://localhost:8080`.
4.  **Check the health endpoint:**
    Open your browser or use `curl` to visit:
    `http://localhost:8080/health`
    You should see: `{"status":"UP"}`

5.  **Check the readiness endpoint (initially NOT READY):**
    Open your browser or use `curl` to visit:
    `http://localhost:8080/ready`
    You should see: `{"status":"NOT_READY","reason":"Agent still initializing"}`

6.  **Trigger readiness:**
    After 5 seconds (the simulated initialization time in `main.go`), visit `http://localhost:8080/ready` again.
    You should now see: `{"status":"READY"}`

This demonstrates how an external system can poll `/ready` and only route traffic to the agent once it transitions to `READY`.

**Optional real-LLM adapter:**
This project is pure orchestration/protocol work with no direct LLM involvement. It provides infrastructure for *any* agent system, regardless of its underlying LLM or reasoning engine. Therefore, no LLM adapter is provided or needed.
