#!/usr/bin/env python3
"""Crawler de https://www.afip.gob.ar/ws/ -> Markdown + assets (PDF, imágenes, etc.)."""
import json
import os
import re
import sys
import time
from collections import deque
from datetime import date
from urllib.parse import urljoin, urlparse, urldefrag, quote, unquote

import requests
from bs4 import BeautifulSoup
from markdownify import markdownify

BASE = "https://www.afip.gob.ar"
PREFIX = "/ws/"
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "docs-afip-original")
SEEDS = ["/ws/", "/ws/programadores/", "/ws/documentacion/", "/ws/aplicativos/", "/ws/menu-ayuda/"]
ASSET_EXT = {
    ".pdf": "pdf", ".png": "img", ".jpg": "img", ".jpeg": "img", ".gif": "img", ".svg": "img", ".webp": "img",
    ".zip": "files", ".doc": "files", ".docx": "files", ".xls": "files", ".xlsx": "files",
    ".wsdl": "files", ".xsd": "files", ".txt": "files", ".rar": "files", ".7z": "files", ".csv": "files",
    ".odt": "files", ".ppt": "files", ".pptx": "files", ".xml": "files", ".json": "files",
}
UA = "Mozilla/5.0 (compatible; ws-docs-offline-copy/1.0)"
DELAY = 0.5

sess = requests.Session()
sess.headers["User-Agent"] = UA


def get(url):
    last = None
    for i in range(4):
        try:
            time.sleep(DELAY)
            r = sess.get(url, timeout=30)
            return r
        except requests.RequestException as e:
            last = e
            time.sleep(2 ** i)
    raise last


def norm(url):
    url, _ = urldefrag(url)
    p = urlparse(url)
    return p._replace(netloc=p.netloc.lower(), scheme="https").geturl()


def ext_of(url):
    return os.path.splitext(urlparse(url).path)[1].lower()


PAGE_EXT = {"", ".asp", ".aspx", ".html", ".htm"}


def is_asset(url):
    return ext_of(url) not in PAGE_EXT


def in_scope_page(url):
    p = urlparse(url)
    return p.netloc == "www.afip.gob.ar" and p.path.startswith(PREFIX) and not is_asset(url) \
        and "/frameworkAFIP/" not in p.path


def asset_local(url):
    p = urlparse(url)
    kind = ASSET_EXT.get(ext_of(url), "files")
    rel = p.path.lstrip("/")
    return os.path.join("assets", kind, rel.replace("/", "__") if not rel.startswith("ws/") else rel[3:].replace("/", "__"))


def page_local(url):
    p = urlparse(url)
    path = p.path[len(PREFIX):]  # relativo a /ws/
    if path == "" or path.endswith("/"):
        path += "index"
    base, _ = os.path.splitext(path)
    return base + ".md"


def fetch_page(url):
    """Devuelve (url_final, html) siguiendo meta-refresh."""
    for _ in range(5):
        r = get(url)
        r.encoding = r.apparent_encoding if r.encoding in (None, "ISO-8859-1") else r.encoding
        if r.status_code != 200:
            return url, None, r.status_code
        soup = BeautifulSoup(r.text, "html.parser")
        m = soup.find("meta", attrs={"http-equiv": re.compile("refresh", re.I)})
        if m and not soup.find("main"):
            t = re.search(r"url=(.+)", m.get("content", ""), re.I)
            if t:
                url = norm(urljoin(r.url, t.group(1).strip()))
                continue
        return norm(r.url), r.text, 200
    return url, None, 0


def relpath(from_file, to_file):
    return os.path.relpath(to_file, os.path.dirname(from_file)).replace(os.sep, "/")


