# Políticas da Play Store para preparo de release

> Consulta: **2026-10-07**. As políticas da Play mudam com frequência —
> trate este arquivo como resumo DATADO e revalidate na data da publicação
> real. A fonte final é sempre a mensagem do próprio Play Console.

## Target API level

- Vigente desde **2026-08-31**: apps novos e updates precisam de
  **target API 36+** (Android 16). Extensão de prazo solicitável no Play
  Console até 2026-11-01.
- Apps existentes abaixo do mínimo perdem descoberta/instalação em devices
  novos (não são removidos da loja).
- Em Flutter o valor vem de `flutter.targetSdkVersion`
  (`FlutterExtension.kt` do SDK pinado) — não de literal no `gradle` do
  app. Conferir a versão do SDK do projeto.
- Doc: https://developer.android.com/google/play/requirements/target-sdk

## Play App Signing

- Duas chaves: **upload key** (gerada localmente, usada para assinar o AAB
  antes do upload; resetável pelo Console) × **app signing key** (gerada e
  guardada pelo Google em KMS; nunca sai de lá).
- Obrigatório para apps novos. Enrolamento: Play Console → Release →
  Setup → App integrity.
- Perder o keystore local **após** publicar: pedir reset do upload key.
  Perder **antes** da 1ª publicação: gerar outro (nenhum update preso).
- Doc: https://developer.android.com/google/play/app-signing

## Conta pessoal × organização (closed testing)

- Conta pessoal criada **após 13/11/2023**: exige closed testing com
  **12 testers × 14 dias contínuos** antes de avançar ao track de produção
  (conta pessoal sem histórico não pode pular direto para produção).
- Conta de organização (verificação de negócio/D-U-N-S): isenta da regra
  dos 12 testers.
- Doc: https://support.google.com/play/android-developer/answer/14151465

## Identificador do app

- `applicationId` é imutável após a 1ª publicação na Play:
  https://developer.android.com/studio/build/application-id.html

## Onde checar de verdade

- Play Console → Setup → API level / Testing / App integrity: a recusa do
  Console é a autoridade final; este resumo é o encurtamento datado para o
  prep não depender de re-leitura da doc inteira.
