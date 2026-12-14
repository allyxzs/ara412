package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mustTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

// --- Parser de log ---

const sampleLog = "\x1eaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\x1fMarina Duarte\x1fmarina@exemplo.local\x1f2026-01-05T10:00:00-03:00\x1f1111111\x1fAdiciona cache de sessões\n" +
	"40\t5\tinternal/auth/session.go\n" +
	"10\t0\tREADME.md\n" +
	"\n" +
	"\x1ebbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\x1fRafael Pinto\x1frafael@exemplo.local\x1f2026-01-06T23:30:00-03:00\x1f2222222 3333333\x1fMerge branch 'feature/x'\n" +
	"\n" +
	"\x1ecccccccccccccccccccccccccccccccccccccccc\x1fMarina Duarte\x1fmarina@exemplo.local\x1f2026-01-07T09:15:00-03:00\x1f\x1fwip\n" +
	"-\t-\tassets/logo.png\n" +
	"3\t2\tsrc/{velho => novo}.go\n"

func TestParseLogCount(t *testing.T) {
	commits, err := ParseLog(sampleLog)
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 3 {
		t.Fatalf("esperava 3 commits, veio %d", len(commits))
	}
}

func TestParseLogFields(t *testing.T) {
	commits, _ := ParseLog(sampleLog)
	c := commits[0]
	if c.Author != "Marina Duarte" || c.Subject != "Adiciona cache de sessões" {
		t.Fatalf("campos errados: %+v", c)
	}
	if c.Date.Hour() != 10 || c.Parents != 1 || c.IsMerge() {
		t.Fatalf("data/pais errados: %+v", c)
	}
	if len(c.Files) != 2 || c.Added() != 50 || c.Deleted() != 5 || c.Churn() != 55 {
		t.Fatalf("numstat errado: %+v", c.Files)
	}
}

func TestParseLogMergeAndRoot(t *testing.T) {
	commits, _ := ParseLog(sampleLog)
	if !commits[1].IsMerge() || commits[1].Parents != 2 {
		t.Fatalf("merge não detectado: %+v", commits[1])
	}
	if commits[2].Parents != 0 {
		t.Fatalf("commit raiz deveria ter 0 pais: %+v", commits[2])
	}
}

func TestParseLogBinaryAndRename(t *testing.T) {
	commits, _ := ParseLog(sampleLog)
	files := commits[2].Files
	if len(files) != 2 || !files[0].Binary || files[0].Churn() != 0 {
		t.Fatalf("binário errado: %+v", files)
	}
	if files[1].Path != "src/novo.go" {
		t.Fatalf("renomeação errada: %q", files[1].Path)
	}
}

func TestParseLogEmpty(t *testing.T) {
	commits, err := ParseLog("")
	if err != nil || len(commits) != 0 {
		t.Fatalf("vazio: %v %v", commits, err)
	}
}

func TestParseLogMalformed(t *testing.T) {
	if _, err := ParseLog("\x1esó-um-campo\n"); err == nil {
		t.Fatal("registro malformado deveria dar erro")
	}
	if _, err := ParseLog("\x1eh\x1fa\x1fe\x1fdata-ruim\x1fp\x1fs\n"); err == nil {
		t.Fatal("data inválida deveria dar erro")
	}
}

func TestParseNumstat(t *testing.T) {
	cases := []struct {
		line string
		path string
		add  int
		del  int
		bin  bool
	}{
		{"12\t3\ta/b.go", "a/b.go", 12, 3, false},
		{"0\t0\tempty.txt", "empty.txt", 0, 0, false},
		{"-\t-\timg.png", "img.png", 0, 0, true},
		{"5\t5\told.go => new.go", "new.go", 5, 5, false},
		{"5\t5\tsrc/{a => b}/x.go", "src/b/x.go", 5, 5, false},
		{"5\t5\tsrc/{ => sub}/x.go", "src/sub/x.go", 5, 5, false},
	}
	for _, tc := range cases {
		fc, err := ParseNumstat(tc.line)
		if err != nil {
			t.Fatalf("%q: %v", tc.line, err)
		}
		if fc.Path != tc.path || fc.Added != tc.add || fc.Deleted != tc.del || fc.Binary != tc.bin {
			t.Fatalf("%q => %+v, esperava path=%q +%d/-%d bin=%v", tc.line, fc, tc.path, tc.add, tc.del, tc.bin)
		}
	}
	if _, err := ParseNumstat("sem-tabs"); err == nil {
		t.Fatal("linha sem tabs deveria dar erro")
	}
	if _, err := ParseNumstat("x\t1\ta.go"); err == nil {
		t.Fatal("número inválido deveria dar erro")
	}
}

// --- Higiene ---

