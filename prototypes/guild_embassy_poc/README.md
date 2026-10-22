# Guild & Embassy Proof-of-Concept Prototype

A standalone, pure Go standard library implementation modeling intra-company multi-agent collaboration (The Guild) and secure inter-company border gateway transit (The Embassy).

Built for **Go 1.25+** with **zero external dependencies** (`go.mod` requires no third-party libraries).

---

## Architecture Overview

```
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                                   ENTERPRISE BOUNDARY                                  │
│                                                                                        │
│   ┌───────────────────────────┐                     ┌───────────────────────────┐      │
│   │   COMPANY A (AlphaCorp)   │                     │   COMPANY B (BetaCorp)    │      │
│   │                           │                     │                           │      │
│   │  ┌─────────────────────┐  │                     │  ┌─────────────────────┐  │      │
│   │  │    GUILD ALPHA      │  │                     │  │     GUILD BETA      │  │      │
│   │  │                     │  │                     │  │                     │  │      │
│   │  │  [Agent A1]         │  │                     │  │  [Agent B1]         │  │      │
│   │  │   (Coordinator)     │  │                     │  │   (Catalog Rep)     │  │      │
│   │  │        │            │  │                     │  │        │            │  │      │
│   │  │   Async Channel &   │  │                     │  │   Async Channel &   │  │      │
│   │  │   Direct RPC Tool   │  │                     │  │   Direct RPC Tool   │  │      │
│   │  │        ▼            │  │                     │  │        ▼            │  │      │
│   │  │  [Agent A2]         │  │                     │  │  [Agent B2]         │  │      │
│   │  │   (Data Specialist) │  │                     │  │   (Settlement Eng)  │  │      │
│   │  └──────────┬──────────┘  │                     │  └──────────▲──────────┘  │      │
│   │             │             │                     │             │             │      │
│   │             ▼             │                     │             │             │      │
│   │   ┌───────────────────┐   │  Cross-Border Link  │   ┌─────────┴─────────┐   │      │
│   │   │  EMBASSY GATEWAY  ├───┼─────────────────────┼──►│  EMBASSY GATEWAY  │   │      │
│   │   │     (Alpha)       │   │  (Protected Transit)│   │     (Beta)        │   │      │
│   │   │ - Data Sanitizer  │   │                     │   │ - Ingress Check   │   │      │
│   │   │ - Outbound ACL    │   │                     │   │ - Inbound ACL     │   │      │
│   │   │ - HITL Approval Q │   │                     │   │ - Agent Routing   │   │      │
│   │   └───────────────────┘   │                     │   └───────────────────┘   │      │
│   └───────────────────────────┘                     └───────────────────────────┘      │
└────────────────────────────────────────────────────────────────────────────────────────┘
```

### 1. Intra-Company Guild (`pkg/guild/`)
- **High-Trust Internal Realm**: Scopes agents, channels, and task queues to a single enterprise.
- **Asynchronous Task Channel**: Broadcasts tasks and lifecycle events (`pending` -> `claimed` -> `in_progress` -> `completed` / `failed`).
- **Atomic Task Claiming (CAS)**: Compare-and-swap state transition ensuring only one agent claims a task.
- **Agent-as-a-Tool (In-Guild RPC)**: Sibling agents invoke each other's specialized tools synchronously in-process.

### 2. Inter-Company Embassy (`pkg/embassy/`)
- **Zero-Trust Border Gateway**: Mediates all communications crossing enterprise perimeters.
- **Data Loss Prevention (DLP)**: Inspects outbound payloads, stripping or redacting confidential fields (`auth_token`, `company_private_tax_id`, `internal_budget_limit`, `private_*`) with `[REDACTED]`.
- **Access Control List (ACL)**: Whitelists authorized partner companies and controls tool export catalogs.
- **Human-in-the-Loop (HITL) Gate**: Suspends sensitive operations into `awaiting_approval` state until an authorized operator explicitly calls `Approve()` or `Reject()`.

### 3. Company Topology (`pkg/company/`)
- Encapsulates enterprise boundaries (`Company` struct holding `Guild` + `Embassy`).
- Enforces strict structural isolation: agents in Company A have references only to their local Guild and Embassy; direct references to foreign companies or foreign agents are structurally prohibited.

---

## Directory Structure

