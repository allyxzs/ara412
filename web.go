package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Porta fixa da família: ARA 412 → 4120, só em 127.0.0.1.
const Port = 4120

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NewHandler monta as rotas da API e da página. Separado do Listen
// para os testes exercitarem 200/400/404/405 sem abrir porta.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/demo", handleDemo)
	mux.HandleFunc("/api/report", handleReport)
	mux.HandleFunc("/api/scan", handleScan)
	return mux
}

func methodGuard(w http.ResponseWriter, r *http.Request, allowed string) bool {
	if r.Method == allowed {
		return true
	}
	w.Header().Set("Allow", allowed)
	writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "método não permitido: use " + allowed})
	return false
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeJSON(w, http.StatusNotFound, apiError{Error: "rota não encontrada: " + r.URL.Path})
		return
	}
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexHTML))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok", "app": "ara412-ritmo", "port": Port, "bind": "127.0.0.1",
	})
}

func handleDemo(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, DemoReport())
}

// handleReport: GET /api/report?repo=/caminho/do/repo
func handleReport(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	repo := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repo == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "parâmetro repo é obrigatório"})
		return
	}
	report, err := ScanRepo(repo)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// handleScan: POST /api/scan {"repo": "/caminho/do/repo"}
func handleScan(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	var body struct {
		Repo string `json:"repo"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "JSON inválido: " + err.Error()})
		return
	}
	if strings.TrimSpace(body.Repo) == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "campo repo é obrigatório"})
		return
	}
	report, err := ScanRepo(body.Repo)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// Serve sobe a interface apenas em 127.0.0.1:4120 (nunca na rede).
func Serve() error {
	addr := fmt.Sprintf("127.0.0.1:%d", Port)
	fmt.Printf("ARA 412 — Ritmo em http://%s (Ctrl+C para parar)\n", addr)
	return http.ListenAndServe(addr, NewHandler())
}

const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 412 — Ritmo · saúde do histórico Git</title>
<style>
  :root{
    --paper:#f6eed8; --paper2:#efe3c6; --ink:#2b2118; --soft:#5d4a2c;
    --staff:#4a3a22; --accent:#7a3b1e; --red:#a33327; --gold:#b98a1d;
    --faded:#a08b5f; --hair:#c9b183;
  }
  *{box-sizing:border-box}
  html{background:#1d120b}
  body{
    margin:0;color:var(--ink);font-family:Georgia,'Times New Roman',serif;
    /* tampo de madeira escura sob a folha */
    background:
      radial-gradient(120% 90% at 50% 0%,rgba(255,214,150,.14),transparent 55%),
      repeating-linear-gradient(90deg,#2a1a10 0 118px,#241509 118px 121px,#2e1d11 121px 238px,#201307 238px 241px),
      #241509;
    padding:34px 14px 56px;
  }
  /* A folha de partitura: pautas impressas de ponta a ponta */
  .sheet{
    position:relative;max-width:1040px;margin:0 auto;padding:30px 46px 38px;
    background:
      repeating-linear-gradient(180deg,transparent 0 118px,rgba(74,58,34,.10) 118px 119px,transparent 119px 132px,
        rgba(74,58,34,.10) 132px 133px,transparent 133px 146px,rgba(74,58,34,.10) 146px 147px,
        transparent 147px 160px,rgba(74,58,34,.10) 160px 161px,transparent 161px 174px,
        rgba(74,58,34,.10) 174px 175px,transparent 175px 232px),
      linear-gradient(175deg,#f9f2df,var(--paper) 30%,var(--paper2));
    box-shadow:0 24px 60px rgba(0,0,0,.55),0 3px 10px rgba(0,0,0,.5);
    transform:rotate(-.25deg);
  }
  .sheet::before{ /* fita adesiva no topo */
    content:"";position:absolute;top:-14px;left:50%;width:170px;height:30px;
    transform:translateX(-50%) rotate(-1.2deg);
    background:rgba(232,214,160,.55);border-left:1px dashed rgba(93,74,44,.4);
    border-right:1px dashed rgba(93,74,44,.4);
  }
  .folio{display:flex;justify-content:space-between;font-size:12px;letter-spacing:2.5px;
    text-transform:uppercase;color:var(--soft)}
  /* Cabeçalho de edição impressa, não barra de app */
  .masthead{position:relative;text-align:center;margin-top:6px;padding-right:150px}
  .opus{font-size:13px;letter-spacing:4px;text-transform:uppercase;color:var(--soft);margin:0}
  h1{margin:2px 0 0;font-size:clamp(52px,9vw,92px);letter-spacing:.14em;font-weight:700;line-height:1}
  .slogan{font-style:italic;font-size:clamp(18px,3vw,24px);margin:6px 0 0;color:var(--accent)}
  .dedication{font-style:italic;color:var(--soft);margin:10px auto 0;max-width:620px;line-height:1.5;font-size:15.5px}
  .edition{margin:14px 0 0;font-size:13px;letter-spacing:1.6px;text-transform:uppercase;color:var(--soft)}
  .edition b{color:var(--ink)}
  /* Metrônomo piramidal sobreposto ao canto da folha */
  .metro{position:absolute;right:-24px;top:-38px;width:168px;margin:0;text-align:center;
    filter:drop-shadow(0 14px 14px rgba(43,25,8,.45))}
  .metro figcaption{font-style:italic;font-size:14px;color:var(--soft);margin-top:2px}
  .metro .rod{transform-box:view-box;transform-origin:84px 196px;
    animation:swing .61s ease-in-out infinite alternate}
  @keyframes swing{from{transform:rotate(-25deg)}to{transform:rotate(25deg)}}
  @media (prefers-reduced-motion:reduce){
    .metro .rod{animation:none;transform:rotate(-14deg)}
    .sheet{transform:none}
  }
  /* Anotação a lápis do maestro: onde se pede outro repositório */
  .annotation{
    margin:26px 8px 4px;padding:12px 18px 14px;transform:rotate(-.4deg);
    border:1.5px solid rgba(93,74,44,.55);border-radius:3px;
    background:rgba(255,252,240,.45);
  }
  .annotation label{display:block;font-style:italic;color:var(--soft);font-size:14.5px;margin-bottom:6px}
  .annotation .row{display:flex;gap:14px;flex-wrap:wrap;align-items:flex-end}
  .annotation input{
    flex:1;min-width:260px;font:inherit;font-size:17px;color:var(--ink);
    background:transparent;border:0;border-bottom:2px solid var(--staff);
    padding:4px 2px;border-radius:0;
  }
  .annotation input::placeholder{color:#9a855e;font-style:italic}
  button{font:inherit;cursor:pointer;padding:7px 18px;border-radius:2px}
  button.play{background:var(--ink);color:var(--paper);border:1px solid var(--ink);letter-spacing:.4px}
  button.ghost{background:transparent;color:var(--accent);border:1px solid var(--accent);font-style:italic}
  button:hover{filter:brightness(1.18)}
  :focus-visible{outline:3px solid var(--gold);outline-offset:2px}
  .hint{font-size:13.5px;color:var(--soft);font-style:italic;line-height:1.5}
  #erro{display:none;color:var(--red);border:1.5px solid var(--red);border-radius:3px;
    padding:9px 14px;margin:14px 8px 0;font-style:italic;transform:rotate(-.3deg)}
  /* Linha de expressão: andamento e números, sem cartões */
  .expression{margin:30px 0 0;border-top:2.5px solid var(--ink);border-bottom:1px solid var(--ink);
    padding:12px 2px 10px}
  .tempo{font-size:21px;font-weight:700;font-style:italic}
  .tempo .mark{font-style:normal}
  .figures{display:flex;flex-wrap:wrap;gap:8px 34px;margin:10px 0 2px;padding:0}
  .figures div{display:flex;align-items:baseline;gap:9px}
  .figures dt{font-size:12px;letter-spacing:1.8px;text-transform:uppercase;color:var(--soft);order:2}
  .figures dd{margin:0;font-size:30px;font-weight:700;font-variant-numeric:tabular-nums}
  .figures dd small{font-size:16px;color:var(--soft)}
  /* Movimentos */
  section{margin-top:38px}
  h2{font-size:24px;margin:0 0 4px;font-weight:700}
  h2 .rehearsal{display:inline-block;border:2px solid var(--ink);padding:0 8px;margin-right:12px;
    font-size:19px;line-height:1.35;vertical-align:2px;background:rgba(255,252,240,.5)}
  h2 .movement{font-size:13px;letter-spacing:3px;text-transform:uppercase;color:var(--soft);
    display:block;margin-bottom:3px;font-weight:400}
  .legend{margin:2px 0 8px}
  svg{display:block;width:100%;height:auto}
  .systems svg{margin-top:6px}
  /* Vozes: programa de concerto com pontilhado, nada de tabela */
  .voices{display:grid;grid-template-columns:1fr 1fr;gap:14px 52px}
  h3{font-size:18px;font-style:italic;margin:14px 0 8px;color:var(--accent)}
  ul.leaders{list-style:none;margin:0;padding:0}
  ul.leaders li{margin:0 0 11px}
  .leader{display:flex;align-items:baseline;gap:8px}
  .leader .name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  .leader .dots{flex:1;border-bottom:2px dotted var(--hair);transform:translateY(-4px);min-width:18px}
  .leader .value{font-variant-numeric:tabular-nums;font-weight:700;white-space:nowrap}
  .leader .value small{color:var(--soft);font-weight:400}
  .wedge{height:7px;margin-top:3px;position:relative}
  .wedge i{position:absolute;left:0;top:0;height:100%;display:block;
    background:linear-gradient(90deg,transparent,var(--accent));
    clip-path:polygon(0 46%,100% 0,100% 100%,0 54%)}
  code{font-family:ui-monospace,Menlo,Consolas,monospace;font-size:13.5px}
  /* Correções a lápis vermelho */
  .corrections{display:grid;grid-template-columns:5fr 7fr;gap:14px 52px}
  .grade-wrap{display:flex;gap:20px;align-items:center;margin:8px 0 14px}
  .grade{flex:0 0 auto;width:104px;height:104px;border:3px solid var(--red);border-radius:50%;
    display:grid;place-items:center;transform:rotate(-7deg);color:var(--red);text-align:center}
  .grade b{font-size:34px;line-height:1;display:block}
  .grade span{font-size:11px;letter-spacing:1px;text-transform:uppercase}
  ol.worst{margin:6px 0 0;padding-left:26px}
  ol.worst li{margin-bottom:12px;line-height:1.45}
  ol.worst .subject{color:var(--red);text-decoration:underline wavy rgba(163,51,39,.65) 1.5px;
    text-underline-offset:4px;font-style:italic}
  ol.worst .why{color:var(--soft);font-size:14px}
  /* Fine */
  .fine{margin-top:44px;text-align:center}
  .fine .word{font-size:30px;font-style:italic;font-weight:700}
  .final-bar{width:220px;height:34px;margin:8px auto 0;border-left:2px solid var(--ink);
    border-right:9px solid var(--ink);
    background:repeating-linear-gradient(180deg,var(--staff) 0 1.6px,transparent 1.6px 8px)}
  .verdict{font-size:20px;font-style:italic;margin:16px auto 6px;max-width:700px;line-height:1.5}
  .footnotes{list-style:none;padding:0;margin:14px auto 0;max-width:760px;text-align:left;
    font-size:14.5px;color:var(--soft);line-height:1.55}
  .footnotes li{margin-bottom:5px}
  footer{margin-top:40px;border-top:1px solid var(--hair);padding-top:14px;text-align:center;
    font-size:12.5px;letter-spacing:1.4px;text-transform:uppercase;color:var(--soft);line-height:2}
  footer code{text-transform:none;letter-spacing:0}
  .sr-only{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0);white-space:nowrap}
  @media(max-width:820px){
    .sheet{padding:24px 20px 32px}
    .masthead{padding-right:0}
    .metro{position:relative;right:auto;top:auto;margin:18px auto 0}
    .voices,.corrections{grid-template-columns:1fr}
  }
</style>
</head>
<body>
<main class="sheet">
  <div class="folio"><span>ARA 412</span><span>folha única · edição local</span></div>

  <header class="masthead">
    <p class="opus">Op. 412 · para repositório e git log</p>
    <h1>RITMO</h1>
    <p class="slogan">O histórico, no compasso.</p>
    <p class="dedication">Saúde do histórico Git local: higiene das mensagens, tamanho dos
    commits, horários de pico, arquivos quentes, autores e merges — lido só da sua
    máquina, sem rede e sem escrever no repositório.</p>
    <p class="edition" id="fonte">preparando a partitura…</p>

    <figure class="metro">
      <svg viewBox="0 0 168 232" role="img" aria-label="Metrônomo piramidal de madeira oscilando">
        <defs>
          <linearGradient id="wood" x1="0" y1="0" x2="1" y2="0">
            <stop offset="0" stop-color="#8a5a33"/><stop offset=".5" stop-color="#6e4423"/>
            <stop offset="1" stop-color="#4f2f16"/>
          </linearGradient>
        </defs>
        <polygon points="52,14 116,14 152,214 16,214" fill="url(#wood)" stroke="#33200e" stroke-width="2.5"/>
        <polygon points="52,14 116,14 124,44 44,44" fill="#5d3a1c" opacity=".65"/>
        <rect x="10" y="214" width="148" height="10" rx="2" fill="#3c2612"/>
        <polygon points="68,30 100,30 112,196 56,196" fill="#f3e8cf" stroke="#33200e" stroke-width="1.6"/>
        <g stroke="#5d4a2c" stroke-width="1.4">
          <line x1="70" y1="52" x2="98" y2="52"/><line x1="68" y1="80" x2="100" y2="80"/>
          <line x1="66" y1="108" x2="102" y2="108"/><line x1="64" y1="136" x2="104" y2="136"/>
          <line x1="62" y1="164" x2="106" y2="164"/>
        </g>
        <g font-family="Georgia,serif" font-size="10.5" fill="#5d4a2c" text-anchor="middle">
          <text x="84" y="47">40</text><text x="84" y="75">60</text><text x="84" y="103">84</text>
          <text x="84" y="131">108</text><text x="84" y="159">132</text>
        </g>
        <g class="rod" id="rod">
          <line x1="84" y1="196" x2="84" y2="34" stroke="#2b2118" stroke-width="3.4"/>
          <rect x="70" y="52" width="28" height="17" fill="#c9a227" stroke="#33200e" stroke-width="1.6"/>
          <line x1="84" y1="52" x2="84" y2="69" stroke="#33200e" stroke-width="1.4"/>
        </g>
        <circle cx="84" cy="196" r="6" fill="#2b2118"/>
        <circle cx="84" cy="196" r="2.4" fill="#c9a227"/>
      </svg>
      <figcaption id="bpm">metrônomo aguardando a primeira batida…</figcaption>
    </figure>
  </header>

  <form class="annotation" id="scan">
    <label for="repo">anotação do maestro — ouvir outro repositório desta máquina:</label>
    <div class="row">
      <input id="repo" type="text" placeholder="/caminho/do/seu/repositorio" autocomplete="off" spellcheck="false">
      <button type="submit" class="play">▶ Ouvir</button>
      <button type="button" class="ghost" id="demo">voltar à demo</button>
    </div>
    <p class="hint" style="margin:8px 0 0">A partitura abaixo nasce da demo sintética embutida.
    Ao escanear, o Ritmo executa apenas <code>git log</code> de leitura no caminho indicado —
    nada sai desta máquina.</p>
  </form>
  <div id="erro" role="alert"></div>

  <div class="expression" aria-label="Resumo do histórico">
    <span class="tempo" id="tempo">Allegro moderato <span class="mark" id="tempo-mark"></span></span>
    <dl class="figures" id="figures"></dl>
  </div>

  <section aria-labelledby="h-pauta">
    <h2 id="h-pauta"><span class="movement">Primeiro movimento</span>
      <span class="rehearsal">A</span>Pauta dos compassos</h2>
    <p class="hint legend">Cada compasso é uma semana: a altura da nota é o número de commits,
    a apojatura conta os merges e a cunha sob a pauta, o churn. Semana silenciosa vira
    nota apagada, em <i>pp</i> — o silêncio também faz parte da música.</p>
    <div class="systems" id="systems"></div>
  </section>

  <section aria-labelledby="h-teclado">
    <h2 id="h-teclado"><span class="movement">Segundo movimento</span>
      <span class="rehearsal">B</span>O teclado das horas</h2>
    <p class="hint legend">Vinte e quatro teclas, uma por hora do dia: quanto mais funda a tecla,
    mais commits àquela hora. A tecla dourada é o pico.</p>
    <div id="keyboard"></div>
    <p class="hint" id="picos"></p>
  </section>

  <section aria-labelledby="h-vozes">
    <h2 id="h-vozes"><span class="movement">Terceiro movimento</span>
      <span class="rehearsal">C</span>As vozes</h2>
    <div class="voices">
      <div>
        <h3>Voz superior — arquivos quentes, por churn</h3>
        <ul class="leaders" id="quentes"></ul>
      </div>
      <div>
        <h3>Voz inferior — autores e concentração</h3>
        <ul class="leaders" id="autores"></ul>
        <p class="hint" id="concentracao"></p>
      </div>
    </div>
  </section>

  <section aria-labelledby="h-correcoes">
    <h2 id="h-correcoes"><span class="movement">Quarto movimento</span>
      <span class="rehearsal">D</span>Correções a lápis vermelho</h2>
    <div class="corrections">
      <div>
        <div class="grade-wrap">
          <div class="grade" id="grade" aria-label="Nota da higiene das mensagens"><div><b>–</b><span>higiene</span></div></div>
          <p class="hint" style="margin:0" id="grade-text">a nota do professor para as mensagens de commit</p>
        </div>
        <ul class="leaders" id="higiene"></ul>
        <h3>Dinâmica dos commits</h3>
        <ul class="leaders" id="dinamica"></ul>
      </div>
      <div>
        <h3>Mensagens mais desafinadas</h3>
        <ol class="worst" id="piores"></ol>
      </div>
    </div>
  </section>

  <section class="fine" aria-labelledby="h-fine">
    <div class="word" id="h-fine">Fine</div>
    <div class="final-bar" aria-hidden="true"></div>
    <p class="verdict" id="veredito"></p>
    <ul class="footnotes" id="notas"></ul>
  </section>

  <footer>
    ARA 412 · família 4xx — ferramentas de dev locais e privadas · Go, só biblioteca padrão<br>
    servidor apenas em 127.0.0.1:4120 · API JSON em <code>/api/demo</code> ·
    <code>/api/report?repo=…</code> · <code>POST /api/scan</code> · <code>/api/health</code>
  </footer>
  <p class="sr-only" aria-live="polite" id="live"></p>
</main>
<script>
const $=id=>document.getElementById(id);
const esc=s=>String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const num=(x,d)=>Number(x).toFixed(d).replace('.',',');
/* Clave de sol desenhada à mão (traço único, caixa 64x150; a espiral
   abraça a linha do sol, segunda de baixo para cima). */
const CLEF='M30 132 C18 146 4 140 8 126 C11 115 24 114 29 124 C33 104 35 74 37 46 '+
  'C38 30 39 16 34 9 C29 2 19 7 21 18 C23 30 34 38 40 52 C48 70 52 86 44 98 '+
  'C35 111 16 108 13 93 C10 78 24 69 36 76 C46 82 45 96 35 99';
function clef(x,top,gap,color){
  const s=(4*gap)/72; /* na caixa da clave, a pauta ocupa y=34..106 */
  return '<g transform="translate('+x+' '+(top-34*s)+') scale('+s+')">'+
    '<path d="'+CLEF+'" fill="none" stroke="'+color+'" stroke-width="3.4" stroke-linecap="round"/></g>';
}
function dynamics(commits,max){
  const f=max?commits/max:0;
  return f<=0.12?'pp':f<=0.35?'p':f<=0.6?'mf':f<=0.85?'f':'ff';
}
function systemSVG(weeks,offset,total,maxC,maxChurn){
  const W=960,H=196,top=58,gap=15,bottom=top+4*gap,startX=122,endX=946;
  const mw=(endX-startX)/8;
  let s='<svg viewBox="0 0 '+W+' '+H+'" role="img" aria-label="Sistema da pauta, compassos '+
    (offset+1)+' a '+(offset+weeks.length)+' de '+total+'">';
  for(let i=0;i<5;i++)
    s+='<line x1="14" y1="'+(top+i*gap)+'" x2="'+endX+'" y2="'+(top+i*gap)+
       '" stroke="#4a3a22" stroke-width="1.5"/>';
  s+=clef(20,top,gap,'#2b2118');
  s+='<text x="86" y="'+(top+27)+'" font-family="Georgia,serif" font-size="27" font-weight="bold" fill="#2b2118">4</text>';
  s+='<text x="86" y="'+(top+57)+'" font-family="Georgia,serif" font-size="27" font-weight="bold" fill="#2b2118">4</text>';
  weeks.forEach((w,i)=>{
    const x0=startX+mw*i, cx=x0+mw/2+8;
    const frac=maxC?w.commits/maxC:0;
    const y=bottom-frac*(4*gap+28);
    const cor=w.commits<=2?'#a08b5f':'#7a3b1e';
    s+='<g><title>'+esc(w.week)+' (desde '+esc(w.start)+'): '+w.commits+' commits, '+
       w.merges+' merges, churn '+w.churn+'</title>';
    /* barra de compasso abrindo a semana */
    s+='<line x1="'+x0+'" y1="'+top+'" x2="'+x0+'" y2="'+bottom+'" stroke="#4a3a22" stroke-width="1.7"/>';
    s+='<text x="'+(x0+5)+'" y="'+(top-14)+'" font-family="Georgia,serif" font-size="12.5" font-style="italic" fill="#5d4a2c">'+
       esc(w.week.replace(/^\d{4}-/,''))+'</text>';
    /* linhas suplementares quando a nota sobe acima da pauta */
    for(let ly=top-2*gap;ly>=y-4;ly-=2*gap)
      s+='<line x1="'+(cx-17)+'" y1="'+ly+'" x2="'+(cx+17)+'" y2="'+ly+'" stroke="#4a3a22" stroke-width="1.5"/>';
    /* apojatura: merges da semana */
    if(w.merges>0){
      const gx=cx-26, gy=Math.min(bottom-6,y+16);
      s+='<line x1="'+(gx+6)+'" y1="'+gy+'" x2="'+(gx+6)+'" y2="'+(gy-24)+'" stroke="#5d4a2c" stroke-width="1.8"/>';
      s+='<line x1="'+(gx+1)+'" y1="'+(gy-6)+'" x2="'+(gx+11)+'" y2="'+(gy-18)+'" stroke="#5d4a2c" stroke-width="1.8"/>';
      s+='<ellipse cx="'+gx+'" cy="'+gy+'" rx="6.5" ry="4.6" fill="#5d4a2c" transform="rotate(-18 '+gx+' '+gy+')"/>';
      s+='<text x="'+gx+'" y="'+(gy-30)+'" text-anchor="middle" font-family="Georgia,serif" font-size="11" fill="#5d4a2c">'+w.merges+'</text>';
    }
    /* a nota da semana: cabeça, haste e bandeira */
    const up=y>=top+2*gap, sx=up?cx+9.5:cx-9.5, sy=up?y-44:y+44;
    s+='<line x1="'+sx+'" y1="'+y+'" x2="'+sx+'" y2="'+sy+'" stroke="'+cor+'" stroke-width="2.5"/>';
    s+='<path d="M '+sx+' '+sy+' q '+(up?15:-15)+' 5 '+(up?13:-13)+' '+(up?19:-19)+
       ' q '+(up?-2:2)+' '+(up?-11:11)+' '+(up?-13:13)+' '+(up?-13:13)+' z" fill="'+cor+'"/>';
    s+='<ellipse cx="'+cx+'" cy="'+y+'" rx="10.5" ry="7.4" fill="'+cor+'" transform="rotate(-18 '+cx+' '+y+')"/>';
    s+='<text x="'+(up?cx-7:cx)+'" y="'+(y-16)+'" text-anchor="middle" font-family="Georgia,serif" '+
       'font-size="14" font-weight="bold" fill="#2b2118">'+w.commits+'</text>';
    /* dinâmica e cunha de churn sob o compasso */
    s+='<text x="'+cx+'" y="'+(bottom+26)+'" text-anchor="middle" font-family="Georgia,serif" '+
       'font-size="16" font-style="italic" font-weight="bold" fill="#7a3b1e">'+dynamics(w.commits,maxC)+'</text>';
    const hw=Math.max(4,(mw-26)*(maxChurn?w.churn/maxChurn:0));
    s+='<path d="M '+(cx-hw/2)+' '+(bottom+40)+' L '+(cx+hw/2)+' '+(bottom+34)+
       ' M '+(cx-hw/2)+' '+(bottom+40)+' L '+(cx+hw/2)+' '+(bottom+46)+
       '" stroke="#5d4a2c" stroke-width="1.4" fill="none"/>';
    s+='</g>';
  });
  const last=offset+weeks.length>=total;
  if(last){
    s+='<line x1="'+(endX-8)+'" y1="'+top+'" x2="'+(endX-8)+'" y2="'+bottom+'" stroke="#4a3a22" stroke-width="1.7"/>';
    s+='<line x1="'+endX+'" y1="'+top+'" x2="'+endX+'" y2="'+bottom+'" stroke="#2b2118" stroke-width="6"/>';
  }else{
    s+='<line x1="'+endX+'" y1="'+top+'" x2="'+endX+'" y2="'+bottom+'" stroke="#4a3a22" stroke-width="1.7"/>';
  }
  return s+'</svg>';
}
function pauta(weeks){
  const maxC=Math.max(1,...weeks.map(w=>w.commits));
  const maxChurn=Math.max(1,...weeks.map(w=>w.churn));
  let out='';
  for(let i=0;i<weeks.length;i+=8)
    out+=systemSVG(weeks.slice(i,i+8),i,weeks.length,maxC,maxChurn);
  return out||'<p class="hint">Sem semanas para tocar.</p>';
}
function teclado(hours,peak){
  const W=960,kw=W/24,top=26,kh=138,max=Math.max(1,...hours);
  const blackAfter=[0,1,3,4,5]; /* depois de dó, ré, fá, sol, lá */
  let s='<svg viewBox="0 0 '+W+' 208" role="img" aria-label="Teclado de 24 horas; pico às '+
    peak+' horas com '+hours[peak]+' commits">';
  s+='<rect x="0" y="'+(top-12)+'" width="'+W+'" height="12" fill="#8c2f24"/>';
  hours.forEach((n,h)=>{
    const f=n/max, x=h*kw;
    const fill=h===peak?'#e8c96a':(h<6?'#ddd3ba':'#fffdf2');
    s+='<g><title>'+h+'h: '+n+' commits</title>';
    s+='<rect x="'+(x+1)+'" y="'+top+'" width="'+(kw-2)+'" height="'+kh+'" fill="'+fill+
       '" stroke="#4a3a22" stroke-width="1.3"/>';
    if(n>0) /* tecla funda: sombra proporcional aos commits */
      s+='<rect x="'+(x+1)+'" y="'+top+'" width="'+(kw-2)+'" height="'+(kh*f)+
         '" fill="#7a3b1e" opacity="'+(0.16+0.5*f)+'"/>';
    if(n>0)
      s+='<text x="'+(x+kw/2)+'" y="'+(top+kh-10)+'" text-anchor="middle" font-family="Georgia,serif" '+
         'font-size="13" font-weight="bold" fill="'+(f>0.55?'#f6eed8':'#2b2118')+'">'+n+'</text>';
    if(h%3===0)
      s+='<text x="'+(x+kw/2)+'" y="'+(top+kh+22)+'" text-anchor="middle" font-family="Georgia,serif" '+
         'font-size="12.5" fill="#5d4a2c">'+h+'h</text>';
    s+='</g>';
  });
  hours.forEach((n,h)=>{
    if(!blackAfter.includes(h%12)||h===23)return;
    const x=(h+1)*kw;
    s+='<rect x="'+(x-11)+'" y="'+top+'" width="22" height="86" fill="#241a10" stroke="#000" stroke-width="1"/>';
  });
  const px=peak*kw+kw/2;
  s+='<path d="M '+px+' '+(top-20)+' l 7 9 h -14 z" fill="#b98a1d"/>';
  return s+'</svg>';
}
function leader(name,value,frac,small){
  return '<li><div class="leader"><span class="name">'+name+'</span><span class="dots"></span>'+
    '<span class="value">'+value+(small?' <small>'+small+'</small>':'')+'</span></div>'+
    (frac===null?'':'<div class="wedge"><i style="width:'+Math.max(2,Math.min(100,frac*100))+'%"></i></div>')+'</li>';
}
function render(r){
  $('fonte').innerHTML='Fonte: <b>'+esc(r.source)+'</b> · '+esc(r.cadence.first)+' → '+esc(r.cadence.last);
  const peakWeek=r.weeks.reduce((a,w)=>w.commits>(a?a.commits:-1)?w:a,null);
  const bpm=Math.max(50,Math.min(140,Math.round((peakWeek?peakWeek.commits:0)*7)));
  $('tempo-mark').textContent='(♩ = '+bpm+')';
  $('rod').style.animationDuration=(60/bpm)+'s';
  $('bpm').textContent='♩ = '+bpm+' · semana de pico: '+(peakWeek?peakWeek.commits:0)+
    ' commits ('+(peakWeek?peakWeek.week:'—')+')';
  const figs=[
    [r.total_commits,'commits ouvidos'],
    [num(r.cadence.commits_per_week,2),'commits / semana'],
    [r.merges+' <small>('+num(r.merge_pct,1)+'%)</small>','merges'],
    [r.authors,'autores'],
    [r.files_touched,'arquivos tocados'],
    [num(r.size.median_files,0)+' <small>arq · '+num(r.size.median_churn,0)+' lin</small>','commit mediano'],
  ];
  $('figures').innerHTML=figs.map(f=>'<div><dd>'+f[0]+'</dd><dt>'+f[1]+'</dt></div>').join('');
  $('systems').innerHTML=pauta(r.weeks);
  $('keyboard').innerHTML=teclado(r.cadence.hours,r.cadence.peak_hour);
  $('picos').textContent='Pico às '+String(r.cadence.peak_hour).padStart(2,'0')+'h ('+
    r.cadence.peak_hour_count+' commits) · dia forte: '+r.cadence.peak_weekday+' ('+
    r.cadence.peak_weekday_count+') · fim de semana '+num(r.cadence.weekend_pct,1)+
    '% · madrugada '+num(r.cadence.night_pct,1)+'% · '+r.cadence.active_days+' dias ativos de '+
    r.cadence.span_days+' · maior silêncio: '+r.cadence.longest_gap_days+' dias · maior sequência: '+
    r.cadence.longest_streak_days+' dias.';
  const maxHot=Math.max(1,...r.hot_files.map(h=>h.churn));
  $('quentes').innerHTML=r.hot_files.map(h=>leader(
    '<code>'+esc(h.path)+'</code>',h.churn,h.churn/maxHot,
    'churn · '+h.touches+' toques · '+h.authors+(h.authors===1?' autor':' autores')
  )).join('')||'<li>Sem arquivos.</li>';
  const maxA=Math.max(1,...r.author_stats.map(a=>a.commits));
  $('autores').innerHTML=r.author_stats.map(a=>leader(
    esc(a.author),a.commits,a.commits/maxA,
    'commits · '+num(a.share_pct,1)+'%'+(a.merges?' · '+a.merges+' merges':'')
  )).join('')||'<li>Sem autores.</li>';
  $('concentracao').textContent='Concentração: top 1 com '+num(r.top1_share_pct,1)+
    '%, top 3 com '+num(r.top3_share_pct,1)+'% · HHI '+num(r.hhi,2)+' (1 = um autor só).';
  const hg=r.hygiene;
  $('grade').innerHTML='<div><b>'+esc(hg.grade)+'</b><span>'+num(hg.score,2)+' / 100</span></div>';
  $('grade').setAttribute('aria-label','Higiene das mensagens: '+num(hg.score,2)+' de 100, nota '+hg.grade);
  $('grade-text').textContent=hg.clean+' de '+r.total_commits+' mensagens limpas; '+
    'as correções abaixo são do professor, não do compilador.';
  $('higiene').innerHTML=[
    ['Limpas',hg.clean],['Curtas (<15 caracteres)',hg.short],
    ['Genéricas (WIP/fix/update)',hg.generic],['Sem imperativo',hg.non_imperative],
    ['Longas (>72)',hg.too_long],['Com ponto final',hg.trailing_dot],
  ].map(x=>leader(x[0],x[1],r.total_commits?x[1]/r.total_commits:0,'')).join('');
  const bk=r.size.buckets||{};
  $('dinamica').innerHTML=[
    ['pp — sem arquivo',bk['0']||0],['p — 1 arquivo',bk['1']||0],
    ['mf — 2 a 5 arquivos',bk['2-5']||0],['f — 6 a 20 arquivos',bk['6-20']||0],
    ['ff — 21+ arquivos',bk['21+']||0],
    ['Grandes (>20 arq. ou >500 lin.)',r.size.big],['Miúdos (0–1 arquivo)',r.size.tiny],
  ].map(x=>leader(x[0],x[1],r.total_commits?x[1]/r.total_commits:0,'')).join('')+
    '<li class="hint">Maior commit: '+r.size.max_churn+' linhas'+
    (r.size.biggest_hash?' (<code>'+esc(r.size.biggest_hash)+'</code> — '+esc(r.size.biggest_subject||'')+')':'')+
    ' · total +' +r.size.total_added+' / −'+r.size.total_deleted+' linhas.</li>';
  $('piores').innerHTML=r.hygiene.worst.map(i=>'<li><span class="subject">“'+esc(i.subject)+'”</span> '+
    '<code>'+esc(i.hash)+'</code> · nota '+i.score+'<br><span class="why">'+
    esc(i.author)+' — '+esc(i.reasons.join('; '))+'</span></li>').join('')||
    '<li>Nenhuma mensagem desafinada. O professor aprova.</li>';
  $('veredito').textContent=r.verdict;
  $('notas').innerHTML=r.notes.map((n,i)=>'<li>'+(i+1)+'. '+esc(n)+'</li>').join('');
  $('live').textContent='Partitura atualizada: '+r.total_commits+' commits, '+r.verdict;
}
async function carregar(url,opts){
  $('erro').style.display='none';
  try{
    const resp=await fetch(url,opts);
    const data=await resp.json();
    if(!resp.ok) throw new Error(data.error||('HTTP '+resp.status));
    render(data);
  }catch(e){ $('erro').textContent='Não consegui ouvir: '+e.message; $('erro').style.display='block'; }
}
$('scan').addEventListener('submit',e=>{
  e.preventDefault();
  const repo=$('repo').value.trim();
  if(!repo){ $('erro').textContent='Informe o caminho do repositório.'; $('erro').style.display='block'; return; }
  carregar('/api/scan',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({repo})});
});
$('demo').addEventListener('click',()=>carregar('/api/demo'));
carregar('/api/demo');
</script>
</body>
</html>
`
