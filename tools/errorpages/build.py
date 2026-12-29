#!/usr/bin/env python3
"""Builds site/errors/ (one page per error unbotch fixed or explained in the break test),
site/errors/index.html and site/sitemap.xml. Run from the repo root: python3 tools/errorpages/build.py .

With --check SCORE.md [SCORE.md...] it builds nothing. It reads the break test's score tables
(UNBOTCH_BREAK_OUT) and fails if the pages no longer match them: a problem now fixed or explained
that has no page, or a page that claims more or less than its score."""
import html, os, re, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from errors import E

repo = sys.argv[1]
BASE = "https://pritam-ago.github.io/unbotch/"
FIXED = {n for n, e in E.items() if e["does"].startswith("Fixes it")}
# Which break-test cases cause the failure for real; the rest replay its error text.
REAL = {int(m.group(1)) for m in re.finditer(r"\{n: (\d+), real: true", open(os.path.join(repo, "break_test.go"), encoding="utf-8").read())}


def check(paths):
    scores, kinds = {}, {}
    for p in paths:
        if not os.path.exists(p):
            print(f"::warning::no score file at {p}, so its problems weren't checked")
            continue
        for line in open(p, encoding="utf-8"):
            m = re.match(r"\|\s*(\d+)\s*\|\s*(\w+)\s*\|\s*([A-Z' ]+?)\s*\|", line)
            if m:
                scores[int(m.group(1))] = m.group(3)
                kinds[int(m.group(1))] = m.group(2)
    if not scores:
        print("::warning::no scores found, nothing checked")
        return 0
    bad = []
    for n, s in sorted(scores.items()):
        if s in ("FIXED", "EXPLAINED") and n not in E:
            bad.append(f"problem {n} is now {s} but has no error page: add its cause, fix and what unbotch does to tools/errorpages/errors.py, then run python3 tools/errorpages/build.py .")
    for n in sorted(E):
        s = scores.get(n)
        page = "FIXED" if n in FIXED else "EXPLAINED"
        if s is None or s in ("NOT RUN", "NOT REPRODUCED"):
            print(f"::warning::problem {n} has a page but was {s or 'not scored'} in this run")
        elif s in ("WRONG", "DOESN'T KNOW"):
            bad.append(f"problem {n} has a page that says unbotch {page.lower()} it, but it scored {s}: fix the rule, or take the page out of tools/errorpages/errors.py")
        elif s != page:
            bad.append(f"problem {n}'s page says {page} but it scored {s}: update its 'does' text in tools/errorpages/errors.py")
        if n in kinds and (kinds[n] == "real") != (n in REAL):
            bad.append(f"problem {n} ran as {kinds[n]} but its page says {'real' if n in REAL else 'replayed'}: rebuild the pages")
    for b in bad:
        print(f"::error::{b}")
    print(f"checked {len(scores)} scores against {len(E)} pages: {len(bad)} out of step")
    return 1 if bad else 0


if "--check" in sys.argv:
    sys.exit(check(sys.argv[sys.argv.index("--check") + 1:]))

# Fuller titles where docs/problems.md keeps only a fragment of the message.
TITLE = {
    19: "'X' is not recognized as an internal or external command",
    59: "The table 'main.X' does not exist in the current database",
    72: "pull access denied for <image>, repository does not exist or may require 'docker login'",
    78: "connect ECONNREFUSED ::1:<port>",
    79: "dial tcp: lookup <host>: no such host",
    90: "Cannot find module '@repo/<package>'",
}

rows, sec = {}, None
for line in open(os.path.join(repo, "docs/problems.md"), encoding="utf-8"):
    if line.startswith("## "):
        sec = line[3:].strip()
    m = re.match(r"\|\s*(\d+)\s*\|", line)
    if m:
        cols = [c.strip() for c in line.strip().strip("|").split("|")]
        rows[int(cols[0])] = dict(section=sec, problem=cols[1], text=cols[2].strip("`"))

def esc(s):
    return html.escape(s, quote=True)

def inline(s):
    out, parts = [], s.split("`")
    for i, p in enumerate(parts):
        out.append(f"<code>{esc(p)}</code>" if i % 2 else esc(p))
    return "".join(out)

