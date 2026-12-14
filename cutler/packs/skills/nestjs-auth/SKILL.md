---
name: nestjs-auth
description: >
  Use when implementing or debugging authentication/authorization in NestJS:
  JWT access/refresh, the registerAsync+ConfigService timing bug (401 em tudo),
  refresh token rotation with token_version, RBAC (@Public + Reflector), throttling
  (Throttler v6), safe self-update DTOs (anti privilege-escalation), and mapping
  PostgreSQL unique violations (23505) to 409. Covers ValidationPipe, DTO hygiene,
  and TypeORM migration/nodenext setup.
---

# NestJS — Autenticação & Autorização

## Auth Setup Checklist

- [ ] `JwtModule.registerAsync` with `ConfigService` (NOT `register()`)
- [ ] `APP_GUARD` registered with `JwtAuthGuard`
- [ ] `@Public()` decorator on unprotected routes
- [ ] `token_version` column exists in user entity
- [ ] `ValidationPipe` global with `whitelist: true` + `forbidNonWhitelisted: true`
- [ ] `ThrottlerGuard` registered with `APP_GUARD` (if rate limiting needed)

## Validation (after setup)

1. Hit protected route without JWT → expect 401
2. Hit with valid JWT → expect 200
3. Hit with expired refresh → expect 401 with token_version mismatch
4. Hit with extra field in body → expect 400 (whitelist rejection)

## JWT: o bug clássico de timing (401 em todas as rotas)

- **Sintoma**: `JwtModule.register()` lê `process.env.JWT_SECRET` ANTES do `ConfigModule.forRoot()` carregar `.env`, enquanto `JwtStrategy` valida com o valor real → **401 em todas as rotas protegidas**.
- **Fix**: `JwtModule.registerAsync()` com `ConfigService` (injetar o `ConfigService` na strategy também).
- **Remover `|| 'fallback-key'`** do secret — crash fast é melhor que default fraco; usar `config.get<string>('JWT_SECRET')!` (non-null assertion, retorna `string | undefined`).
- Config namespace: `registerAs('app', ...)` → `config.get('app.jwtSecret')`.

### Full JWT fix code

```typescript
// auth.module.ts
@Module({
  imports: [
    JwtModule.registerAsync({
      imports: [ConfigModule],
      inject: [ConfigService],
      useFactory: (config: ConfigService) => ({
        secret: config.get<string>('JWT_SECRET'),
        signOptions: { expiresIn: '15m' },
      }),
    }),
  ],
})
export class AuthModule {}
```

```typescript
// jwt.strategy.ts
@Injectable()
export class JwtStrategy extends PassportStrategy(Strategy) {
  constructor(config: ConfigService) {
    super({
      jwtFromRequest: ExtractJwt.fromAuthHeaderAsBearerToken(),
      secretOrKey: config.get<string>('JWT_SECRET'),
    });
  }
}
```

## Refresh token rotation (invalida tokens reutilizados)

- Coluna `token_version` (default 0) no usuário; incluir no payload JWT (access + refresh).
- No refresh: comparar `payload.token_version !== usuario.token_version` → rejeitar (token reutilizado).
- Incrementar `token_version` no DB **após cada refresh**; resetar para 0 no login — invalida todos os refresh anteriores.

## RBAC

- `@Public()` + `JwtAuthGuard` lendo `IS_PUBLIC_KEY` via `Reflector`.
- `RbacGuard` comparando `PERMISSIONS_KEY` do handler com um mapa perfil→permissões (scopes own/group/all).
- Dead code comum: `JwtAuthGuard` estendendo `AuthGuard('jwt')` mas nunca registrado como `APP_GUARD`.

## Throttling (Throttler v6)

