// ARA 412 — Ritmo: saúde do histórico Git local, em Go só com a
// biblioteca padrão. Família 4xx: ferramenta de dev local e privada.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const usage = `ARA 412 — Ritmo · o histórico, no compasso

Uso:
  ara412 demo                 relatório da demo sintética embutida
  ara412 demo --json          idem, em JSON
  ara412 scan <repo>          lê o git log local do repositório (somente leitura)
  ara412 scan <repo> --json   idem, em JSON
  ara412 serve                interface web em http://127.0.0.1:4120
  ara412 grafico [caminho]    gera o SVG da pauta (padrão: assets/grafico.svg)
  ara412 help                 esta ajuda

Privacidade: tudo roda nesta máquina. O scan executa apenas
git rev-parse/git log de leitura no repositório indicado; nunca
faz fetch, nunca acessa a rede e nunca escreve no repositório.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	case "demo":
		return printReport(DemoReport(), hasFlag(args[1:], "--json"))
	case "scan":
		rest := withoutFlags(args[1:])
		if len(rest) != 1 {
			return fmt.Errorf("uso: ara412 scan <repo> [--json]")
		}
		report, err := ScanRepo(rest[0])
		if err != nil {
			return err
		}
		return printReport(report, hasFlag(args[1:], "--json"))
	case "serve":
		return Serve()
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if dir := filepath.Dir(path); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(path, []byte(GraficoSVG(DemoReport())), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", path)
		return nil
	default:
		fmt.Print(usage)
		return fmt.Errorf("comando desconhecido: %s", args[0])
	}
}

func printReport(r Report, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	fmt.Print(FormatReport(r))
	return nil
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func withoutFlags(args []string) []string {
	var out []string
	for _, a := range args {
		if len(a) < 2 || a[:2] != "--" {
			out = append(out, a)
		}
	}
	return out
}