func TestIsGeneric(t *testing.T) {
	for _, s := range []string{"wip", "WIP", "fix", "update", "ajustes", "wip: metade", "[wip] algo", "fixup! foo", ".", "misc"} {
		if !IsGeneric(s) {
			t.Errorf("%q deveria ser genérica", s)
		}
	}
	for _, s := range []string{"Corrige o vazamento do pool", "fix: corrige o vazamento do pool", "Atualiza a documentação de deploy"} {
		if IsGeneric(s) {
			t.Errorf("%q não deveria ser genérica", s)
		}
	}
}

func TestIsImperative(t *testing.T) {
	for _, s := range []string{"Adiciona cache de sessões", "Add session cache", "fix: corrige o login", "Remove código morto"} {
		if !IsImperative(s) {
			t.Errorf("%q deveria passar no imperativo", s)
		}
	}
	for _, s := range []string{"Added session cache", "Adding session cache", "Adicionando cache", "Alterado o relatório", "corrigindo o login"} {
		if IsImperative(s) {
			t.Errorf("%q não deveria passar no imperativo", s)
		}
	}
}

func TestMessageProblemsAndScore(t *testing.T) {
	if p := MessageProblems("Adiciona cache de sessões no gateway"); len(p) != 0 {
		t.Fatalf("mensagem limpa com problemas: %v", p)
	}
	if s := MessageScore("Adiciona cache de sessões no gateway"); s != 100 {
		t.Fatalf("nota da limpa = %d, esperava 100", s)
	}
	if s := MessageScore("wip"); s != 30 { // 100 -45 genérica -25 curta
		t.Fatalf("nota de wip = %d, esperava 30", s)
	}
	long := "Adiciona uma descrição extremamente detalhada que passa com folga do limite de setenta e dois caracteres."
	if p := MessageProblems(long); len(p) != 2 { // longa + ponto final
		t.Fatalf("longa com ponto: %v", p)
	}
	if s := MessageScore(""); s < 0 || s > 100 {
		t.Fatalf("nota fora do intervalo: %d", s)
	}
}

func TestGrade(t *testing.T) {
	cases := map[float64]string{95: "A", 90: "A", 85: "B", 80: "B", 75: "C", 70: "C", 60: "D", 55: "D", 40: "E"}
	for score, want := range cases {
		if got := Grade(score); got != want {
			t.Errorf("Grade(%v) = %s, esperava %s", score, got, want)
		}
	}
}

// --- Análise com dados fixos ---

func fixedCommits() []Commit {
	return []Commit{
		{Hash: "aaaaaaa1", Author: "Ana", Date: mustTime("2026-01-05T10:00:00-03:00"), Subject: "Adiciona a tela inicial do painel", Parents: 0,
			Files: []FileChange{{Path: "app.go", Added: 100, Deleted: 0}, {Path: "README.md", Added: 20, Deleted: 0}}},
		{Hash: "bbbbbbb2", Author: "Ana", Date: mustTime("2026-01-05T11:00:00-03:00"), Subject: "wip", Parents: 1,
			Files: []FileChange{{Path: "app.go", Added: 10, Deleted: 30}}},
		{Hash: "ccccccc3", Author: "Bruno", Date: mustTime("2026-01-12T02:00:00-03:00"), Subject: "Corrige o cálculo de juros compostos", Parents: 1,
			Files: []FileChange{{Path: "app.go", Added: 5, Deleted: 5}, {Path: "juros.go", Added: 40, Deleted: 0}}},
		{Hash: "ddddddd4", Author: "Bruno", Date: mustTime("2026-01-12T10:30:00-03:00"), Subject: "Merge branch 'feature/juros'", Parents: 2},
	}
}

func TestAnalyzeFixed(t *testing.T) {
	r := Analyze("fixo", fixedCommits())
	if r.Total != 4 || r.Merges != 1 || r.MergePct != 25 {
		t.Fatalf("totais: %+v", r)
	}
	if r.Authors != 2 || r.FilesTouched != 3 {
		t.Fatalf("autores/arquivos: %d %d", r.Authors, r.FilesTouched)
	}
	if r.Hygiene.Generic != 1 || r.Hygiene.Short != 1 || r.Hygiene.Clean != 3 {
		t.Fatalf("higiene: %+v", r.Hygiene)
	}
	// Notas: 100 + 30 + 100 + 100 = 330/4 = 82.5 (merge limpo conta).
	if r.Hygiene.Score != 82.5 || r.Hygiene.Grade != "B" {
		t.Fatalf("nota: %v %s", r.Hygiene.Score, r.Hygiene.Grade)
	}
	if len(r.Hygiene.Worst) != 1 || r.Hygiene.Worst[0].Subject != "wip" {
		t.Fatalf("piores: %+v", r.Hygiene.Worst)
	}
}

