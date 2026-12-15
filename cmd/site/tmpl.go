package main

const pageTmpl = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · Unending</title>
<meta name="claude:search" content="Unending is a counterfactual encyclopedia of a world where the Nalanda mahavihara never stopped teaching after 1199. Readers scroll an illustrated storyboard from 1199 to 2026, browse articles, toggle a diff of changed sentences and click any change to trace its causal chain. Bright lapis, palm-leaf gold and vermilion, like a Pala manuscript; an alternate-history wiki.">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Fraunces:opsz,wght@9..144,500;9..144,700;9..144,900&family=Source+Serif+4:ital,opsz,wght@0,8..60,400;0,8..60,600;1,8..60,400&family=Inter:wght@400;500;600;700&display=swap">
<style>
:root{color-scheme:light;--lapis:#1C3F94;--deep:#0F2357;--gold:#E9B949;--palm:#F6E7C1;--verm:#E0452B;--brick:#B4532F;--ink:#14172B;--muted:#4D5270;--rule:#E4DCC8;--hl:#FFE08A;--paper:#FFFFFF}
*{box-sizing:border-box;min-width:0}
html{scroll-behavior:smooth;scroll-padding-top:130px}
body{margin:0;background:var(--paper);color:var(--ink);font:17px/1.65 'Source Serif 4',Georgia,serif;overflow-x:clip}
a{color:var(--lapis);text-decoration:none;font-weight:500}a:hover{text-decoration:underline;text-decoration-color:var(--verm);text-decoration-thickness:2px}
a.missing{color:var(--brick)}
h1,h2,h3,.disp{font-family:Fraunces,Georgia,serif;letter-spacing:-.01em}
.k,.pill,button,nav{font-family:Inter,system-ui,sans-serif}
.wrap{max-width:1240px;margin:0 auto;padding:0 20px}
header.top{background:var(--lapis);color:#fff;position:sticky;top:0;z-index:20;box-shadow:0 3px 0 var(--gold)}
.bar{display:flex;flex-wrap:wrap;align-items:center;gap:10px 22px;padding:10px 0}
.brand{display:flex;align-items:center;gap:10px;color:#fff}.brand:hover{text-decoration:none}
.brand b{font:900 26px/1 Fraunces,serif}.brand small{display:block;font:600 10px Inter,sans-serif;color:var(--gold);letter-spacing:.08em}
.bar nav{display:flex;flex-wrap:wrap;gap:6px;margin-left:auto}
.bar nav a,.bar nav button{all:unset;cursor:pointer;color:#fff;font:600 14px Inter,sans-serif;padding:10px 14px;border-radius:999px}
.bar nav a:hover,.bar nav button:hover{background:rgba(255,255,255,.14);text-decoration:none}
.bar nav a:focus-visible,.bar nav button:focus-visible{outline:3px solid var(--gold)}
.bar nav a.hot{background:var(--gold);color:var(--deep)}
.banner{background:var(--deep);color:#D9DFF2;font:13px/1.5 Inter,sans-serif;padding:7px 0}.banner a{color:var(--gold)}
footer{background:var(--deep);color:#B9C1DB;font:13px Inter,sans-serif;padding:28px 0;margin-top:60px}
.pill{display:inline-flex;align-items:center;gap:6px;padding:5px 12px;border-radius:999px;font-size:13px;font-weight:600}
.c-modified{background:var(--hl);color:#5A3E06}.c-transformed{background:var(--verm);color:#fff}.c-newborn{background:#D8F0D2;color:#1F5A1A}.c-untouched{background:#E8EAF2;color:var(--muted)}.c-erased{background:#EDEAF3;color:#5C567A}
.k{font-size:12px;color:var(--muted)}
.btn{display:inline-block;padding:14px 22px;border-radius:999px;font:700 15px Inter,sans-serif;background:var(--gold);color:var(--deep);margin:0 8px 8px 0;transition:transform .15s}.btn:hover{text-decoration:none;transform:translateY(-2px)}
.btn.ghost{background:transparent;color:#fff;box-shadow:inset 0 0 0 2px rgba(255,255,255,.5)}

.hero{background:var(--lapis);color:#fff}
.hero .wrap{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.15fr);gap:36px;align-items:center;padding-top:46px;padding-bottom:50px}
.hero h1{font-size:clamp(38px,5.4vw,64px);line-height:1.02;margin:16px 0 16px;font-weight:900}
.hero h1 em{font-style:normal;color:var(--gold)}
.hero p{font-size:19px;color:#E3E8F7;margin:0 0 26px;max-width:36ch}
.hero .art svg{width:100%;height:auto;border-radius:24px;display:block;box-shadow:12px 12px 0 var(--deep)}
.counters{display:flex;flex-wrap:wrap;gap:30px;margin-top:22px;font-family:Inter,sans-serif}
.counters b{display:block;font:900 36px/1 Fraunces,serif;color:var(--gold)}.counters span{font-size:13px;color:#C9D2EE}
.strip{background:var(--palm);padding:40px 0 30px}
.strip h2{font-size:32px;margin:0 0 4px}
.reel{display:flex;gap:18px;overflow-x:auto;scroll-snap-type:x mandatory;padding:16px 2px 22px}
.reel a{flex:0 0 260px;scroll-snap-align:start;background:#fff;border-radius:18px;overflow:hidden;color:var(--ink);border:2px solid var(--ink);box-shadow:5px 5px 0 var(--ink);transition:transform .2s}
.reel a:hover{transform:translateY(-5px) rotate(-1deg);text-decoration:none}
.reel svg{display:block;width:100%;height:auto;border-bottom:2px solid var(--ink)}
.reel .t{padding:12px 16px 16px}.reel .y{font:900 28px/1 Fraunces,serif;color:var(--verm)}.reel .h{font:700 16px/1.3 Fraunces,serif;margin-top:6px}
.mgrid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,340px),1fr));gap:26px;padding:40px 0}
.card{background:#fff;border-radius:18px;border:2px solid var(--ink);box-shadow:6px 6px 0 var(--ink);overflow:hidden}
.card h2{margin:0;padding:14px 20px;font-size:21px;background:var(--gold);border-bottom:2px solid var(--ink)}
.card.red h2{background:var(--verm);color:#fff}
.card .in{padding:16px 20px;font-size:16px}
.mgrid .body h2{margin:0;padding:14px 20px;font-size:21px;background:var(--lapis);color:#fff;border:2px solid var(--ink);border-bottom:0;border-radius:18px 18px 0 0}
.mgrid .body ul{margin:0 0 26px;padding:16px 20px 18px 38px;border:2px solid var(--ink);border-radius:0 0 18px 18px;background:#fff;box-shadow:6px 6px 0 var(--ink);font-size:16px}
.mgrid .body li{margin:7px 0}

.ahead{background:var(--lapis);color:#fff;padding:34px 0 28px}
.ahead h1{font-size:clamp(36px,5vw,58px);line-height:1.02;margin:12px 0 16px;font-weight:900}
.tabs{display:flex;gap:6px}.tabs a{color:#fff;font:600 14px Inter,sans-serif;padding:9px 15px;border-radius:999px;background:rgba(255,255,255,.12)}.tabs a.on{background:#fff;color:var(--lapis)}
.meta{display:flex;flex-wrap:wrap;align-items:center;gap:10px}
.dots{display:inline-flex;gap:5px;align-items:center;font:600 13px Inter,sans-serif;color:#fff;background:rgba(255,255,255,.12);padding:6px 13px;border-radius:999px}
.dots i{width:10px;height:10px;border-radius:50%;background:var(--gold)}
#diff{height:36px;padding:0 18px;border-radius:999px;font:700 13px Inter,sans-serif;cursor:pointer;background:var(--gold);color:var(--deep);border:0}
body.nodiff #diff{background:rgba(255,255,255,.15);color:#fff}
.cols{display:flex;flex-wrap:wrap;gap:40px;align-items:flex-start;padding-top:32px}
article.main{flex:999 1 600px}
.body h2{font-size:27px;margin:30px 0 8px}
.chg{background:linear-gradient(transparent 55%,var(--hl) 55%);cursor:pointer;transition:background .2s;border-radius:2px}
.chg:hover,.chg.sel{background:var(--hl)}
.chg.sel{box-shadow:0 0 0 2px var(--verm)}
.chg:focus-visible{outline:3px solid var(--lapis)}
body.nodiff .chg{background:none;box-shadow:none}
.ours{display:block;margin-top:28px;padding:18px 22px;background:var(--palm);border-radius:16px;font-size:16px}
.ours b{font:700 12px Inter,sans-serif;letter-spacing:.06em;color:var(--brick)}
aside.why{flex:1 1 340px;background:#fff;border:2px solid var(--ink);border-radius:18px;box-shadow:6px 6px 0 var(--ink);position:sticky;top:96px;overflow:hidden}
.why h2{margin:0;padding:14px 20px;background:var(--verm);color:#fff;font-size:22px;border-bottom:2px solid var(--ink)}
.why .in{padding:18px 20px}
.claim{margin:0 0 10px;font-size:16px;line-height:1.5;background:var(--hl);padding:10px 12px;border-radius:10px}
.step{display:flex;gap:12px;animation:rise .4s both}
.rail{display:flex;flex-direction:column;align-items:center;width:16px;flex:none}
.dot{width:14px;height:14px;border-radius:50%;border:3px solid var(--verm);background:#fff;margin-top:4px;flex:none}
.line{flex:1;width:3px;background:var(--gold);min-height:18px}
.step .t{padding-bottom:14px;font:14px/1.45 Inter,sans-serif}
.car{font:12px Inter,sans-serif;color:var(--brick);margin-top:3px}
.zero .dot{background:var(--verm)}
.cmp{margin-top:14px;padding-top:12px;border-top:2px dashed var(--rule)}
@keyframes rise{from{opacity:0;transform:translateY(8px)}}

.shead{background:var(--verm);color:#fff;padding:48px 0 38px;text-align:center}
.shead h1{font-size:clamp(36px,5.6vw,66px);line-height:1.02;margin:14px 0 12px;font-weight:900}
.shead p{font-size:19px;max-width:46ch;margin:0 auto;color:#FFE9E3}
.eras{position:sticky;top:62px;z-index:10;background:var(--deep);padding:9px 0}
.eras .wrap{display:flex;gap:8px;overflow-x:auto;align-items:center}
.eras a{flex:none;color:#fff;font:600 13px Inter,sans-serif;padding:7px 13px;border-radius:999px;background:rgba(255,255,255,.1)}
.eras a.on{background:var(--gold);color:var(--deep)}
.yr{position:fixed;right:20px;bottom:20px;z-index:30;font:900 40px/1 Fraunces,serif;color:var(--gold);background:var(--deep);padding:12px 18px 10px;border-radius:18px;border:2px solid var(--gold);box-shadow:5px 5px 0 var(--ink)}.yr small{display:block;font:600 11px Inter,sans-serif;color:#C9D2EE;letter-spacing:.06em}
.board{background:var(--palm);padding:30px 0 70px}
.spine{position:relative}
.spine::before{content:"";position:absolute;left:50%;top:0;bottom:120px;width:6px;margin-left:-3px;background:repeating-linear-gradient(var(--verm) 0 14px,transparent 14px 22px);border-radius:3px}
.era{position:relative;text-align:center;margin:36px 0 24px}
.era span{display:inline-block;background:var(--lapis);color:#fff;font:700 14px Inter,sans-serif;letter-spacing:.04em;padding:9px 18px;border-radius:999px;box-shadow:0 0 0 6px var(--palm)}
.sc{position:relative;display:grid;grid-template-columns:minmax(0,1fr) 70px minmax(0,1fr);align-items:start;margin:0 0 30px}
.sc .knot{grid-column:2;grid-row:1;justify-self:center;margin-top:34px;width:28px;height:28px;border-radius:50%;background:var(--gold);border:5px solid var(--verm);box-shadow:0 0 0 6px var(--palm);z-index:1}
.sc.l .box{grid-column:1;grid-row:1}.sc.r .box{grid-column:3;grid-row:1}
.box{background:#fff;border:2px solid var(--ink);border-radius:22px;box-shadow:7px 7px 0 var(--ink);overflow:hidden;transition:transform .6s cubic-bezier(.2,.8,.2,1),opacity .6s}
.box svg{display:block;width:100%;height:200px;border-bottom:2px solid var(--ink)}
.box .t{padding:18px 22px 20px}
.box .y{font:900 46px/1 Fraunces,serif;color:var(--verm)}
.box h3{font-size:25px;line-height:1.15;margin:6px 0 10px}
.box p{margin:0 0 12px;font-size:16.5px}
.box .ow{font:14px/1.45 Inter,sans-serif;color:var(--muted);background:#F1EFF6;border-radius:10px;padding:8px 12px;margin-bottom:12px}
.box .ow b{color:#5C567A}
.chips{display:flex;flex-wrap:wrap;gap:6px;margin-top:6px}
.chip{font:600 12.5px/1.3 Inter,sans-serif;padding:7px 11px;border-radius:999px;background:var(--palm);color:var(--ink)}
.chip.c{background:#E3E9F8;color:var(--lapis)}.chip.e{background:#FCE2DC;color:#A82D17}
.chip:hover{text-decoration:none;filter:brightness(.94)}
.sc.inh .box{border-style:dashed;box-shadow:7px 7px 0 #9C8F7A}
.sc.flash .box{animation:flash 1.4s}
@keyframes flash{30%{box-shadow:0 0 0 8px var(--gold),7px 7px 0 var(--ink)}}
.js .reveal .box{opacity:0;transform:translateY(40px)}
.js .reveal.l .box{transform:translate(-40px,30px) rotate(-2deg)}.js .reveal.r .box{transform:translate(40px,30px) rotate(2deg)}
.js .reveal.in .box{opacity:1;transform:none}
.end{text-align:center;margin-top:30px;position:relative;background:var(--palm)}
.end .y{font:900 64px/1 Fraunces,serif;color:var(--lapis)}

.plain{padding-top:34px}
table{border-collapse:collapse;width:100%;font:13px Inter,sans-serif;background:#fff}
th,td{border:1px solid var(--rule);padding:7px 9px;text-align:left;vertical-align:top}
th{background:var(--gold)}
tr:nth-child(even) td{background:#FBF8F0}
.tablebox{overflow-x:auto;border:2px solid var(--ink);border-radius:14px;box-shadow:6px 6px 0 var(--ink)}
.erased{max-width:760px;margin:50px auto 0;text-align:center}
.erased h1{font-size:clamp(34px,5vw,52px);line-height:1.05}
.erased .card{text-align:left;margin-top:26px}
.talk p{margin:0 0 16px}
@media(max-width:820px){.hero .wrap{grid-template-columns:minmax(0,1fr)}.spine::before{left:18px}.sc{grid-template-columns:40px minmax(0,1fr)}.sc .knot{grid-column:1;margin-top:26px}.sc.l .box,.sc.r .box{grid-column:2}.era{text-align:left}.eras{top:0}header.top{position:static}}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}html{scroll-behavior:auto}.js .reveal .box{opacity:1;transform:none}}
</style>
<script>document.documentElement.classList.add('js')</script>
</head>
<body>
<header class="top"><div class="wrap bar">
  <a class="brand" href="{{.Root}}index.html"><svg width="38" height="38" viewBox="0 0 34 34" aria-hidden="true"><circle cx="17" cy="17" r="13" fill="none" stroke="#E9B949" stroke-width="3" stroke-dasharray="70 12" stroke-linecap="round"/><circle cx="17" cy="17" r="6" fill="#E0452B"/></svg><span><b>Unending</b><small>THE ENCYCLOPEDIA THAT KEPT TEACHING</small></span></a>
  <nav><a class="{{if eq .Kind "story"}}hot{{end}}" href="{{.Root}}story.html">Storyboard</a><a href="{{.Root}}wiki/nalanda-compact.html">Canon zero</a><button type="button" id="rand">Surprise me</button><a href="{{.Root}}ledger.html">The ledger</a></nav>
</div></header>
<div class="banner"><div class="wrap">A counterfactual encyclopedia. This world split from ours in 1199 CE, when the Nalanda Compact kept the mahaviharas of Magadha teaching.{{if .Article}}{{if .Article.RealTitle}} <a href="https://en.wikipedia.org/wiki/{{.Article.RealTitle}}" rel="noopener">See our world's article</a>{{end}}{{end}}</div></div>

{{if eq .Kind "main"}}{{with .Main}}
<section class="hero"><div class="wrap">
  <div>
    <span class="pill" style="background:var(--verm);color:#fff">Today in the fork · {{.Date}}</span>
    <h1>What if Nalanda <em>never stopped teaching?</em></h1>
    <p>In 1199, monks, merchants and farmers made a deal that saved the greatest library in Asia. This is the encyclopedia of the world that followed, and every changed sentence traces back to that one deal.</p>
    <a class="btn" href="story.html">Walk the timeline</a><a class="btn ghost" href="wiki/nalanda-compact.html">Read the Compact</a>
    <div class="counters"><div><b>827</b><span>years of unbroken teaching</span></div><div><b>{{.Facts}}</b><span>canon facts</span></div><div><b>{{.Articles}}</b><span>articles so far</span></div></div>
  </div>
  <div class="art">{{$.Hero}}</div>
</div></section>
{{if $.Story}}<section class="strip"><div class="wrap">
  <h2>Eight centuries in a scroll</h2><p class="k" style="font-size:14px;margin:0">Swipe through the ripples, or open the full storyboard.</p>
  <div class="reel">{{range $.Story.Scenes}}<a href="story.html#s{{.ID}}">{{.Art}}<div class="t"><div class="y">{{.Year}}</div><div class="h">{{.Headline}}</div></div></a>{{end}}</div>
</div></section>{{end}}
<div class="wrap"><div class="mgrid">
  <div>{{if .Featured}}<div class="card" style="margin-bottom:26px"><h2>Today's featured article</h2><div class="in">{{.FeatHTML}} <a href="wiki/{{.Featured.Slug}}.html">Read on</a></div></div>{{end}}
  <div class="card red"><h2>How this world was built</h2><div class="in" style="font:15px/1.6 Inter,sans-serif">Every changed sentence is highlighted. Click one and watch its chain of causes unroll back to 1199, each step with the person, ship or text that carried it. Nothing changes without a carrier, and nobody alive today is touched.</div></div></div>
  <div class="body">{{.Sections}}</div>
</div></div>
{{end}}{{end}}

{{if eq .Kind "article"}}{{with .Article}}
<section class="ahead"><div class="wrap">
  <nav class="tabs"><a class="on" href="{{.Slug}}.html">Article</a>{{if .HasTalk}}<a href="../talk/{{.Slug}}.html">Talk</a>{{end}}</nav>
  <h1>{{.Title}}</h1>
  <div class="meta"><span class="pill c-{{.Class}}">{{.Class}}</span>{{if ge .Ripple 0}}<span class="dots">{{range seq .Ripple}}<i></i>{{end}} {{.Ripple}} hop{{if ne .Ripple 1}}s{{end}} from 1199</span>{{end}}
  {{if .Markers}}<span class="dots">{{.ChangedSent}} of {{.TotalSent}} sentences rewritten</span><button id="diff" type="button" aria-pressed="true">Diff: on</button>{{else}}<span class="dots">No ripple reached this page. It reads as in our world.</span>{{end}}</div>
</div></section>
<div class="wrap"><div class="cols">
<article class="main"><div class="body">{{$.Body}}</div></article>
{{if .Markers}}<aside class="why" id="why"><h2>Why?</h2><div class="in" id="whyin"><p class="k">Click a highlighted sentence to trace it back to 1199.</p></div></aside>{{end}}
</div></div>
{{end}}{{end}}

{{if eq .Kind "erased"}}{{with .Erased}}
<div class="wrap"><div class="erased">
  <span class="pill c-erased">Erased by the fork</span>
  <h1>Unending has no article called <i>{{$.Article.Title}}</i>.</h1>
  <svg viewBox="0 0 320 200" style="width:280px;height:auto;border-radius:18px" aria-hidden="true">{{ghost}}</svg>
  <div class="body" style="text-align:left">{{$.Body}}</div>
  <div class="card"><h2>Why it never happened</h2><div class="in">
  {{range .Steps}}<div class="step"><div class="rail"><span class="dot"></span><span class="line"></span></div><div class="t"><div class="k">{{.Year}} · fact {{.ID}}</div>{{.Text}}{{if .Carrier}}<div class="car">Carried by {{.Carrier}}</div>{{end}}</div></div>{{end}}
  </div></div>
</div></div>
{{end}}{{end}}

{{if eq .Kind "talk"}}
<section class="ahead"><div class="wrap"><nav class="tabs"><a href="../wiki/{{.Article.Slug}}.html">Article</a><a class="on" href="{{.Article.Slug}}.html">Talk</a></nav><h1>{{.Title}}</h1><p style="margin:0;color:#DDE3F5">How this article was argued into existence. Writers propose, checkers challenge, the Showrunner rules.</p></div></section>
<div class="wrap plain"><div class="card"><div class="in talk body">{{.Talk}}</div></div></div>
{{end}}

{{if eq .Kind "story"}}{{with .Story}}
<section class="shead"><div class="wrap"><span class="pill" style="background:var(--gold);color:var(--deep)">The storyboard</span><h1>{{.Title}}</h1><p>Scroll from 1199 to today. Every scene is a canon fact, and every chip jumps to what caused it or what it caused next.</p></div></section>
<nav class="eras" aria-label="Eras"><div class="wrap">{{range .Eras}}<a href="#era-{{slug .}}">{{.}}</a>{{end}}</div></nav><div class="yr" aria-hidden="true"><small>YOU ARE IN</small><span id="yr">1199</span></div>
<section class="board"><div class="wrap spine">
{{range .Scenes}}
  {{if .NewEra}}<div class="era" id="era-{{slug .Era}}"><span>{{.Era}}</span></div>{{end}}
  <div class="sc {{.Side}} reveal{{if .Inherited}} inh{{end}}" id="s{{.ID}}" data-year="{{.Year}}">
    <span class="knot" aria-hidden="true"></span>
    <div class="box">{{.Art}}<div class="t">
      <div class="y">{{.Year}}</div>
      <h3>{{.Headline}}</h3>
      <p>{{.Body}}</p>
      {{if .Ours}}<div class="ow"><b>In our world:</b> {{.Ours}}</div>{{end}}
      <div class="chips">
        {{if .Carrier}}<span class="chip">Carried by {{.Carrier}}</span>{{end}}
        {{range .Causes}}<a class="chip c" href="#s{{.ID}}" title="{{.Note}}">Because · {{.Year}} · {{.Headline}}</a>{{end}}
        {{range .Effects}}<a class="chip e" href="#s{{.ID}}">Led to · {{.Year}} · {{.Headline}}</a>{{end}}
        {{if .Article}}<a class="chip" href="wiki/{{.Article}}.html">Read the article</a>{{end}}
      </div>
    </div></div>
  </div>
{{end}}
<div class="end"><div class="y">2026</div><p class="disp" style="font-size:24px;margin:6px 0 18px">and the lectures are still going.</p><a class="btn" href="index.html">Open the encyclopedia</a></div>
</div></section>
{{end}}{{end}}

{{if eq .Kind "ledger"}}{{with .Ledger}}
<section class="ahead"><div class="wrap"><h1>The ledger</h1><p style="margin:0;color:#DDE3F5">The single source of truth. Every fact passed the checks for laws 1, 2, 3 and 7 before it could appear on a page. Hops is the length of its chain back to 1199.</p></div></section>
<div class="wrap plain">
<div class="tablebox"><table><tr><th>id</th><th>year</th><th>subject</th><th>predicate</th><th>object</th><th>kind</th><th>status</th><th>carrier</th><th>causes</th><th>hops</th><th>author</th></tr>
{{range .Facts}}<tr><td>{{.ID}}</td><td>{{if .DateFrom}}{{.DateFrom}}{{end}}</td><td>{{.Subject}}</td><td>{{.Predicate}}</td><td>{{.Object}}</td><td>{{.Kind}}</td><td>{{.Status}}</td><td>{{.Carrier}}</td><td>{{.Causes}}</td><td>{{.Hops}}</td><td>{{.Author}}</td></tr>{{end}}
</table></div>
<h2 style="margin-top:34px">Disputes</h2>
<div class="tablebox"><table><tr><th>id</th><th>fact</th><th>reason</th><th>raised by</th><th>detail</th><th>ruling</th><th>status</th></tr>
{{range .Disputes}}<tr><td>{{.ID}}</td><td>{{if .FactA}}{{.FactA}}{{end}}</td><td>{{.Reason}}</td><td>{{.RaisedBy}}</td><td>{{.Detail}}</td><td>{{.Resolution}}</td><td>{{.Status}}</td></tr>{{end}}
</table></div></div>
{{end}}{{end}}

<footer><div class="wrap">Unending is a work of fiction about a world that diverged in 1199. It is not Wikipedia and is not affiliated with it.</div></footer>
<script>
{
  const slugs = {{.Slugs}};
  const root = "{{.Root}}";
  document.getElementById('rand').onclick = () => { location.href = root + 'wiki/' + slugs[Math.floor(Math.random()*slugs.length)] + '.html'; };
  const why = {{if .WhyJSON}}{{.WhyJSON}}{{else}}{}{{end}};
  const box = document.getElementById('whyin');
  const diff = document.getElementById('diff');
  if (diff) diff.onclick = () => { const off = document.body.classList.toggle('nodiff'); diff.textContent = off ? 'Diff: off' : 'Diff: on'; diff.setAttribute('aria-pressed', String(!off)); };
  const esc = s => String(s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  function show(el){
    const e = why[el.dataset.f]; if (!e || !box) return;
    document.querySelectorAll('.chg.sel').forEach(x => x.classList.remove('sel'));
    el.classList.add('sel'); document.body.classList.remove('nodiff'); if (diff) diff.textContent = 'Diff: on';
    let h = '<p class="claim">' + esc(el.textContent) + '</p><div class="k" style="margin-bottom:12px">fact ' + e.id + ' · ' + e.hops + ' hop' + (e.hops===1?'':'s') + ' from 1199</div>';
    (e.steps||[]).forEach((s, i) => {
      const d = 'style="animation-delay:' + (i*120) + 'ms"';
      if (s.id === 1) { h += '<div class="step zero" ' + d + '><div class="rail"><span class="dot"></span></div><div class="t"><div class="k">canon zero · 1199</div><b class="disp" style="font-size:17px">The Nalanda Compact is sealed</b>' + (s.note ? '<div class="car">because: ' + esc(s.note) + '</div>' : '') + '</div></div>'; return; }
      h += '<div class="step" ' + d + '><div class="rail"><span class="dot"></span><span class="line"></span></div><div class="t"><div class="k">' + esc(s.year) + ' · fact ' + s.id + '</div>' + esc(s.text) + (s.carrier ? '<div class="car">Carried by ' + esc(s.carrier) + '</div>' : '') + (s.note ? '<div class="k">because: ' + esc(s.note) + '</div>' : '') + '</div></div>';
    });
    if (e.ours) h += '<div class="cmp"><div class="k" style="letter-spacing:.05em;font-weight:700;color:var(--brick)">IN OUR WORLD</div><p style="margin:6px 0 0;font-size:15px;line-height:1.5">' + esc(e.ours) + '</p></div>';
    box.innerHTML = h;
  }
  document.querySelectorAll('.chg').forEach(el => {
    el.onclick = () => show(el);
    el.onkeydown = ev => { if (ev.key === 'Enter' || ev.key === ' ') { ev.preventDefault(); show(el); } };
  });
  const first = document.querySelector('.chg'); if (first) show(first);

  const scs = document.querySelectorAll('.sc');
  if (scs.length) {
    const yr = document.getElementById('yr');
    const eraLinks = document.querySelectorAll('.eras a');
    const reveal = new IntersectionObserver(es => es.forEach(en => { if (en.isIntersecting) en.target.classList.add('in'); }), {rootMargin: '0px 0px -10% 0px'});
    scs.forEach(s => reveal.observe(s));
    const track = new IntersectionObserver(es => es.forEach(en => {
      if (!en.isIntersecting) return;
      yr.textContent = en.target.dataset.year;
      let era = en.target.previousElementSibling;
      while (era && !era.classList.contains('era')) era = era.previousElementSibling;
      if (era) eraLinks.forEach(a => a.classList.toggle('on', a.getAttribute('href') === '#' + era.id));
    }), {rootMargin: '-45% 0px -50% 0px'});
    scs.forEach(s => track.observe(s));
    const flash = () => { const t = location.hash && document.querySelector(location.hash); if (t && t.classList.contains('sc')) { t.classList.add('in'); t.classList.remove('flash'); void t.offsetWidth; t.classList.add('flash'); } };
    addEventListener('hashchange', flash); flash();
  }
}
</script>
</body>
</html>`
