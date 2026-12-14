// ARA 412 — Ritmo: saúde do histórico Git local.
//
// O núcleo é puro: recebe commits já lidos (da demo sintética ou do
// `git log` local) e produz um relatório determinístico sobre higiene
// de mensagens, tamanho, horários, arquivos quentes, autores e merges.
// Nenhuma função deste arquivo toca disco, rede ou relógio.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// FileChange é uma linha do --numstat: linhas somadas/removidas num arquivo.
type FileChange struct {
	Path    string `json:"path"`
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
	Binary  bool   `json:"binary,omitempty"`
}

// Churn é o movimento total de linhas do arquivo num commit.
func (f FileChange) Churn() int { return f.Added + f.Deleted }

// Commit é um registro do histórico, já normalizado pelo parser.
type Commit struct {
	Hash    string       `json:"hash"`
	Author  string       `json:"author"`
	Email   string       `json:"email,omitempty"`
	Date    time.Time    `json:"date"`
	Subject string       `json:"subject"`
	Parents int          `json:"parents"`
	Files   []FileChange `json:"files,omitempty"`
}

// IsMerge diz se o commit tem mais de um pai.
func (c Commit) IsMerge() bool { return c.Parents > 1 }

// Added soma as linhas adicionadas no commit.
func (c Commit) Added() int {
	n := 0
	for _, f := range c.Files {
		n += f.Added
	}
	return n
}

// Deleted soma as linhas removidas no commit.
func (c Commit) Deleted() int {
	n := 0
	for _, f := range c.Files {
		n += f.Deleted
	}
	return n
}

// Churn soma adições e remoções do commit.
func (c Commit) Churn() int { return c.Added() + c.Deleted() }

// ShortHash devolve os 7 primeiros caracteres do hash.
func (c Commit) ShortHash() string {
	if len(c.Hash) > 7 {
		return c.Hash[:7]
	}
	return c.Hash
}

// Issue é um problema de higiene encontrado numa mensagem.
type Issue struct {
	Hash    string   `json:"hash"`
	Subject string   `json:"subject"`
	Author  string   `json:"author"`
	Score   int      `json:"score"`
	Reasons []string `json:"reasons"`
}

// Hygiene resume a qualidade das mensagens de commit.
type Hygiene struct {
	Score         float64 `json:"score"` // 0–100, média por commit
	Grade         string  `json:"grade"` // A–E
	Short         int     `json:"short"`
	Generic       int     `json:"generic"`
	NonImperative int     `json:"non_imperative"`
	TooLong       int     `json:"too_long"`
	TrailingDot   int     `json:"trailing_dot"`
	Clean         int     `json:"clean"`
	Worst         []Issue `json:"worst"`
}

// Size resume o tamanho dos commits.
type Size struct {
	AvgFiles       float64        `json:"avg_files"`
	MedianFiles    float64        `json:"median_files"`
	MaxFiles       int            `json:"max_files"`
	AvgChurn       float64        `json:"avg_churn"`
	MedianChurn    float64        `json:"median_churn"`
	MaxChurn       int            `json:"max_churn"`
	TotalAdded     int            `json:"total_added"`
	TotalDeleted   int            `json:"total_deleted"`
	Big            int            `json:"big"`  // >20 arquivos ou >500 linhas
	Tiny           int            `json:"tiny"` // 0 ou 1 arquivo
	Buckets        map[string]int `json:"buckets"`
	BiggestHash    string         `json:"biggest_hash,omitempty"`
	BiggestSubject string         `json:"biggest_subject,omitempty"`
}

// Cadence resume o ritmo temporal do histórico.
type Cadence struct {
	First            string  `json:"first,omitempty"`
	Last             string  `json:"last,omitempty"`
	SpanDays         int     `json:"span_days"`
	ActiveDays       int     `json:"active_days"`
	CommitsPerWeek   float64 `json:"commits_per_week"`
	LongestGapDays   int     `json:"longest_gap_days"`
	LongestStreak    int     `json:"longest_streak_days"`
	PeakHour         int     `json:"peak_hour"`
	PeakHourCount    int     `json:"peak_hour_count"`
	PeakWeekday      string  `json:"peak_weekday"`
	PeakWeekdayCount int     `json:"peak_weekday_count"`
	WeekendPct       float64 `json:"weekend_pct"`
	NightPct         float64 `json:"night_pct"` // 00h–05h
	Hours            [24]int `json:"hours"`
	Weekdays         [7]int  `json:"weekdays"` // segunda..domingo
}

