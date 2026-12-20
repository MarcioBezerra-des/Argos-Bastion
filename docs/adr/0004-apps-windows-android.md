# ADR 0004: aplicativos Windows primeiro, depois Android

- Status: aceita
- Data: 2026-12-19

## Contexto

O Tauri 2 (2.13) atende Windows, Android e iOS. O iOS exige macOS com Xcode e a conta Apple Developer (US$ 99 por ano). O Windows exige assinatura de código para evitar o aviso do SmartScreen.

## Decisão

Na Fase 5, Windows primeiro e Android em seguida. O iPhone fica fora até haver Mac e conta Apple.

## Consequências

- Custo do certificado de assinatura Windows (OV ou Artifact Signing), a cotar.
- O front compartilhado precisa funcionar no WebView2 e no WebView do Android.
