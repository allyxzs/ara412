# Changelog — ARA 412 Ritmo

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
