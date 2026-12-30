# Polyglot Codebase Knowledge Graph

> Generated offline by **readmenator**. 8 files, 122 symbols, 58 imports. Supports C, C++, Python, Go, Rust, JS/TS, Java, C#, Shell, PHP, Dart, GDScript, Nim, ASM, Ruby, Swift, Kotlin, Scala, Lua, Elixir.
> No LLMs. No tokens. Pure static analysis. See more [here](https://github.com/grisuno/ReadMenator)

**Start here:** Statistics Dashboard for scope, God Nodes for blast radius, Architecture Reference for per-file API. Agents: prefer `readmenator-agent/INDEX.md` + `SYMBOLS.md`.

**Wiki:** prefer `readmenator-wiki/index.md` for progressive disclosure: one synthesis page per community, `connections.json` with EXTRACTED vs INFERRED confidence, `queries.md` log, `REPORT.md` audit.

**Confidence:** EXTRACTED = parsed from source, INFERRED = heuristic bridge, AMBIGUOUS = reported, never hidden. See `readmenator-wiki/REPORT.md`.

**Total Files Parsed:** 8 | **Total Symbols Extracted:** 122 | **Total Imports:** 58

<!-- ranking_model: v1.0 | weights: {ppr:0.45,auth:0.2,test:0.15,doc:0.1,fresh:0.1} | alpha:0.85 | commit:446e99e | date:2026-07-18 -->


## Table of Contents

1. [Statistics Dashboard](#statistics-dashboard)
2. [Architectural Layers](#architectural-layers)
3. [Architecture Overview](#architecture-overview)
4. [Execution Flows](#execution-flows)
5. [Ranked Context](#ranked-context)
6. [God Nodes](#god-nodes)
7. [Suggested Questions](#suggested-questions)
8. [Force-Graph Explorer](#force-graph-explorer)
9. [Corpus Analytics](#corpus-analytics)
10. [Taint Propagation Map](#taint-propagation-map)
11. [Hotspot Analysis](#hotspot-analysis)
12. [Change Impact Analysis](#change-impact-analysis)
13. [Suggested Linting Rules](#suggested-linting-rules)
14. [Dataflow Analysis](#dataflow-analysis)
15. [Concept Graph](#concept-graph)
16. [Orphans](#orphans)
17. [Query Recipes](#query-recipes)
18. [Structural Knowledge Map](#structural-knowledge-map)
19. [UML Class Diagram](#uml-class-diagram)
20. [Code Property Graph](#code-property-graph)
21. [Architecture Reference](#architecture-reference)
    - [GO (5 files)](#go-5-files)
    - [JS (1 files)](#js-1-files)
    - [PY (1 files)](#py-1-files)
    - [SH (1 files)](#sh-1-files)

---

## Statistics Dashboard

| Metric | Value |
|--------|-------|
| Total Files | 8 |
| Total Symbols | 122 |
| Total Imports | 58 |
| Call Edges | 843 |
| Inheritance Edges | 5 |
| Languages | 4 |
| Avg Symbols/File | 15.2 |
| Avg Imports/File | 7.2 |

### Top Files by Import Count (Fan-Out)

| File | Imports | Symbols | Language |
|------|---------|---------|----------|
| `app.py` | 17 | 72 | py |
| `handlers.go` | 14 | 17 | go |
| `crypto.go` | 12 | 13 | go |
| `main.go` | 7 | 1 | go |
| `beacon_sessions.go` | 6 | 14 | go |
| `schemas.go` | 2 | 1 | go |

---

## Architectural Layers

Auto-detected from path patterns, naming conventions, and imported frameworks.

| Layer | Files |
|-------|-------|
| utility | 7 |
| presentation | 1 |

### utility

- `app.py` (py, 72 symbols)
- `beacon_sessions.go` (go, 14 symbols)
- `crypto.go` (go, 13 symbols)
- `install.sh` (sh, 0 symbols)
- `main.go` (go, 1 symbols)
- `schemas.go` (go, 1 symbols)
- `dashboard.js` (js, 4 symbols)

### presentation

- `handlers.go` (go, 17 symbols)

---

## Architecture Overview

2 components stacked in 1 dependency tiers (weighted Eades-Lin-Smyth ordering: arrows point from dependent to dependency, top to bottom). Labels are import counts, thick arrows the top quartile; 0 transitively implied edges are omitted. Dashed red arrows are upward dependencies: the smallest set of imports that closes every cycle and breaks the layering. Cyan components hold entry points. Interactive version: `readmenator-apidocs/index.html#/flows`.

```mermaid
flowchart TB
    classDef default fill:#111827,stroke:#38bdf8,color:#e5e7eb;
    classDef entry fill:#0e7490,stroke:#22d3ee,color:#ecfeff,stroke-width:2px;
    subgraph lane_0["Tier 1"]
        direction LR
        n_d_web["web<br/>1 files, 4 symbols<br/>Core / utility"]:::default
        n_d__root_["(root)<br/>7 files, 118 symbols<br/>Core / utility"]:::entry
    end
```

---

## Execution Flows

Entry points are scored from `__main__` guards, `main` functions, entry-style names and files, and call-graph sources. Each flow walks resolved calls in call-site order (depth <= 4, <= 40 steps); numbers give the call order, dashed arrows revisit an already expanded callee, red arrows are recursion. Interactive version with zoom and per-node docs: `readmenator-apidocs/index.html#/flows`.

### `main.main`

`main.go:13`, score 13: `main` in a compiled-language file; entry-style name `main`; defined in entry file `main.go`.

Call tree:

```mermaid
flowchart LR
    classDef entry fill:#0e7490,stroke:#22d3ee,color:#ecfeff,stroke-width:2px;
    classDef external fill:#1a1530,stroke:#a78bfa,color:#ede9fe;
    n_main_go__main["main.main<br/>main.go:13"]:::entry
    n_schemas_go__InitializeCollections["schemas.InitializeCollections<br/>InitializeCollections crea las colecciones ne...<br/>schemas.go:10"]:::external
    n_handlers_go__RegisterC2Routes["handlers.RegisterC2Routes<br/>handlers.go:46"]:::external
    n_handlers_go__HandleLogin["handlers.HandleLogin<br/>handlers.go:270"]:::external
    n_handlers_go__HandleGetConnectedClients["handlers.HandleGetConnectedClients<br/>handlers.go:298"]:::external
    n_handlers_go__HandleIssueCommandLegacy["handlers.HandleIssueCommandLegacy<br/>handlers.go:318"]:::external
    n_handlers_go__enqueueCommand["handlers.enqueueCommand<br/>handlers.go:341"]:::external
    n_handlers_go__HandleBeaconHandshake["handlers.HandleBeaconHandshake<br/>handlers.go:87"]:::external
    n_beacon_sessions_go__EncodeHandshakeResponse["beacon_sessions.EncodeHandshakeResponse<br/>beacon_sessions.go:146"]:::external
    n_handlers_go__HandleLazyBeaconPoll["handlers.HandleLazyBeaconPoll<br/>handlers.go:111"]:::external
    n_handlers_go__touchClient["handlers.touchClient<br/>handlers.go:173"]:::external
    n_handlers_go__pendingCommand["handlers.pendingCommand<br/>handlers.go:197"]:::external
    n_handlers_go__HandleLazyBeaconReport["handlers.HandleLazyBeaconReport<br/>handlers.go:139"]:::external
    n_handlers_go__recordResult["handlers.recordResult<br/>handlers.go:214"]:::external
    n_handlers_go__truncate["handlers.truncate<br/>handlers.go:455"]:::external
    n_handlers_go__writeLogCSV["handlers.writeLogCSV<br/>handlers.go:360"]:::external
    n_handlers_go__HandleIssueCommand["handlers.HandleIssueCommand<br/>handlers.go:327"]:::external
    n_handlers_go__HandleListClients["handlers.HandleListClients<br/>handlers.go:403"]:::external
    n_handlers_go__HandleGetResults["handlers.HandleGetResults<br/>handlers.go:425"]:::external
    n_main_go__main -->|"1"| n_schemas_go__InitializeCollections
    n_main_go__main -->|"2"| n_handlers_go__RegisterC2Routes
    n_handlers_go__RegisterC2Routes -->|"1"| n_handlers_go__HandleLogin
    n_handlers_go__RegisterC2Routes -->|"2"| n_handlers_go__HandleGetConnectedClients
    n_handlers_go__RegisterC2Routes -->|"3"| n_handlers_go__HandleIssueCommandLegacy
    n_handlers_go__HandleIssueCommandLegacy -->|"1"| n_handlers_go__enqueueCommand
    n_handlers_go__RegisterC2Routes -->|"4"| n_handlers_go__HandleBeaconHandshake
    n_handlers_go__HandleBeaconHandshake -->|"1"| n_beacon_sessions_go__EncodeHandshakeResponse
    n_handlers_go__RegisterC2Routes -->|"5"| n_handlers_go__HandleLazyBeaconPoll
    n_handlers_go__HandleLazyBeaconPoll -->|"1"| n_handlers_go__touchClient
    n_handlers_go__HandleLazyBeaconPoll -->|"2"| n_handlers_go__pendingCommand
    n_handlers_go__RegisterC2Routes -->|"6"| n_handlers_go__HandleLazyBeaconReport
    n_handlers_go__HandleLazyBeaconReport -->|"1"| n_handlers_go__recordResult
    n_handlers_go__recordResult -->|"1"| n_handlers_go__truncate
    n_handlers_go__recordResult -->|"2"| n_handlers_go__writeLogCSV
    n_handlers_go__RegisterC2Routes -->|"7"| n_handlers_go__HandleIssueCommand
    n_handlers_go__HandleIssueCommand -.-> n_handlers_go__enqueueCommand
    n_handlers_go__RegisterC2Routes -->|"8"| n_handlers_go__HandleListClients
    n_handlers_go__RegisterC2Routes -->|"9"| n_handlers_go__HandleGetResults
```

Cross-file sequence:

```mermaid
sequenceDiagram
    autonumber
    participant p_main_go as main.go
    participant p_schemas_go as schemas.go
    participant p_handlers_go as handlers.go
    participant p_beacon_sessions_go as beacon_sessions.go
    p_main_go->>p_schemas_go: InitializeCollections()
    p_main_go->>p_handlers_go: RegisterC2Routes()
    p_handlers_go->>p_beacon_sessions_go: EncodeHandshakeResponse()
```

### `app.main`

`app.py:1811`, score 9: entry-style name `main`; defined in entry file `app.py`; called from the `__main__` guard.

Control flow:

```mermaid
flowchart TB
    classDef default fill:#111827,stroke:#38bdf8,color:#e5e7eb;
    classDef entry fill:#0e7490,stroke:#22d3ee,color:#ecfeff,stroke-width:2px;
    n_s1(["start app.main"]):::entry
    n_s2[/"try"/]:::default
    n_s3(["return"]):::entry
    n_s4["create_modern_ui()"]:::default
    n_s5(["end"]):::entry
    n_s1 --> n_s2
    n_s2 -->|"except ImportError"| n_s3
    n_s2 --> n_s4
    n_s4 --> n_s5
```

Call tree:

```mermaid
flowchart LR
    classDef default fill:#111827,stroke:#38bdf8,color:#e5e7eb;
    classDef entry fill:#0e7490,stroke:#22d3ee,color:#ecfeff,stroke-width:2px;
    n_app_py__main["app.main<br/>Función principal<br/>app.py:1811"]:::entry
    n_app_py__create_modern_ui["app.create_modern_ui<br/>app.py:1265"]:::default
    n_app_py__setup_modern_theme["app.setup_modern_theme<br/>app.py:73"]:::default
    n_app_py__StatusBar["app.StatusBar<br/>app.py:172"]:::default
    n_app_py__ModernConsole["app.ModernConsole<br/>app.py:256"]:::default
    n_app_py__ModernTreeview["app.ModernTreeview<br/>app.py:199"]:::default
    n_app_py__set_title["app.ModernTreeview.set_title<br/>app.py:253"]:::default
    n_app_py__create_tools_grid["app.create_tools_grid<br/>Crear grid de herramientas<br/>app.py:1427"]:::default
    n_app_py__create_tool_card["app.create_tool_card<br/>Crear card de herramienta<br/>app.py:1479"]:::default
    n_app_py__create_modern_menu["app.create_modern_menu<br/>Crear menú moderno<br/>app.py:1503"]:::default
    n_app_py__setup_keyboard_shortcuts["app.setup_keyboard_shortcuts<br/>Configurar atajos de teclado<br/>app.py:1541"]:::default
    n_app_py__login["app.login<br/>app.py:662"]:::default
    n_app_py__show_notification["app.show_notification<br/>Mostrar notificación en el sistema<br/>app.py:683"]:::default
    n_app_py__refresh_clients["app.refresh_clients<br/>app.py:699"]:::default
    n_app_py__start_polling["app.start_polling<br/>app.py:1181"]:::default
    n_app_py__upload_file["app.upload_file<br/>app.py:1244"]:::default
    n_app_py__export_logs["app.export_logs<br/>Exportar logs a archivo<br/>app.py:1551"]:::default
    n_app_py__on_closing["app.on_closing<br/>Manejar cierre de aplicación<br/>app.py:1804"]:::default
    n_app_py__stop_polling["app.stop_polling<br/>app.py:1190"]:::default
    n_app_py__ImplantCard["app.ImplantCard<br/>app.py:391"]:::default
    n_app_py__main -->|"1"| n_app_py__create_modern_ui
    n_app_py__create_modern_ui -->|"1"| n_app_py__setup_modern_theme
    n_app_py__create_modern_ui -->|"2"| n_app_py__StatusBar
    n_app_py__create_modern_ui -->|"3"| n_app_py__ModernConsole
    n_app_py__create_modern_ui -->|"4"| n_app_py__ModernTreeview
    n_app_py__create_modern_ui -->|"5"| n_app_py__set_title
    n_app_py__create_modern_ui -->|"6"| n_app_py__create_tools_grid
    n_app_py__create_tools_grid -->|"1"| n_app_py__create_tool_card
    n_app_py__create_modern_ui -->|"7"| n_app_py__create_modern_menu
    n_app_py__create_modern_ui -->|"8"| n_app_py__setup_keyboard_shortcuts
    n_app_py__setup_keyboard_shortcuts -->|"1"| n_app_py__login
    n_app_py__login -->|"1"| n_app_py__show_notification
    n_app_py__login -->|"2"| n_app_py__refresh_clients
    n_app_py__login -->|"3"| n_app_py__start_polling
    n_app_py__setup_keyboard_shortcuts -->|"2"| n_app_py__upload_file
    n_app_py__upload_file -->|"1"| n_app_py__show_notification
    n_app_py__setup_keyboard_shortcuts -->|"3"| n_app_py__export_logs
    n_app_py__export_logs -->|"1"| n_app_py__show_notification
    n_app_py__setup_keyboard_shortcuts -->|"4"| n_app_py__on_closing
    n_app_py__on_closing -->|"1"| n_app_py__stop_polling
    n_app_py__setup_keyboard_shortcuts -->|"5"| n_app_py__refresh_clients
    n_app_py__refresh_clients -->|"1"| n_app_py__ImplantCard
    n_app_py__refresh_clients -->|"2"| n_app_py__show_notification
    n_app_py__create_modern_ui -->|"9"| n_app_py__show_notification
```

---

## Ranked Context

Files ranked by composite score for the current query context. The ranking combines Personalized PageRank (query relevance), global authority, test coverage, documentation coverage, and code freshness. Model: v1.0.

| Rank | File | Composite | PPR | Authority | Test | Doc |
|------|------|-----------|-----|-----------|------|-----|
| 1 | `schemas.go` | 0.1000 | 0.0000 | 0.0000 | 0.00 | 1.00 |
| 2 | `app.py` | 0.0375 | 0.0000 | 0.0000 | 0.00 | 0.38 |
| 3 | `beacon_sessions.go` | 0.0000 | 0.0000 | 0.0000 | 0.00 | 0.00 |
| 4 | `crypto.go` | 0.0000 | 0.0000 | 0.0000 | 0.00 | 0.00 |
| 5 | `handlers.go` | 0.0000 | 0.0000 | 0.0000 | 0.00 | 0.00 |
| 6 | `install.sh` | 0.0000 | 0.0000 | 0.0000 | 0.00 | 0.00 |
| 7 | `main.go` | 0.0000 | 0.0000 | 0.0000 | 0.00 | 0.00 |
| 8 | `dashboard.js` | 0.0000 | 0.0000 | 0.0000 | 0.00 | 0.00 |

---

## God Nodes

Most architecturally central files ranked by combined import/export degree and symbol richness.

| File | Score | Connections | PageRank |
|------|-------|-------------|----------|
| `app.py` | 7.2 | | 0.0000 |
| `handlers.go` | 1.7 | | 0.0000 |
| `beacon_sessions.go` | 1.4 | | 0.0000 |
| `crypto.go` | 1.3 | | 0.0000 |
| `dashboard.js` | 0.4 | | 0.0000 |
| `main.go` | 0.1 | | 0.0000 |
| `schemas.go` | 0.1 | | 0.0000 |
| `install.sh` | 0.0 | | 0.0000 |

---

## Suggested Questions

Auto-generated exploration prompts based on graph structure:

- What does app.py depend on, and what depends on it? (0 connections)
- What does handlers.go depend on, and what depends on it? (0 connections)
- What does beacon_sessions.go depend on, and what depends on it? (0 connections)
- What is StatusBar in app.py and how is it used?
- What is beaconSession in beacon_sessions.go and how is it used?

---

## Force-Graph Explorer

Heterogeneous explorer payload (files, communities, layers, externals) rendered with force-graph physics, stable family colors, log2 node sizing, and convex-hull community overlays. Open `readmenator-maps/graph-force.html` (linked from the maps gallery) or run `explorer`.

- Nodes: 48 (external: 38, file: 8, layer: 2)
- Edges: 66

---

## Corpus Analytics

Attribution funnel and distributions for the explorer dashboard.

- Files: 8 | With symbols: 7 | Attributed: 0 | God nodes: 8 | Symbols: 122

- Layer `utility`: 7 files
- Layer `presentation`: 1 files

- Language `go`: 5 files
- Language `js`: 1 files
- Language `py`: 1 files
- Language `sh`: 1 files

---

## Taint Propagation Map

Taint analysis traces how dangerous imports propagate through the codebase via transitive dependencies. Source files import dangerous modules directly; sink files receive the danger indirectly.

**Taint Sources:** 1 | **Taint Sinks:** 1 | **Propagation Paths:** 1

- `app.py` imports `requests` (0 hop to `app.py`) [medium]
  Path: app.py

---

## Hotspot Analysis

Files ranked by combined complexity (symbol count) and centrality (connection count). High-scoring files are architecturally critical and may need refactoring attention.

| File | Complexity | Centrality | Combined | Symbols | Connections |
|------|-----------|------------|----------|---------|-------------|
| `schemas.go` | 0.014 | 0.091 | 0.060 | 1 | 2 |
| `app.py` | 1.000 | 0.773 | 0.864 | 72 | 17 |
| `beacon_sessions.go` | 0.194 | 0.273 | 0.241 | 14 | 6 |
| `crypto.go` | 0.181 | 0.545 | 0.400 | 13 | 12 |
| `handlers.go` | 0.236 | 0.636 | 0.476 | 17 | 14 |
| `install.sh` | 0.000 | 0.000 | 0.000 | 0 | 0 |
| `main.go` | 0.014 | 0.318 | 0.197 | 1 | 7 |
| `dashboard.js` | 0.056 | 1.000 | 0.622 | 4 | 22 |

---

## Dataflow Analysis

Procedural intra-function dataflow findings (zero tokens, regex-based heuristics, all INFERRED). Each lead is grounded at file:line for manual review.

**1 findings** (UNCHECKED_ALLOC: 1).

| File | Function | Line | Kind | Variable | Description |
|------|----------|------|------|----------|-------------|
| `app.py` | `load_os_image` | 590 | `UNCHECKED_ALLOC` | `img` | Result of allocator stored in `img` is never checked against NULL. |

---

## Concept Graph

Semantic second-brain layer: nouns are concept nodes, verbs are edges. Each noun maps atomically to a file set (EXTRACTED); each verb aggregates structural imports, calls, and inherits into consumes, invokes, extends, depends_on, or bridges (INFERRED).

**19 concepts, 0 relations.**

| Concept | Files | Mentions |
|---------|-------|----------|
| `beacon` | 4 | 23 |
| `open` | 4 | 6 |
| `client` | 3 | 7 |
| `handshake` | 3 | 3 |
| `load` | 2 | 12 |
| `create` | 2 | 10 |
| `log` | 2 | 8 |
| `command` | 2 | 6 |
| `crea` | 2 | 5 |
| `session` | 2 | 5 |
| `clients` | 2 | 4 |
| `get` | 2 | 4 |
| `frame` | 2 | 3 |
| `keys` | 2 | 3 |
| `new` | 2 | 3 |
| `implants` | 2 | 2 |
| `list` | 2 | 2 |
| `login` | 2 | 2 |
| `seal` | 2 | 2 |

### Dialectic Prompts

- Thesis: `beacon` centralizes 4 files; Antithesis: `client` pulls 3 files with 3 shared (Jaccard 0.75); Synthesis: should they merge, split by layer, or keep `bridges` explicit?
- Thesis: `beacon` centralizes 4 files; Antithesis: `clients` pulls 2 files with 2 shared (Jaccard 0.50); Synthesis: should they merge, split by layer, or keep `bridges` explicit?
- Thesis: `beacon` centralizes 4 files; Antithesis: `command` pulls 2 files with 2 shared (Jaccard 0.50); Synthesis: should they merge, split by layer, or keep `bridges` explicit?
- Thesis: `beacon` centralizes 4 files; Antithesis: `create` pulls 2 files with 2 shared (Jaccard 0.50); Synthesis: should they merge, split by layer, or keep `bridges` explicit?
- Thesis: `beacon` centralizes 4 files; Antithesis: `frame` pulls 2 files with 2 shared (Jaccard 0.50); Synthesis: should they merge, split by layer, or keep `bridges` explicit?
- Thesis: `beacon` centralizes 4 files; Antithesis: `get` pulls 2 files with 2 shared (Jaccard 0.50); Synthesis: should they merge, split by layer, or keep `bridges` explicit?
- Thesis: `beacon` centralizes 4 files; Antithesis: `handshake` pulls 3 files with 3 shared (Jaccard 0.75); Synthesis: should they merge, split by layer, or keep `bridges` explicit?
- Thesis: `beacon` centralizes 4 files; Antithesis: `keys` pulls 2 files with 2 shared (Jaccard 0.50); Synthesis: should they merge, split by layer, or keep `bridges` explicit?
- Thesis: `beacon` centralizes 4 files; Antithesis: `log` pulls 2 files with 2 shared (Jaccard 0.50); Synthesis: should they merge, split by layer, or keep `bridges` explicit?
- Thesis: `beacon` centralizes 4 files; Antithesis: `login` pulls 2 files with 2 shared (Jaccard 0.50); Synthesis: should they merge, split by layer, or keep `bridges` explicit?

---

## Change Impact Analysis

Files sorted by how many other files would be affected if they changed. High-impact files should be changed with caution.

| File | Direct Dependents | Transitive Dependents | Total Impact |
|------|------------------|----------------------|--------------|
| `app.py` | 0 | 0 | 0 |
| `beacon_sessions.go` | 0 | 0 | 0 |
| `crypto.go` | 0 | 0 | 0 |
| `handlers.go` | 0 | 0 | 0 |
| `install.sh` | 0 | 0 | 0 |
| `main.go` | 0 | 0 | 0 |
| `schemas.go` | 0 | 0 | 0 |
| `dashboard.js` | 0 | 0 | 0 |

---

## Suggested Linting Rules

Automatically suggested linting and security rules based on patterns detected in the codebase. These can be exported as Semgrep rules using the `--export-rules` flag.

| Rule ID | Severity | Description | Language | Matches |
|---------|----------|-------------|----------|---------|
| `RM001` | info | Large number of functions in py: 67 total | py | 67 |
| `RM002` | info | Large number of functions in go: 39 total | go | 39 |
| `RM003` | info | Large number of functions in js: 4 total | js | 4 |
| `RM004` | info | Print statement found (consider logging instead) | python | 12 |

---

## Orphans

Files with no documentation or low connectivity. These are candidates for documentation investment or cleanup.

- `beacon_sessions.go` (14 symbols, no doc)
- `crypto.go` (13 symbols, no doc)
- `handlers.go` (17 symbols, no doc)
- `install.sh` (0 symbols, no doc)
- `main.go` (1 symbols, no doc)
- `dashboard.js` (4 symbols, no doc)

---

## Query Recipes

Example queries you can run against this knowledge base using the ranking engine:

```
# Find files most relevant to a concept
readmenator query "Where is the import resolver implemented?"

# Rank files by relevance to a topic
readmenator query "How does documentation generation work?"

# Explain why a file ranks highly
readmenator query "explain readmenator/_documentation.py"

# Trace dependency paths with ranked context
readmenator query "path from CLI to exporter"
```

The ranking model uses the following signals:

- **Personalized PageRank** (45% weight): query-specific relevance via seed propagation
- **Global Authority** (20% weight): structural importance via standard PageRank
- **Test Coverage** (15% weight): fraction of symbols referenced in test files
- **Doc Coverage** (10% weight): presence of docstrings and file-level docs
- **Freshness** (10% weight): recent modification activity

Results include score decomposition and justification paths for each ranked item.

---

## Structural Knowledge Map

> **Note:** The visual graph below has been intelligently pruned to the top 300 most relevant nodes to prevent rendering crashes. Full details of all files are documented in the Architecture Reference.

```mermaid
graph LR
    classDef mod fill:#1e1e1e,stroke:#ff6666,stroke-width:2px,color:#fff;
    classDef cls fill:#2d2d2d,stroke:#4ec9b0,stroke-width:2px,color:#fff;
    classDef fn fill:#333,stroke:#dcdcaa,stroke-width:1px,color:#dcdcaa;
    classDef ext fill:#111,stroke:#666,stroke-dasharray:5 5,color:#aaa;
    web_js_dashboard_js["dashboard.js (js)"]
    class web_js_dashboard_js mod;
    web_js_dashboard_js_loadDashboard["loadDashboard"]
    class web_js_dashboard_js_loadDashboard fn;
    web_js_dashboard_js --> web_js_dashboard_js_loadDashboard
    web_js_dashboard_js_loadImplantsList["loadImplantsList"]
    class web_js_dashboard_js_loadImplantsList fn;
    web_js_dashboard_js --> web_js_dashboard_js_loadImplantsList
    web_js_dashboard_js_openTerminal["openTerminal"]
    class web_js_dashboard_js_openTerminal fn;
    web_js_dashboard_js --> web_js_dashboard_js_openTerminal
    web_js_dashboard_js_logout["logout"]
    class web_js_dashboard_js_logout fn;
    web_js_dashboard_js --> web_js_dashboard_js_logout
    app_py["app.py (py)"]
    class app_py mod;
    app_py_setup_modern_theme["setup_modern_theme"]
    class app_py_setup_modern_theme fn;
    app_py --> app_py_setup_modern_theme
    app_py_StatusBar["StatusBar"]
    class app_py_StatusBar cls;
    app_py --> app_py_StatusBar
    app_py_ModernTreeview["ModernTreeview"]
    class app_py_ModernTreeview cls;
    app_py --> app_py_ModernTreeview
    app_py_ModernConsole["ModernConsole"]
    class app_py_ModernConsole cls;
    app_py --> app_py_ModernConsole
    app_py_ImplantCard["ImplantCard"]
    class app_py_ImplantCard cls;
    app_py --> app_py_ImplantCard
    handlers_go["handlers.go (go)"]
    class handlers_go mod;
    crypto_go["crypto.go (go)"]
    class crypto_go mod;
    main_go["main.go (go)"]
    class main_go mod;
    beacon_sessions_go["beacon_sessions.go (go)"]
    class beacon_sessions_go mod;
    schemas_go["schemas.go (go)"]
    class schemas_go mod;
    install_sh["install.sh (sh)"]
    class install_sh mod;
    web_js_dashboard_js ~~~ schemas_go
    app_py ~~~ install_sh
    ext_tkinter["tkinter"]
    class ext_tkinter ext;
    app_py -.->|imports| ext_tkinter
    app_py -.->|imports| ext_tkinter
    ext_requests["requests"]
    class ext_requests ext;
    app_py -.->|imports| ext_requests
    ext_os["os"]
    class ext_os ext;
    app_py -.->|imports| ext_os
    ext_csv["csv"]
    class ext_csv ext;
    app_py -.->|imports| ext_csv
    ext_time["time"]
    class ext_time ext;
    app_py -.->|imports| ext_time
    ext_threading["threading"]
    class ext_threading ext;
    app_py -.->|imports| ext_threading
    ext_json["json"]
    class ext_json ext;
    app_py -.->|imports| ext_json
    ext_queue["queue"]
    class ext_queue ext;
    app_py -.->|imports| ext_queue
    ext_re["re"]
    class ext_re ext;
    app_py -.->|imports| ext_re
    ext_datetime["datetime"]
    class ext_datetime ext;
    app_py -.->|imports| ext_datetime
    ext_PIL["PIL"]
    class ext_PIL ext;
    app_py -.->|imports| ext_PIL
    ext_watchdog_observers["watchdog.observers"]
    class ext_watchdog_observers ext;
    app_py -.->|imports| ext_watchdog_observers
    ext_watchdog_events["watchdog.events"]
    class ext_watchdog_events ext;
    app_py -.->|imports| ext_watchdog_events
    app_py -.->|imports| ext_PIL
    app_py -.->|imports| ext_watchdog_observers
    app_py -.->|imports| ext_watchdog_events
    ext_crypto_rand["rand"]
    class ext_crypto_rand ext;
    beacon_sessions_go -.->|imports| ext_crypto_rand
    ext_encoding_base64["base64"]
    class ext_encoding_base64 ext;
    beacon_sessions_go -.->|imports| ext_encoding_base64
    ext_encoding_binary["binary"]
    class ext_encoding_binary ext;
    beacon_sessions_go -.->|imports| ext_encoding_binary
    ext_errors["errors"]
    class ext_errors ext;
    beacon_sessions_go -.->|imports| ext_errors
    ext_sync["sync"]
    class ext_sync ext;
    beacon_sessions_go -.->|imports| ext_sync
    beacon_sessions_go -.->|imports| ext_time
    ext_crypto_aes["aes"]
    class ext_crypto_aes ext;
    crypto_go -.->|imports| ext_crypto_aes
    ext_crypto_cipher["cipher"]
    class ext_crypto_cipher ext;
    crypto_go -.->|imports| ext_crypto_cipher
    ext_crypto_ecdh["ecdh"]
    class ext_crypto_ecdh ext;
    crypto_go -.->|imports| ext_crypto_ecdh
    ext_crypto_hkdf["hkdf"]
    class ext_crypto_hkdf ext;
    crypto_go -.->|imports| ext_crypto_hkdf
    ext_crypto_mlkem["mlkem"]
    class ext_crypto_mlkem ext;
    crypto_go -.->|imports| ext_crypto_mlkem
    crypto_go -.->|imports| ext_crypto_rand
    ext_crypto_sha256["sha256"]
    class ext_crypto_sha256 ext;
    crypto_go -.->|imports| ext_crypto_sha256
    crypto_go -.->|imports| ext_encoding_base64
    crypto_go -.->|imports| ext_encoding_binary
```

---

## UML Class Diagram

Auto-generated Mermaid class diagrams from parsed class-level symbols, split into groups of at most 6 classes so each diagram stays readable. Per-module class diagrams with exact members live in `readmenator-apidocs/modules/`.

#### `app.py`

```mermaid
classDiagram
  direction LR
  class app_py_StatusBar {
    <<class>>
    +setup_modern_theme()
    +login()
    +show_notification(message, type)
    +refresh_clients()
    +select_client(client_id)
    +create_beacon_tab(client_id)
    +load_implant_config(client_id)
    +create_intel_tab(parent, client_id)
    +create_section_header(parent, title)
    +load_intel_data(client_id)
  }
  class app_py_ModernTreeview {
    <<class>>
    +setup_modern_theme()
    +login()
    +show_notification(message, type)
    +refresh_clients()
    +select_client(client_id)
    +create_beacon_tab(client_id)
    +load_implant_config(client_id)
    +create_intel_tab(parent, client_id)
    +create_section_header(parent, title)
    +load_intel_data(client_id)
  }
  class app_py_ModernConsole {
    <<class>>
    +setup_modern_theme()
    +login()
    +show_notification(message, type)
    +refresh_clients()
    +select_client(client_id)
    +create_beacon_tab(client_id)
    +load_implant_config(client_id)
    +create_intel_tab(parent, client_id)
    +create_section_header(parent, title)
    +load_intel_data(client_id)
  }
  class app_py_ImplantCard {
    <<class>>
    +setup_modern_theme()
    +login()
    +show_notification(message, type)
    +refresh_clients()
    +select_client(client_id)
    +create_beacon_tab(client_id)
    +load_implant_config(client_id)
    +create_intel_tab(parent, client_id)
    +create_section_header(parent, title)
    +load_intel_data(client_id)
  }
  class app_py_LogHandler {
    <<class>>
    +setup_modern_theme()
    +login()
    +show_notification(message, type)
    +refresh_clients()
    +select_client(client_id)
    +create_beacon_tab(client_id)
    +load_implant_config(client_id)
    +create_intel_tab(parent, client_id)
    +create_section_header(parent, title)
    +load_intel_data(client_id)
  }
```

#### `beacon_sessions.go`, `crypto.go`

```mermaid
classDiagram
  direction LR
  class beacon_sessions_go_beaconSession {
    <<struct>>
    +NewBeaconSessionStore(
    +sweep(s *BeaconSessionStore) sweep(
    +Create(s *BeaconSessionStore) Create(
    +getLocked(s *BeaconSessionStore) getLocked(
    +get(s *BeaconSessionStore) get(
    +Keys(s *BeaconSessionStore) Keys(
    +BindClient(s *BeaconSessionStore) BindClient(
    +SealToBeacon(s *BeaconSessionStore) SealToBeacon(
    +OpenFromBeacon(s *BeaconSessionStore) OpenFromBeacon(
    +Drop(s *BeaconSessionStore) Drop(
  }
  class beacon_sessions_go_BeaconSessionStore {
    <<struct>>
    +NewBeaconSessionStore(
    +sweep(s *BeaconSessionStore) sweep(
    +Create(s *BeaconSessionStore) Create(
    +getLocked(s *BeaconSessionStore) getLocked(
    +get(s *BeaconSessionStore) get(
    +Keys(s *BeaconSessionStore) Keys(
    +BindClient(s *BeaconSessionStore) BindClient(
    +SealToBeacon(s *BeaconSessionStore) SealToBeacon(
    +OpenFromBeacon(s *BeaconSessionStore) OpenFromBeacon(
    +Drop(s *BeaconSessionStore) Drop(
  }
  class crypto_go_beaconHandshakeMessage {
    <<struct>>
    +base64DecodeStrict(
    +Respond(r *BeaconHybridResponder) Respond(
    +deriveBeaconSessionKeys(
    +keyFor(k *BeaconSessionKeys) keyFor(
    +BeaconSealFrame(
    +NewBeaconReplayWindow(
    +Accepts(w *BeaconReplayWindow) Accepts(
    +Remember(w *BeaconReplayWindow) Remember(
    +BeaconOpenFrame(
  }
  class crypto_go_BeaconSessionKeys {
    <<struct>>
    +base64DecodeStrict(
    +Respond(r *BeaconHybridResponder) Respond(
    +deriveBeaconSessionKeys(
    +keyFor(k *BeaconSessionKeys) keyFor(
    +BeaconSealFrame(
    +NewBeaconReplayWindow(
    +Accepts(w *BeaconReplayWindow) Accepts(
    +Remember(w *BeaconReplayWindow) Remember(
    +BeaconOpenFrame(
  }
  class crypto_go_BeaconHybridResponder {
    <<struct>>
    +base64DecodeStrict(
    +Respond(r *BeaconHybridResponder) Respond(
    +deriveBeaconSessionKeys(
    +keyFor(k *BeaconSessionKeys) keyFor(
    +BeaconSealFrame(
    +NewBeaconReplayWindow(
    +Accepts(w *BeaconReplayWindow) Accepts(
    +Remember(w *BeaconReplayWindow) Remember(
    +BeaconOpenFrame(
  }
  class crypto_go_BeaconReplayWindow {
    <<struct>>
    +base64DecodeStrict(
    +Respond(r *BeaconHybridResponder) Respond(
    +deriveBeaconSessionKeys(
    +keyFor(k *BeaconSessionKeys) keyFor(
    +BeaconSealFrame(
    +NewBeaconReplayWindow(
    +Accepts(w *BeaconReplayWindow) Accepts(
    +Remember(w *BeaconReplayWindow) Remember(
    +BeaconOpenFrame(
  }
```

#### `handlers.go`

```mermaid
classDiagram
  direction LR
  class handlers_go_beaconReport {
    <<struct>>
    +RegisterC2Routes(
    +HandleBeaconHandshake(
    +HandleLazyBeaconPoll(
    +HandleLazyBeaconReport(
    +touchClient(
    +pendingCommand(
    +recordResult(
    +HandleLogin(
    +HandleGetConnectedClients(
    +HandleIssueCommandLegacy(
  }
```

---

## Code Property Graph

Machine-readable Code Property Graph (CPG) in JSON-LD format. This block allows AI agents to parse the full structural graph without additional file reads. Compatible with GraphRAG pipelines.

```json
{"@context": "https://schema.org", "analysis": {"communities": [], "god_nodes": [{"node_id": "app.py", "score": 7.2}, {"node_id": "handlers.go", "score": 1.7}, {"node_id": "beacon_sessions.go", "score": 1.4}, {"node_id": "crypto.go", "score": 1.3}, {"node_id": "web/js/dashboard.js", "score": 0.4}, {"node_id": "main.go", "score": 0.1}, {"node_id": "schemas.go", "score": 0.1}, {"node_id": "install.sh", "score": 0.0}], "surprising_connections": []}, "edges": [{"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "tkinter"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "tkinter"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "requests"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "os"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "csv"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "time"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "threading"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "json"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "queue"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "re"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "datetime"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "PIL"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "watchdog.observers"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "watchdog.events"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "PIL"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "watchdog.observers"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "app.py", "target": "watchdog.events"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "beacon_sessions.go", "target": "crypto/rand"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "beacon_sessions.go", "target": "encoding/base64"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "beacon_sessions.go", "target": "encoding/binary"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "beacon_sessions.go", "target": "errors"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "beacon_sessions.go", "target": "sync"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "beacon_sessions.go", "target": "time"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "crypto/aes"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "crypto/cipher"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "crypto/ecdh"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "crypto/hkdf"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "crypto/mlkem"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "crypto/rand"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "crypto/sha256"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "encoding/base64"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "encoding/binary"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "encoding/json"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "errors"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "crypto.go", "target": "fmt"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "encoding/csv"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "encoding/json"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "fmt"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "io"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "net/http"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "os"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "path/filepath"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "regexp"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "strings"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "time"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "github.com/pocketbase/dbx"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "github.com/pocketbase/pocketbase"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "github.com/pocketbase/pocketbase/apis"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "handlers.go", "target": "github.com/pocketbase/pocketbase/core"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "main.go", "target": "crypto/tls"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "main.go", "target": "github.com/pocketbase/pocketbase"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "main.go", "target": "github.com/pocketbase/pocketbase/core"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "main.go", "target": "log"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "main.go", "target": "net/http"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "main.go", "target": "os"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "main.go", "target": "path/filepath"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "schemas.go", "target": "github.com/pocketbase/pocketbase"}, {"confidence": "EXTRACTED", "relation": "imports", "source": "schemas.go", "target": "github.com/pocketbase/pocketbase/core"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "apply"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "loadDashboard"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "fetch"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "json"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "getElementById"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "getElementById"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "getElementById"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "loadImplantsList"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "error"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "getElementById"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "getElementById"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "loadImplantsList"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "getElementById"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "createElement"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "openTerminal"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "appendChild"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "openTerminal"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "alert"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "logout"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "addEventListener"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "loadDashboard"}, {"confidence": "EXTRACTED", "relation": "calls", "source": "web/js/dashboard.js", "target": "setInterval"}], "generator": "readmenator", "metadata": {"edge_count": 906, "file_count": 8, "language_count": 4, "symbol_count": 122}, "nodes": [{"doc": "app.py  Autor: Gris Iscomeback Correo electrónico: grisiscomeback[at]gmail[dot]com Fecha de creación: xx/xx/xxxx Licencia: GPL v3  Descripción:", "id": "app.py", "kind": "module", "label": "app.py", "language": "py", "sha256": "418442e223ae0195", "symbol_count": 72, "symbols": [{"kind": "function", "line": 73, "name": "setup_modern_theme", "signature": "def setup_modern_theme()"}, {"kind": "class", "line": 172, "name": "StatusBar", "signature": "class StatusBar(Frame)"}, {"kind": "class", "line": 199, "name": "ModernTreeview", "signature": "class ModernTreeview(Frame)"}, {"kind": "class", "line": 256, "name": "ModernConsole", "signature": "class ModernConsole(Frame)"}, {"kind": "class", "line": 391, "name": "ImplantCard", "signature": "class ImplantCard(Frame)"}, {"kind": "function", "line": 662, "name": "login", "signature": "def login()"}, {"doc": "Mostrar notificación en el sistema", "kind": "function", "line": 683, "name": "show_notification", "signature": "def show_notification(message, type)"}, {"kind": "function", "line": 699, "name": "refresh_clients", "signature": "def refresh_clients()"}, {"kind": "function", "line": 718, "name": "select_client", "signature": "def select_client(client_id)"}, {"doc": "Crea una nueva pestaña para un beacon, con subpestañas de Consola e Intel.", "kind": "function", "line": 729, "name": "create_beacon_tab", "signature": "def create_beacon_tab(client_id)"}, {"doc": "Carga la configuración del implant desde el archivo JSON.", "kind": "function", "line": 756, "name": "load_implant_config", "signature": "def load_implant_config(client_id)"}, {"doc": "Crea la pestaña de Inteligencia/Recon para un beacon específico.", "kind": "function", "line": 769, "name": "create_intel_tab", "signature": "def create_intel_tab(parent, client_id)"}, {"doc": "Crea un encabezado de sección para la pestaña de Intel.", "kind": "function", "line": 850, "name": "create_section_header", "signature": "def create_section_header(parent, title)"}, {"doc": "Extrae y parsea datos de inteligencia del archivo .log del cliente.", "kind": "function", "line": 857, "name": "load_intel_data", "signature": "def load_intel_data(client_id)"}, {"kind": "function", "line": 922, "name": "is_client_active", "signature": "def is_client_active(client_id)"}, {"kind": "function", "line": 928, "name": "load_latest_client_info_dict", "signature": "def load_latest_client_info_dict(client_id)"}, {"kind": "function", "line": 963, "name": "refresh_table_view", "signature": "def refresh_table_view(tree)"}, {"kind": "function", "line": 987, "name": "create_table_view_frame", "signature": "def create_table_view_frame(parent)"}, {"kind": "function", "line": 1021, "name": "toggle_global_view", "signature": "def toggle_global_view()"}, {"doc": "Crea un encabezado de sección para la pestaña de Intel.", "kind": "function", "line": 1042, "name": "create_section_header", "signature": "def create_section_header(parent, title)"}, {"doc": "Extrae y parsea datos de inteligencia del archivo .log del cliente.", "kind": "function", "line": 1049, "name": "load_intel_data", "signature": "def load_intel_data(client_id)"}, {"kind": "class", "line": 1115, "name": "LogHandler", "signature": "class LogHandler(FileSystemEventHandler)"}, {"kind": "function", "line": 1163, "name": "process_queue", "signature": "def process_queue()"}, {"kind": "function", "line": 1181, "name": "start_polling", "signature": "def start_polling()"}, {"kind": "function", "line": 1190, "name": "stop_polling", "signature": "def stop_polling()"}, {"kind": "function", "line": 1197, "name": "auto_refresh_clients", "signature": "def auto_refresh_clients()"}, {"kind": "function", "line": 1206, "name": "load_implants_data", "signature": "def load_implants_data()"}, {"kind": "function", "line": 1218, "name": "load_banners_data", "signature": "def load_banners_data()"}, {"kind": "function", "line": 1226, "name": "load_access_log", "signature": "def load_access_log()"}, {"kind": "function", "line": 1244, "name": "upload_file", "signature": "def upload_file()"}, {"kind": "function", "line": 1265, "name": "create_modern_ui", "signature": "def create_modern_ui()"}, {"doc": "Crear grid de herramientas", "kind": "function", "line": 1427, "name": "create_tools_grid", "signature": "def create_tools_grid(parent)"}, {"doc": "Crear card de herramienta", "kind": "function", "line": 1479, "name": "create_tool_card", "signature": "def create_tool_card(parent, tool)"}, {"doc": "Crear menú moderno", "kind": "function", "line": 1503, "name": "create_modern_menu", "signature": "def create_modern_menu()"}, {"doc": "Configurar atajos de teclado", "kind": "function", "line": 1541, "name": "setup_keyboard_shortcuts", "signature": "def setup_keyboard_shortcuts()"}, {"doc": "Exportar logs a archivo", "kind": "function", "line": 1551, "name": "export_logs", "signature": "def export_logs()"}, {"doc": "Ventana de gestión de payloads", "kind": "function", "line": 1586, "name": "manage_payloads", "signature": "def manage_payloads()"}, {"doc": "Mostrar ventana de estadísticas", "kind": "function", "line": 1626, "name": "show_statistics", "signature": "def show_statistics()"}, {"doc": "Mostrar ventana de configuración", "kind": "function", "line": 1668, "name": "show_settings", "signature": "def show_settings()"}, {"doc": "Mostrar ayuda", "kind": "function", "line": 1721, "name": "show_help", "signature": "def show_help()"}, {"doc": "Mostrar información del programa", "kind": "function", "line": 1792, "name": "show_about", "signature": "def show_about()"}, {"doc": "Manejar cierre de aplicación", "kind": "function", "line": 1804, "name": "on_closing", "signature": "def on_closing()"}, {"doc": "Función principal", "kind": "function", "line": 1811, "name": "main", "signature": "def main()"}, {"kind": "method", "line": 173, "name": "__init__", "signature": "def __init__(self, parent)"}, {"kind": "method", "line": 188, "name": "update_status", "signature": "def update_status(self, text, connected)"}, {"kind": "method", "line": 194, "name": "update_time", "signature": "def update_time(self)"}, {"kind": "method", "line": 200, "name": "__init__", "signature": "def __init__(self, parent, columns, data_loader)"}, {"kind": "method", "line": 241, "name": "refresh_data", "signature": "def refresh_data(self)"}, {"kind": "method", "line": 253, "name": "set_title", "signature": "def set_title(self, title)"}, {"kind": "method", "line": 257, "name": "__init__", "signature": "def __init__(self, parent, client_id)"}, {"doc": "Carga el historial de comandos desde el archivo .log del cliente", "kind": "method", "line": 310, "name": "load_command_history", "signature": "def load_command_history(self)"}, {"kind": "method", "line": 333, "name": "send_command", "signature": "def send_command(self, client_id)"}, {"doc": "Navegar hacia arriba en el historial de comandos", "kind": "method", "line": 358, "name": "navigate_history_up", "signature": "def navigate_history_up(self, event)"}, {"doc": "Navegar hacia abajo en el historial de comandos", "kind": "method", "line": 372, "name": "navigate_history_down", "signature": "def navigate_history_down(self, event)"}, {"kind": "method", "line": 387, "name": "add_text", "signature": "def add_text(self, text, tag)"}, {"kind": "method", "line": 392, "name": "__init__", "signature": "def __init__(self, parent, client_id, on_select)"}, {"doc": "Carga la información más reciente del cliente desde su archivo .log Y su archivo .json de configuración.", "kind": "method", "line": 489, "name": "load_latest_client_info", "signature": "def load_latest_client_info(self)"}, {"doc": "Actualiza el indicador de estado basado en la última actividad", "kind": "method", "line": 539, "name": "update_status_indicator", "signature": "def update_status_indicator(self)"}, {"kind": "method", "line": 554, "name": "on_card_click", "signature": "def on_card_click(self, event)"}, {"kind": "method", "line": 558, "name": "open_console", "signature": "def open_console(self)"}, {"kind": "method", "line": 562, "name": "open_files", "signature": "def open_files(self)"}, {"kind": "method", "line": 566, "name": "open_processes", "signature": "def open_processes(self)"}, {"doc": "Cargar imagen del sistema operativo basado en el client_id", "kind": "method", "line": 570, "name": "load_os_image", "signature": "def load_os_image(self, client_id)"}, {"kind": "method", "line": 601, "name": "toggle_view", "signature": "def toggle_view(self)"}, {"kind": "method", "line": 611, "name": "show_table_view", "signature": "def show_table_view(self)"}, {"kind": "method", "line": 656, "name": "show_card_view", "signature": "def show_card_view(self)"}, {"kind": "function", "line": 1011, "name": "on_table_select", "signature": "def on_table_select(event)"}, {"kind": "method", "line": 1116, "name": "__init__", "signature": "def __init__(self, log_dir)"}, {"kind": "method", "line": 1120, "name": "on_modified", "signature": "def on_modified(self, event)"}, {"kind": "method", "line": 1131, "name": "process_log_file", "signature": "def process_log_file(self, client_id)"}, {"kind": "function", "line": 1292, "name": "configure_canvas_width", "signature": "def configure_canvas_width(event)"}, {"kind": "function", "line": 1342, "name": "configure_scroll_region", "signature": "def configure_scroll_region(event)"}]}, {"id": "beacon_sessions.go", "kind": "module", "label": "beacon_sessions.go", "language": "go", "sha256": "a07f258dcff41dec", "symbol_count": 14, "symbols": [{"kind": "function", "line": 34, "name": "NewBeaconSessionStore", "signature": "func NewBeaconSessionStore("}, {"kind": "function", "line": 38, "name": "sweep", "signature": "func (s *BeaconSessionStore) sweep("}, {"kind": "function", "line": 46, "name": "Create", "signature": "func (s *BeaconSessionStore) Create("}, {"kind": "function", "line": 76, "name": "getLocked", "signature": "func (s *BeaconSessionStore) getLocked("}, {"kind": "function", "line": 88, "name": "get", "signature": "func (s *BeaconSessionStore) get("}, {"kind": "function", "line": 94, "name": "Keys", "signature": "func (s *BeaconSessionStore) Keys("}, {"kind": "function", "line": 102, "name": "BindClient", "signature": "func (s *BeaconSessionStore) BindClient("}, {"kind": "function", "line": 119, "name": "SealToBeacon", "signature": "func (s *BeaconSessionStore) SealToBeacon("}, {"kind": "function", "line": 130, "name": "OpenFromBeacon", "signature": "func (s *BeaconSessionStore) OpenFromBeacon("}, {"kind": "function", "line": 140, "name": "Drop", "signature": "func (s *BeaconSessionStore) Drop("}, {"kind": "function", "line": 146, "name": "EncodeHandshakeResponse", "signature": "func EncodeHandshakeResponse("}, {"kind": "function", "line": 155, "name": "BeaconNewCounter", "signature": "func BeaconNewCounter("}, {"kind": "struct", "line": 21, "name": "beaconSession"}, {"kind": "struct", "line": 29, "name": "BeaconSessionStore"}]}, {"id": "crypto.go", "kind": "module", "label": "crypto.go", "language": "go", "sha256": "3199af2cab857f80", "symbol_count": 13, "symbols": [{"kind": "function", "line": 51, "name": "base64DecodeStrict", "signature": "func base64DecodeStrict("}, {"kind": "function", "line": 58, "name": "Respond", "signature": "func (r *BeaconHybridResponder) Respond("}, {"kind": "function", "line": 114, "name": "deriveBeaconSessionKeys", "signature": "func deriveBeaconSessionKeys("}, {"kind": "function", "line": 138, "name": "keyFor", "signature": "func (k *BeaconSessionKeys) keyFor("}, {"kind": "function", "line": 152, "name": "BeaconSealFrame", "signature": "func BeaconSealFrame("}, {"kind": "function", "line": 185, "name": "NewBeaconReplayWindow", "signature": "func NewBeaconReplayWindow("}, {"kind": "function", "line": 192, "name": "Accepts", "signature": "func (w *BeaconReplayWindow) Accepts("}, {"kind": "function", "line": 206, "name": "Remember", "signature": "func (w *BeaconReplayWindow) Remember("}, {"kind": "function", "line": 227, "name": "BeaconOpenFrame", "signature": "func BeaconOpenFrame("}, {"kind": "struct", "line": 36, "name": "beaconHandshakeMessage"}, {"kind": "struct", "line": 43, "name": "BeaconSessionKeys"}, {"kind": "struct", "line": 49, "name": "BeaconHybridResponder"}, {"kind": "struct", "line": 179, "name": "BeaconReplayWindow"}]}, {"id": "handlers.go", "kind": "module", "label": "handlers.go", "language": "go", "sha256": "352c7c5e16d8b9d8", "symbol_count": 17, "symbols": [{"kind": "function", "line": 46, "name": "RegisterC2Routes", "signature": "func RegisterC2Routes("}, {"kind": "function", "line": 87, "name": "HandleBeaconHandshake", "signature": "func HandleBeaconHandshake("}, {"kind": "function", "line": 111, "name": "HandleLazyBeaconPoll", "signature": "func HandleLazyBeaconPoll("}, {"kind": "function", "line": 139, "name": "HandleLazyBeaconReport", "signature": "func HandleLazyBeaconReport("}, {"kind": "function", "line": 173, "name": "touchClient", "signature": "func touchClient("}, {"kind": "function", "line": 197, "name": "pendingCommand", "signature": "func pendingCommand("}, {"kind": "function", "line": 214, "name": "recordResult", "signature": "func recordResult("}, {"kind": "function", "line": 270, "name": "HandleLogin", "signature": "func HandleLogin("}, {"kind": "function", "line": 298, "name": "HandleGetConnectedClients", "signature": "func HandleGetConnectedClients("}, {"kind": "function", "line": 318, "name": "HandleIssueCommandLegacy", "signature": "func HandleIssueCommandLegacy("}, {"kind": "function", "line": 327, "name": "HandleIssueCommand", "signature": "func HandleIssueCommand("}, {"kind": "function", "line": 341, "name": "enqueueCommand", "signature": "func enqueueCommand("}, {"kind": "function", "line": 360, "name": "writeLogCSV", "signature": "func writeLogCSV("}, {"kind": "function", "line": 403, "name": "HandleListClients", "signature": "func HandleListClients("}, {"kind": "function", "line": 425, "name": "HandleGetResults", "signature": "func HandleGetResults("}, {"kind": "function", "line": 455, "name": "truncate", "signature": "func truncate("}, {"kind": "struct", "line": 33, "name": "beaconReport"}]}, {"id": "install.sh", "kind": "module", "label": "install.sh", "language": "sh", "sha256": "c907d80fd6734993", "symbol_count": 0, "symbols": []}, {"id": "main.go", "kind": "module", "label": "main.go", "language": "go", "sha256": "d5d45bca90c14b56", "symbol_count": 1, "symbols": [{"kind": "function", "line": 13, "name": "main", "signature": "func main("}]}, {"id": "schemas.go", "kind": "module", "label": "schemas.go", "language": "go", "sha256": "ce02fe4c8bdb990d", "symbol_count": 1, "symbols": [{"doc": "InitializeCollections crea las colecciones necesarias si no existen Usando la API de PocketBase v0.31.0", "kind": "function", "line": 10, "name": "InitializeCollections", "signature": "func InitializeCollections("}]}, {"id": "web/js/dashboard.js", "kind": "module", "label": "dashboard.js", "language": "js", "sha256": "8d329f0db1f1a991", "symbol_count": 4, "symbols": [{"kind": "function", "line": 10, "name": "loadDashboard"}, {"kind": "function", "line": 36, "name": "loadImplantsList"}, {"kind": "function", "line": 62, "name": "openTerminal"}, {"kind": "function", "line": 66, "name": "logout"}]}], "type": "CodePropertyGraph", "version": "1.0"}
```

---

## Architecture Reference

### GO (5 files)

#### `beacon_sessions.go`
**Path:** `beacon_sessions.go`

**Functions:**
- `NewBeaconSessionStore` (line 34) `func NewBeaconSessionStore(`
- `sweep` (line 38) `func (s *BeaconSessionStore) sweep(`
- `Create` (line 46) `func (s *BeaconSessionStore) Create(`
- `getLocked` (line 76) `func (s *BeaconSessionStore) getLocked(`
- `get` (line 88) `func (s *BeaconSessionStore) get(`
- `Keys` (line 94) `func (s *BeaconSessionStore) Keys(`
- `BindClient` (line 102) `func (s *BeaconSessionStore) BindClient(`
- `SealToBeacon` (line 119) `func (s *BeaconSessionStore) SealToBeacon(`
- `OpenFromBeacon` (line 130) `func (s *BeaconSessionStore) OpenFromBeacon(`
- `Drop` (line 140) `func (s *BeaconSessionStore) Drop(`
- `EncodeHandshakeResponse` (line 146) `func EncodeHandshakeResponse(`
- `BeaconNewCounter` (line 155) `func BeaconNewCounter(`

**Structs:**
- `beaconSession` (line 21)
- `BeaconSessionStore` (line 29)

#### `crypto.go`
**Path:** `crypto.go`

**Functions:**
- `base64DecodeStrict` (line 51) `func base64DecodeStrict(`
- `Respond` (line 58) `func (r *BeaconHybridResponder) Respond(`
- `deriveBeaconSessionKeys` (line 114) `func deriveBeaconSessionKeys(`
- `keyFor` (line 138) `func (k *BeaconSessionKeys) keyFor(`
- `BeaconSealFrame` (line 152) `func BeaconSealFrame(`
- `NewBeaconReplayWindow` (line 185) `func NewBeaconReplayWindow(`
- `Accepts` (line 192) `func (w *BeaconReplayWindow) Accepts(`
- `Remember` (line 206) `func (w *BeaconReplayWindow) Remember(`
- `BeaconOpenFrame` (line 227) `func BeaconOpenFrame(`

**Structs:**
- `beaconHandshakeMessage` (line 36)
- `BeaconSessionKeys` (line 43)
- `BeaconHybridResponder` (line 49)
- `BeaconReplayWindow` (line 179)

#### `handlers.go`
**Path:** `handlers.go`

**Functions:**
- `RegisterC2Routes` (line 46) `func RegisterC2Routes(`
- `HandleBeaconHandshake` (line 87) `func HandleBeaconHandshake(`
- `HandleLazyBeaconPoll` (line 111) `func HandleLazyBeaconPoll(`
- `HandleLazyBeaconReport` (line 139) `func HandleLazyBeaconReport(`
- `touchClient` (line 173) `func touchClient(`
- `pendingCommand` (line 197) `func pendingCommand(`
- `recordResult` (line 214) `func recordResult(`
- `HandleLogin` (line 270) `func HandleLogin(`
- `HandleGetConnectedClients` (line 298) `func HandleGetConnectedClients(`
- `HandleIssueCommandLegacy` (line 318) `func HandleIssueCommandLegacy(`
- `HandleIssueCommand` (line 327) `func HandleIssueCommand(`
- `enqueueCommand` (line 341) `func enqueueCommand(`
- `writeLogCSV` (line 360) `func writeLogCSV(`
- `HandleListClients` (line 403) `func HandleListClients(`
- `HandleGetResults` (line 425) `func HandleGetResults(`
- `truncate` (line 455) `func truncate(`

**Structs:**
- `beaconReport` (line 33)

#### `main.go`
**Path:** `main.go`

**Functions:**
- `main` (line 13) `func main(`

#### `schemas.go`
**Path:** `schemas.go`

**Functions:**
- `InitializeCollections` (line 10) `func InitializeCollections(` - *InitializeCollections crea las colecciones necesarias si no existen Usando la API de PocketBase v0.31.0*

### JS (1 files)

#### `dashboard.js`
**Path:** `web/js/dashboard.js`

**Functions:**
- `loadDashboard` (line 10)
- `loadImplantsList` (line 36)
- `openTerminal` (line 62)
- `logout` (line 66)

### PY (1 files)

#### `app.py`
**Path:** `app.py`
**File Doc:** *app.py  Autor: Gris Iscomeback Correo electrónico: grisiscomeback[at]gmail[dot]com Fecha de creación: xx/xx/xxxx Licencia: GPL v3  Descripción:*

**Classes:**
- `StatusBar` (line 172) `class StatusBar(Frame)`
- `ModernTreeview` (line 199) `class ModernTreeview(Frame)`
- `ModernConsole` (line 256) `class ModernConsole(Frame)`
- `ImplantCard` (line 391) `class ImplantCard(Frame)`
- `LogHandler` (line 1115) `class LogHandler(FileSystemEventHandler)`

**Functions:**
- `setup_modern_theme` (line 73) `def setup_modern_theme()`
- `login` (line 662) `def login()`
- `show_notification` (line 683) `def show_notification(message, type)` - *Mostrar notificación en el sistema*
- `refresh_clients` (line 699) `def refresh_clients()`
- `select_client` (line 718) `def select_client(client_id)`
- `create_beacon_tab` (line 729) `def create_beacon_tab(client_id)` - *Crea una nueva pestaña para un beacon, con subpestañas de Consola e Intel.*
- `load_implant_config` (line 756) `def load_implant_config(client_id)` - *Carga la configuración del implant desde el archivo JSON.*
- `create_intel_tab` (line 769) `def create_intel_tab(parent, client_id)` - *Crea la pestaña de Inteligencia/Recon para un beacon específico.*
- `create_section_header` (line 850) `def create_section_header(parent, title)` - *Crea un encabezado de sección para la pestaña de Intel.*
- `load_intel_data` (line 857) `def load_intel_data(client_id)` - *Extrae y parsea datos de inteligencia del archivo .log del cliente.*
- `is_client_active` (line 922) `def is_client_active(client_id)`
- `load_latest_client_info_dict` (line 928) `def load_latest_client_info_dict(client_id)`
- `refresh_table_view` (line 963) `def refresh_table_view(tree)`
- `create_table_view_frame` (line 987) `def create_table_view_frame(parent)`
- `toggle_global_view` (line 1021) `def toggle_global_view()`
- `create_section_header` (line 1042) `def create_section_header(parent, title)` - *Crea un encabezado de sección para la pestaña de Intel.*
- `load_intel_data` (line 1049) `def load_intel_data(client_id)` - *Extrae y parsea datos de inteligencia del archivo .log del cliente.*
- `process_queue` (line 1163) `def process_queue()`
- `start_polling` (line 1181) `def start_polling()`
- `stop_polling` (line 1190) `def stop_polling()`
- `auto_refresh_clients` (line 1197) `def auto_refresh_clients()`
- `load_implants_data` (line 1206) `def load_implants_data()`
- `load_banners_data` (line 1218) `def load_banners_data()`
- `load_access_log` (line 1226) `def load_access_log()`
- `upload_file` (line 1244) `def upload_file()`
- `create_modern_ui` (line 1265) `def create_modern_ui()`
- `create_tools_grid` (line 1427) `def create_tools_grid(parent)` - *Crear grid de herramientas*
- `create_tool_card` (line 1479) `def create_tool_card(parent, tool)` - *Crear card de herramienta*
- `create_modern_menu` (line 1503) `def create_modern_menu()` - *Crear menú moderno*
- `setup_keyboard_shortcuts` (line 1541) `def setup_keyboard_shortcuts()` - *Configurar atajos de teclado*
- `export_logs` (line 1551) `def export_logs()` - *Exportar logs a archivo*
- `manage_payloads` (line 1586) `def manage_payloads()` - *Ventana de gestión de payloads*
- `show_statistics` (line 1626) `def show_statistics()` - *Mostrar ventana de estadísticas*
- `show_settings` (line 1668) `def show_settings()` - *Mostrar ventana de configuración*
- `show_help` (line 1721) `def show_help()` - *Mostrar ayuda*
- `show_about` (line 1792) `def show_about()` - *Mostrar información del programa*
- `on_closing` (line 1804) `def on_closing()` - *Manejar cierre de aplicación*
- `main` (line 1811) `def main()` - *Función principal*
- `on_table_select` (line 1011) `def on_table_select(event)`
- `configure_canvas_width` (line 1292) `def configure_canvas_width(event)`
- `configure_scroll_region` (line 1342) `def configure_scroll_region(event)`

**Methods:**
- `__init__` (line 173) `def __init__(self, parent)`
- `update_status` (line 188) `def update_status(self, text, connected)`
- `update_time` (line 194) `def update_time(self)`
- `__init__` (line 200) `def __init__(self, parent, columns, data_loader)`
- `refresh_data` (line 241) `def refresh_data(self)`
- `set_title` (line 253) `def set_title(self, title)`
- `__init__` (line 257) `def __init__(self, parent, client_id)`
- `load_command_history` (line 310) `def load_command_history(self)` - *Carga el historial de comandos desde el archivo .log del cliente*
- `send_command` (line 333) `def send_command(self, client_id)`
- `navigate_history_up` (line 358) `def navigate_history_up(self, event)` - *Navegar hacia arriba en el historial de comandos*
- `navigate_history_down` (line 372) `def navigate_history_down(self, event)` - *Navegar hacia abajo en el historial de comandos*
- `add_text` (line 387) `def add_text(self, text, tag)`
- `__init__` (line 392) `def __init__(self, parent, client_id, on_select)`
- `load_latest_client_info` (line 489) `def load_latest_client_info(self)` - *Carga la información más reciente del cliente desde su archivo .log Y su archivo .json de configuración.*
- `update_status_indicator` (line 539) `def update_status_indicator(self)` - *Actualiza el indicador de estado basado en la última actividad*
- `on_card_click` (line 554) `def on_card_click(self, event)`
- `open_console` (line 558) `def open_console(self)`
- `open_files` (line 562) `def open_files(self)`
- `open_processes` (line 566) `def open_processes(self)`
- `load_os_image` (line 570) `def load_os_image(self, client_id)` - *Cargar imagen del sistema operativo basado en el client_id*
- `toggle_view` (line 601) `def toggle_view(self)`
- `show_table_view` (line 611) `def show_table_view(self)`
- `show_card_view` (line 656) `def show_card_view(self)`
- `__init__` (line 1116) `def __init__(self, log_dir)`
- `on_modified` (line 1120) `def on_modified(self, event)`
- `process_log_file` (line 1131) `def process_log_file(self, client_id)`

### SH (1 files)

#### `install.sh`
**Path:** `install.sh`

*No symbols extracted*
