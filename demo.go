package main

import (
	"fmt"
	"time"
)

// Demo determinística: histórico sintético embutido, gerado por um LCG
// de semente fixa. Não depende de nenhum repositório real, de relógio
// nem de rede — os mesmos números em qualquer máquina, para sempre.
// Serve de âncora para README, gráfico, GIF e testes.

type lcg struct{ state uint32 }

func (l *lcg) next() uint32 {
	l.state = l.state*1664525 + 1013904223
	return l.state >> 8
}

func (l *lcg) intn(n int) int { return int(l.next() % uint32(n)) }

func (l *lcg) pick(xs []string) string { return xs[l.intn(len(xs))] }

var demoAuthors = []struct {
	name  string
	share int // peso relativo na escolha
}{
	{"Marina Duarte", 34},
	{"Rafael Pinto", 26},
	{"Beatriz Lemos", 18},
	{"Tomás Ferreira", 12},
	{"Lia Nakamura", 10},
}

var demoGoodSubjects = []string{
	"Adiciona cache de sessões no gateway",
	"Corrige vazamento de conexão no pool",
	"Extrai validador de CPF para pacote próprio",
	"Documenta o fluxo de deploy no README",
	"Remove dependência morta do parser antigo",
	"Introduz fila de retentativas com backoff",
	"Simplifica a consulta de pedidos abertos",
	"Protege o endpoint de exportação com token",
	"Divide o relatório mensal em etapas",
	"Ajusta o fuso horário dos agendamentos",
	"Cobre o cálculo de juros com testes de borda",
	"Renomeia o módulo de faturamento legado",
	"Limita o tamanho do upload de anexos",
	"Registra métricas de latência por rota",
	"Reorganiza as migrações por domínio",
	"Valida o dígito verificador antes de salvar",
	"Padroniza os nomes das variáveis de ambiente",
	"Isola o cliente de e-mail atrás de interface",
	"Corrige a ordenação estável da listagem",
	"Adiciona índice composto na tabela de eventos",
}

var demoBadSubjects = []string{
	"wip", "fix", "update", "ajustes", "stuff", "temp",
	"Added new screen", "Fixing the bug", "mudanças",
	"corrigindo o login de novo", "Alterado o relatório",
	"misc changes", "teste", "oops", "mais um fix",
}

var demoFiles = []string{
	"internal/api/handlers.go",
	"internal/api/router.go",
	"internal/auth/session.go",
	"internal/billing/invoice.go",
	"internal/billing/tax.go",
	"internal/report/monthly.go",
	"internal/queue/worker.go",
	"web/app.js",
	"web/styles.css",
	"web/index.html",
	"db/migrations/001_init.sql",
	"db/migrations/002_events.sql",
	"README.md",
	"go.mod",
	"cmd/server/main.go",
	"internal/api/handlers_test.go",
	"internal/report/monthly_test.go",
	"docs/deploy.md",
}

// hotFilesDemo são os arquivos que a demo faz esquentar de propósito.
var hotFilesDemo = []string{
	"internal/api/handlers.go",
	"web/app.js",
	"internal/billing/invoice.go",
}

// DemoCommits gera o histórico sintético fixo: 16 semanas a partir de
// segunda-feira, 5 de janeiro de 2026, com cadência de dias úteis,
// pico no meio da manhã, alguns commits noturnos e de fim de semana,
// merges ocasionais e uma mistura honesta de mensagens boas e ruins.
func DemoCommits() []Commit {
	rng := &lcg{state: 4122026}
	loc := time.FixedZone("BRT", -3*60*60)
	start := time.Date(2026, 1, 5, 9, 0, 0, 0, loc) // segunda-feira
	var commits []Commit
	serial := 0
	for week := 0; week < 16; week++ {
		// Ritmo por semana: cresce, tem uma semana de silêncio (a 9ª,
		// recesso) e volta forte — a pauta conta essa história.
		perWeek := 7 + rng.intn(6)
		if week == 8 {
			perWeek = 1
		}
		if week == 9 {
			perWeek = 14
		}
		for i := 0; i < perWeek; i++ {
			serial++
			dayOffset := week*7 + rng.intn(5) // segunda..sexta
			hour := 9 + rng.intn(4)           // pico 9h–12h
			switch roll := rng.intn(100); {
			case roll < 8: // madrugada
				hour = rng.intn(5)
			case roll < 18: // tarde/noite
				hour = 14 + rng.intn(7)
			case roll < 23: // fim de semana
				dayOffset = week*7 + 5 + rng.intn(2)
				hour = 10 + rng.intn(6)
			}
			date := start.AddDate(0, 0, dayOffset).
				Add(time.Duration(hour-9)*time.Hour + time.Duration(rng.intn(60))*time.Minute)
			author := pickAuthor(rng)
			subject := rng.pick(demoGoodSubjects)
			if rng.intn(100) < 22 { // ~1 em 5 mensagens desafinadas
				subject = rng.pick(demoBadSubjects)
			}
			parents := 1
			if rng.intn(100) < 7 {
				parents = 2
				subject = fmt.Sprintf("Merge branch 'feature/semana-%d'", week+1)
			}
			c := Commit{
				Hash:    demoHash(serial),
				Author:  author,
				Email:   emailFor(author),
				Date:    date,
				Subject: subject,
				Parents: parents,
			}
			if parents == 1 {
				nFiles := 1 + rng.intn(4)
				if rng.intn(100) < 6 { // commit grande ocasional
					nFiles = 8 + rng.intn(16)
				}
				used := map[string]bool{}
				for f := 0; f < nFiles; f++ {
					path := rng.pick(demoFiles)
					if f == 0 && rng.intn(100) < 45 {
						path = rng.pick(hotFilesDemo)
					}
					if used[path] {
						continue
					}
					used[path] = true
					added := 2 + rng.intn(45)
					deleted := rng.intn(30)
					if nFiles > 7 {
						added += rng.intn(80)
					}
					c.Files = append(c.Files, FileChange{Path: path, Added: added, Deleted: deleted})
				}
			}
			commits = append(commits, c)
		}
	}
	return commits
}

// demoHash fabrica um hash de 40 hexadecimais a partir do número de
// série (splitmix32 em cinco blocos) — estável e sem zeros à esquerda.
func demoHash(serial int) string {
	x := uint32(serial)*0x9E3779B9 + 412
	out := ""
	for i := 0; i < 5; i++ {
		x += 0x9E3779B9
		z := x
		z = (z ^ (z >> 16)) * 0x85EBCA6B
		z = (z ^ (z >> 13)) * 0xC2B2AE35
		z ^= z >> 16
		out += fmt.Sprintf("%08x", z)
	}
	return out
}

func pickAuthor(rng *lcg) string {
	total := 0
	for _, a := range demoAuthors {
		total += a.share
	}
	roll := rng.intn(total)
	for _, a := range demoAuthors {
		if roll < a.share {
			return a.name
		}
		roll -= a.share
	}
	return demoAuthors[0].name
}

func emailFor(name string) string {
	switch name {
	case "Marina Duarte":
		return "marina@exemplo.local"
	case "Rafael Pinto":
		return "rafael@exemplo.local"
	case "Beatriz Lemos":
		return "beatriz@exemplo.local"
	case "Tomás Ferreira":
		return "tomas@exemplo.local"
	default:
		return "lia@exemplo.local"
	}
}

// DemoReport é o relatório da demo sintética.
func DemoReport() Report {
	return Analyze("demo sintética embutida (histórico fictício, determinístico)", DemoCommits())
}
