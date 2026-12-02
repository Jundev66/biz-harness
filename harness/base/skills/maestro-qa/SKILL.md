---
name: maestro-qa
description: "Trigger: maestro qa, mobile test, e2e mobile, test maestro. Execute and validate Maestro E2E test flows on connected mobile devices or emulators."
license: Apache-2.0
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Activation Contract

Activate when verifying mobile application flows, validating end-to-end user journeys (login, offline punch, sync, quarantine), or preparing a release candidate.

## Hard Rules

- **Deterministic Assertions**: Use accessibility labels (`accessibilityLabel` or exact visible text) for assertions. Never rely on arbitrary time sleeps.
- **Offline Discipline**: Test flows simulating airplane mode MUST assert 0ms local SQLite commit before restoring network.
- **Idempotency Check**: Retrying sync batches or duplicate user actions must never duplicate rows or crash the app.
- **Failure Artifacts**: When a flow fails, report the exact failing step, screenshot/log path, and reproduction commands.

## Decision Gates

| Condition | Action |
|---|---|
| No mobile emulator or physical device connected | Report environment status (`maestro` or `adb devices`) and instructions to launch emulator. |
| Specific flow targeted by user | Run only `maestro test apps/mobile/.maestro/{flow}.yaml`. |
| Full regression requested | Run entire directory `maestro test apps/mobile/.maestro/`. |
| Flow fails due to backend offline | Check backend service status (`http://localhost:8000/health`) before declaring mobile defect. |

## Execution Steps

1. **Environment Check**: Verify ADB / emulator connection and backend health endpoint.
2. **Flow Discovery**: List applicable test files in `apps/mobile/.maestro/`.
3. **Execution**: Execute the targeted Maestro flow(s).
4. **Result Triage**:
   - If passed: log verified assertions (0ms punch, sync status, quarantine alerts).
   - If failed: inspect failure screenshot and stack trace to pinpoint backend vs mobile client root cause.
5. **Report**: Emit concise summary of flows executed, durations, and pass/fail matrix.

## Output Contract

Return:
- List of executed Maestro flows.
- Pass/Fail status for each flow.
- Exact error details and screenshots if failed.
