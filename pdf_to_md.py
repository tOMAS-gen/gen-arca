#!/usr/bin/env python3
"""Convierte docs-afip-original/assets/pdf/*.pdf a Markdown (con bloques de código e imágenes extraídas).

Salida: docs-afip-original/pdf-md/<nombre>/<nombre>.md + images/. Los PDFs originales se mantienen.
Uso: pdf_to_md.py [filtro_nombre ...]
"""
import json
import os
import re
import sys
from urllib.parse import quote

import pymupdf
import pymupdf4llm

ROOT = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(ROOT, "docs-afip-original")
SRC = os.path.join(OUT, "assets", "pdf")
DST = os.path.join(OUT, "pdf-md")


def convert(name):
    base = name[:-4].replace(" ", "_")
    folder = os.path.join(DST, base)
    md_path = os.path.join(folder, base + ".md")
    os.makedirs(os.path.join(folder, "images"), exist_ok=True)
    pdf_path = os.path.join(SRC, name)
    with pymupdf.open(pdf_path) as doc:
        pages = len(doc)
        text = pymupdf4llm.to_markdown(
            doc, write_images=True, image_path=os.path.join(folder, "images"),
            image_format="png", dpi=150, force_text=True, show_progress=False,
        )
    # rutas de imágenes relativas a la carpeta del md
    text = re.sub(r"\(([^()\n]*?)images/", "(images/", text)
    imgs = sorted(os.listdir(os.path.join(folder, "images")))
    if not imgs:
        os.rmdir(os.path.join(folder, "images"))
    rel_pdf = os.path.relpath(pdf_path, folder)
    header = (
        f"---\nsource_pdf: {name}\npages: {pages}\n---\n\n"
        f"> **Fuente original:** [{name}]({quote(rel_pdf)}) — si algo se ve mal en esta "
        f"transcripción (tablas, código, diagramas), consultar el PDF.\n\n"
    )
    with open(md_path, "w", encoding="utf-8") as f:
        f.write(header + text)
    return {"md": os.path.relpath(md_path, OUT), "pages": pages, "images": len(imgs),
            "code_blocks": text.count("```") // 2, "chars": len(text), "status": "ok"}


def main():
    filtros = sys.argv[1:]
    names = sorted(n for n in os.listdir(SRC) if n.lower().endswith(".pdf")
                   and (not filtros or any(f in n for f in filtros)))
    manifest_path = os.path.join(DST, "manifest.json")
    os.makedirs(DST, exist_ok=True)
    manifest = json.load(open(manifest_path)) if os.path.exists(manifest_path) else {}
    for i, n in enumerate(names, 1):
        try:
            manifest[n] = convert(n)
            print(f"[{i}/{len(names)}] {n}: {manifest[n]['pages']}p {manifest[n]['images']} img {manifest[n]['code_blocks']} code", flush=True)
        except Exception as e:  # PDF dañado/cifrado: registrar y seguir
            manifest[n] = {"status": "failed", "error": str(e)}
            print(f"[{i}/{len(names)}] FAIL {n}: {e}", flush=True)
        json.dump(manifest, open(manifest_path, "w"), indent=2, ensure_ascii=False)
    fails = [n for n, v in manifest.items() if v["status"] == "failed"]
    print(f"\n{len(names)} procesados, {len(fails)} fallas")
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main())
