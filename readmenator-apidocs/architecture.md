# BlackObsidianC2 Architecture and Execution Flows

[Back to index](index.md)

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