// WeekBeat é uma semana do histórico: uma batida na pauta.
type WeekBeat struct {
	Week    string `json:"week"` // ex.: 2026-W03
	Start   string `json:"start"`
	Commits int    `json:"commits"`
	Churn   int    `json:"churn"`
	Merges  int    `json:"merges"`
}

// HotFile é um arquivo ordenado por churn acumulado.
type HotFile struct {
	Path    string `json:"path"`
	Churn   int    `json:"churn"`
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
	Touches int    `json:"touches"`
	Authors int    `json:"authors"`
}

// AuthorStat resume a participação de um autor.
type AuthorStat struct {
	Author  string  `json:"author"`
	Commits int     `json:"commits"`
	Share   float64 `json:"share_pct"`
	Added   int     `json:"added"`
	Deleted int     `json:"deleted"`
	Merges  int     `json:"merges"`
}

// Report é o relatório completo de saúde do histórico.
type Report struct {
	Source       string       `json:"source"`
	Total        int          `json:"total_commits"`
	Merges       int          `json:"merges"`
	MergePct     float64      `json:"merge_pct"`
	Authors      int          `json:"authors"`
	FilesTouched int          `json:"files_touched"`
	Hygiene      Hygiene      `json:"hygiene"`
	Size         Size         `json:"size"`
	Cadence      Cadence      `json:"cadence"`
	Weeks        []WeekBeat   `json:"weeks"`
	HotFiles     []HotFile    `json:"hot_files"`
	AuthorStats  []AuthorStat `json:"author_stats"`
	Top1Share    float64      `json:"top1_share_pct"`
	Top3Share    float64      `json:"top3_share_pct"`
	HHI          float64      `json:"hhi"` // concentração 0–1
	Verdict      string       `json:"verdict"`
	Notes        []string     `json:"notes"`
}

var weekdayNames = [7]string{"segunda", "terça", "quarta", "quinta", "sexta", "sábado", "domingo"}

// weekdayIndex converte time.Weekday (domingo=0) para segunda=0..domingo=6.
func weekdayIndex(d time.Weekday) int { return (int(d) + 6) % 7 }

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func pct(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return round2(100 * float64(part) / float64(total))
}

func median(xs []int) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]int(nil), xs...)
	sort.Ints(s)
	mid := len(s) / 2
	if len(s)%2 == 1 {
		return float64(s[mid])
	}
	return float64(s[mid-1]+s[mid]) / 2
}

// genericSubjects são mensagens que não dizem nada sobre a mudança.
var genericSubjects = map[string]bool{
	"wip": true, "fix": true, "fixes": true, "update": true, "updates": true,
	"misc": true, "stuff": true, "temp": true, "tmp": true, "asdf": true,
	"test": true, "teste": true, "changes": true, "change": true,
	"ajustes": true, "ajuste": true, "correções": true, "correção": true,
	"refactor": true, "refatoração": true, "commit": true, ".": true,
	"initial commit": true, "first commit": true, "more": true, "oops": true,
}

// IsGeneric diz se a mensagem é genérica (WIP, fix solto, update…).
func IsGeneric(subject string) bool {
	s := strings.ToLower(strings.TrimSpace(subject))
	if s == "" || s == "." {
		return true
	}
	s = strings.Trim(s, " .!:-")
	if genericSubjects[s] {
		return true
	}
	for _, prefix := range []string{"wip", "wip:", "wip ", "[wip]", "fixup!", "squash!"} {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

// IsImperative aplica a heurística documentada: a primeira palavra não
// pode estar no passado/gerúndio (EN: -ed/-ing; PT: -ado/-ada/-ando/
// -endo/-indo/-ou). "Add cache" passa; "Added cache" e "Adicionando
// cache" não. É heurística, não gramática completa — ver limitações.
func IsImperative(subject string) bool {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(subject)))
	if len(fields) == 0 {
		return false
	}
	first := strings.Trim(fields[0], "[]():.,!-*")
	// Prefixos convencionais (feat:, fix:) não são o verbo.
	if strings.HasSuffix(fields[0], ":") && len(fields) > 1 {
		first = strings.Trim(fields[1], "[]():.,!-*")
	}
	for _, suf := range []string{"ing", "ando", "endo", "indo"} {
		if strings.HasSuffix(first, suf) && len(first) > len(suf)+1 {
			return false
		}
	}
	for _, suf := range []string{"ed", "ado", "ada", "ados", "adas"} {
		if strings.HasSuffix(first, suf) && len(first) > len(suf)+1 {
			return false
		}
	}
	return true
}

