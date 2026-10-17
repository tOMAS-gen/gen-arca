#!/usr/bin/env python3
"""En los .md del sitio, agrega junto a cada link a un PDF un link a su versión .md (idempotente)."""
import glob, os, re
from urllib.parse import quote, unquote
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "docs-afip-original")
pat = re.compile(r'(\[[^\]]*\]\(([^)\s]*assets/pdf/([^)\s]+?\.pdf))(?:\s+"[^"]*")?\))(?! · \[MD\])', re.I)
n = 0
for f in glob.glob(os.path.join(OUT, "*/**/*.md"), recursive=True) + glob.glob(os.path.join(OUT, "*.md")):
    rel = os.path.relpath(f, OUT)
    if rel.startswith(("pdf-md", "_verify")) or rel == "README.md":
        continue
    txt = open(f, encoding="utf-8").read()
    def sub(m):
        global n
        base = unquote(m.group(3))[:-4].replace(" ", "_")
        target = os.path.join(OUT, "pdf-md", base, base + ".md")
        if not os.path.exists(target):
            return m.group(0)
        n += 1
        return m.group(0) + f" · [MD]({quote(os.path.relpath(target, os.path.dirname(f)))})"
    new = pat.sub(sub, txt)
    if new != txt:
        open(f, "w", encoding="utf-8").write(new)
print("links MD agregados:", n)
