---
name: refactor-patterns
description: >
  Use when refactoring legacy or complex code across stacks: applying Object Calisthenics,
  SOLID principles, reducing cyclomatic complexity, early-return patterns, eliminating magic strings,
  or modernizing domain logic without altering observable behavior.
---

# Refactor Patterns — Object Calisthenics & Clean Architecture

Guia prático para refatoração disciplinada e evolução de código legado, garantindo que o comportamento observável seja rigorosamente preservado através de testes automatizados e micro-fatias.

---

## 1. Princípios Fundamentais (Invariantes de Refatoração)

1. **Red-Before-Green & Test Safety Net**: Nunca refatore sem uma suíte de testes passando. Se o código legado não tem testes, escreva testes de caracterização (approval tests ou regression tests) **antes** de alterar uma única linha de implementação.
2. **Micro-Passos Atômicos**: Altere uma única regra/método por vez. Rode os testes a cada micro-passo. Se quebrar, reverta imediatamente (`git checkout`) em vez de acumular correções em cascata.
3. **Preservação de Interface Externa (ISP / DIP)**: Mantenha as assinaturas públicas intactas ou use o padrão *Strangler Fig* (cria novo método limpo, redireciona o legado, deprecia, remove).
4. **Sem Strings Mágicas**: Substitua literais de string e constantes numéricas soltas por enums, Value Objects ou constantes de escopo restrito.

---

## 2. As 9 Regras de Object Calisthenics

```
┌────────────────────────────────────────────────────────────────────────┐
│                   AS 9 REGRAS DE OBJECT CALISTHENICS                   │
├──────┬────────────────────────────────┬────────────────────────────────┤
│ N    │ Regra                          │ Benefício Imediato             │
├──────┼────────────────────────────────┼────────────────────────────────┤
│ 1    │ Apenas 1 nível de indentação   │ Elimina loops/ifs aninhados    │
│ 2    │ Não use a palavra-chave ELSE   │ Força early-return e polimorf. │
│ 3    │ Encapsule tipos primitivos     │ Cria Value Objects tipados     │
│ 4    │ Coleções de primeira classe    │ Agrupa comportamento em listas │
│ 5    │ Apenas 1 ponto por linha       │ Respeita a Lei de Demeter      │
│ 6    │ Não abrevie nomes              │ Clareza e intenção semântica   │
│ 7    │ Mantenha entidades pequenas    │ Classes ≤ 150 linhas; mét. ≤ 20│
│ 8    │ Max 2 variáveis de instância   │ Alta coesão e acoplamento baixo│
│ 9    │ Sem getters/setters livres     │ Encapsulamento real (Tell, Don'│
│      │ (Tell, Don't Ask)              │ t Ask)                         │
└──────┴────────────────────────────────┴────────────────────────────────┘
```

---

## 3. Catálogo de Refatorações Práticas

### 3.1. Eliminação de ELSE via Guard Clauses (Early Return)

**Antes (Code Smell: Complexidade Ciclomática e Arrow Anti-Pattern)**:
```typescript
function processPayment(order: Order, account: Account): Result {
  if (order.isValid) {
    if (account.hasBalance(order.total)) {
      if (!order.isPaid) {
        account.debit(order.total);
        order.markPaid();
        return Result.ok();
      } else {
        return Result.fail("Order already paid");
      }
    } else {
      return Result.fail("Insufficient funds");
    }
  } else {
    return Result.fail("Invalid order");
  }
}
```

**Depois (Calisthenic: 1 Indentação, Early-Return, Zero Else)**:
```typescript
function processPayment(order: Order, account: Account): Result {
  if (!order.isValid) return Result.fail("Invalid order");
  if (order.isPaid) return Result.fail("Order already paid");
  if (!account.hasBalance(order.total)) return Result.fail("Insufficient funds");

  account.debit(order.total);
  order.markPaid();
  return Result.ok();
}
```

---

### 3.2. Encapsulamento de Primitivos em Value Objects (Regra 3)

Em vez de passar `email: string` ou `valor: number` soltos pelo sistema:

```typescript
export class Money {
  private constructor(public readonly amount: number, public readonly currency: string) {
    if (amount < 0) throw new Error("Valor monetário não pode ser negativo");
    if (!currency || currency.length !== 3) throw new Error("Moeda ISO inválida");
  }

  public static of(amount: number, currency: string = "BRL"): Money {
    return new Money(amount, currency.toUpperCase());
  }

  public add(other: Money): Money {
    if (this.currency !== other.currency) throw new Error("Moedas incompatíveis");
    return new Money(this.amount + other.amount, this.currency);
  }
}
```

---

### 3.3. Tell, Don't Ask (Regra 9)

**Antes (Getters violando encapsulamento)**:
```typescript
if (user.getProfile().getPermissions().contains("ADMIN")) {
  user.getSettings().setEnabled(true);
}
```

**Depois (Tell, Don't Ask com encapsulamento)**:
```typescript
if (user.isAdmin()) {
  user.enableFeature();
}
```

---

## 4. Checklist de Verificação Pós-Refatoração

- [ ] Todos os testes automatizados existentes continuam passando sem alteração de asserção.
- [ ] Nenhum método possui mais de 1 nível de indentação lógica.
- [ ] A palavra-chave `else` foi eliminada através de guard clauses ou polimorfismo.
- [ ] Novas estruturas possuem encapsulamento real (sem mutação direta de propriedades).
- [ ] Diff budget respeitado: alterações focadas e atômicas.
