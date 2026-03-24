# Temporal Workflow Demo — Runbook

A step-by-step guide to setting up, running, and testing the `temporal-demo` Go project.

---

## Table of Contents

1. [Overview](#overview)
2. [Prerequisites](#prerequisites)
3. [Project Structure](#project-structure)
4. [Installation](#installation)
5. [Running the Tests](#running-the-tests)
6. [Running End-to-End](#running-end-to-end)
7. [Exploring the Temporal UI](#exploring-the-temporal-ui)
8. [Common Errors and Fixes](#common-errors-and-fixes)

---

## Overview

This project demonstrates the core concepts of [Temporal](https://temporal.io) — a durable workflow orchestration platform — using Go. It models an **order processing pipeline** with four sequential steps:

```
ValidateOrder → ChargePayment → ShipOrder → SendConfirmation
```

Each step is a Temporal **Activity** (isolated, retriable unit of work). The **Workflow** orchestrates them in order, applying retry policies and timeouts. A **Worker** process polls the Temporal server and executes the workflow and activity logic. A **Starter** submits workflow executions to the server.

---

## Prerequisites

### 1. Go 1.21 or later

The project uses Go modules. Download from https://go.dev/dl/ or install via your system package manager.

```bash
# Verify
go version
# Expected: go version go1.21.x or later (this project was built with go1.25.8)
```

### 2. Temporal CLI (dev server)

The Temporal CLI includes a self-contained development server — no database required.

> **Important:** Do NOT use the `temporalio/auto-setup` Docker image for local development. That image is designed for production and requires an external database (Cassandra or PostgreSQL). It will bind to the container's internal IP and be unreachable from `localhost`.

**Install via the official installer (Linux/macOS):**

```bash
curl -fsSL https://temporal.download/cli.sh | sh
```

The binary is installed to `~/.temporalio/bin/temporal`. Add it to your PATH permanently:

```bash
# bash
echo 'export PATH="$PATH:$HOME/.temporalio/bin"' >> ~/.bashrc && source ~/.bashrc

# zsh
echo 'export PATH="$PATH:$HOME/.temporalio/bin"' >> ~/.zshrc && source ~/.zshrc
```

**Verify:**

```bash
temporal --version
# Expected: temporal version 1.x.x (Server 1.x.x, UI 2.x.x)
```

**Alternative — macOS with Homebrew:**

```bash
brew install temporal
```

### 3. Git (optional)

Only needed if you are cloning this project from a repository.

```bash
git --version
```

---

## Project Structure

```
temporal-demo/
├── go.mod                          # Go module definition (module: temporal-demo)
├── go.sum                          # Dependency checksums
├── RUNBOOK.md                      # This document
│
├── activity/
│   ├── activities.go               # Activity functions: ValidateOrder, ChargePayment,
│   │                               #   ShipOrder, SendConfirmation
│   └── activities_test.go          # Unit tests for each activity
│
├── workflow/
│   ├── order_workflow.go           # Workflow definition: OrderWorkflow
│   │                               #   Declares task queue name, retry policies, timeouts
│   └── order_workflow_test.go      # Workflow tests using Temporal's TestWorkflowEnvironment
│                                   #   (no server required)
│
├── worker/
│   └── main.go                     # Long-running process: connects to Temporal server,
│                                   #   registers workflow + activities, polls for tasks
│
└── starter/
    └── main.go                     # One-shot client: submits two sample orders and
                                    #   blocks until each workflow completes
```

### Key concepts at a glance

| Concept | File | What it shows |
|---|---|---|
| Activity | `activity/activities.go` | Isolated units of work with real I/O |
| Workflow | `workflow/order_workflow.go` | Durable orchestration, sequential steps |
| RetryPolicy | `workflow/order_workflow.go:29` | Per-activity exponential backoff config |
| Activity timeout | `workflow/order_workflow.go:28` | `StartToCloseTimeout` per step |
| Tolerated failure | `workflow/order_workflow.go:68` | Email error ignored; workflow still succeeds |
| Workflow ID idempotency | `starter/main.go:35` | Re-submitting same ID reuses existing run |
| Unit testing workflows | `workflow/order_workflow_test.go` | Mock activities, time-skipping, no server needed |

---

## Installation

```bash
# 1. Enter the project directory
cd temporal-demo

# 2. Download all Go dependencies
go mod download

# 3. Verify the build compiles cleanly
go build ./...
```

---

## Running the Tests

All tests run **without a Temporal server**. The Temporal SDK ships a `testsuite` package that simulates the server in-process, including automatic time-skipping for retry backoff delays.

```bash
# Run all tests with verbose output
go test ./activity/... ./workflow/... -v
```

### What each test covers

**Activity tests** (`activity/activities_test.go`) — exercise each function directly:

| Test | Scenario |
|---|---|
| `TestValidateOrder_Valid` | Happy path validation |
| `TestValidateOrder_InvalidCustomer` | Customer ID `"invalid"` returns an error |
| `TestValidateOrder_ZeroAmount` | Amount ≤ 0 returns an error |
| `TestChargePayment_Success` | Normal charge succeeds |
| `TestChargePayment_FlakyOrder` | Order ID `"flaky-order"` always errors (simulates a retriable gateway timeout) |
| `TestShipOrder` | Returns a tracking number |
| `TestSendConfirmation` | Email sends without error |
| `TestValidateOrder_Direct` | Calls the activity function directly with `context.Background()` |

**Workflow tests** (`workflow/order_workflow_test.go`) — mock activities and verify orchestration logic:

| Test | Scenario |
|---|---|
| `Test_HappyPath` | All four steps succeed; result contains `"successfully processed"` |
| `Test_ValidationFailure` | Validation errors; payment and shipping are never called |
| `Test_PaymentFailure` | All payment retries exhausted; workflow fails |
| `Test_InvalidAmount` | Zero-amount order fails at validation |
| `Test_ConfirmationEmailFailureIsIgnored` | SMTP error on the last step; workflow still succeeds |

### Expected output (abbreviated)

```
--- PASS: TestValidateOrder_Valid (0.13s)
--- PASS: TestChargePayment_FlakyOrder (0.00s)
...
--- PASS: TestOrderWorkflow/Test_HappyPath (0.00s)
--- PASS: TestOrderWorkflow/Test_ConfirmationEmailFailureIsIgnored (0.05s)
PASS
ok  	temporal-demo/activity	0.65s
ok  	temporal-demo/workflow	0.07s
```

Note: the workflow tests are near-instant because the test environment skips retry timers automatically.

---

## Running End-to-End

You need **three separate terminals** open in the `temporal-demo` directory.

### Terminal 1 — Start the Temporal dev server

```bash
temporal server start-dev
```

Expected output:

```
Temporal CLI 1.x.x (Server 1.x.x, UI 2.x.x)

Temporal Server:  localhost:7233
Temporal UI:      http://localhost:8233
```

Leave this running for the entire session. The dev server stores all state in memory — it resets when you stop it.

### Terminal 2 — Start the Worker

The worker is a long-running process that connects to the server, registers the workflow and all activities, then polls the `order-processing` task queue for work.

```bash
cd temporal-demo
go run ./worker/
```

Expected output:

```
2026/03/24 13:16:32 Worker listening on task queue: order-processing
2026/03/24 13:16:32 INFO  Started Worker Namespace default TaskQueue order-processing WorkerID ...
```

Leave this running.

### Terminal 3 — Submit workflows with the Starter

The starter creates two `OrderWorkflow` executions and waits synchronously for each to complete.

```bash
cd temporal-demo
go run ./starter/
```

Expected output:

```
Started workflow  workflowID=order-workflow-ORD-001  runID=...
[ValidateOrder]  Validating order ORD-001 for customer cust-42
[ChargePayment]  Charging $99.99 for order ORD-001
[ShipOrder]      Creating shipment for order ORD-001
[SendConfirmation] Emailing customer cust-42: Order ORD-001 shipped — tracking: TRACK-ORD-001-001
Workflow ORD-001 result: Order ORD-001 successfully processed — Order ORD-001 shipped — tracking: TRACK-ORD-001-001

Started workflow  workflowID=order-workflow-ORD-002  runID=...
...
Workflow ORD-002 result: Order ORD-002 successfully processed — Order ORD-002 shipped — tracking: TRACK-ORD-002-001
```

### Idempotency behaviour

The starter assigns a fixed `WorkflowID` per order (e.g. `order-workflow-ORD-001`). If you run `go run ./starter/` again **while the server is still running**, Temporal will return the result of the already-completed run instead of starting a new one. To trigger a fresh execution, either restart the dev server or change the order IDs in `starter/main.go`.

---

## Exploring the Temporal UI

While the dev server is running, open a browser and go to:

```
http://localhost:8233
```

From the UI you can:

- **List all workflow executions** and see their status (Running, Completed, Failed)
- **Inspect workflow history** — every activity start, completion, and retry is recorded as an immutable event
- **View retry attempts** — if an activity failed and was retried, each attempt appears separately with its error message
- **See input/output payloads** for each workflow and activity call
- **Search by Workflow ID** — e.g. search for `order-workflow-ORD-001` to find a specific run

---

## Common Errors and Fixes

### `connection refused` on port 7233

```
Unable to create Temporal client: failed reaching server: ... dial tcp 127.0.0.1:7233: connect: connection refused
```

**Cause:** The Temporal dev server is not running, or it was started with the wrong image.

**Fix:** Start the dev server in a separate terminal:

```bash
temporal server start-dev
```

Do not use `docker run temporalio/auto-setup` — that image requires a database and binds to the container's internal IP, not `localhost`.

---

### Worker exits immediately with `Unable to create Temporal client`

Same cause as above. Always start the Temporal dev server before running the worker or starter.

---

### `go: command not found`

Go is not installed or not on your PATH.

**Fix:** Install from https://go.dev/dl/ and follow the PATH instructions for your OS.

---

### `temporal: command not found`

The Temporal CLI binary is not on your PATH.

**Fix:**

```bash
export PATH="$PATH:$HOME/.temporalio/bin"
# Make permanent:
echo 'export PATH="$PATH:$HOME/.temporalio/bin"' >> ~/.bashrc && source ~/.bashrc
```

---

### Workflow completes instantly on second run (no activity logs)

**Cause:** Workflow ID deduplication — the dev server returned the cached result of the previous completed run.

**Fix:** Restart the dev server (`Ctrl+C` in Terminal 1 and re-run `temporal server start-dev`), or change the `WorkflowID` values in `starter/main.go`.