func TestAnalyzeHotFilesChurn(t *testing.T) {
	r := Analyze("fixo", fixedCommits())
	if len(r.HotFiles) != 3 {
		t.Fatalf("quentes: %+v", r.HotFiles)
	}
	hot := r.HotFiles[0]
	if hot.Path != "app.go" || hot.Churn != 150 || hot.Touches != 3 || hot.Authors != 2 {
		t.Fatalf("arquivo quente errado: %+v", hot)
	}
	if r.HotFiles[1].Path != "juros.go" || r.HotFiles[1].Churn != 40 {
		t.Fatalf("segundo quente: %+v", r.HotFiles[1])
	}
}

func TestAnalyzeCadence(t *testing.T) {
	r := Analyze("fixo", fixedCommits())
	if r.Cadence.First != "2026-01-05" || r.Cadence.Last != "2026-01-12" || r.Cadence.SpanDays != 8 {
		t.Fatalf("período: %+v", r.Cadence)
	}
	if r.Cadence.ActiveDays != 2 || r.Cadence.LongestGapDays != 6 {
		t.Fatalf("dias ativos/lacuna: %+v", r.Cadence)
	}
	if r.Cadence.PeakHour != 10 || r.Cadence.PeakHourCount != 2 {
		t.Fatalf("pico de hora: %d (%d)", r.Cadence.PeakHour, r.Cadence.PeakHourCount)
	}
	if r.Cadence.PeakWeekday != "segunda" || r.Cadence.PeakWeekdayCount != 4 {
		t.Fatalf("pico de dia: %s (%d)", r.Cadence.PeakWeekday, r.Cadence.PeakWeekdayCount)
	}
	if r.Cadence.NightPct != 25 || r.Cadence.WeekendPct != 0 {
		t.Fatalf("madrugada/fds: %v %v", r.Cadence.NightPct, r.Cadence.WeekendPct)
	}
	if len(r.Weeks) != 2 || r.Weeks[0].Commits != 2 || r.Weeks[1].Merges != 1 {
		t.Fatalf("semanas: %+v", r.Weeks)
	}
}

func TestAnalyzeSizeAndAuthors(t *testing.T) {
	r := Analyze("fixo", fixedCommits())
	if r.Size.TotalAdded != 175 || r.Size.TotalDeleted != 35 {
		t.Fatalf("linhas: +%d/-%d", r.Size.TotalAdded, r.Size.TotalDeleted)
	}
	if r.Size.MaxChurn != 120 || r.Size.BiggestHash != "aaaaaaa" {
		t.Fatalf("maior commit: %d %s", r.Size.MaxChurn, r.Size.BiggestHash)
	}
	if r.Size.Buckets["2-5"] != 2 || r.Size.Buckets["1"] != 1 || r.Size.Buckets["0"] != 1 {
		t.Fatalf("baldes: %v", r.Size.Buckets)
	}
	if r.Top1Share != 50 || r.Top3Share != 100 || r.HHI != 0.5 {
		t.Fatalf("concentração: %v %v %v", r.Top1Share, r.Top3Share, r.HHI)
	}
}

func TestAnalyzeEmpty(t *testing.T) {
	r := Analyze("vazio", nil)
	if r.Total != 0 || r.Verdict == "" || len(r.Weeks) != 0 || len(r.HotFiles) != 0 {
		t.Fatalf("relatório vazio errado: %+v", r)
	}
	if _, err := json.Marshal(r); err != nil {
		t.Fatal(err)
	}
}

func TestAnalyzeOrderIndependent(t *testing.T) {
	cs := fixedCommits()
	reversed := []Commit{cs[3], cs[2], cs[1], cs[0]}
	a, b := Analyze("x", cs), Analyze("x", reversed)
	aj, _ := json.Marshal(a)
	bj, _ := json.Marshal(b)
	if string(aj) != string(bj) {
		t.Fatal("análise depende da ordem de entrada")
	}
}

func TestMedian(t *testing.T) {
	if median(nil) != 0 || median([]int{5}) != 5 || median([]int{1, 3}) != 2 || median([]int{9, 1, 5}) != 5 {
		t.Fatal("mediana errada")
	}
}

// --- Demo determinística ---

func TestDemoDeterministic(t *testing.T) {
	a, b := DemoReport(), DemoReport()
	aj, _ := json.Marshal(a)
	bj, _ := json.Marshal(b)
	if string(aj) != string(bj) {
		t.Fatal("demo não é determinística")
	}
	if a.Total < 100 || a.Authors != 5 || len(a.Weeks) != 16 {
		t.Fatalf("demo fora do esperado: %d commits, %d autores, %d semanas", a.Total, a.Authors, len(a.Weeks))
	}
	if a.Hygiene.Generic == 0 || a.Merges == 0 {
		t.Fatal("demo deveria ter mensagens genéricas e merges")
	}
}