```
prototypes/guild_embassy_poc/
├── go.mod                     # Zero-dependency Go module (Go 1.25)
├── README.md                  # Prototype architectural documentation
├── simulation_test.go         # End-to-end integration test suite
├── cmd/
│   └── simulation/
│       └── main.go            # Standalone CLI simulation executable
└── pkg/
    ├── models/                # Shared domain models & typed errors
    │   ├── types.go
    │   └── errors.go
    ├── guild/                 # Intra-company agent & guild domain
    │   ├── agent.go
    │   ├── channel.go
    │   ├── guild.go
    │   ├── tool.go
    │   └── guild_test.go
    ├── embassy/               # Inter-company border gateway domain
    │   ├── acl.go
    │   ├── border.go
    │   ├── hitl.go
    │   ├── sanitizer.go
    │   └── embassy_test.go
    ├── company/               # Enterprise boundary & simulation topology
    │   ├── company.go
    │   └── company_test.go
    └── simulation/            # 4-phase simulation scenarios & reporting
        ├── runner.go
        └── scenarios.go
```

---

## Quick Start & Execution

### 1. Standalone Simulation CLI
Run the automated end-to-end simulation modeling AlphaCorp and BetaCorp:

```powershell
$env:GOWORK="off"; go run ./cmd/simulation/main.go
```

The script runs all 4 phases, displays structured progress with ASCII status badges, prints an Acceptance Criteria matrix, and terminates with exit code `0`.

### 2. Run Automated Test Suite
Execute the entire unit, adversarial, concurrency, and E2E integration test suite:

```powershell
$env:GOWORK="off"; go test -v ./...
```

To run static analysis:

```powershell
$env:GOWORK="off"; go vet ./...
```

---

## Simulation Phases & Acceptance Criteria Mapping

| AC # | Requirement | Implementation Component | Simulation Scenario | Status |
|---|---|---|---|:---:|
| **AC-1** | Asynchronous task delegation via Guild channel with atomic state updates | `pkg/guild/channel.go`<br>`pkg/guild/guild.go` | **Phase 1: Scenario 1.1**<br>Agent A1 creates audit task; Agent A2 claims via atomic CAS and completes work. | `[PASS]` |
| **AC-2** | Synchronous intra-guild Agent-as-a-Tool RPC invocation | `pkg/guild/tool.go`<br>`pkg/guild/agent.go` | **Phase 1: Scenario 1.2**<br>Agent A1 calls Agent A2's `calculate_risk_score` tool via in-guild RPC. | `[PASS]` |
| **AC-3** | Inter-company access strictly through Embassy; direct bypass impossible | `pkg/company/company.go`<br>`pkg/guild/guild.go` | **Phase 4: Scenario 4.2**<br>Direct cross-guild tool calls and rogue registrations fail closed (`ErrUnauthorized`, `ErrCrossGuildProhibited`). | `[PASS]` |
| **AC-4** | Confidential data filtered/redacted by DLP and unauthorized tools blocked by ACL | `pkg/embassy/sanitizer.go`<br>`pkg/embassy/acl.go` | **Phase 2: Scenario 2.1 & Phase 4: Scenario 4.1**<br>Secrets redacted to `[REDACTED]`; unexported tool `admin_dump_database` blocked with `ErrACLForbidden`. | `[PASS]` |
| **AC-5** | Sensitive operations suspended by HITL gate until approved or rejected | `pkg/embassy/hitl.go`<br>`pkg/embassy/border.go` | **Phase 3: Scenarios 3.1 & 3.2**<br>High-value order suspends until operator approves; unauthorized order rejected with `ErrHITLRejected` without tool execution. | `[PASS]` |
| **AC-6** | Standalone simulation script runs with zero dependencies and exits 0 | `cmd/simulation/main.go`<br>`pkg/simulation/runner.go` | `go run ./cmd/simulation/main.go` runs all phases and exits cleanly with code 0. | `[PASS]` |

---

## Key Security Guarantees
1. **DLP Enforcement**: Plaintext secrets (`internal_budget_limit`, `company_private_tax_id`, `auth_token`, `private_*`) are permanently masked with `[REDACTED]` before leaving Company A's Embassy.
2. **Fail-Closed ACL**: Inbound border requests are validated against partner whitelists and explicit tool exports. Any unexported tool or unauthorized caller receives `ErrACLForbidden`.
3. **HITL Synchronization**: Operations flagged for human approval suspend the calling thread in a non-busy channel wait. Operators inspect sanitized ticket summaries before signaling approval or rejection.
4. **Zero-Trust Network Isolation**: Agents never hold cross-guild pointers or socket addresses. All foreign requests must transit through the local Embassy gateway.