HEAD = """<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{title}</title>
<meta name="description" content="{desc}">
<link rel="canonical" href="{url}">
<link rel="icon" href="{up}favicon.svg" type="image/svg+xml">
<link rel="apple-touch-icon" href="{up}apple-touch-icon.png">
<meta name="color-scheme" content="light dark">
<meta name="theme-color" content="#e7e4df" media="(prefers-color-scheme: light)">
<meta name="theme-color" content="#171513" media="(prefers-color-scheme: dark)">
<meta property="og:type" content="article">
<meta property="og:title" content="{title}">
<meta property="og:description" content="{desc}">
<meta property="og:url" content="{url}">
<meta property="og:image" content="{base}og-2026-12-29.png">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:image" content="{base}og-2026-12-29.png">
<link rel="preload" href="{up}fonts/schibsted-grotesk-latin-800-normal.woff2" as="font" type="font/woff2" crossorigin>
<link rel="stylesheet" href="{up}style.css?v=5">
</head>
<body>
<header class="w top">
  <a class="logo" href="{up}">unbotch</a>
  <nav aria-label="Links"><a href="{up}errors/">Errors</a><a href="https://github.com/pritam-ago/unbotch/blob/main/docs/reference.md">Docs</a><a href="https://github.com/pritam-ago/unbotch">GitHub</a></nav>
</header>
<main>
"""

FOOT = """</main>
<footer class="foot">
  <div class="w">
    <span>MIT licence · v0.7.0</span>
    <a href="{up}#install">Install unbotch</a>
    <a href="https://github.com/pritam-ago/unbotch/issues">Report a missed error</a>
    <a href="https://github.com/pritam-ago/unbotch/blob/main/docs/problems.md">How it was scored</a>
    <a href="https://github.com/pritam-ago/unbotch">GitHub</a>
  </div>
</footer>
</body>
</html>
"""

def title_of(n):
    return TITLE.get(n, rows[n]["text"])

out_dir = os.path.join(repo, "site/errors")
os.makedirs(out_dir, exist_ok=True)
by_sec = {}
for n in sorted(E):
    by_sec.setdefault(rows[n]["section"], []).append(n)

for n in sorted(E):
    e, r = E[n], rows[n]
    t = title_of(n)
    url = f"{BASE}errors/{e['slug']}/"
    first = e["cause"].split(". ")[0].rstrip(".") + "."
    desc = f"{first} How to fix it by hand, and what unbotch does about it."
    fixed = n in FIXED
    verdict = "unbotch fixes this" if fixed else "unbotch explains this"
    steps = "\n".join(f"    <li>{inline(s)}</li>" for s in e["fix"])
    if n in REAL:
        tested = "This was tested by causing the failure for real in a small project and running it through unbotch."
    else:
        tested = "This was tested by replaying this error's real text, not by causing the failure itself, so it shows that unbotch recognises the error."
    related = [m for m in by_sec[r["section"]] if m != n][:6]
    rel = "\n".join(f'    <li><a href="../{E[m]["slug"]}/"><code>{esc(title_of(m))}</code></a></li>' for m in related)
    body = f"""<article class="err w">
  <p class="kicker"><a href="../">Errors</a> · {esc(r['section'])}</p>
  <h1><code>{esc(t)}</code></h1>
  <p class="lede">{esc(r['problem'])}.</p>
</article>

<section class="band" aria-label="The error">
  <div class="w">
    <p class="cap"><span>what you see</span></p>
<pre tabindex="0"><span class="e">{esc(t)}</span></pre>
  </div>
</section>

<section class="err w">
  <h2>Why it happens</h2>
  <p>{inline(e['cause'])}</p>

  <h2>Fix it by hand</h2>
  <ol class="steps">
{steps}
  </ol>

  <h2>{verdict}</h2>
  <p>{inline(re.sub(r'^(Fixes|Explains) it\. ', '', e['does']))}</p>
  <p class="note">Run your project through it, for example <code>unbotch npm start</code> or <code>unbotch go run .</code>. {"It asks before it changes anything. " if fixed else "For this one it tells you the cause, and the fix is yours to make. "}{tested} <a href="https://github.com/pritam-ago/unbotch/blob/main/docs/problems.md">The scoring</a> lists the misses too. No LLM, and nothing leaves your machine.</p>
  <p class="go"><a href="../../#install">Install unbotch</a></p>
</section>
"""
    if rel:
        body += f"""
<section class="err w rel">
  <h2>Related errors</h2>
  <ul>
{rel}
  </ul>
</section>
"""
    d = os.path.join(out_dir, e["slug"])
    os.makedirs(d, exist_ok=True)
    with open(os.path.join(d, "index.html"), "w", encoding="utf-8") as f:
        f.write(HEAD.format(title=esc(f"{t}: cause and fix"), desc=esc(desc), url=url, up="../../", base=BASE))
        f.write(body)
        f.write(FOOT.format(up="../../"))