// MessageProblems lista os problemas de higiene de uma mensagem.
func MessageProblems(subject string) []string {
	var out []string
	trimmed := strings.TrimSpace(subject)
	if utf8.RuneCountInString(trimmed) < 15 {
		out = append(out, "curta (<15 caracteres)")
	}
	if IsGeneric(trimmed) {
		out = append(out, "genérica (WIP/fix/update solto)")
	}
	if !IsImperative(trimmed) {
		out = append(out, "sem imperativo (passado/gerúndio)")
	}
	if utf8.RuneCountInString(trimmed) > 72 {
		out = append(out, "longa (>72 caracteres)")
	}
	if strings.HasSuffix(trimmed, ".") && !IsGeneric(trimmed) {
		out = append(out, "termina com ponto final")
	}
	return out
}

// MessageScore pontua uma mensagem de 0 a 100.
func MessageScore(subject string) int {
	score := 100
	for _, p := range MessageProblems(subject) {
		switch {
		case strings.HasPrefix(p, "genérica"):
			score -= 45
		case strings.HasPrefix(p, "curta"):
			score -= 25
		case strings.HasPrefix(p, "sem imperativo"):
			score -= 20
		case strings.HasPrefix(p, "longa"):
			score -= 10
		case strings.HasPrefix(p, "termina"):
			score -= 5
		}
	}
	if score < 0 {
		score = 0
	}
	return score
}

// Grade converte a nota média em letra A–E.
func Grade(score float64) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 55:
		return "D"
	default:
		return "E"
	}
}

