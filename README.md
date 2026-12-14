<div align="center">
  <img src="assets/logo.svg" width="820" alt="ARA 412 — Ritmo">
  <p><strong>🎼 O histórico, no compasso.</strong></p>
  <p>Saúde do histórico Git local em Go (só biblioteca padrão): higiene das mensagens,
  tamanho dos commits, horários de pico, arquivos quentes por churn, autores e merges —
  lido apenas da sua máquina, sem rede e sem escrever no repositório.</p>
  <p>
    <img alt="Go 1.22" src="https://img.shields.io/badge/Go-1.22-00ADD8">
    <img alt="Testes" src="https://img.shields.io/badge/testes-28%2F28-brightgreen">
    <img alt="Porta" src="https://img.shields.io/badge/web-127.0.0.1%3A4120-7a3b1e">
    <img alt="Licença MIT" src="https://img.shields.io/badge/licen%C3%A7a-MIT-blue">
  </p>
  <img src="assets/demo.gif" width="820" alt="Demo do ARA 412 Ritmo: folha de partitura sobre madeira escura, compassos ganhando notas enquanto o metrônomo piramidal oscila">
</div>

## O que é

O **Ritmo** é o ARA 412 da família 4xx (ferramentas de dev locais e privadas).
Ele ouve o histórico de um repositório Git que já está no seu disco e responde,
com números: as mensagens dizem o que mudou? Os commits são contidos ou gigantes?
A que horas e em que dias o projeto anda? Quais arquivos esquentam de tanto churn?
Quem assina o quê — e quanto isso está concentrado?

A interface é uma **folha de partitura** sobre madeira escura, reconhecível antes
de ler o título: cabeçalho de edição impressa ("Op. 412"), metrônomo piramidal de
madeira sobreposto ao canto da folha oscilando no andamento da semana de pico
(♩ = 98 na demo), e quatro movimentos em vez de cartões e tabelas. No primeiro,
cada semana é um **compasso** da pauta — clave de sol desenhada à mão em SVG,
altura da nota = commits, apojatura = merges, cunha sob a pauta = churn, dinâmica
de *pp* a *ff* pela força da semana. Depois vêm o **teclado das horas** (24 teclas,
a dourada é o pico), as **vozes** (arquivos quentes e autores em programa de
concerto, com pontilhado e cunhas de crescendo) e as **correções a lápis
vermelho** (nota da higiene circulada, mensagens desafinadas sublinhadas).
Semana de recesso aparece como nota apagada em *pp* — o silêncio também faz
parte da música. O metrônomo respeita `prefers-reduced-motion`.

## Valores reais da demo

A demo é um **histórico sintético embutido e determinístico** (semente fixa, sem
depender de nenhum repositório real): os mesmos números em qualquer máquina.
São as âncoras conferidas pelos testes e pelo gráfico:

| Medida | Valor |
| --- | --- |
| Commits | **148** (10 merges, 6,8%) |
| Período | 2026-01-05 → 2026-04-24 (110 dias, 67 ativos) |
| Cadência | **9,42 commits/semana** · semana de silêncio W10 com 1 commit · volta forte W11 com 14 |
| Higiene das mensagens | **89,80/100 (nota B)** · 116 limpas · 28 curtas · 14 genéricas · 9 sem imperativo |
| Tamanho | mediana de 2 arquivos / 89 linhas · maior commit com 1.400 linhas (`35a9658`) |
| Pico | **11h** (35 commits) · **quarta-feira** (35) · fim de semana 3,4% · madrugada 9,5% |
| Arquivo mais quente | `web/app.js` — 38 toques, 1.924 linhas de churn, 5 autores |
| Concentração | Marina Duarte 32,4% · top 3 = 79,0% · HHI 0,24 |
| Veredito | “Ritmo bom, com alguns compassos desafinados nas mensagens.” |

![Print da folha de partitura da demo](assets/print.png)

![Gráfico gerado da demo](assets/grafico.svg)

## Como rodar

Requer **Go 1.22+** e, para o scan, o `git` no PATH. Nada para instalar além disso
(zero dependências: só a biblioteca padrão).

```sh
./bin/ara412 demo                 # relatório da demo sintética
./bin/ara412 demo --json          # idem, em JSON
./bin/ara412 scan ~/meu-projeto   # lê o git log local do seu repositório
./bin/ara412 scan . --json        # idem, em JSON
./bin/ara412 serve                # interface em http://127.0.0.1:4120
./bin/ara412 grafico              # regenera assets/grafico.svg
./bin/ara412 help                 # ajuda
```

Na primeira chamada o lançador `bin/ara412` compila o binário (cache em
`bin/.ara412-bin`, fora do Git) e executa a partir do seu diretório atual,
então caminhos relativos de `scan` funcionam como esperado.

Atalhos pelo `Makefile` (com TABs, como manda o figurino):
`make test`, `make demo`, `make serve`, `make grafico`, `make assets`, `make check`.

## O que ele mede

