package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// MaxCommits limita a leitura para históricos gigantes não travarem a UI.
const MaxCommits = 5000

// ScanRepo lê o histórico local de um repositório executando apenas
// comandos git de leitura (rev-parse + log). Nunca faz fetch, nunca
// acessa rede, nunca escreve no repositório. O caminho vai como
// argumento (-C), sem shell, então não há injeção de comando.
func ScanRepo(repo string) (Report, error) {
	commits, err := ReadRepo(repo)
	if err != nil {
		return Report{}, err
	}
	abs, err := filepath.Abs(repo)
	if err != nil {
		abs = repo
	}
	return Analyze("repositório local: "+abs, commits), nil
}

// ReadRepo valida o caminho e devolve os commits lidos do `git log`.
func ReadRepo(repo string) ([]Commit, error) {
	if strings.TrimSpace(repo) == "" {
		return nil, fmt.Errorf("informe o caminho do repositório")
	}
	info, err := os.Stat(repo)
	if err != nil {
		return nil, fmt.Errorf("caminho não encontrado: %s", repo)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("não é um diretório: %s", repo)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if out, err := runGit(ctx, repo, "rev-parse", "--is-inside-work-tree"); err != nil {
		return nil, fmt.Errorf("não parece um repositório Git: %s (%s)", repo, strings.TrimSpace(out))
	}
	out, err := runGit(ctx, repo,
		"log", "--numstat", "--date=iso-strict",
		"--max-count="+fmt.Sprint(MaxCommits),
		"--format="+logFormat)
	if err != nil {
		// Repositório sem nenhum commit: git log sai com erro, mas o
		// relatório vazio é a resposta certa, não uma falha.
		if strings.Contains(out, "does not have any commits") || strings.Contains(out, "bad default revision") {
			return []Commit{}, nil
		}
		return nil, fmt.Errorf("git log falhou em %s: %s", repo, strings.TrimSpace(out))
	}
	return ParseLog(out)
}

// runGit executa um subcomando git somente-leitura no repositório.
func runGit(ctx context.Context, repo string, args ...string) (string, error) {
	full := append([]string{"-C", repo}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0", // nunca pedir credencial/rede
		"GIT_CONFIG_NOSYSTEM=1",
		"LC_ALL=C",
	)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