// Analyze produz o relatório completo a partir dos commits.
// A ordem de entrada não importa: tudo é reordenado por data.
func Analyze(source string, commits []Commit) Report {
	sorted := append([]Commit(nil), commits...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Date.Equal(sorted[j].Date) {
			return sorted[i].Hash < sorted[j].Hash
		}
		return sorted[i].Date.Before(sorted[j].Date)
	})

	r := Report{Source: source, Total: len(sorted)}
	r.Size.Buckets = map[string]int{"0": 0, "1": 0, "2-5": 0, "6-20": 0, "21+": 0}
	if len(sorted) == 0 {
		r.Hygiene.Grade = "E"
		r.Verdict = "Histórico vazio: nenhum commit para ouvir."
		r.Notes = []string{"Sem commits no intervalo lido; nada a medir."}
		r.Weeks = []WeekBeat{}
		r.HotFiles = []HotFile{}
		r.AuthorStats = []AuthorStat{}
		r.Hygiene.Worst = []Issue{}
		return r
	}

	// Higiene + tamanho + merges.
	var issues []Issue
	scoreSum := 0
	var fileCounts, churns []int
	for _, c := range sorted {
		if c.IsMerge() {
			r.Merges++
		}
		problems := MessageProblems(c.Subject)
		score := MessageScore(c.Subject)
		scoreSum += score
		if len(problems) == 0 {
			r.Hygiene.Clean++
		} else {
			issues = append(issues, Issue{Hash: c.ShortHash(), Subject: c.Subject, Author: c.Author, Score: score, Reasons: problems})
		}
		for _, p := range problems {
			switch {
			case strings.HasPrefix(p, "curta"):
				r.Hygiene.Short++
			case strings.HasPrefix(p, "genérica"):
				r.Hygiene.Generic++
			case strings.HasPrefix(p, "sem imperativo"):
				r.Hygiene.NonImperative++
			case strings.HasPrefix(p, "longa"):
				r.Hygiene.TooLong++
			case strings.HasPrefix(p, "termina"):
				r.Hygiene.TrailingDot++
			}
		}
		nf, ch := len(c.Files), c.Churn()
		fileCounts = append(fileCounts, nf)
		churns = append(churns, ch)
		r.Size.TotalAdded += c.Added()
		r.Size.TotalDeleted += c.Deleted()
		if nf > r.Size.MaxFiles {
			r.Size.MaxFiles = nf
		}
		if ch > r.Size.MaxChurn {
			r.Size.MaxChurn = ch
			r.Size.BiggestHash = c.ShortHash()
			r.Size.BiggestSubject = c.Subject
		}
		if nf > 20 || ch > 500 {
			r.Size.Big++
		}
		if nf <= 1 {
			r.Size.Tiny++
		}
		switch {
		case nf == 0:
			r.Size.Buckets["0"]++
		case nf == 1:
			r.Size.Buckets["1"]++
		case nf <= 5:
			r.Size.Buckets["2-5"]++
		case nf <= 20:
			r.Size.Buckets["6-20"]++
		default:
			r.Size.Buckets["21+"]++
		}
	}
	r.MergePct = pct(r.Merges, r.Total)
	r.Hygiene.Score = round2(float64(scoreSum) / float64(r.Total))
	r.Hygiene.Grade = Grade(r.Hygiene.Score)
	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Score != issues[j].Score {
			return issues[i].Score < issues[j].Score
		}
		return issues[i].Hash < issues[j].Hash
	})
	if len(issues) > 10 {
		issues = issues[:10]
	}
	if issues == nil {
		issues = []Issue{}
	}
	r.Hygiene.Worst = issues
	r.Size.AvgFiles = round2(float64(sumInts(fileCounts)) / float64(r.Total))
	r.Size.MedianFiles = median(fileCounts)
	r.Size.AvgChurn = round2(float64(sumInts(churns)) / float64(r.Total))
	r.Size.MedianChurn = median(churns)

	// Cadência: horas, dias da semana, lacunas, sequência.
	r.Cadence.First = sorted[0].Date.Format("2006-01-02")
	r.Cadence.Last = sorted[len(sorted)-1].Date.Format("2006-01-02")
	firstDay := dayStart(sorted[0].Date)
	lastDay := dayStart(sorted[len(sorted)-1].Date)
	r.Cadence.SpanDays = int(lastDay.Sub(firstDay).Hours()/24) + 1
	active := map[string]bool{}
	weekend, night := 0, 0
	for _, c := range sorted {
		r.Cadence.Hours[c.Date.Hour()]++
		wd := weekdayIndex(c.Date.Weekday())
		r.Cadence.Weekdays[wd]++
		if wd >= 5 {
			weekend++
		}
		if c.Date.Hour() < 6 {
			night++
		}
		active[c.Date.Format("2006-01-02")] = true
	}
	r.Cadence.ActiveDays = len(active)
	r.Cadence.WeekendPct = pct(weekend, r.Total)
	r.Cadence.NightPct = pct(night, r.Total)
	if r.Cadence.SpanDays > 0 {
		r.Cadence.CommitsPerWeek = round2(7 * float64(r.Total) / float64(r.Cadence.SpanDays))
	}
	for h, n := range r.Cadence.Hours {
		if n > r.Cadence.PeakHourCount {
			r.Cadence.PeakHour, r.Cadence.PeakHourCount = h, n
		}
	}
	peakWd := 0
	for i, n := range r.Cadence.Weekdays {
		if n > r.Cadence.Weekdays[peakWd] {
			peakWd = i
		}
	}
	r.Cadence.PeakWeekday = weekdayNames[peakWd]
	r.Cadence.PeakWeekdayCount = r.Cadence.Weekdays[peakWd]
	// Maior lacuna e maior sequência de dias ativos consecutivos.
	days := make([]time.Time, 0, len(active))
	for d := range active {
		t, _ := time.Parse("2006-01-02", d)
		days = append(days, t)
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })
	streak := 1
	r.Cadence.LongestStreak = 1
	for i := 1; i < len(days); i++ {
		gap := int(days[i].Sub(days[i-1]).Hours() / 24)
		if gap-1 > r.Cadence.LongestGapDays {
			r.Cadence.LongestGapDays = gap - 1
		}
		if gap == 1 {
			streak++
			if streak > r.Cadence.LongestStreak {
				r.Cadence.LongestStreak = streak
			}
		} else {
			streak = 1
		}
	}

	// Batidas semanais (semana ISO, segunda-feira como início).
	weekMap := map[string]*WeekBeat{}
	var weekKeys []string
	for _, c := range sorted {
		y, w := c.Date.ISOWeek()
		key := fmt.Sprintf("%04d-W%02d", y, w)
		beat, ok := weekMap[key]
		if !ok {
			monday := dayStart(c.Date).AddDate(0, 0, -weekdayIndex(c.Date.Weekday()))
			beat = &WeekBeat{Week: key, Start: monday.Format("2006-01-02")}
			weekMap[key] = beat
			weekKeys = append(weekKeys, key)
		}
		beat.Commits++
		beat.Churn += c.Churn()
		if c.IsMerge() {
			beat.Merges++
		}
	}
	sort.Strings(weekKeys)
	r.Weeks = make([]WeekBeat, 0, len(weekKeys))
	for _, k := range weekKeys {
		r.Weeks = append(r.Weeks, *weekMap[k])
	}

	// Arquivos quentes por churn.
	type hotAgg struct {
		hot     HotFile
		authors map[string]bool
	}
	hotMap := map[string]*hotAgg{}
	for _, c := range sorted {
		for _, f := range c.Files {
			agg, ok := hotMap[f.Path]
			if !ok {
				agg = &hotAgg{hot: HotFile{Path: f.Path}, authors: map[string]bool{}}
				hotMap[f.Path] = agg
			}
			agg.hot.Churn += f.Churn()
			agg.hot.Added += f.Added
			agg.hot.Deleted += f.Deleted
			agg.hot.Touches++
			agg.authors[c.Author] = true
		}
	}
	r.FilesTouched = len(hotMap)
	r.HotFiles = make([]HotFile, 0, len(hotMap))
	for _, agg := range hotMap {
		agg.hot.Authors = len(agg.authors)
		r.HotFiles = append(r.HotFiles, agg.hot)
	}
	sort.Slice(r.HotFiles, func(i, j int) bool {
		if r.HotFiles[i].Churn != r.HotFiles[j].Churn {
			return r.HotFiles[i].Churn > r.HotFiles[j].Churn
		}
		return r.HotFiles[i].Path < r.HotFiles[j].Path
	})
	if len(r.HotFiles) > 10 {
		r.HotFiles = r.HotFiles[:10]
	}

	// Autores e concentração.
	authorMap := map[string]*AuthorStat{}
	for _, c := range sorted {
		a, ok := authorMap[c.Author]
		if !ok {
			a = &AuthorStat{Author: c.Author}
			authorMap[c.Author] = a
		}
		a.Commits++
		a.Added += c.Added()
		a.Deleted += c.Deleted()
		if c.IsMerge() {
			a.Merges++
		}
	}
	r.Authors = len(authorMap)
	r.AuthorStats = make([]AuthorStat, 0, len(authorMap))
	for _, a := range authorMap {
		a.Share = pct(a.Commits, r.Total)
		r.AuthorStats = append(r.AuthorStats, *a)
		share := float64(a.Commits) / float64(r.Total)
		r.HHI += share * share
	}
	r.HHI = round2(r.HHI*100) / 100
	sort.Slice(r.AuthorStats, func(i, j int) bool {
		if r.AuthorStats[i].Commits != r.AuthorStats[j].Commits {
			return r.AuthorStats[i].Commits > r.AuthorStats[j].Commits
		}
		return r.AuthorStats[i].Author < r.AuthorStats[j].Author
	})
	if len(r.AuthorStats) > 0 {
		r.Top1Share = r.AuthorStats[0].Share
	}
	for i := 0; i < len(r.AuthorStats) && i < 3; i++ {
		r.Top3Share = round2(r.Top3Share + r.AuthorStats[i].Share)
	}

	r.Verdict, r.Notes = verdict(r)
	return r
}

