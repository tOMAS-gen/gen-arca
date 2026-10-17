#!/usr/bin/env python3
"""Renderiza docs-afip-original/**/*.md a HTML (docs-afip-original/_verify/html) para chequeo visual."""
import glob, os, re
from markdown_it import MarkdownIt
md = MarkdownIt("commonmark").enable("table")
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "docs-afip-original")
DST = os.path.join(OUT, "_verify", "html")
CSS = "body{font:16px/1.5 system-ui;max-width:900px;margin:2em auto;padding:0 1em}img{max-width:100%}table{border-collapse:collapse}td,th{border:1px solid #ccc;padding:4px 8px}code,pre{background:#f4f4f4}"
for f in glob.glob(os.path.join(OUT, "**/*.md"), recursive=True):
    rel = os.path.relpath(f, OUT)
    if rel.startswith("_verify"): continue
    txt = re.sub(r"^---\n.*?\n---\n", "", open(f, encoding="utf-8").read(), flags=re.S)
    html = md.render(txt)
    html = re.sub(r'(href|src)="([^"]+?)\.md(#[^"]*)?"', r'\1="\2.html\3"', html)
    out = os.path.join(DST, rel[:-3] + ".html")
    os.makedirs(os.path.dirname(out), exist_ok=True)
    depth = rel.count("/")
    # rutas relativas a assets: _verify/html/<rel> -> ../../ + depth
    html = html.replace('"../assets/', '"' + "../" * (2 + depth) + "assets/").replace('"assets/', '"' + "../" * (2 + depth) + "assets/") if depth else html.replace('"assets/', '"../../assets/')
    open(out, "w", encoding="utf-8").write(f"<meta charset=utf-8><style>{CSS}</style>{html}")
print("ok")
