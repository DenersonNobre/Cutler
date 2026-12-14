---
name: typescript-patterns
description: >
  Use when working with TypeScript: generics, utility types, error handling patterns,
  discriminated unions, type guards, or debugging type inference issues. Covers
  tsconfig.json best practices, strict mode, and common type patterns.
---

# TypeScript Patterns — Cross-Stack Reference

## When to Use

- Criando tipos genéricos reutilizáveis.
- Implementando error handling tipado (Result pattern).
- Debuggando type inference complexo.
- Configurando tsconfig.json para projetos grandes.
- Usando discriminated unions para state machines.

## Generics

### Basic

```typescript
function identity<T>(arg: T): T {
  return arg;
}

const result = identity<string>("hello"); // string
const inferred = identity(42); // number (inferido)
```

### Constrained

```typescript
function getProperty<T, K extends keyof T>(obj: T, key: K): T[K] {
  return obj[key];
}

const user = { name: "John", age: 30 };
const name = getProperty(user, "name"); // string
const age = getProperty(user, "age"); // number
```

### Generic Interfaces

```typescript
interface ApiResponse<T> {
  data: T;
  status: number;
  message: string;
}

interface User {
  id: number;
  name: string;
}

const response: ApiResponse<User> = {
  data: { id: 1, name: "John" },
  status: 200,
  message: "OK"
};
```

## Utility Types

### Common

```typescript
// Partial — todos os campos opcionais
type PartialUser = Partial<User>;

// Required — todos os campos obrigatórios
type RequiredUser = Required<User>;

// Pick — só campos específicos
type UserName = Pick<User, "name">;

// Omit — exclui campos
type UserWithoutId = Omit<User, "id">;

// Record — mapa tipado
type UserMap = Record<string, User>;

// Readonly
type ReadonlyUser = Readonly<User>;
```

### Advanced

```typescript
// Exclude — remove tipos de union
type StringOrNumber = string | number;
type OnlyString = Exclude<StringOrNumber, number>; // string

// Extract — extrai tipos de union
type OnlyNumber = Extract<StringOrNumber, number>; // number

// NonNullable
type MaybeString = string | null | undefined;
type DefiniteString = NonNullable<MaybeString>; // string

// ReturnType
function getUser() { return { id: 1, name: "John" }; }
type UserReturn = ReturnType<typeof getUser>;
```

## Discriminated Unions

### State Machine

```typescript
type RequestState<T> =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "success"; data: T }
  | { status: "error"; error: string };

function handleState(state: RequestState<User>) {
  switch (state.status) {
    case "idle":
      return "Ready";
    case "loading":
      return "Loading...";
    case "success":
      return `Got user: ${state.data.name}`;
    case "error":
      return `Error: ${state.error}`;
  }
}
```

### Result Pattern

```typescript
type Result<T, E = Error> =
  | { ok: true; value: T }
  | { ok: false; error: E };

function divide(a: number, b: number): Result<number, string> {
  if (b === 0) {
    return { ok: false, error: "Division by zero" };
  }
  return { ok: true, value: a / b };
}

const result = divide(10, 2);
if (result.ok) {
  console.log(result.value); // 5
} else {
  console.log(result.error); // "Division by zero"
}
```

## Type Guards

### Custom Type Guards

```typescript
function isUser(obj: unknown): obj is User {
  return (
    typeof obj === "object" &&
    obj !== null &&
    "id" in obj &&
    "name" in obj &&
    typeof (obj as User).id === "number"
  );
}

function processUser(data: unknown) {
  if (isUser(data)) {
    console.log(data.name); // TypeScript knows it's User
  }
}
```

### Assertion Functions

```typescript
function assertString(value: unknown): asserts value is string {
  if (typeof value !== "string") {
    throw new Error(`Expected string, got ${typeof value}`);
  }
}

function process(value: unknown) {
  assertString(value);
  console.log(value.toUpperCase()); // TypeScript knows it's string
}
```

## Error Handling

### Typed Errors

```typescript
class AppError extends Error {
  constructor(
    message: string,
    public code: string,
    public statusCode: number
  ) {
    super(message);
  }
}

class NotFoundError extends AppError {
  constructor(resource: string) {
    super(`${resource} not found`, "NOT_FOUND", 404);
  }
}

// Uso
function getUser(id: number): User {
  const user = db.find(id);
  if (!user) {
    throw new NotFoundError("User");
  }
  return user;
}
```

### Async Error Handling

```typescript
async function safeAsync<T>(
  promise: Promise<T>
): Promise<Result<T, Error>> {
  try {
    const data = await promise;
    return { ok: true, value: data };
  } catch (error) {
    return { ok: false, error: error as Error };
  }
}

// Uso
const result = await safeAsync(getUser(1));
if (result.ok) {
  console.log(result.value);
}
```

## tsconfig.json Best Practices

### Strict Mode

```json
{
  "compilerOptions": {
    "strict": true,
    "noUncheckedIndexedAccess": true,
    "noImplicitReturns": true,
    "noFallthroughCasesInSwitch": true,
    "forceConsistentCasingInFileNames": true
  }
}
```

### Path Aliases

```json
{
  "compilerOptions": {
    "baseUrl": ".",
    "paths": {
      "@/*": ["src/*"],
      "@tests/*": ["tests/*"]
    }
  }
}
```

## Common Patterns

### Builder Pattern

```typescript
class UserBuilder {
  private user: Partial<User> = {};

  withId(id: number): this {
    this.user.id = id;
    return this;
  }

  withName(name: string): this {
    this.user.name = name;
    return this;
  }

  build(): User {
    if (!this.user.id || !this.user.name) {
      throw new Error("Missing required fields");
    }
    return this.user as User;
  }
}

const user = new UserBuilder()
  .withId(1)
  .withName("John")
  .build();
```

### Mapped Types

```typescript
type Nullable<T> = { [P in keyof T]: T[P] | null };

type Optional<T> = { [P in keyof T]?: T[P] };

type Getters<T> = {
  [P in keyof T as `get${Capitalize<string & P>}`]: () => T[P];
};

type UserGetters = Getters<User>;
// { getId: () => number; getName: () => string }
```

## Troubleshooting

| Erro | Causa | Fix |
|------|-------|-----|
| `Type 'X' is not assignable to type 'Y'` | Tipos incompatíveis | Verificar type narrowing |
| `Object is possibly 'undefined'` | Null check faltando | Adicionar `!` ou `if` check |
| `No overload matches this call` | Argumentos errados | Verificar assinatura da função |
| `Type instantiation is excessively deep` | Generic complexo demais | Simplificar tipos |
| `Property 'X' does not exist on type 'Y'` | Propriedade não existe | Usar type guard ou `as` |
