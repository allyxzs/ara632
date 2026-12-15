# Changelog

## 1.0.0 — 2026-12-15

- Primeira versão do ARA 632 · Ponte de Entregas.
- Pedidos em JSON e CSV viram remessas por transportadora: peso cubado,
  região e faixa pelo CEP, custo/prazo por tabela de tarifas configurável
  (com padrões), seguro sobre o valor declarado, limites de peso/dimensão.
- Etiquetas com código determinístico, resumo por transportadora e fila de
  postagem ordenada por prazo.
- CLI (`demo`, `remessas`, `etiquetas`, `grafico`, `serve`, `versao`, `help`)
  e API JSON local (`/api/health`, `/api/demo`, `POST /api/remessas`).
- Balcão de expedição web em 127.0.0.1:6320: balança de ponteiro, caixa de
  papelão e etiquetas com carimbo.
- Integração externa só com URL/credencial declaradas pelo usuário; nada é
  enviado automaticamente e credenciais aparecem mascaradas (••••1234).
