# Changelog — ARA 412 Ritmo

## 1.1.0 — 2026-12-14 (redesenho de interface)

- Redesenho completo da apresentação, sem tocar núcleo, CLI, API JSON,
  testes nem valores: a página vira uma folha de partitura creme sobre
  madeira escura, com cabeçalho de edição impressa e quatro movimentos
  no lugar do esqueleto cabeçalho + cartões + tabelas.
- Pauta com clave de sol desenhada à mão em SVG e um compasso por
  semana (altura da nota = commits, apojatura = merges, cunha = churn,
  dinâmica pp–ff); metrônomo piramidal animado no andamento da semana
  de pico, respeitando `prefers-reduced-motion`.
- Horários como teclado de piano de 24 teclas (pico dourado), arquivos
  e autores como vozes em programa de concerto com pontilhado, higiene
  como correções a lápis vermelho com nota circulada e veredito sob a
  barra final ("Fine").
- `assets/grafico.svg`, `assets/demo.gif` e `assets/print.png`
  regenerados na nova identidade (820×460, números da própria demo);
  gráfico continua determinístico e conferido byte a byte.

## 1.0.0 — 2026-12-14

- Primeira versão: saúde do histórico Git local em Go 1.22 (só biblioteca padrão).
- CLI `bin/ara412` com `demo`, `scan <repo>`, `serve`, `grafico` e `help`.
- Demo sintética determinística embutida (148 commits, 16 semanas, 5 autores),
  sem depender de repositório real.
- Scan somente-leitura via `git log --numstat` no repositório indicado:
  higiene de mensagens, tamanho dos commits, horários/dias de pico,
  arquivos quentes por churn, autores/concentração (top1/top3/HHI) e merges.
- Interface web em `127.0.0.1:4120` com tema metrônomo/partitura:
  pauta com uma nota por semana, metrônomo animado no ritmo do histórico.
- API JSON com respostas 200/400/404/405 (`/api/health`, `/api/demo`,
  `/api/report`, `/api/scan`).
- Gráfico SVG gerado e conferido byte a byte; assets `demo.gif`/`print.png`
  de 820×460 gerados com PIL (`tools/make_gifs.py`).
