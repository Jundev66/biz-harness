---
name: codely-unit-testing
description: "Trigger: unit test, object mother, mock repository, vitest, phpunit, pytest, codely testing, frontend unit test, backend unit test. Enforce CodelyTV-style isolated unit testing with Object Mothers, port mocks, and test pyramid discipline across Backend and Frontend."
---

# CodelyTV Unit & Integration Testing

## Purpose
Enforce fast, deterministic, isolated unit tests (and focused integration tests) across both Backend and Frontend using **Object Mothers**, **Port/Repository Mocks**, and **Behavior Assertions** rather than implementation coupling.

## Test Pyramid Discipline
1. **Unit Tests (70-80%)**: Domain Value Objects, Rich Aggregates, Application Use Cases / Command Handlers, Frontend Custom Hooks / Signals / Stores / Form Validation. Zero network, zero real DB.
2. **Integration Tests (15-25%)**: Persistence adapters against test DB (PostgreSQL/MySQL/Redis) and HTTP controller contract tests (status codes, Zod/DTO validation, RFC 7807 errors).
3. **E2E Tests (5-10%)**: Handled by `playwright-qa` / `maestro-qa` for critical user journeys.

## Hard Rules
- **Object Mother Pattern (MANDATORY)**: Never construct raw entity literals or large payloads inline in test bodies. Use `*Mother::create(...)` / `*Mother.random()` / `*Mother.invalid...()` builders with sensible defaults and partial overrides.
- **Mock Ports, Never Concrete Infra**: Mock `ClientRepository`, `EventBus`, or `HttpClient` interfaces. Never mock ORM internals (`Eloquent`, `PrismaClient` internals) inside Application use-case tests.
- **Verify Behavior & Domain Events**: Assert state changes, repository port calls (`shouldSave`, `expect(repo.save).toHaveBeenCalledWith(...)`), and published Domain Events.
- **Zero Comments Policy**: Test names and Mother factories must make intent 100% self-explanatory.

## Backend Patterns

### Application Use Case Test (Node/TS Vitest, PHPUnit, Pytest, Go)
- Arrange: Instantiate domain entities & commands via `EntityMother.random()` and `CommandMother.create(...)`.
- Stub/Mock: Configure repository port (`repo.search.mockResolvedValue(entity)`).
- Act: Execute handler (`await handler.execute(command)`).
- Assert: Verify `repo.save` received the mutated aggregate and `eventBus.publish` received expected domain events.
- Negative cases: Always test `NotFoundException`, domain invariant violations, and unauthorized tenant access.

## Frontend Patterns (React/Next.js & Angular)

### 1. Presentational & Container Components (Vitest + Testing Library)
- Query by accessibility roles (`getByRole`, `getByLabelText`), never CSS classes.
- Inject mocked repository/service ports via props or DI providers.
- Assert loading (`role="status"`), error (`role="alert"`), and empty states.

### 2. Forms & Validation
- Use `FormDataMother.invalidEmail()` / `FormDataMother.empty()` to verify validation messages appear and `repository.save` is **NOT** called.

### 3. Hooks / Signals / Stores
- Test custom hooks (`renderHook`) and Angular Signals/Services in isolation with mocked repository ports, verifying optimistic updates, error rollback, and cache invalidation.