- `ThrottlerModule.forRoot({ throttlers: [{ ttl: 60000, limit: 60 }] })` + `APP_GUARD`/`ThrottlerGuard`.
- `@Throttle({ default: { limit, ttl } })` por endpoint; `@SkipThrottle()`.
- Limites sugeridos: register=5/min, login=10/min, refresh=10/min, forgot-password=3/min, reset-password=5/min.
- **`TooManyRequestsException` NÃO existe** em `@nestjs/common` — usar `new HttpException(msg, HttpStatus.TOO_MANY_REQUESTS)`. Lista real: BadRequest, Unauthorized, Forbidden, NotFound, NotAcceptable, Conflict, Gone, InternalServerError, NotImplemented, BadGateway, ServiceUnavailable.

## DTO de self-update (anti escalada de privilégio)

- NUNCA reutilizar DTO de admin nem usar `dto: any` — expõe `senha_hash`/`perfil`/`ativo`/`tentativas_falhas`/`bloqueado_ate`/`reset_token`.
- **DTO minimalista por endpoint** com `@IsOptional()`.
- `@IsNotEmpty()` obrigatório em campos requeridos — `@IsString()` sozinho aceita string vazia.
- `DTOs em snake_case` alinhados ao schema do banco; entities em `camelCase` com `@Column({ name: 'snake_case' })` — class-validator NÃO transforma nomes automaticamente (só com `@Transform`/class-transformer).

## PostgreSQL unique violation → 409

- Código `23505` (`unique_violation`); TypeORM lança `QueryFailedError` com `driverError.code`.
- Converter em `ConflictException` (senão 500 genérico). Vale também para rotas com `unique: true`.

### Exception filter

```typescript
@Catch(QueryFailedError)
export class UniqueViolationFilter implements ExceptionFilter {
  catch(exception: QueryFailedError, host: ArgumentsHost) {
    if (exception.driverError.code === '23505') {
      throw new ConflictException('Record already exists');
    }
    throw exception;
  }
}
```

## ValidationPipe global

- `whitelist: true` remove campos não declarados; `forbidNonWhitelisted: true` rejeita campos extras; `transform: true` converte query params (`?page=1` string→number).

## Configuração TypeORM / TypeScript

- NestJS 11 default: `module: "nodenext"` + `moduleResolution: "nodenext"`.
- `FindOptionsRelations<T>` exige OBJETO `{ relation: true }`, não `string[]` — `relations: ['categoria']` dá TS2322 (vale para find/findOne/findOneOrFail).
- Migrations + nodenext: `data-source.ts` separado (lê `process.env` direto, roda via ts-node — NÃO ConfigService); `synchronize: false` no DataSource de migração (runtime pode usar `true`); script: `npx ts-node -P tsconfig.json -r tsconfig-paths/register ./node_modules/typeorm/cli.js migration:generate -d src/database/data-source.ts`.
- `noImplicitAny: false` permite inferência silenciosa de `Promise<any>` — ativar `noImplicitAny: true`/`strict` no SCAFFOLD (ativar tarde quebra dezenas de pontos); pacotes sem types (`pg`) → `@types/pg`.

## E2E com banco real

- A app user precisa ser **OWNER** das tabelas — tabelas criadas por outra role impedem SELECT/INSERT/DELETE; **`GRANT ALL PRIVILEGES` não resolve ownership**.
- Fix e2e: DB dedicada com `DB_SYNC=true` (TypeORM cria as tabelas como app user) + `rolcreatedb: true` para criar DBs no beforeAll.

## Validação

Rode o script de validação para diagnosticar problemas:

```bash
pwsh -NoProfile -File ./scripts/validate-nestjs-auth.ps1
pwsh -NoProfile -File ./scripts/validate-nestjs-auth.ps1 -AppUrl "http://localhost:4000"
```

Ou teste manualmente os 6 pontos de validação acima.

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| 401 em todas rotas | `JwtModule.register()` (sem async) | Usar `registerAsync` + `ConfigService` |
| `TooManyRequestsException` não existe | Import errado | Usar `HttpException(msg, HttpStatus.TOO_MANY_REQUESTS)` |
| TS2322 em `relations` | String array | Usar `{ relation: true }` object |
| `23505` → 500 | Sem exception filter | Adicionar `UniqueViolationFilter` |
| E2E: permission denied | App user não é owner | Usar DB dedicada com `DB_SYNC=true` |
