# Turns the repo's own docs (docs/*.md and two README sections) into pages on the site, so the
# site links to its own copy and the copy never drifts: build.py rebuilds them, and CI fails if
# site/ wasn't rebuilt after a doc changed. It reads the plain Markdown these docs use: headings,
# paragraphs, lists (nested by two spaces), tables, indented code, `code`, **bold**, *em*, links.
import html, os, re

REPO_URL = "https://github.com/pritam-ago/unbotch"

# Each doc: where it comes from, where it goes on the site, its title and a one-line description.
DOCS = [
    dict(src="docs/problems.md", out="problems", title="The 100 problems",
         desc="The 100 common setup and run problems unbotch is scored on, with each one's error text, where it was seen, and what unbotch can do."),
    dict(src="docs/scores/scan-scores.md", out="projects", title="The 30 projects",
         desc="How well unbotch plan reads public projects it had never seen, project by project, and how each plan was judged."),
    dict(src="docs/scores/starters.md", out="starters", title="Starters",
         desc="unbotch on projects just made with a starter command (Vite, Next.js, Angular, Flask, Spring Boot and more), run the way a beginner would, before and after."),
    dict(src="docs/reference.md", out="docs", title="Reference",
         desc="Everything unbotch does, in detail: every command, option and what it looks at."),
    dict(src="docs/how-it-works.md", out="how-it-works", title="How unbotch works",
         desc="A walk through unbotch's code in the order it runs, for someone new to Go."),
    dict(src="docs/adding-a-language.md", out="adding-a-language", title="Adding a language",
         desc="The pieces a new language needs in unbotch: rules, the planner, tests and a try-it project."),
    dict(src="README.md", section="### Steps for each system", out="install", title="Steps for each system",
         desc="Install unbotch from a downloaded binary on Windows, macOS or Linux, step by step."),
    dict(src="README.md", section="## What it can't do", out="limits", title="What it can't do yet",
         desc="What unbotch doesn't do: what it never changes, what it can't run yet, and where it gets things wrong."),
]

# A link to one of these files points at its page on the site; any other file in the repo
# points at GitHub.
PAGE_OF = {d["src"]: d["out"] for d in DOCS if "section" not in d}


def esc(s):
    return html.escape(s, quote=True)


def slug(text):
    # GitHub's anchors: lowercase, punctuation dropped, spaces to hyphens.
    t = re.sub(r"<[^>]+>", "", text).lower()
    t = re.sub(r"[^\w\- ]", "", t)
    return t.strip().replace(" ", "-")


def resolve(href, src):
    if re.match(r"^[a-z]+:", href) or href.startswith("#"):
        return href
    path, _, frag = href.partition("#")
    full = os.path.normpath(os.path.join(os.path.dirname(src), path)).replace("\\", "/")
    if full in PAGE_OF:
        return f"../{PAGE_OF[full]}/" + (f"#{frag}" if frag else "")
    if full == "README.md":
        return REPO_URL + (f"#{frag}" if frag else "")
    return f"{REPO_URL}/blob/main/{full}" + (f"#{frag}" if frag else "")


def inline(s, src):
    out, parts = [], s.split("`")
    for i, p in enumerate(parts):
        if i % 2:
            out.append(f"<code>{esc(p)}</code>")
            continue
        p = esc(p)
        p = re.sub(r"\[([^\]]+)\]\(([^)\s]+)\)", lambda m: f'<a href="{esc(resolve(html.unescape(m.group(2)), src))}">{m.group(1)}</a>', p)
        p = re.sub(r"\*\*(.+?)\*\*", r"<strong>\1</strong>", p)
        p = re.sub(r"(?<![\w*])\*(?!\s)(.+?)(?<!\s)\*(?![\w*])", r"<em>\1</em>", p)
        out.append(p)
    return "".join(out)


