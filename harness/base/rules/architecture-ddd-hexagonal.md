# Rule: Hexagonal Architecture and Domain-Driven Design (DDD)

## 1. Core Principles
All business features must adhere to Domain-Driven Design and Hexagonal Architecture (Ports and Adapters). The system is organized into decoupled layers where dependencies strictly point inwards:

```
[ Presentation (Controllers / Gateways) ]  ───┐
                                              │
[ Infrastructure (Supabase / Postgres / DB) ] ┼──► [ Application (Use Cases / DTOs) ] ──► [ Domain (Entities / VOs / Ports) ]
```

## 2. Layer Guidelines

### Domain Layer (`src/modules/<niche>/domain/`)
- **Purity**: Zero external framework dependencies (no NestJS, no ORM, no database decorators).
- **Entities & Aggregate Roots**: Inherit from `Entity<TId>` or `AggregateRoot<TId>`. Encapsulate invariants and business behavior (e.g. `changeEmail()`, `deactivate()`).
- **Value Objects**: Immutable classes extending `ValueObject<T>` with internal validation (e.g., `Email`, `Money`, `UserId`).
- **Domain Events**: Dispatched when significant state changes occur (`UserCreatedEvent`).
- **Ports**: Outbound interfaces defining persistence or external contracts (e.g. `UserRepositoryPort`). Never import implementations here.
- **Domain Exceptions**: Subclass `DomainException` to represent business violations.

### Application Layer (`src/modules/<niche>/application/`)
- **Use Cases**: Single-purpose command or query services (e.g., `CreateOrderUseCase`, `GetProductByIdUseCase`).
- **DTOs**: Explicit Input and Output contracts. Input DTOs validate incoming data (`class-validator`); Response DTOs define serializable views.
- **Mappers**: Pure static mappers transforming Domain Entities to Response DTOs.
- **Ports Usage**: Depend only on Port symbols/interfaces injected via Nest DI.

### Infrastructure Layer (`src/modules/<niche>/infrastructure/`)
- **Adapters**: Concrete implementations of Domain Ports (e.g., `SupabaseUserRepository`, `PostgresOrderRepository`, `StripePaymentAdapter`).
- **Data Mappers**: Map database rows/documents to and from Domain Entities (`rehydrate`).
- **Clients**: Factory providers managing connection pooling or external SDKs (`SupabaseClientFactory`).

### Presentation Layer (`src/modules/<niche>/presentation/`)
- **Single-Action Controllers**: Exactly ONE controller per HTTP endpoint.
- **Swagger Documentation**: Every controller, method, and DTO must be annotated with `@ApiTags`, `@ApiOperation`, and `@ApiResponse`.
- **Validation**: Rely on global `ValidationPipe` with DTOs. Keep controllers thin (only call the use case and return the result).

## 3. Clean Code Policy
- Do not clutter code with redundant or trivial explanatory comments.
- Code must be self-explanatory through meaningful naming, domain terms (Ubiquitous Language), and clean types.
