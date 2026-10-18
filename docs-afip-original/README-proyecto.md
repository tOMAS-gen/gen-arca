# Documentación original de ARCA/AFIP — Web Services SOAP

Copia offline de https://www.afip.gob.ar/ws/ tomada el 2026-10-17.

- Esta carpeta — documentación: páginas del sitio en `.md`, PDFs originales (`assets/`, no versionados) y PDFs convertidos a `.md` (`pdf-md/`).
- `normativa/` — resoluciones generales bajadas de InfoLEG en `.md`, con un análisis de qué afecta a la librería al principio y el texto íntegro después (ej. `RG-5003-2021.md`, factura A a monotributistas).
- `scripts/scrape_ws.py` → descarga sitio y assets · `scripts/pdf_to_md.py` → PDFs a MD · `scripts/link_pdf_md.py` → enlaza PDF↔MD · `scripts/render_md.py` → render para verificación visual.

Referencia: tag `afip-ws-2026-10-17`.
