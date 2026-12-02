---
name: playwright-qa
description: "Trigger: playwright qa, e2e web, test playwright, qa sandbox, browser test, prueba de fuego. Execute multi-tier adversarial E2E stress testing in local Chrome sandbox."
license: Apache-2.0
metadata:
  author: gentleman-programming
  version: "2.0"
---

## Activation Contract

Activate when running end-to-end browser verification, putting a feature through adversarial "prueba de fuego", or validating release readiness via Playwright in local Chrome sandbox.

## Hard Rules

- **QA Runbook Compliance**: When `plans/{ticket-id}-qa-matrix.md` exists, the test suite MUST implement and validate every scenario described in that document: business model goals, client acceptance criteria, edge-case exploits, and adjacent flows.
- **Adjacent Flow & Zero-Regression Verification (MANDATORY)**: A feature must NEVER be tested in isolation. The QA suite must traverse connected and dependent modules (e.g., verifying that creating/paying an invoice updates the customer balance, order status, and ledger records without breaking existing screens) across all authorized and unauthorized roles.
- **4-Tier Adversarial Test Matrix (MANDATORY)**: Every feature under test must be validated across 4 distinct scenario tiers:
  1. **Tier 1 (Happy Path)**: Standard nominal flow fulfilling client requirements with valid credentials, inputs, and UI assertions.
  2. **Tier 2 (Boundary & Input Resilience)**: Extreme strings, emojis, empty forms, negative money amounts, and simulated SQL injection.
  3. **Tier 3 (Zero-Leakage Multi-Tenant Isolation & Role Switching)**: Strict proof that Tenant B cannot access or leak Tenant A entities by direct ID navigation or `X-Tenant-ID` header tampering. Switching between user roles to verify RBAC guards.
  4. **Tier 4 (Chaos, Financial Exploits & Idempotency)**: Rapid double-clicks / concurrent duplicate API submits to assert `Idempotency-Key` middleware (preventing duplicate payments or entity creation), and page reloads (F5) during mutations.
- **Deterministic Selectors**: Target elements using accessibility roles (`getByRole`), test IDs (`getByTestId`), or label text. Never use brittle CSS selectors or arbitrary sleep calls.
- **Visual Feedback for Recordings**: When executed in `--headed` mode for screen recordings (OBS), apply a human-observable pacing (`slowMo: 500-800ms`) and visible interaction traces.
- **Failure Artifacts**: When any scenario fails, automatically save screenshot, console logs, and trace zip.

## Decision Gates

| Condition | Action |
|---|---|
| Happy path passes but edge cases omitted | Enforce execution of Tier 2 (boundaries) and Tier 3 (multi-tenant leak check). |
| Feature mutates tenant data | Execute cross-tenant switch: Login as Tenant B and verify zero visibility of Tenant A's record. |
| Button submission can be clicked repeatedly | Test rapid double-click to assert backend idempotency and UI disabled state. |
| Screen recording (OBS) active | Run with `--headed` and visual pacing so the interaction is visible on screen. |

## Execution Steps

1. **Environment Check**: Verify local frontend and backend services are running on their configured local sandbox ports.
2. **Scenario Matrix Formulation**:
   - Define Tier 1 (Happy Path), Tier 2 (Boundary), Tier 3 (Multi-tenant Zero-Leakage), and Tier 4 (Chaos).
3. **Automated Suite Generation / Execution**:
   - Write or update `tests/e2e/{feature}.spec.ts` covering all 4 tiers.
   - Execute: `npx playwright test tests/e2e/{feature}.spec.ts --project=chromium [--headed]`.
4. **Adversarial Verification**:
   - Inspect assertions: Did any edge case crash the UI? Did Tenant B see Tenant A's data? Did double-click create duplicate rows?
5. **Verdict & Report**: Emit matrix summary (Tier 1 to 4) with pass/fail status and evidence screenshots.