func sumInts(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

func dayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// verdict traduz os números em leitura curta, sem inventar limiares ocultos.
func verdict(r Report) (string, []string) {
	var notes []string
	if r.Hygiene.Generic > 0 {
		notes = append(notes, fmt.Sprintf("%d mensagens genéricas (WIP/fix/update) — %.1f%% do histórico não diz o que mudou.", r.Hygiene.Generic, pct(r.Hygiene.Generic, r.Total)))
	}
	if r.Size.Big > 0 {
		notes = append(notes, fmt.Sprintf("%d commits grandes (>20 arquivos ou >500 linhas); o maior moveu %d linhas (%s).", r.Size.Big, r.Size.MaxChurn, r.Size.BiggestHash))
	}
	if r.Top1Share >= 60 {
		notes = append(notes, fmt.Sprintf("Concentração alta: um autor assina %.1f%% dos commits (HHI %.2f).", r.Top1Share, r.HHI))
	}
	if r.Cadence.NightPct >= 15 {
		notes = append(notes, fmt.Sprintf("%.1f%% dos commits nascem entre 00h e 05h — ritmo noturno marcado.", r.Cadence.NightPct))
	}
	if r.Cadence.LongestGapDays >= 14 {
		notes = append(notes, fmt.Sprintf("Maior silêncio: %d dias sem commit.", r.Cadence.LongestGapDays))
	}
	if len(r.HotFiles) > 0 && r.HotFiles[0].Touches >= 10 {
		notes = append(notes, fmt.Sprintf("Arquivo mais quente: %s (%d toques, %d linhas de churn).", r.HotFiles[0].Path, r.HotFiles[0].Touches, r.HotFiles[0].Churn))
	}
	if len(notes) == 0 {
		notes = append(notes, "Nenhum desvio forte: mensagens claras, commits contidos e cadência regular.")
	}
	var v string
	switch {
	case r.Hygiene.Score >= 85 && r.Size.Big == 0:
		v = "Compasso firme: histórico legível e commits contidos."
	case r.Hygiene.Score >= 70:
		v = "Ritmo bom, com alguns compassos desafinados nas mensagens."
	case r.Hygiene.Score >= 55:
		v = "Ritmo irregular: vale afinar as mensagens e fatiar os commits grandes."
	default:
		v = "Fora do compasso: o histórico pede uma sessão de afinação."
	}
	return v, notes
}

// FormatReport imprime o relatório em texto, para a CLI.
func FormatReport(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 412 — Ritmo · %s\n", r.Source)
	fmt.Fprintf(&b, "Commits: %d · merges: %d (%.1f%%) · autores: %d · arquivos tocados: %d\n",
		r.Total, r.Merges, r.MergePct, r.Authors, r.FilesTouched)
	fmt.Fprintf(&b, "Período: %s → %s (%d dias, %d ativos, %.2f commits/semana)\n",
		r.Cadence.First, r.Cadence.Last, r.Cadence.SpanDays, r.Cadence.ActiveDays, r.Cadence.CommitsPerWeek)
	fmt.Fprintf(&b, "Higiene: %.2f/100 (nota %s) · limpas %d · curtas %d · genéricas %d · sem imperativo %d · longas %d\n",
		r.Hygiene.Score, r.Hygiene.Grade, r.Hygiene.Clean, r.Hygiene.Short, r.Hygiene.Generic, r.Hygiene.NonImperative, r.Hygiene.TooLong)
	fmt.Fprintf(&b, "Tamanho: média %.2f arquivos / %.2f linhas · mediana %.0f arquivos / %.0f linhas · maior %d linhas (%s)\n",
		r.Size.AvgFiles, r.Size.AvgChurn, r.Size.MedianFiles, r.Size.MedianChurn, r.Size.MaxChurn, r.Size.BiggestHash)
	fmt.Fprintf(&b, "Pico: %02dh (%d commits) · %s (%d) · fim de semana %.1f%% · madrugada %.1f%%\n",
		r.Cadence.PeakHour, r.Cadence.PeakHourCount, r.Cadence.PeakWeekday, r.Cadence.PeakWeekdayCount, r.Cadence.WeekendPct, r.Cadence.NightPct)
	fmt.Fprintf(&b, "Concentração: top1 %.1f%% · top3 %.1f%% · HHI %.2f\n", r.Top1Share, r.Top3Share, r.HHI)
	b.WriteString("\nBatidas por semana:\n")
	for _, w := range r.Weeks {
		fmt.Fprintf(&b, "  %s (%s) %3d commits %s\n", w.Week, w.Start, w.Commits, strings.Repeat("♪", minInt(w.Commits, 40)))
	}
	b.WriteString("\nArquivos quentes:\n")
	for _, h := range r.HotFiles {
		fmt.Fprintf(&b, "  %-36s churn %5d · %d toques · %d autores\n", h.Path, h.Churn, h.Touches, h.Authors)
	}
	b.WriteString("\nAutores:\n")
	for _, a := range r.AuthorStats {
		fmt.Fprintf(&b, "  %-24s %3d commits (%.1f%%) +%d/-%d\n", a.Author, a.Commits, a.Share, a.Added, a.Deleted)
	}
	if len(r.Hygiene.Worst) > 0 {
		b.WriteString("\nMensagens mais desafinadas:\n")
		for _, is := range r.Hygiene.Worst {
			fmt.Fprintf(&b, "  %s [%3d] %q — %s\n", is.Hash, is.Score, is.Subject, strings.Join(is.Reasons, "; "))
		}
	}
	fmt.Fprintf(&b, "\nVeredito: %s\n", r.Verdict)
	for _, n := range r.Notes {
		fmt.Fprintf(&b, "  • %s\n", n)
	}
	return b.String()
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
