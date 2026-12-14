package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Formato pedido ao `git log`: registro começa com \x1e, campos separados
// por \x1f, seguidos das linhas do --numstat. Delimitadores de controle
// não aparecem em assuntos normais, então o parser não adivinha nada.
const logFormat = "%x1e%H%x1f%an%x1f%ae%x1f%aI%x1f%P%x1f%s"

// ParseLog lê a saída de `git log --numstat --format=<logFormat>`.
func ParseLog(out string) ([]Commit, error) {
	var commits []Commit
	records := strings.Split(out, "\x1e")
	for _, rec := range records {
		rec = strings.TrimLeft(rec, "\n")
		if strings.TrimSpace(rec) == "" {
			continue
		}
		lines := strings.Split(rec, "\n")
		fields := strings.Split(lines[0], "\x1f")
		if len(fields) != 6 {
			return nil, fmt.Errorf("registro de log malformado: %q", lines[0])
		}
		date, err := time.Parse(time.RFC3339, fields[3])
		if err != nil {
			return nil, fmt.Errorf("data inválida %q: %w", fields[3], err)
		}
		parents := 0
		if strings.TrimSpace(fields[4]) != "" {
			parents = len(strings.Fields(fields[4]))
		}
		c := Commit{
			Hash:    fields[0],
			Author:  fields[1],
			Email:   fields[2],
			Date:    date,
			Parents: parents,
			Subject: fields[5],
		}
		for _, line := range lines[1:] {
			if strings.TrimSpace(line) == "" {
				continue
			}
			fc, err := ParseNumstat(line)
			if err != nil {
				return nil, err
			}
			c.Files = append(c.Files, fc)
		}
		commits = append(commits, c)
	}
	if commits == nil {
		commits = []Commit{}
	}
	return commits, nil
}

// ParseNumstat lê uma linha "adicionadas<TAB>removidas<TAB>caminho".
// Arquivos binários vêm como "-\t-\tcaminho". Renomeações vêm como
// "antigo => novo" (ou com prefixo comum "src/{a => b}.go"); o caminho
// guardado é o destino, para o churn seguir o arquivo atual.
func ParseNumstat(line string) (FileChange, error) {
	parts := strings.SplitN(line, "\t", 3)
	if len(parts) != 3 {
		return FileChange{}, fmt.Errorf("linha numstat malformada: %q", line)
	}
	fc := FileChange{Path: renameTarget(parts[2])}
	if parts[0] == "-" && parts[1] == "-" {
		fc.Binary = true
		return fc, nil
	}
	added, err := strconv.Atoi(parts[0])
	if err != nil {
		return FileChange{}, fmt.Errorf("numstat: adicionadas inválidas em %q", line)
	}
	deleted, err := strconv.Atoi(parts[1])
	if err != nil {
		return FileChange{}, fmt.Errorf("numstat: removidas inválidas em %q", line)
	}
	fc.Added, fc.Deleted = added, deleted
	return fc, nil
}

// renameTarget resolve a notação de renomeação do git para o caminho novo.
func renameTarget(path string) string {
	if !strings.Contains(path, " => ") {
		return path
	}
	// Forma com chaves: "src/{velho => novo}.go" ou "src/{ => sub}/x.go".
	if open := strings.Index(path, "{"); open >= 0 {
		if closeIdx := strings.Index(path[open:], "}"); closeIdx >= 0 {
			closeIdx += open
			inner := path[open+1 : closeIdx]
			if arrow := strings.Index(inner, " => "); arrow >= 0 {
				return path[:open] + inner[arrow+4:] + path[closeIdx+1:]
			}
		}
	}
	parts := strings.SplitN(path, " => ", 2)
	return parts[1]
}
