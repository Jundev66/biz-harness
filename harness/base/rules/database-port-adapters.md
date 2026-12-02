# Rule: Database Decoupling with Ports & Adapters

## 1. Architectural Invariant
Domain and Application layers must NEVER directly reference or import:
- `@supabase/supabase-js`
- `@prisma/client`
- `typeorm`
- `pg` or any specific database client

All persistence logic is hidden behind **Domain Repository Ports** (`<entity>.repository.port.ts`).

## 2. Supabase Integration
By default, the seed provides a Supabase PostgREST adapter:
- `SupabaseClientFactory`: Initializes the client using `SUPABASE_URL` and `SUPABASE_KEY`.
- `Supabase<Entity>Repository`: Implements `<Entity>RepositoryPort` by performing operations via `client.from('table_name')`.
- `Supabase<Entity>Mapper`: Converts between PostgreSQL snake_case columns and domain camelCase models.

## 3. How to Swap the Database (e.g., to Prisma, TypeORM, or Kysely)

### Step 1: Create the New Adapter
Inside `src/modules/<niche>/infrastructure/adapters/<orm-name>/`:
```typescript
@Injectable()
export class PrismaUserRepository implements UserRepositoryPort {
  constructor(private readonly prisma: PrismaService) {}

  async findById(id: UserId): Promise<User | null> {
    const row = await this.prisma.user.findUnique({ where: { id: id.value } });
    return row ? PrismaUserMapper.toDomain(row) : null;
  }
  // Implement remaining port methods...
}
```

### Step 2: Switch the Provider in Module
In `<niche>.module.ts`:
```typescript
@Module({
  providers: [
    // Change this provider:
    {
      provide: USER_REPOSITORY_PORT,
      useClass: PrismaUserRepository, // Swapped seamlessly!
    },
  ],
})
export class UsersModule {}
```
**Zero changes are required in domain entities, use cases, or controllers.**
