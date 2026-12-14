---
name: playwright-e2e
description: >
  Use when creating, debugging, or optimizing End-to-End (E2E) automated tests with Playwright:
  configuring test runners, resilient locators, Page Object Model, network mocking, visual regression,
  or running headless CI suites across web applications.
---

# Playwright E2E Testing Patterns

Guia canônico para criação e manutenção de suítes de testes End-to-End (E2E) determinísticas, resilientes e rápidas com Playwright.

---

## 1. Princípios de Resiliência (Zero Flakiness)

1. **Evite Seletores Frágeis**: Nunca use caminhos XPath absolutos (`/html/body/div[1]/...`) ou classes puramente de estilo CSS (`.btn-primary-blue-active`).
2. **Priorize Locators Acessíveis (Role / Label)**:
   ```typescript
   // Recomendado: espelha a experiência do usuário real
   page.getByRole('button', { name: 'Finalizar Compra' });
   page.getByLabel('E-mail do Usuário');
   page.getByPlaceholder('Digite sua senha');
   
   // Fallback quando não há role semântico:
   page.getByTestId('checkout-submit-btn');
   ```
3. **Auto-Waiting Nativo**: Não use `page.waitForTimeout(5000)`. O Playwright espera automaticamente que os elementos estejam visíveis, estáveis e interativos antes de clicar ou preencher.
4. **Isolamento de Estado de Teste**: Cada teste deve rodar em seu próprio `BrowserContext` limpo (cookies, localStorage e cache isolados).

---

## 2. Estrutura com Page Object Model (POM)

Mantenha a lógica de seleção de tela separada da lógica de asserção de regras de negócio.

### 2.1. Definição do Page Object

```typescript
import { Page, Locator, expect } from '@playwright/test';

export class LoginPage {
  readonly page: Page;
  readonly emailInput: Locator;
  readonly passwordInput: Locator;
  readonly submitButton: Locator;
  readonly errorMessage: Locator;

  constructor(page: Page) {
    this.page = page;
    this.emailInput = page.getByLabel('E-mail');
    this.passwordInput = page.getByLabel('Senha');
    this.submitButton = page.getByRole('button', { name: 'Entrar' });
    this.errorMessage = page.getByRole('alert');
  }

  async goto() {
    await this.page.goto('/login');
  }

  async login(email: string, pass: string) {
    await this.emailInput.fill(email);
    await this.passwordInput.fill(pass);
    await this.submitButton.click();
  }
}
```

### 2.2. Execução do Teste E2E

```typescript
import { test, expect } from '@playwright/test';
import { LoginPage } from '../pages/LoginPage';

test.describe('Autenticação de Usuário', () => {
  test('deve autenticar e redirecionar para o dashboard com credenciais válidas', async ({ page }) => {
    const loginPage = new LoginPage(page);
    await loginPage.goto();
    await loginPage.login('<email>', 'SenhaForte123!');

    await expect(page).toHaveURL(/.*dashboard/);
    await expect(page.getByRole('heading', { name: 'Painel Geral' })).toBeVisible();
  });

  test('deve exibir mensagem de erro ao errar a senha', async ({ page }) => {
    const loginPage = new LoginPage(page);
    await loginPage.goto();
    await loginPage.login('<email>', 'SenhaErrada');

    await expect(loginPage.errorMessage).toContainText('Credenciais inválidas');
  });
});
```

---

## 3. Network Mocking e Interceptação

Para testes herméticos que não dependem da disponibilidade de APIs externas instáveis:

```typescript
test('simula falha de gateway no checkout', async ({ page }) => {
  // Intercepta a rota da API de pagamento e retorna erro 500
  await page.route('**/api/payment/checkout', async (route) => {
    await route.fulfill({
      status: 500,
      contentType: 'application/json',
      body: JSON.stringify({ error: 'Gateway de pagamento indisponível' }),
    });
  });

  // Executa o fluxo na UI e valida feedback amigável
  await page.goto('/checkout');
  await page.getByRole('button', { name: 'Confirmar' }).click();
  await expect(page.getByText('Não foi possível processar o pagamento')).toBeVisible();
});
```

---

## 4. Execução no Windows e CI Headless

```powershell
# Execução headless completa
npx playwright test

# Execução interativa com UI para debug visual
npx playwright test --ui

# Inspeção do Trace Viewer após falha
npx playwright show-trace test-results/.../trace.zip
```
