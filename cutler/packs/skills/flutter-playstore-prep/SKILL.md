---
name: flutter-playstore-prep
description: >
  Use when preparing a Flutter app for Google Play Store release: package
  identifier triplet (applicationId / Android namespace / iOS bundle-id),
  upload keystore + key.properties signing in build.gradle.kts, AAB build
  with --target, keytool signature verification, targetSdk policy, Play App
  Signing and closed-testing account rules. Also for "preparar app para a
  Play Store", assinatura de release, keystore, AAB, applicationId,
  bundle-id, publicar app.
---

# Preparo de app Flutter para a Play Store (sem publicar)

## When to Use

- Deixar um app Flutter pronto para subir na Play Store (identificador,
  assinatura, AAB, políticas) — sem criar a listing de fato.
- Corrigir release assinado com debug keys ou migrar o applicationId antes
  da 1ª publicação.
- Saber o que checar antes de clicar "Create release" no Console.

## Identificador: o triplo que precisa bater (e é IMUTÁVEL depois)

| Onde | Campo |
|------|-------|
| `android/app/build.gradle.kts` | `namespace` + `applicationId` |
| `android/app/src/main/kotlin/<rota>/MainActivity.kt` | `package` (e o caminho do diretório) |
| `ios/Runner.xcodeproj/project.pbxproj` | `PRODUCT_BUNDLE_IDENTIFIER` (~7 ocorrências) |

- O `applicationId` é o nome do pacote na Play e é **imutável após a 1ª
  publicação** — trocar depois exige publicar um app novo. Escolher antes.
- Migração de domínio é um commit atômico: trocar os 3 pontos, mover o
  `MainActivity.kt` para `kotlin/<novo-pacote>/` e varrer
  `git grep <id-antigo>` até dar 0. O lado iOS é troca mecânica no pbxproj
  (só validável num Mac — declarar a limitação, não fingir que testou).
- Não há validação de package no build: erro de id só aparece na subida
  ("invalid package name") ou depois, quando já é tarde para trocar.

## Assinatura de release (keystore próprio)

A Play não aceita assinatura de debug. Componentes:

1. **`scripts/create-keystore.ps1`** (gerador idempotente; `Get-Help` para
   uso) → cria `android/upload-keystore.jks` + `android/key.properties`
   (ambos gitignored). Senha alnum 24 chars gravada **só** no
   `key.properties`; backup do par no gerenciador de senha na hora.
2. **`build.gradle.kts`** com o wiring completo:
   - `import java.io.FileInputStream` / `import java.util.Properties`;
   - `rootProject.file("key.properties")` + `load(...)` condicional;
   - `signingConfigs.create("release")` lendo as 4 props;
   - `buildTypes.release.signingConfig`: usa release se o arquivo existe,
     senão **fallback explícito para debug com `println` de aviso** (clone
     novo sem segredo continua buildando).
3. **Verificação obrigatória** (o wiring pode estar errado e o build ainda
   passa):
   ```bash
   keytool -printcert -jarfile build\app\outputs\bundle\release\app-release.aab
   ```
   Owner tem de ser o DN do keystore de upload — nunca "Android Debug".

`storeFile=../upload-keystore.jks` no `key.properties` é relativo ao módulo
Gradle (`android/app/`), por isso o `../` — não "corrigir" para `./`.

Após a 1ª publicação, o **Play App Signing** guarda a app signing key
(Google/KMS); o upload key local fica resetável pelo Console. Antes da 1ª
publicação, perder o `.jks` = gerar outro (nenhum update ainda preso).

## Build do AAB

```bash
puro flutter build appbundle --target=lib/main_prod.dart
```

- **`--target` é obrigatório em repo sem `lib/main.dart`** — sem ele o
  build falha com `Target file "lib\main.dart" not found`. Aponte para o
  entrypoint de produção.
- Sempre via o wrapper do SDK pinado do projeto (`puro flutter` — o
  `flutter` do PATH ignora o `.puro.json`).
- Play aceita só AAB (não APK).

## Políticas que mudam (revalidar na data da publicação)

Consulta de 2026-10-07 — URLs e detalhes em
`references/play-store-policies.md`:

- **Target API**: desde 2026-08-31, apps novos e updates exigem API 36+.
  Flutter 3.35.x defaulta 36 (`FlutterExtension.kt` do SDK) — conferir o
  pin do SDK do projeto, não o literal do app.
- **Conta pessoal** (criada após 13/11/2023): closed testing com 12
  testers × 14 dias antes do track de produção; conta de organização é
  isenta.
- **Play App Signing**: obrigatório para apps novos.

## Gotchas (o que quebra na prática)

- **Release assinado com debug silenciosamente**: sem `key.properties`, o
  fallback faz o build passar — só o `keytool` denuncia. É por isso que a
  verificação é etapa obrigatória, não dica.
- **keytool: `ST=`, nunca `SP=`** — `-dname` com `SP=` aborta com
  `Invalid keyword "SP"` (a keyword legal de estado é `ST`).
- **`key.properties` é ASCII puro** (Properties do Java lê ISO-8859-1):
  acento no dname grava lixo — valores sem acento. O script bloqueia isso.
- **`.gitignore` tem de cobrir `key.properties` e `**/*.jks`** antes do
  1º commit; nunca commitar os dois arquivos.
- **Senha não é recuperável**: perdida sem backup, gera-se outro keystore
  (ok antes da 1ª publicação; depois, pede-se reset do upload key).
- Ícone via `flutter_launcher_icons` (config no pubspec); permissões do
  manifesto alimentam o Data Safety do Console (app offline = formulário
  simples).

## Checklist

- [ ] applicationId/namespace/MainActivity + bundle-id iOS batendo; id escolhido de vez
- [ ] `scripts/create-keystore.ps1` rodou; `.jks` + `key.properties` gitignored e com backup
- [ ] wiring de signing no `build.gradle.kts` com fallback avisado
- [ ] AAB buildado com `--target` de produção
- [ ] `keytool -printcert -jarfile` mostra o DN do upload key
- [ ] targetSdk ≥ exigência vigente da Play
- [ ] regra de conta/closed-test verificada na data
- [ ] `puro flutter analyze` 0 issues + `puro flutter test` verde

## Arquivos desta skill

- `references/play-store-policies.md` — políticas consultadas, URLs e data
  (drift: política da Play muda; sempre revalidar na data real).
- `scripts/create-keystore.ps1` — gerador idempotente de keystore +
  key.properties (`Get-Help`; exit 0 pronto/gerado, 1 estado inconsistente,
  2 pré-requisito ausente, 3 keytool falhou, 4 parâmetro inválido).
- `evals/evals.json` — casos de avaliação da skill.