- **Higiene das mensagens** — nota 0–100 por commit (média e letra A–E), contando
  mensagens curtas (<15 caracteres), genéricas (`wip`, `fix`, `update`, `ajustes`…),
  sem imperativo (heurística documentada: passado/gerúndio em PT/EN, ex. “Added…”,
  “corrigindo…”), longas (>72) e com ponto final. As 10 mais desafinadas vêm listadas
  com hash, nota e motivos.
- **Tamanho dos commits** — arquivos e linhas (média, mediana, máximo), baldes
  0 / 1 / 2–5 / 6–20 / 21+ arquivos, commits grandes (>20 arquivos ou >500 linhas).
- **Ritmo temporal** — batidas por semana ISO, commits/semana, dias ativos, maior
  silêncio, maior sequência de dias ativos, pico de hora e de dia da semana,
  % de fim de semana e de madrugada (00h–05h).
- **Arquivos quentes** — top 10 por churn acumulado (adições + remoções), com
  toques e número de autores distintos. Renomeações seguem o caminho novo;
  binários contam toque, sem linhas.
- **Autores e concentração** — commits, participação, linhas e merges por autor;
  top 1, top 3 e índice HHI (1 = um autor só).
- **Merges** — quantidade e percentual do histórico.

## Privacidade

Tudo roda **nesta máquina**. O scan executa apenas dois comandos git de leitura
no repositório indicado — `git rev-parse --is-inside-work-tree` e
`git log --numstat` (no máximo 5.000 commits, com timeout de 30s) — passados como
argumentos, sem shell. Nunca faz `fetch`, nunca acessa a rede, nunca escreve no
repositório e nunca pede credencial (`GIT_TERMINAL_PROMPT=0`). O servidor web
escuta **somente em `127.0.0.1:4120`**. A demo não lê disco nenhum: é sintética.

## API JSON

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | interface (folha de partitura + metrônomo piramidal) |
| `/api/health` | GET | `{"status":"ok","app":"ara412-ritmo","port":4120,"bind":"127.0.0.1"}` |
| `/api/demo` | GET | relatório completo da demo sintética |
| `/api/report?repo=/caminho` | GET | relatório do repositório local indicado |
| `/api/scan` | POST `{"repo":"/caminho"}` | idem, via corpo JSON |

Erros sempre em JSON (`{"error":"…"}`): **400** para caminho ausente/inválido ou
JSON quebrado, **404** para rota inexistente e **405** para método errado
(com cabeçalho `Allow`).

## Testes

```sh
go vet ./...
go test ./... -count=1     # 28 testes
make check                 # testes + gráfico byte a byte + demo
```

A suíte cobre o parser do `git log` (numstat, binários, renomeações com chaves,
merge, commit raiz, registros malformados), a higiene (genéricas, imperativo,
nota e letra), a análise com dados fixos (churn, cadência, concentração, ordem
de entrada irrelevante), as âncoras da demo (148 commits, 89,80, `web/app.js`),
o scan em repositório Git real temporário (e em repositório vazio) e os códigos
200/400/404/405 da API. O CI (`.github/workflows/ci.yml`, Ubuntu 24.04 +
`setup-go` 1.22) roda vet + testes, a demo e confere `assets/grafico.svg`
byte a byte contra o gerado.

Os assets visuais (820×460) são gerados por `tools/make_gifs.py` (PIL), que lê
os números da própria demo (`demo --json`) para o GIF nunca divergir do programa.

## Estrutura

```
ara412/
├── bin/ara412            # lançador (compila e executa)
├── main.go               # CLI: demo, scan, serve, grafico, help
├── ritmo.go              # núcleo puro: higiene, tamanho, cadência, churn, autores
├── parse.go              # parser do git log --numstat (delimitadores \x1e/\x1f)
├── scan.go               # leitura somente-leitura do repositório local
├── demo.go               # histórico sintético determinístico (LCG de semente fixa)
├── grafico.go            # SVG da folha de partitura, determinístico
├── web.go                # servidor 127.0.0.1:4120 + API JSON + folha de partitura
├── ritmo_test.go         # 28 testes
├── tools/make_gifs.py    # demo.gif + print.png (PIL, 820×460)
├── assets/               # logo.svg, demo.gif, print.png, grafico.svg
├── Makefile · go.mod · .gitattributes · .gitignore
├── CHANGELOG.md · LICENSE
└── .github/workflows/ci.yml
```

## Limitações

- A leitura é limitada aos **5.000 commits** mais recentes do branch atual
  (`HEAD`); não varre outros branches nem tags.
- “Sem imperativo” é uma **heurística** de sufixos (PT/EN), não análise gramatical:
  pode absolver ou condenar mensagens fora do padrão — por isso os motivos são
  sempre listados, para você julgar.
- Horários usam o fuso gravado em cada commit (o do autor na época), sem conversão.
- Merges entram na cadência e na higiene, mas o `git log --numstat` não lista
  arquivos para eles; o churn de um merge conta como zero.
- Autores são agrupados pelo nome gravado no commit (sem `.mailmap`): a mesma
  pessoa com dois nomes aparece duas vezes.
- Sem OAuth, sem GitHub, sem rede: repositório remoto precisa estar clonado.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