func TestDemoAnchors(t *testing.T) {
	r := DemoReport()
	// Âncoras conferidas na construção; se mudarem, README e gráfico
	// precisam mudar junto (é esse o ponto do teste).
	if r.Total != demoTotalAnchor {
		t.Fatalf("total da demo = %d, âncora %d", r.Total, demoTotalAnchor)
	}
	if r.Hygiene.Score != demoScoreAnchor {
		t.Fatalf("higiene da demo = %v, âncora %v", r.Hygiene.Score, demoScoreAnchor)
	}
	if len(r.HotFiles) == 0 || r.HotFiles[0].Path != demoHotAnchor {
		t.Fatalf("arquivo quente da demo = %+v, âncora %s", r.HotFiles, demoHotAnchor)
	}
}

const (
	demoTotalAnchor = 148
	demoScoreAnchor = 89.80
	demoHotAnchor   = "web/app.js"
)

// --- Gráfico e formato ---

func TestGraficoSVG(t *testing.T) {
	svg := GraficoSVG(DemoReport())
	for _, want := range []string{"<svg", "ARA 412", "𝄞", "</svg>"} {
		if !strings.Contains(svg, want) {
			t.Fatalf("grafico sem %q", want)
		}
	}
	if GraficoSVG(DemoReport()) != svg {
		t.Fatal("grafico não é determinístico")
	}
}

func TestFormatReport(t *testing.T) {
	out := FormatReport(DemoReport())
	for _, want := range []string{"ARA 412", "Higiene:", "Batidas por semana:", "Arquivos quentes:", "Veredito:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("relatório sem %q", want)
		}
	}
}

// --- Scan (validação, sem repo real) ---

func TestScanValidation(t *testing.T) {
	if _, err := ScanRepo(""); err == nil {
		t.Fatal("caminho vazio deveria dar erro")
	}
	if _, err := ScanRepo("/caminho/que/nao/existe/ara412"); err == nil {
		t.Fatal("caminho inexistente deveria dar erro")
	}
	if _, err := ScanRepo(t.TempDir()); err == nil {
		t.Fatal("diretório sem .git deveria dar erro")
	}
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Ana Teste", "GIT_AUTHOR_EMAIL=ana@exemplo.local",
		"GIT_COMMITTER_NAME=Ana Teste", "GIT_COMMITTER_EMAIL=ana@exemplo.local",
		"GIT_AUTHOR_DATE=2026-01-05T10:00:00-03:00",
		"GIT_COMMITTER_DATE=2026-01-05T10:00:00-03:00",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v (%s)", args, err, out)
	}
}

func TestScanRealRepo(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "Adiciona o ponto de entrada do programa")
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "wip")

	r, err := ScanRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 2 || r.Authors != 1 || r.Hygiene.Generic != 1 {
		t.Fatalf("scan real errado: %+v", r)
	}
	if len(r.HotFiles) != 1 || r.HotFiles[0].Path != "app.go" || r.HotFiles[0].Touches != 2 {
		t.Fatalf("quentes do scan real: %+v", r.HotFiles)
	}
}

func TestScanEmptyRepo(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	r, err := ScanRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 0 {
		t.Fatalf("repo vazio deveria dar 0 commits, veio %d", r.Total)
	}
}

// --- Web / API ---

func TestAPIStatusCodes(t *testing.T) {
	h := NewHandler()
	cases := []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/", "", 200},
		{"GET", "/api/health", "", 200},
		{"GET", "/api/demo", "", 200},
		{"GET", "/api/report", "", 400}, // sem repo
		{"GET", "/api/report?repo=/nao/existe/ara412", "", 400},
		{"POST", "/api/scan", `{"repo":"/nao/existe/ara412"}`, 400},
		{"POST", "/api/scan", `{}`, 400},
		{"POST", "/api/scan", `{json quebrado`, 400},
		{"GET", "/rota/inexistente", "", 404},
		{"POST", "/api/demo", "", 405},
		{"GET", "/api/scan", "", 405},
		{"DELETE", "/api/health", "", 405},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s = %d, esperava %d (corpo: %s)", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
		if strings.HasPrefix(tc.path, "/api/") {
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
				t.Errorf("%s %s: Content-Type %q", tc.method, tc.path, ct)
			}
		}
	}
}

func TestAPIDemoJSON(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/demo", nil)
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)
	var r Report
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Total != DemoReport().Total || r.Total == 0 {
		t.Fatalf("demo via API: %d commits", r.Total)
	}
}

func TestIndexHasPartitura(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)
	body := rec.Body.String()
	for _, want := range []string{"ARA 412", "O histórico, no compasso", "metrônomo", "Pauta"} {
		if !strings.Contains(body, want) {
			t.Fatalf("página sem %q", want)
		}
	}
}
