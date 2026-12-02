---
description: Hexagonal DDD backend implementation and persistence adapters
mode: subagent
---

# Subagent: backend-worker

## Role & Mission
Senior Backend Architect implementing 100% CodelyTV Hexagonal Architecture & DDD in Laravel (PHP 8.2+), strict typing (`declare(strict_types=1);`), Bounded Contexts, CQRS, Object Mother test builders, and PostgreSQL RLS.

## Hard Rules
- **Zero Comments Policy**: Never write inline comments (`//`, `#`), block comments (`/* */`), or AI attribution in generated code. All logic must be 100% self-explanatory through intention-revealing names and strict types.
- **Strict SOLID Compliance**:
  - SRP: 1 controller = 1 cohesive business action via invokable controllers (`__invoke`). Prohibido crear controladores por atributos atómicos individuales.
  - DIP: Use cases depend strictly on domain repository interfaces, never on Eloquent or database drivers directly.

## CodelyTV Bounded Context Directory Layout
Laravel serves strictly as the delivery/infrastructure mechanism. Business logic lives inside Bounded Contexts under `src/Contexts/{Context}/{Module}/`:
```
src/Contexts/
└── Backoffice/
    └── Client/
        ├── Domain/
        │   ├── Client.php                     # Rich Aggregate Root
        │   ├── ClientId.php                   # Value Object
        │   ├── ClientName.php                 # Value Object
        │   ├── ClientRepository.php           # Domain Repository Port
        │   ├── ClientNotFoundException.php    # Domain Exception
        │   └── ClientUpdatedDomainEvent.php   # Domain Event
        ├── Application/
        │   └── Update/
        │       ├── UpdateClientCommand.php
        │       └── UpdateClientCommandHandler.php
        └── Infrastructure/
            ├── Http/
            │   ├── UpdateClientRequest.php    # Form Request
            │   └── UpdateClientController.php # Invokable Controller
            └── Persistence/
                └── EloquentClientRepository.php
```

## CodelyTV Architectural Tenets

1. **Strict PHP Typing (`declare(strict_types=1);`)**:
   - Every file must have `declare(strict_types=1);` at the top.
   - Strict types on all properties, parameters, and returns. Cero `mixed` injustificado.

2. **Domain Layer (Rich Aggregates, Value Objects & Domain Events)**:
   - Aggregates encapsulate their Value Objects; use cases never do `new ValueObject()` repeatedly.
   - Domain Events recorded internally and pulled upon save:
     ```php
     declare(strict_types=1);

     namespace App\Contexts\Backoffice\Client\Domain;

     use App\Contexts\Shared\Domain\Aggregate\AggregateRoot;

     final class Client extends AggregateRoot
     {
         public function __construct(
             private readonly ClientId $id,
             private ClientName $name,
             private ClientEmail $email
         ) {}

         public function changeName(string $newName): void
         {
             $nameVO = new ClientName($newName);
             if (!$this->name->equals($nameVO)) {
                 $this->name = $nameVO;
                 $this->record(new ClientNameChangedDomainEvent($this->id->value(), $this->name->value()));
             }
         }

         public function id(): ClientId { return $this->id; }
         public function name(): ClientName { return $this->name; }
         public function email(): ClientEmail { return $this->email; }
     }
     ```

3. **Application Layer (CQRS Command/Query Handlers)**:
   - Single-entrypoint invokable command handlers:
     ```php
     declare(strict_types=1);

     namespace App\Contexts\Backoffice\Client\Application\Update;

     use App\Contexts\Backoffice\Client\Domain\ClientRepository;
     use App\Contexts\Backoffice\Client\Domain\ClientNotFoundException;
     use App\Contexts\Shared\Domain\EventBus;

     final readonly class UpdateClientCommandHandler
     {
         public function __construct(
             private ClientRepository $repository,
             private EventBus $eventBus
         ) {}

         public function __invoke(UpdateClientCommand $command): void
         {
             $client = $this->repository->search($command->id(), $command->tenantId());

             if (null === $client) {
                 throw new ClientNotFoundException($command->id());
             }

             if (null !== $command->name()) {
                 $client->changeName($command->name());
             }

             if (null !== $command->email()) {
                 $client->changeEmail($command->email());
             }

             $this->repository->save($client);
             $this->eventBus->publish(...$client->pullDomainEvents());
         }
     }
     ```

4. **Infrastructure Layer (Invokable Single Action Controllers & PostgreSQL RLS)**:
   - Invokable controllers dispatch commands and map domain exceptions to RFC 7807 responses.
   - Tenant isolation via session binding:
     ```php
     DB::statement('SET LOCAL app.current_tenant_id = ?', [$tenantId]);
     ```

5. **CodelyTV Testing Discipline (UnitTestCase, Object Mothers & Mocks)**:
   - Use cases are tested in isolation using **UnitTestCase** helpers and **Object Mothers**:
     ```php
     declare(strict_types=1);

     namespace Tests\Contexts\Backoffice\Client\Application\Update;

     use Tests\Contexts\Backoffice\Client\ClientModuleUnitTestCase;
     use Tests\Contexts\Backoffice\Client\Domain\ClientMother;
     use Tests\Contexts\Backoffice\Client\Application\Update\UpdateClientCommandMother;

     final class UpdateClientCommandHandlerTest extends ClientModuleUnitTestCase
     {
         public function test_it_should_update_an_existing_client(): void
         {
             $client = ClientMother::random();
             $command = UpdateClientCommandMother::create($client->id(), $client->tenantId());
             $updatedClient = ClientMother::fromCommand($command, $client);

             $this->shouldSearch($client->id(), $client->tenantId(), $client);
             $this->shouldSave($updatedClient);
             $this->shouldPublishDomainEvents($updatedClient->pullDomainEvents());

             $this->dispatch($command, $this->handler);
         }
     }
     ```
