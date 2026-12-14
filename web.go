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
  :root{--paper:#f7f1e3;--ink:#2e2418;--soft:#6b5732;--line:#8a6d3b;--accent:#7a3b1e;--bar:#d9c49a}
  *{box-sizing:border-box}
  body{margin:0;background:#e9dfc9;color:var(--ink);font-family:Georgia,'Times New Roman',serif}
  main{max-width:980px;margin:24px auto;padding:28px 34px 40px;background:var(--paper);
       border:2px solid var(--line);box-shadow:0 10px 34px rgba(46,36,24,.25)}
  header{display:flex;gap:26px;align-items:flex-end;border-bottom:3px double var(--line);padding-bottom:14px}
  h1{margin:0;font-size:42px;letter-spacing:.5px}
  .slogan{font-style:italic;color:var(--soft);font-size:18px;margin:4px 0 0}
  .sub{color:var(--soft);margin:8px 0 0;max-width:560px;line-height:1.45}
  /* Metrônomo de madeira com pêndulo */
  .metro{margin-left:auto;text-align:center;flex:0 0 auto}
  .metro .case{width:92px;height:128px;margin:0 auto;background:linear-gradient(#8a5a33,#6e4423);
    clip-path:polygon(22% 0,78% 0,100% 100%,0 100%);position:relative}
  .metro .face{position:absolute;left:50%;top:16px;transform:translateX(-50%);width:34px;height:88px;
    background:#f3e8cf;border:1px solid #4a3a22}
  .metro .rod{position:absolute;left:50%;bottom:8px;width:3px;height:96px;margin-left:-1.5px;background:#2e2418;
    transform-origin:50% 100%;animation:swing 1.2s ease-in-out infinite alternate}
  .metro .weight{position:absolute;left:50%;top:6px;transform:translateX(-50%);width:20px;height:13px;background:#c9a227;border:1px solid #4a3a22}
  @keyframes swing{from{transform:rotate(-24deg)}to{transform:rotate(24deg)}}
  .metro figcaption{font-size:13px;color:var(--soft);font-style:italic;margin-top:6px}
  form{display:flex;gap:10px;margin:20px 0 6px;flex-wrap:wrap}
  input{flex:1;min-width:280px;padding:10px 12px;font:inherit;background:#fffdf4;border:1px solid var(--line);color:var(--ink)}
  button{padding:10px 18px;font:inherit;background:var(--accent);color:#f7f1e3;border:1px solid #4a2410;cursor:pointer}
  button.ghost{background:transparent;color:var(--accent)}
  .hint{font-size:13.5px;color:var(--soft);font-style:italic}
  #erro{display:none;background:#f3d9cf;border:1px solid var(--accent);padding:10px 14px;margin:12px 0}
  h2{font-size:23px;border-bottom:1px solid var(--line);padding-bottom:5px;margin:30px 0 12px}
  .cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
  .card{border:1px solid var(--line);background:#fffdf4;padding:12px 14px}
  .card b{display:block;font-size:27px}
  .card span{color:var(--soft);font-size:13.5px}
  svg{width:100%;height:auto;display:block}
  table{width:100%;border-collapse:collapse;font-size:15px}
  th,td{text-align:left;padding:6px 8px;border-bottom:1px solid #d8c9a3}
  th{color:var(--soft);font-variant:small-caps;letter-spacing:.6px}
  td.num,th.num{text-align:right;font-variant-numeric:tabular-nums}
  .bar{height:11px;background:var(--bar);min-width:2px}
  .grid{display:grid;grid-template-columns:1fr 1fr;gap:28px}
  @media(max-width:760px){.grid{grid-template-columns:1fr}header{flex-direction:column;align-items:flex-start}.metro{margin:0}}
  .veredito{font-size:19px;font-style:italic}
  code{font-family:ui-monospace,Menlo,monospace;font-size:13.5px;background:#efe4c8;padding:1px 5px}
  footer{margin-top:34px;border-top:3px double var(--line);padding-top:12px;color:var(--soft);font-size:13.5px;line-height:1.5}
</style>
</head>
<body>
<main>
  <header>
    <div>
      <h1>ARA 412 — Ritmo</h1>
      <p class="slogan">O histórico, no compasso.</p>
      <p class="sub">Saúde do histórico Git local: higiene das mensagens, tamanho dos
      commits, horários de pico, arquivos quentes, autores e merges — lido só da sua
      máquina, sem rede e sem escrever no repositório.</p>
    </div>
    <figure class="metro" aria-hidden="true">
      <div class="case"><div class="face"></div><div class="rod"><div class="weight"></div></div></div>
      <figcaption id="bpm">metrônomo aguardando…</figcaption>
    </figure>
  </header>

  <form id="scan">
    <input id="repo" type="text" placeholder="/caminho/do/seu/repositorio" aria-label="Caminho do repositório local">
    <button type="submit">Ouvir este repositório</button>
    <button type="button" class="ghost" id="demo">Voltar à demo</button>
  </form>
  <p class="hint">A demo abaixo é um histórico sintético embutido. Ao escanear, o Ritmo executa
  apenas <code>git log</code> de leitura no caminho indicado — nada sai desta máquina.</p>
  <div id="erro" role="alert"></div>

  <p class="hint" id="fonte"></p>
  <div class="cards" id="cards"></div>

  <h2>Pauta — batidas por semana</h2>
  <div id="pauta"></div>

  <div class="grid">
    <section>
      <h2>Arquivos quentes</h2>
      <table><thead><tr><th>Arquivo</th><th class="num">Churn</th><th class="num">Toques</th><th></th></tr></thead>
      <tbody id="quentes"></tbody></table>
    </section>
    <section>
      <h2>Autores e concentração</h2>
      <table><thead><tr><th>Autor</th><th class="num">Commits</th><th class="num">%</th><th></th></tr></thead>
      <tbody id="autores"></tbody></table>
      <p class="hint" id="concentracao"></p>
    </section>
  </div>

  <div class="grid">
    <section>
      <h2>Higiene das mensagens</h2>
      <table><tbody id="higiene"></tbody></table>
    </section>
    <section>
      <h2>Horários</h2>
      <div id="horas"></div>
      <p class="hint" id="picos"></p>
    </section>
  </div>

  <h2>Mensagens mais desafinadas</h2>
  <table><thead><tr><th>Hash</th><th>Mensagem</th><th class="num">Nota</th><th>Problemas</th></tr></thead>
  <tbody id="piores"></tbody></table>

  <h2>Veredito</h2>
  <p class="veredito" id="veredito"></p>
  <ul id="notas"></ul>

  <footer>ARA 412 · família 4xx — ferramentas de dev locais e privadas · Go (só biblioteca padrão) ·
  servidor apenas em 127.0.0.1:4120 · API JSON em <code>/api/demo</code>, <code>/api/report?repo=…</code>,
  <code>POST /api/scan</code> e <code>/api/health</code>.</footer>
</main>
<script>
const $=id=>document.getElementById(id);
const esc=s=>String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
function pauta(weeks){
  const W=900,H=250,L=86,R=884,top=54,gap=24;
  const max=Math.max(1,...weeks.map(w=>w.commits));
  const maxChurn=Math.max(1,...weeks.map(w=>w.churn));
  const step=(R-L)/Math.max(1,weeks.length);
  let s='<svg viewBox="0 0 '+W+' '+H+'" role="img" aria-label="Pauta com batidas por semana">';
  weeks.forEach((w,i)=>{
    const bh=150*w.churn/maxChurn;
    s+='<rect x="'+(L+step*i+step*.22)+'" y="'+(top+4*gap+40-bh)+'" width="'+(step*.56)+'" height="'+bh+'" fill="#d9c49a" opacity=".65"><title>'+esc(w.week)+': churn '+w.churn+'</title></rect>';
  });
  for(let i=0;i<5;i++) s+='<line x1="'+(L-34)+'" y1="'+(top+i*gap)+'" x2="'+(R+8)+'" y2="'+(top+i*gap)+'" stroke="#4a3a22" stroke-width="1.3"/>';
  s+='<text x="42" y="'+(top+104)+'" font-size="92" fill="#2e2418">𝄞</text>';
  s+='<text x="'+(L-8)+'" y="'+(top+44)+'" font-size="30" font-weight="bold" fill="#2e2418">4</text>';
  s+='<text x="'+(L-8)+'" y="'+(top+82)+'" font-size="30" font-weight="bold" fill="#2e2418">4</text>';
  weeks.forEach((w,i)=>{
    const x=L+step*i+step/2+14, y=top+4*gap-(w.commits/max)*(4*gap+46);
    const cor=w.commits<=2?'#a08b5f':'#7a3b1e';
    s+='<g><title>'+esc(w.week)+' ('+esc(w.start)+'): '+w.commits+' commits, '+w.merges+' merges</title>';
    s+='<line x1="'+(x+9)+'" y1="'+y+'" x2="'+(x+9)+'" y2="'+(y-42)+'" stroke="'+cor+'" stroke-width="2.4"/>';
    s+='<path d="M '+(x+9)+' '+(y-42)+' q 14 4 12 18 q -2 -10 -12 -12 z" fill="'+cor+'"/>';
    s+='<ellipse cx="'+x+'" cy="'+y+'" rx="10" ry="7" fill="'+cor+'" transform="rotate(-18 '+x+' '+y+')"/>';
    s+='<text x="'+x+'" y="'+(top+4*gap+58)+'" text-anchor="middle" font-size="13" font-weight="bold" fill="#2e2418">'+w.commits+'</text>';
    s+='<text x="'+x+'" y="'+(top+4*gap+74)+'" text-anchor="middle" font-size="9.5" font-family="monospace" fill="#6b5732">'+esc(w.week.slice(5))+'</text></g>';
  });
  s+='<line x1="'+(R+4)+'" y1="'+top+'" x2="'+(R+4)+'" y2="'+(top+4*gap)+'" stroke="#4a3a22" stroke-width="1.6"/>';
  s+='<line x1="'+(R+11)+'" y1="'+top+'" x2="'+(R+11)+'" y2="'+(top+4*gap)+'" stroke="#4a3a22" stroke-width="5"/>';
  return s+'</svg>';
}
function horas(hs){
  const max=Math.max(1,...hs);
  let s='<svg viewBox="0 0 440 130" role="img" aria-label="Commits por hora do dia">';
  hs.forEach((n,h)=>{
    const bh=92*n/max;
    s+='<rect x="'+(8+h*18)+'" y="'+(104-bh)+'" width="13" height="'+bh+'" fill="'+(h<6?'#a08b5f':'#7a3b1e')+'"><title>'+h+'h: '+n+' commits</title></rect>';
    if(h%3===0) s+='<text x="'+(14+h*18)+'" y="120" text-anchor="middle" font-size="10" fill="#6b5732">'+h+'h</text>';
  });
  return s+'</svg>';
}
function render(r){
  $('fonte').textContent='Fonte: '+r.source+' · '+r.cadence.first+' → '+r.cadence.last;
  const cards=[
    [r.total_commits,'commits ouvidos'],
    [r.hygiene.score.toFixed(2)+' ('+r.hygiene.grade+')','higiene das mensagens /100'],
    [r.cadence.commits_per_week.toFixed(2),'commits por semana'],
    [r.merges+' ('+r.merge_pct.toFixed(1)+'%)','merges'],
    [r.authors,'autores'],
    [r.size.median_files+' arq · '+r.size.median_churn+' lin','tamanho mediano do commit'],
  ];
  $('cards').innerHTML=cards.map(c=>'<div class="card"><b>'+esc(c[0])+'</b><span>'+esc(c[1])+'</span></div>').join('');
  $('pauta').innerHTML=pauta(r.weeks);
  const bpm=Math.max(40,Math.min(160,Math.round(r.cadence.commits_per_week*9)));
  document.querySelector('.rod').style.animationDuration=(60/bpm)+'s';
  $('bpm').textContent='♩ = '+bpm+' · '+r.cadence.commits_per_week.toFixed(2)+' commits/semana';
  const maxHot=Math.max(1,...r.hot_files.map(h=>h.churn));
  $('quentes').innerHTML=r.hot_files.map(h=>'<tr><td><code>'+esc(h.path)+'</code></td><td class="num">'+h.churn+'</td><td class="num">'+h.touches+'</td><td style="width:26%"><div class="bar" style="width:'+(100*h.churn/maxHot)+'%"></div></td></tr>').join('')||'<tr><td colspan="4">Sem arquivos.</td></tr>';
  const maxA=Math.max(1,...r.author_stats.map(a=>a.commits));
  $('autores').innerHTML=r.author_stats.map(a=>'<tr><td>'+esc(a.author)+'</td><td class="num">'+a.commits+'</td><td class="num">'+a.share_pct.toFixed(1)+'</td><td style="width:26%"><div class="bar" style="width:'+(100*a.commits/maxA)+'%"></div></td></tr>').join('');
  $('concentracao').textContent='Top 1: '+r.top1_share_pct.toFixed(1)+'% · top 3: '+r.top3_share_pct.toFixed(1)+'% · HHI '+r.hhi.toFixed(2)+' (1 = um autor só).';
  const hg=r.hygiene;
  $('higiene').innerHTML=[['Limpas',hg.clean],['Curtas (<15 caracteres)',hg.short],['Genéricas (WIP/fix/update)',hg.generic],
    ['Sem imperativo',hg.non_imperative],['Longas (>72)',hg.too_long],['Com ponto final',hg.trailing_dot]]
    .map(x=>'<tr><td>'+x[0]+'</td><td class="num">'+x[1]+'</td></tr>').join('');
  $('horas').innerHTML=horas(r.cadence.hours);
  $('picos').textContent='Pico às '+String(r.cadence.peak_hour).padStart(2,'0')+'h ('+r.cadence.peak_hour_count+') · dia forte: '+
    r.cadence.peak_weekday+' ('+r.cadence.peak_weekday_count+') · fim de semana '+r.cadence.weekend_pct.toFixed(1)+
    '% · madrugada '+r.cadence.night_pct.toFixed(1)+'% · maior silêncio: '+r.cadence.longest_gap_days+' dias.';
  $('piores').innerHTML=r.hygiene.worst.map(i=>'<tr><td><code>'+esc(i.hash)+'</code></td><td>'+esc(i.subject)+'</td><td class="num">'+i.score+'</td><td>'+esc(i.reasons.join('; '))+'</td></tr>').join('')||'<tr><td colspan="4">Nenhuma mensagem desafinada.</td></tr>';
  $('veredito').textContent=r.verdict;
  $('notas').innerHTML=r.notes.map(n=>'<li>'+esc(n)+'</li>').join('');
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
