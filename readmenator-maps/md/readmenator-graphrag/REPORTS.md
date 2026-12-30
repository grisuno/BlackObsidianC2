# GraphRAG Community Reports

Entities: 187 | Relationships: 293 | Communities: 1 | Themes: 0 | Text units: 123

Query with `readmenator . ask "<question>"` (local: BM25 + Personalized PageRank; global: map-reduce over these reports) or the MCP tool `readmenator.graphrag`.

## Project overview (`root`, root, rating 7.0)

8 files in 1 communities. Highest-impact communities: unassigned files (7.0). God nodes: app.py, handlers.go, beacon_sessions.go, crypto.go, web/js/dashboard.js.

- [unassigned files] rating 7.0: `app.py` ranks 1 by PageRank, 0 importers, 72 symbols: Autor: Gris Iscomeback Correo electrónico: grisiscomeback[at]gmail[dot]com Fecha de creación: xx/xx/xxxx Licencia: GPL v3  Descripción:
- Key entities: file:app.py, file:handlers.go
- Children: c0
- Root rating = highest community rating.

## unassigned files (`c0`, community, rating 7.0)

8 files under root (go 5, js 1, py 1, sh 1), mostly utility. Core file app.py (PageRank 0.1250, imported by 0 files): Autor: Gris Iscomeback Correo electrónico: grisiscomeback[at]gmail[dot]com Fecha de creación: xx/xx/xxxx Licencia: GPL v3  Descripción: Key abstractions: StatusBar, ModernTreeview, ModernConsole, ImplantCard, LogHandler, setup_modern_theme.

- `app.py` ranks 1 by PageRank, 0 importers, 72 symbols: Autor: Gris Iscomeback Correo electrónico: grisiscomeback[at]gmail[dot]com Fecha de creación: xx/xx/xxxx Licencia: GPL v3  Descripción:
- `beacon_sessions.go` ranks 2 by PageRank, 0 importers, 14 symbols.
- `crypto.go` ranks 3 by PageRank, 0 importers, 13 symbols.
- Hotspot `app.py`: 72 symbols, 17 connections (score 0.86).
- Hotspot `web/js/dashboard.js`: 4 symbols, 22 connections (score 0.62).
- Taint: 1 paths reach this group via requests.
- Dataflow: 1 INFERRED issues (first: UNCHECKED_ALLOC in load_os_image).
- Key entities: file:app.py, file:handlers.go, file:crypto.go, file:beacon_sessions.go, sym:beacon_sessions.go::get@88, sym:app.py::show_notification@683, file:web/js/dashboard.js, file:main.go
- Rating 7.0/10 = 7 x PageRank share 1.00 + 3 x risk 0.00. Internal imports: 0.