def md(text, src, rows_ids=False):
    lines = text.split("\n")
    out, i, toc = [], 0, []
    para = []

    def flush():
        if para:
            out.append("<p>" + inline(" ".join(x.strip() for x in para), src) + "</p>")
            para.clear()

    while i < len(lines):
        ln = lines[i]
        m = re.match(r"^(#{1,4}) (.+)$", ln)
        if m:
            flush()
            lvl = len(m.group(1))
            txt = inline(m.group(2), src)
            sid = slug(m.group(2))
            if lvl == 2:
                toc.append((sid, txt))
            out.append(f'<h{lvl} id="{sid}">{txt}</h{lvl}>')
            i += 1
            continue
        if ln.startswith("|"):
            flush()
            tbl = []
            while i < len(lines) and lines[i].startswith("|"):
                tbl.append([c.strip() for c in lines[i].strip().strip("|").split("|")])
                i += 1
            head, body = tbl[0], [r for r in tbl[1:] if not all(re.match(r"^:?-+:?$", c) for c in r)]
            h = "".join(f"<th>{inline(c, src)}</th>" for c in head)
            rws = []
            for r in body:
                rid = f' id="p{r[0]}"' if rows_ids and r and r[0].isdigit() else ""
                rws.append(f"<tr{rid}>" + "".join(f"<td>{inline(c, src)}</td>" for c in r) + "</tr>")
            out.append(f'<div class="tbl"><table><thead><tr>{h}</tr></thead><tbody>{"".join(rws)}</tbody></table></div>')
            continue
        if re.match(r"^ {4}\S", ln) or (ln.startswith("    ") and ln.strip()):
            flush()
            code = []
            while i < len(lines) and (lines[i].startswith("    ") or (not lines[i].strip() and i + 1 < len(lines) and lines[i + 1].startswith("    "))):
                code.append(lines[i][4:])
                i += 1
            out.append('<pre class="code" tabindex="0"><code>' + esc("\n".join(code)) + "</code></pre>")
            continue
        if re.match(r"^(\s*)([-*]|\d+\.) ", ln):
            flush()
            items = []  # (indent, ordered, text)
            while i < len(lines):
                lm = re.match(r"^(\s*)([-*]|\d+\.) (.*)$", lines[i])
                if lm:
                    items.append([len(lm.group(1)), lm.group(2).rstrip('.') if lm.group(2)[0].isdigit() else None, lm.group(3)])
                elif lines[i].strip() and lines[i].startswith(" ") and items:
                    items[-1][2] += " " + lines[i].strip()
                else:
                    break
                i += 1
            out.append(render_list(items, src))
            continue
        if not ln.strip():
            flush()
            i += 1
            continue
        para.append(ln)
        i += 1
    flush()
    return "\n".join(out), toc


def render_list(items, src):
    html_out, stack = [], []  # stack of (indent, tag)
    flat = len({ind for ind, _, _ in items}) == 1
    short = flat and len(items) >= 4 and all(len(re.sub(r"[`*\[\]]|\(.*?\)", "", t)) <= 48 for _, _, t in items)
    cls = ' class="cols"' if short else ""
    for ind, ordered, text in items:
        tag = "ol" if ordered else "ul"
        start = f' start="{ordered}"' if ordered and ordered != "1" else ""
        while stack and ind < stack[-1][0]:
            html_out.append(f"</li></{stack.pop()[1]}>")
        if not stack or ind > stack[-1][0]:
            html_out.append(f"<{tag}{start}{cls if not stack else ''}>")
            stack.append((ind, tag))
        else:
            html_out.append("</li>")
        html_out.append("<li>" + inline(text, src))
    while stack:
        html_out.append(f"</li></{stack.pop()[1]}>")
    return "".join(html_out)


def section(text, heading):
    # The lines under a README heading, up to the next heading of the same or a higher level.
    lvl = len(heading.split(" ")[0])
    lines = text.split("\n")
    start = lines.index(heading) + 1
    end = len(lines)
    for j in range(start, len(lines)):
        m = re.match(r"^(#{1,6}) ", lines[j])
        if m and len(m.group(1)) <= lvl:
            end = j
            break
    return "\n".join(lines[start:end]).strip()


def build(repo, head, foot, base):
    urls = []
    for d in DOCS:
        text = open(os.path.join(repo, d["src"]), encoding="utf-8").read()
        if "section" in d:
            text = section(text, d["section"])
        else:
            text = re.sub(r"^# .+\n+", "", text, count=1)  # the page gives its own title
        body, toc = md(text, d["src"], rows_ids=d["out"] == "problems")
        src_url = f"{REPO_URL}/blob/main/{d['src']}"
        if "section" in d:
            src_url = REPO_URL + "#" + slug(d["section"].lstrip("# "))
        nav = ""
        if len(toc) >= 3:
            nav = '  <nav class="toc" aria-label="On this page"><span class="lab">on this page</span>' + "".join(f'<a href="#{s}">{t}</a>' for s, t in toc) + "</nav>\n"
        side = ""
        if not nav:
            others = "".join(f'<a href="../{o["out"]}/">{esc(o["title"])}</a>' for o in DOCS if o["out"] != d["out"])
            side = f'  <aside class="doc-side" aria-label="More docs"><span class="lab">more docs</span>{others}<a href="../errors/">The errors it knows</a></aside>\n'
        page = f"""<article class="doc w{' has-toc' if nav else ' has-side'}">
  <header class="doc-h">
    <p class="kicker"><a href="../">unbotch</a> · from <a href="{src_url}">{esc(d['src'])}</a></p>
    <h1>{esc(d['title'])}</h1>
  </header>
{nav}  <div class="doc-b">
{body}
  </div>
{side}</article>
"""
        out = os.path.join(repo, "site", d["out"])
        os.makedirs(out, exist_ok=True)
        with open(os.path.join(out, "index.html"), "w", encoding="utf-8") as f:
            f.write(head.format(title=f"{d['title']} · unbotch", desc=esc(d["desc"]), url=f"{base}{d['out']}/", up="../", base=base))
            f.write(page)
            f.write(foot.format(up="../"))
        urls.append(f"{base}{d['out']}/")
    return urls