# Index of all error pages
lists = []
for s, ns in by_sec.items():
    items = "\n".join(f'    <li><a href="{E[n]["slug"]}/"><code>{esc(title_of(n))}</code></a><span>{"fixes" if n in FIXED else "explains"}{"" if n in REAL else ", text replayed"}</span></li>' for n in ns)
    lists.append(f'  <h2>{esc(s)}</h2>\n  <ul class="list">\n{items}\n  </ul>')
idx = f"""<article class="err w">
  <h1>Errors unbotch knows.</h1>
  <p class="lede">{len(E)} setup errors from Node, Go, Docker and databases. Each page has the cause, the fix by hand, and what unbotch does. Only errors it fixed or explained when tested are listed. Some were tested for real; for the rest, marked "text replayed", the test only replayed the error text.</p>
</article>
<section class="err w">
{chr(10).join(lists)}
</section>
"""
with open(os.path.join(out_dir, "index.html"), "w", encoding="utf-8") as f:
    f.write(HEAD.format(title="Errors unbotch knows: causes and fixes", desc=esc(f"{len(E)} common setup errors from Node, Go, Docker and databases, with the cause, the fix by hand, and what unbotch does."), url=BASE + "errors/", up="../", base=BASE))
    f.write(idx)
    f.write(FOOT.format(up="../"))

# The home page's chart of the errors it knows, by kind: kept in step with the pages above.
counts = sorted(by_sec.items(), key=lambda kv: -len(kv[1]))
top = max(len(ns) for _, ns in counts)
chart_rows = []
for sec_name, ns in counts:
    real = sum(1 for n in ns if n in REAL)
    fixes = sum(1 for n in ns if n in FIXED)
    note = f"fixes {fixes}, explains {len(ns) - fixes}" if fixes else f"explains {len(ns)}"
    chart_rows.append(f'      <tr><th scope="row">{esc(sec_name)}<small>{note}</small></th><td><div class="bar two" title="{real} caused for real, {len(ns) - real} replayed"><i style="width:{100 * real / top:.1f}%"></i><u style="width:{100 * (len(ns) - real) / top:.1f}%"></u></div></td><td class="v"><b>{len(ns)}</b></td></tr>')
real_all = sum(1 for n in E if n in REAL)
chart = f"""<!-- errors-chart:start -->
    <figcaption><b>The errors it knows, by kind</b><span><i class="key k1"></i>caused for real in the test <i class="key k2"></i>its real error text replayed</span></figcaption>
    <table class="chart kinds">
{chr(10).join(chart_rows)}
    </table>
    <p class="fine">From the break test: {real_all} caused for real and {len(E) - real_all} replayed. It fixes {len(FIXED)} and explains {len(E) - len(FIXED)}, each with the cause and the fix by hand. <a href="errors/">All {len(E)} errors</a></p>
<!-- errors-chart:end -->"""
home = os.path.join(repo, "site/index.html")
page = open(home, encoding="utf-8").read()
a, b = page.index("<!-- errors-chart:start -->"), page.index("<!-- errors-chart:end -->") + len("<!-- errors-chart:end -->")
with open(home, "w", encoding="utf-8") as f:
    f.write(page[:a] + chart + page[b:])

urls = [BASE, BASE + "errors/"] + [f"{BASE}errors/{E[n]['slug']}/" for n in sorted(E)]
with open(os.path.join(repo, "site/sitemap.xml"), "w", encoding="utf-8") as f:
    f.write('<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n')
    for u in urls:
        f.write(f"  <url><loc>{u}</loc></url>\n")
    f.write("</urlset>\n")
print(len(E), "pages,", len(FIXED), "fixed")
