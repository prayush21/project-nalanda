package main

const pageTmpl = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · Unending</title>
<meta name="claude:search" content="Unending is a counterfactual encyclopedia of a world where the Nalanda mahavihara never stopped teaching after 1199. Readers browse articles, toggle a diff of changed sentences and click any change to trace its causal chain back to the divergence. It looks like a warm paper encyclopedia, similar to an alternate-history wiki.">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Source+Serif+4:ital,opsz,wght@0,8..60,400;0,8..60,600;0,8..60,700;1,8..60,400&family=Inter:wght@400;500;600&display=swap">
<style>
:root{--paper:#FAF7F0;--ink:#1D1B17;--muted:#5E584C;--rule:#E2DCCD;--link:#1E4F8F;--saffron:#B4541A;--hl:#F7E2A8;--hl2:#F2C96B;--panel:#F3EEE1}
*{box-sizing:border-box}
body{margin:0;background:var(--paper);color:var(--ink);font-family:'Source Serif 4',Georgia,serif}
a{color:var(--link);text-decoration:none}a:hover{text-decoration:underline}
a.missing{color:#A23B2A}
.ui{font-family:Inter,system-ui,sans-serif}
header.top{border-bottom:1px solid var(--rule);background:#FFFDF8}
.wrap{max-width:1200px;margin:0 auto;padding:0 24px}
.bar{display:flex;flex-wrap:wrap;align-items:center;gap:20px;padding:14px 0}
.brand{display:flex;align-items:center;gap:10px;color:var(--ink)}
.brand b{font-size:24px}.brand small{display:block;font-family:Inter,sans-serif;font-size:11px;color:var(--muted);letter-spacing:.04em}
.bar nav{display:flex;flex-wrap:wrap;gap:18px;font-size:14px;margin-left:auto}
.bar nav button{all:unset;cursor:pointer;color:var(--link)}
.banner{background:#EFE8D6;border-bottom:1px solid var(--rule);font-size:13px;color:#4A4438;padding:8px 0}
main{padding:24px 0 48px}
.cols{display:flex;flex-wrap:wrap;gap:28px;align-items:flex-start}
article.main{flex:999 1 600px;min-width:0}
.tabs{display:flex;gap:4px;border-bottom:1px solid var(--rule);font-size:14px}
.tabs a{padding:10px 14px}
.tabs a.on{border:1px solid var(--rule);border-bottom-color:var(--paper);margin-bottom:-1px;border-radius:6px 6px 0 0;color:var(--ink);font-weight:500}
h1{margin:22px 0 6px;font-size:38px;font-weight:600}
.meta{display:flex;flex-wrap:wrap;align-items:center;gap:10px;font-size:13px;margin-bottom:18px}
.pill{padding:4px 10px;border-radius:999px;font-weight:600}
.c-modified,.c-transformed{background:var(--hl);color:#5A3E06}.c-newborn{background:#E3EEDF;color:#2C5A23}.c-untouched{background:#ECEAE4;color:#4A4438}.c-erased{background:#F6DCCB;color:#7A2E0E}
.ripple{background:#E9EEF4;color:#1E3A5F;font-weight:500}
#diff{height:32px;padding:0 14px;border-radius:6px;font:600 13px Inter,sans-serif;cursor:pointer;background:var(--ink);color:#fff;border:1px solid var(--ink)}
body.nodiff #diff{background:#fff;color:var(--ink);border-color:#CFC7B4}
.body{font-size:17px;line-height:1.7}
.body h2{font-size:22px;font-weight:600;margin:22px 0 8px;border-bottom:1px solid var(--rule);padding-bottom:4px}
.chg{background:var(--hl);border-radius:3px;padding:1px 2px;cursor:pointer}
.chg.sel{background:var(--hl2);box-shadow:0 0 0 2px var(--saffron)}
body.nodiff .chg{background:none;box-shadow:none;padding:0}
.ours{display:block;margin-top:22px;padding:14px 18px;background:var(--panel);border-radius:6px;font-size:15px;line-height:1.6;color:#3A352C}
.ours b{font:600 12px Inter,sans-serif;letter-spacing:.06em;color:var(--muted)}
aside.why{flex:1 1 340px;min-width:0;border:1px solid var(--rule);background:#fff;border-radius:8px;overflow:hidden;position:sticky;top:16px}
.why h2{margin:0;padding:12px 18px;background:var(--panel);border-bottom:1px solid var(--rule);font-size:18px}
.why .in{padding:16px 18px}
.claim{margin:0 0 14px;font-size:15px;line-height:1.5;background:var(--hl);padding:8px 10px;border-radius:4px}
.step{display:flex;gap:12px}.rail{display:flex;flex-direction:column;align-items:center;width:14px}
.dot{width:12px;height:12px;border-radius:50%;border:2px solid var(--saffron);background:#fff;margin-top:4px}
.line{flex:1;width:2px;background:var(--rule);min-height:18px}
.step .t{padding-bottom:14px;font-size:14px;line-height:1.45}
.k{font-size:12px;color:var(--muted)}.car{font-size:12px;color:#6B4A12;margin-top:3px}
.zero{display:flex;gap:12px}.zero .dot{background:var(--saffron);width:14px;height:14px}
.cmp{margin-top:16px;padding-top:12px;border-top:1px solid var(--rule)}
.card{border:1px solid var(--rule);background:#fff;border-radius:8px;overflow:hidden;margin-bottom:22px}
.card h2{margin:0;padding:10px 18px;background:var(--panel);border-bottom:1px solid var(--rule);font-size:18px;font-weight:600}
.card .in{padding:14px 18px;font-size:16px;line-height:1.6}
.card ul{margin:0;padding-left:20px}
.welcome{display:flex;flex-wrap:wrap;justify-content:space-between;align-items:flex-end;gap:16px;border:1px solid var(--rule);background:#FFFDF8;border-radius:8px;padding:22px 26px;margin-bottom:22px}
.welcome h1{margin:0;font-size:34px}.stats{display:flex;gap:28px}.stats div{display:flex;flex-direction:column}.stats b{font-size:22px}
.mcols{display:grid;grid-template-columns:repeat(auto-fit,minmax(340px,1fr));gap:22px}
.mcols .body h2{margin:0;padding:10px 18px;background:#E9EEF4;border:1px solid var(--rule);border-radius:8px 8px 0 0;font-size:18px}
.mcols .body ul{margin:0 0 22px;padding:14px 18px 16px 36px;border:1px solid var(--rule);border-top:0;border-radius:0 0 8px 8px;background:#fff;font-size:15px;line-height:1.55}
table{border-collapse:collapse;width:100%;font-size:13px;background:#fff}
th,td{border:1px solid var(--rule);padding:6px 8px;text-align:left;vertical-align:top}
th{background:var(--panel)}
.tablebox{overflow-x:auto}
.erased{max-width:760px;margin:40px auto 0}
.erased h1{font-size:38px;line-height:1.15}
.talk p{margin:0 0 16px}
footer{border-top:1px solid var(--rule);background:#FFFDF8;font-size:12px;color:var(--muted);padding:16px 0}
</style>
</head>
<body class="ui-root">
<header class="top"><div class="wrap bar ui">
  <a class="brand" href="{{.Root}}index.html"><svg width="34" height="34" viewBox="0 0 34 34" aria-hidden="true"><circle cx="17" cy="17" r="13" fill="none" stroke="#B4541A" stroke-width="2.5" stroke-dasharray="70 12" stroke-linecap="round"/><circle cx="17" cy="17" r="6" fill="none" stroke="#1D1B17" stroke-width="2"/></svg><span><b style="font-family:'Source Serif 4',serif">Unending</b><small>THE ENCYCLOPEDIA THAT KEPT TEACHING</small></span></a>
  <nav><button type="button" id="rand">Random article</button><a href="{{.Root}}wiki/nalanda-compact.html">Canon zero</a><a href="{{.Root}}ledger.html">The ledger</a></nav>
</div></header>
<div class="banner ui"><div class="wrap">You are reading a counterfactual encyclopedia. This world diverged from ours in 1199 CE, when the Nalanda Compact kept the mahaviharas of Magadha teaching.{{if .Article}}{{if .Article.RealTitle}} <a href="https://en.wikipedia.org/wiki/{{.Article.RealTitle}}" rel="noopener">Read our world's article</a>{{end}}{{end}}</div></div>
<main><div class="wrap">

{{if eq .Kind "main"}}{{with .Main}}
<section class="welcome"><div><h1>Welcome to Unending</h1><p style="margin:6px 0 0;font-size:17px;color:#4A4438">the free encyclopedia of a world where Nalanda never stopped teaching.</p></div>
<div class="stats ui"><div><b>{{.Articles}}</b><span class="k">articles</span></div><div><b>{{.Facts}}</b><span class="k">canon facts</span></div><div><b>{{.Date}}</b><span class="k">today in the fork</span></div></div></section>
<div class="mcols">
<div>{{if .Featured}}<div class="card"><h2>Today's featured article</h2><div class="in">{{.FeatHTML}} <a href="wiki/{{.Featured.Slug}}.html">(Full article…)</a></div></div>{{end}}
<div class="card"><h2>How this world was built</h2><div class="in ui" style="font-size:14px">Every changed sentence traces back to one event. Open any article, keep <b>Diff</b> on, and click a highlight to see <b>Why?</b> Every fact and every argument is in <a href="ledger.html">the ledger</a>.</div></div></div>
<div class="body">{{.Sections}}</div>
</div>
{{end}}{{end}}

{{if eq .Kind "article"}}{{with .Article}}
<div class="cols">
<article class="main">
  <nav class="tabs ui"><a class="on" href="{{.Slug}}.html">Article</a>{{if .HasTalk}}<a href="../talk/{{.Slug}}.html">Talk</a>{{end}}</nav>
  <h1>{{.Title}}</h1>
  <div class="meta ui"><span class="pill c-{{.Class}}">{{.Class}}</span>{{if ge .Ripple 0}}<span class="pill ripple">{{.Ripple}} hop{{if ne .Ripple 1}}s{{end}} from 1199</span>{{end}}
  {{if .Markers}}<span class="k">{{.ChangedSent}} of {{.TotalSent}} sentences differ from our world</span><button id="diff" type="button" aria-pressed="true">Diff: on</button>{{else}}<span class="k">No canon fact reaches this article. The text matches our world.</span>{{end}}</div>
  <div class="body">{{$.Body}}</div>
</article>
{{if .Markers}}<aside class="why ui" id="why"><h2 style="font-family:'Source Serif 4',serif">Why?</h2><div class="in" id="whyin"><p class="k">Click a highlighted sentence to trace it back to 1199.</p></div></aside>{{end}}
</div>
{{end}}{{end}}

{{if eq .Kind "erased"}}{{with .Erased}}
<div class="erased">
  <span class="k ui" style="letter-spacing:.08em">ERASED BY THE FORK</span>
  <h1>Unending does not have an article with this exact name.</h1>
  <p style="font-size:19px"><i>{{$.Article.Title}}</i> never happened here.</p><div class="body">{{$.Body}}</div>
  <div class="card ui"><h2 style="font-family:'Source Serif 4',serif">Why?</h2><div class="in">
  {{range .Steps}}<div class="step"><div class="rail"><span class="dot"></span><span class="line"></span></div><div class="t"><div class="k">{{.Year}} · fact {{.ID}}</div>{{.Text}}{{if .Carrier}}<div class="car">Carrier: {{.Carrier}}</div>{{end}}</div></div>{{end}}
  </div></div>
</div>
{{end}}{{end}}

{{if eq .Kind "talk"}}
<nav class="tabs ui"><a href="../wiki/{{.Article.Slug}}.html">Article</a><a class="on" href="{{.Article.Slug}}.html">Talk</a></nav>
<h1>{{.Title}}</h1>
<p class="k ui">The argument that settled this article. Writers propose, checkers challenge, the Showrunner rules.</p>
<div class="card"><div class="in talk body">{{.Talk}}</div></div>
{{end}}

{{if eq .Kind "ledger"}}{{with .Ledger}}
<h1>The ledger</h1>
<p class="ui k" style="font-size:14px">The single source of truth for the fork. Every fact below passed the insert checks for laws 1, 2, 3 and 7; hops is the length of its Why? chain back to canon zero.</p>
<div class="tablebox"><table class="ui"><tr><th>id</th><th>year</th><th>subject</th><th>predicate</th><th>object</th><th>kind</th><th>status</th><th>carrier</th><th>causes</th><th>hops</th><th>author</th></tr>
{{range .Facts}}<tr><td>{{.ID}}</td><td>{{if .DateFrom}}{{.DateFrom}}{{end}}</td><td>{{.Subject}}</td><td>{{.Predicate}}</td><td>{{.Object}}</td><td>{{.Kind}}</td><td>{{.Status}}</td><td>{{.Carrier}}</td><td>{{.Causes}}</td><td>{{.Hops}}</td><td>{{.Author}}</td></tr>{{end}}
</table></div>
<h2 style="margin-top:28px">Disputes</h2>
<div class="tablebox"><table class="ui"><tr><th>id</th><th>fact</th><th>reason</th><th>raised by</th><th>detail</th><th>ruling</th><th>status</th></tr>
{{range .Disputes}}<tr><td>{{.ID}}</td><td>{{if .FactA}}{{.FactA}}{{end}}</td><td>{{.Reason}}</td><td>{{.RaisedBy}}</td><td>{{.Detail}}</td><td>{{.Resolution}}</td><td>{{.Status}}</td></tr>{{end}}
</table></div>
{{end}}{{end}}

</div></main>
<footer class="ui"><div class="wrap">Unending is a work of fiction. It is not Wikipedia and is not affiliated with it.</div></footer>
<script>
(function(){
  var slugs = {{.Slugs}};
  var root = "{{.Root}}";
  document.getElementById('rand').onclick = function(){ location.href = root + 'wiki/' + slugs[Math.floor(Math.random()*slugs.length)] + '.html'; };
  var why = {{if .WhyJSON}}{{.WhyJSON}}{{else}}{}{{end}};
  var box = document.getElementById('whyin');
  var diff = document.getElementById('diff');
  if (diff) diff.onclick = function(){ var off = document.body.classList.toggle('nodiff'); diff.textContent = off ? 'Diff: off' : 'Diff: on'; diff.setAttribute('aria-pressed', String(!off)); };
  function esc(s){ return String(s).replace(/[&<>"]/g, function(c){ return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]; }); }
  function show(el){
    var e = why[el.dataset.f]; if (!e || !box) return;
    document.querySelectorAll('.chg.sel').forEach(function(x){ x.classList.remove('sel'); });
    el.classList.add('sel'); document.body.classList.remove('nodiff'); if (diff) diff.textContent = 'Diff: on';
    var h = '<p class="claim" style="font-family:\'Source Serif 4\',serif">' + esc(el.textContent) + '</p><div class="k" style="margin-bottom:10px">fact ' + e.id + ' · ' + e.hops + ' hop' + (e.hops===1?'':'s') + ' from 1199</div>';
    (e.steps||[]).forEach(function(s, i){
      var last = s.id === 1;
      if (last) { h += '<div class="zero"><span class="dot"></span><div><div class="k">canon zero · 1199 · fact 1</div><b>The Nalanda Compact is sealed</b>' + (s.note ? '<div class="car">because: ' + esc(s.note) + '</div>' : '') + '</div></div>'; return; }
      h += '<div class="step"><div class="rail"><span class="dot"></span><span class="line"></span></div><div class="t"><div class="k">' + esc(s.year) + ' · fact ' + s.id + '</div>' + esc(s.text) + (s.carrier ? '<div class="car">Carrier: ' + esc(s.carrier) + '</div>' : '') + (s.note ? '<div class="k">because: ' + esc(s.note) + '</div>' : '') + '</div></div>';
    });
    if (e.ours) h += '<div class="cmp"><div class="k" style="letter-spacing:.04em">OUR WORLD\'S VERSION</div><p style="margin:6px 0 0;font-family:\'Source Serif 4\',serif;font-size:15px;line-height:1.5">' + esc(e.ours) + '</p></div>';
    box.innerHTML = h;
  }
  document.querySelectorAll('.chg').forEach(function(el){
    el.onclick = function(){ show(el); };
    el.onkeydown = function(ev){ if (ev.key === 'Enter' || ev.key === ' ') { ev.preventDefault(); show(el); } };
  });
  var first = document.querySelector('.chg'); if (first) show(first);
})();
</script>
</body>
</html>`