def main():
    os.makedirs(OUT, exist_ok=True)
    manifest = {"pages": {}, "assets": {}}
    queue = deque(norm(BASE + s) for s in SEEDS)
    seen = set(queue)
    jumbos = {}
    page_html = {}   # url final -> (soup, local_md)
    assets_todo = {}  # url -> local

    # Fase 1: descubrir y bajar páginas
    while queue:
        url = queue.popleft()
        final, html, status = fetch_page(url)
        if html is None:
            manifest["pages"][url] = {"status": "failed", "http": status}
            print("FAIL", url, status)
            continue
        if final != url:
            seen.add(final)
        if final in page_html:
            continue
        soup = BeautifulSoup(html, "html.parser")
        main_el = soup.find("main") or soup.body or soup
        title = (soup.title.get_text(strip=True) if soup.title else final)
        jumbo = soup.select_one(".jumbotron")
        jt = " — ".join(x.get_text(" ", strip=True) for x in jumbo.find_all(["h1", "h2", "p"])) if jumbo else ""
        jumbos[final] = jt
        page_html[final] = (main_el, title, page_local(final))
        print("PAGE", final)
        for a in main_el.find_all("a", href=True):
            u = norm(urljoin(final, a["href"]))
            if not u.startswith("http"):
                continue
            if in_scope_page(u) and u not in seen:
                seen.add(u)
                queue.append(u)
        # el sub-nav está fuera de <main>: descubrir hermanos allí también
        for a in soup.find_all("a", href=True):
            u = norm(urljoin(final, a["href"]))
            if u.startswith("http") and in_scope_page(u) and u not in seen and u.endswith(".asp"):
                seen.add(u)
                queue.append(u)

    # Fase 2: recolectar assets y convertir
    for final, (main_el, title, local) in page_html.items():
        for tag, attr in (("a", "href"), ("img", "src")):
            for el in main_el.find_all(tag):
                v = el.get(attr)
                if not v:
                    continue
                u = norm(urljoin(final, v))
                if urlparse(u).netloc.lower() != "www.afip.gob.ar" or "/frameworkAFIP/" in u:
                    continue
                if is_asset(u):
                    assets_todo[u] = asset_local(u)

    for u, local in assets_todo.items():
        dest = os.path.join(OUT, local)
        if os.path.exists(dest) and os.path.getsize(dest) > 0:
            manifest["assets"][u] = {"file": local, "status": "cached", "bytes": os.path.getsize(dest)}
            continue
        r = get(u)
        if r.status_code == 200 and r.content:
            os.makedirs(os.path.dirname(dest), exist_ok=True)
            with open(dest, "wb") as f:
                f.write(r.content)
            manifest["assets"][u] = {"file": local, "status": "ok", "bytes": len(r.content)}
            print("ASSET", u)
        else:
            manifest["assets"][u] = {"file": local, "status": "failed", "http": r.status_code}
            print("FAIL ASSET", u, r.status_code)

    page_by_url = {u: l for u, (_, _, l) in page_html.items()}
    today = date.today().isoformat()
    for final, (main_el, title, local) in page_html.items():
        out_file = os.path.join(OUT, local)
        os.makedirs(os.path.dirname(out_file), exist_ok=True)
        for el in main_el(["script", "style", "noscript"]):
            el.decompose()
        for tag, attr in (("a", "href"), ("img", "src")):
            for el in main_el.find_all(tag):
                v = el.get(attr)
                if not v or v.startswith(("#", "mailto:", "tel:", "javascript:")):
                    continue
                u = norm(urljoin(final, v))
                frag = urldefrag(urljoin(final, v))[1]
                if u in page_by_url:
                    new = relpath(out_file, os.path.join(OUT, page_by_url[u])) + (f"#{frag}" if frag else "")
                elif u in assets_todo and manifest["assets"].get(u, {}).get("status") in ("ok", "cached"):
                    new = relpath(out_file, os.path.join(OUT, assets_todo[u]))
                else:
                    new = urljoin(final, v)
                if not new.startswith("http"):
                    new = quote(new, safe="/#._-~")
                else:
                    new = quote(new, safe=":/?&=#._-~%+")
                el[attr] = new
        for a in main_el.find_all("a"):
            for h in a.find_all(["h1", "h2", "h3", "h4", "h5", "h6"]):
                h.name = "strong"
        md = markdownify(str(main_el), heading_style="ATX", bullets="-")
        md = re.sub(r"\n{3,}", "\n\n", md).strip() + "\n"
        if jumbos.get(final):
            md = f"# {jumbos[final]}\n\n" + md
        front = f'---\nsource_url: {final}\ntitle: "{title}"\nfetched: {today}\n---\n\n'
        with open(out_file, "w", encoding="utf-8") as f:
            f.write(front + md)
        manifest["pages"][final] = {"file": local, "status": "ok", "bytes": len(md)}

    with open(os.path.join(OUT, "manifest.json"), "w", encoding="utf-8") as f:
        json.dump(manifest, f, indent=2, ensure_ascii=False)
    with open(os.path.join(OUT, "README.md"), "w", encoding="utf-8") as f:
        f.write(f"# Copia offline de {BASE}{PREFIX}\n\nGenerada {today}.\n\n## Páginas\n\n")
        for u, l in sorted(page_by_url.items(), key=lambda x: x[1]):
            f.write(f"- [{page_html[u][1]}]({l}) — <{u}>\n")
        f.write("\n## Assets\n\n")
        for u, v in sorted(manifest["assets"].items()):
            f.write(f"- [{v['file']}]({v['file']}) — <{u}> ({v['status']})\n")
    failed = [u for sec in manifest.values() for u, v in sec.items() if v["status"] == "failed"]
    print(f"\n{len(page_html)} páginas, {len(assets_todo)} assets, {len(failed)} fallas")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
