---
name: do-task
description: "Trigger: do task, feature plan, card analysis, implement ticket, sdd, odd. Analyze task, explain in plain terms, decide SDD/ODD, draft architecture plan, guide parallel implementation, review and test."
license: Apache-2.0
metadata:
  author: gentleman-programming
  version: "2.0"
---

## Activation Contract

Activate when starting work on any feature, ticket, bug, or issue.
This skill governs the complete development lifecycle: plain-language problem intake, strategy routing (SDD vs ODD), technical planning, parallel execution, adversarial review, and testing.

## Hard Rules

- **Explain First in Plain Language**: Always break down the ticket/problem in functional, non-hyper-technical terms first so human and agent align on what is broken or needed before discussing architecture.
- **Strategy Routing (SDD vs ODD)**:
  - Choose **SDD (Spec-Driven Development)** for features adding new tables/fields, multi-tenant RLS changes, cross-cutting flows (backend + frontend), or high-risk business logic. Requires a formal plan in `plans/{ticket-id}-{slug}.md`.
  - Choose **ODD (Organic-Driven Development)** for localized bug fixes, single-file patches, or minor UI tweaks where full spec drafting introduces unnecessary overhead.
- **No Blind Coding**: For SDD, never write production code without explicit user sign-off on the generated plan.
- **Zero Comments In Code (Self-Documenting Code)**: Never write inline comments (`//`) or block comments (`/* */`) inside source code. Logic must be 100% self-explanatory through intention-revealing naming, Value Objects, and strict typing.
- **Strict SOLID Compliance**: Enforce Single Responsibility (1 controller = 1 action, 1 use case = 1 command/query), Open/Closed, Liskov Substitution, Interface Segregation, and Dependency Inversion across all layers.
- **Architectural Tenets**:
  - Backend: Hexagonal / DDD (Domain, Application use cases, Infrastructure single controllers/repositories).
  - Multi-Tenant: Strict PostgreSQL RLS (`tenant_id = current_setting('app.current_tenant_id')`).
  - Frontend: Modular Nuxt 3 with Repository pattern, Pinia store per module, and JWT tenant context injection.
- **Review & Test Discipline**: Every ticket must pass adversarial review (`judgment-day`) and unit tests before triggering E2E verification via `playwright-qa`.

## Decision Gates

| Condition | Action |
|---|---|
| Ambiguous requirements or business uncertainty | Explain the gap in plain terms and ask the human for clarification; do not guess. |
| Feature touches DB schema or multi-tenant policies | Mandatory SDD: plan migrations, RLS policies, and repository filters. |
| Isolated, low-risk fix or localized tweak | Route to ODD: execute directly inline or via bounded worker, verifying immediately. |
| Plan drafted in `plans/` | STOP and present to user for approval before dispatching workers. |
| Code completed and unit tests green | Run `judgment-day` review, then hand off to `playwright-qa`. |

## Execution Steps

0. **Pre-flight & Auto-Bootstrap**:
   - Check if project dependencies (`node_modules`) exist; if not, execute `npm install` (or detected package manager).
   - Verify PostgreSQL / Docker status; if down, run `docker compose up -d`.
   - Read `AGENTS.md` and verify that the 4 subagents (`backend-worker`, `frontend-worker`, `security-auditor`, `qa-playwright`) are defined in runtime via `define_subagent` if needed.
1. **Intake & Plain Language Breakdown**:
   - Read ticket details, user story, and acceptance criteria.
   - Explain the problem in simple, clear language: What is the user trying to do? What is currently failing or missing?
2. **Strategy Selection (SDD vs ODD)**:
   - Declare whether this ticket runs under SDD or ODD, justifying why.
3. **Plan Generation & Domain Modeling Gate (for SDD)**:
   - **Domain Modeling First**: Define the pure domain layer before touching infrastructure:
     - Pure Entities & Value Objects (zero external dependencies).
     - Business invariants & domain rules (e.g., validation, status transitions, tenant boundary rules).
     - Repository interface contracts (ports).
   - Detail the technical implementation in `plans/{ticket-id}-{slug}.md`:
     - Domain models & invariants
     - Backend single controllers & PostgreSQL RLS policies
     - Frontend repository & Pinia state
     - Multi-tenant isolation verification points
     - Unit test plan
   - Request user sign-off on the domain model and architecture before writing the first line of code.
4. **Parallel Worker Execution**:
   - Dispatch Backend Worker: domain logic, use case, single controller, migrations/RLS.
   - Dispatch Frontend Worker: module UI, repository client, Pinia store, JWT injection.
5. **Review, Unit Verification & QA Test Plan Generation**:
   - Run adversarial review via `judgment-day`.
   - Run unit/integration tests (backend test suite and frontend unit tests with mocks).
   - **Generate QA Specification Document (`plans/{ticket-id}-qa-matrix.md`)**:
     Document the complete test strategy for `playwright-qa`:
     - **Business Model Context**: The core business problem, why it exists, and ubiquitous language.
     - **What was Built & Architectural Rationale**: Explanation of domain entities, use cases, PostgreSQL RLS, Nuxt 3 repositories, and middleware (including `Idempotency-Key` enforcement).
     - **Blast Radius & Adjacent Flows Analysis**: Explicit mapping of all upstream dependencies (e.g. source orders, client balances) and downstream side-effects (e.g. invoice statuses, stock, ledger, audit tables).
     - **Client Requirements Checklist**: Concrete acceptance criteria to validate.
     - **Unforeseen Edge Cases & Risk Vectors**: Potential pitfalls (duplicate submissions, race conditions, negative money amounts, tenant leakage).
     - **Adversarial Test Runbook (4-Tier Exploitation & Regression Matrix)**:
       - *Nominal Flow*: Client acceptance criteria verification.
       - *Adjacent & Downstream Integrity*: Verifying connected workflows (did updating entity A correctly trigger state transitions and balance updates in entity B across all roles?).
       - *Multi-Tenant Attack*: Attempting cross-tenant access via direct ID/URL or header spoofing (`X-Tenant-ID`).
       - *RBAC & Privilege Escalation*: Testing unprivileged vs privileged role boundaries on both target and adjacent features.
       - *Financial Exploitation & Idempotency*: Concurrent duplicate payment/mutation spam to assert `Idempotency-Key` middleware and single-processing guarantee.
6. **E2E Handoff & Browser Exploitation**:
   - Trigger `playwright-qa` to execute tests strictly adhering to `plans/{ticket-id}-qa-matrix.md` in local Chrome sandbox, asserting that the feature cannot be exploited or duplicated.

## Output Contract

Return:
- Plain language summary of the ticket.
- Selected strategy (SDD or ODD).
- Path to `plans/{ticket-id}-{slug}.md` (if SDD).
- Path to `plans/{ticket-id}-qa-matrix.md` (QA Runbook).
- Status of parallel implementations, code review, and unit tests.
- Browser test report from `playwright-qa` with exploitation verdict.
