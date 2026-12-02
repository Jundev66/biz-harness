# Rule: Single-Action Controllers

## 1. Concept
Instead of monolithic controllers with multiple methods (`getUsers`, `createUser`, `updateUser`, `deleteUser`), each action MUST be encapsulated into its own dedicated controller class.

## 2. Benefits
- **Single Responsibility Principle (SRP)**: Each controller is focused on one single route and action.
- **Independence & Isolation**: Modifications to one endpoint do not affect other endpoints.
- **Easy Route Middleware & Guards**: Guards, interceptors, and decorators apply specifically to the exact action without pollution.
- **Clear OpenAPI / Swagger Specs**: Documentation is concise, isolated, and easy to maintain.

## 3. Structure Pattern
- File naming: `<action>-<entity>.controller.ts` (e.g. `create-user.controller.ts`, `find-order-by-id.controller.ts`).
- Method name: Use `handle(...)` or `execute(...)` as the single public handler method.

### Standard Template:
```typescript
import { Body, Controller, HttpCode, HttpStatus, Post } from '@nestjs/common';
import { ApiTags, ApiOperation, ApiResponse, ApiBadRequestResponse } from '@nestjs/swagger';
import { CreateOrderUseCase } from '../../application/use-cases/create-order/create-order.use-case.js';
import { CreateOrderDto } from '../../application/use-cases/create-order/create-order.dto.js';
import { OrderResponseDto } from '../../application/dtos/order.response.dto.js';

@ApiTags('Orders')
@Controller('orders')
export class CreateOrderController {
  constructor(private readonly useCase: CreateOrderUseCase) {}

  @Post()
  @HttpCode(HttpStatus.CREATED)
  @ApiOperation({
    summary: 'Create a new order',
    description: 'Processes incoming order request and initiates fulfillment lifecycle.',
  })
  @ApiResponse({
    status: HttpStatus.CREATED,
    description: 'Order created successfully',
    type: OrderResponseDto,
  })
  @ApiBadRequestResponse({ description: 'Invalid payload structure' })
  async handle(@Body() dto: CreateOrderDto): Promise<OrderResponseDto> {
    return this.useCase.execute(dto);
  }
}
```
