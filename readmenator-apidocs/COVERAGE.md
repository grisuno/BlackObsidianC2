# Documentation Coverage

Overall: **23.9%** (26 of 109 public modules, types, and callables). Data members are excluded from the ratio.

[Back to index](index.md)

## By kind

| Kind | Documented | Total | Coverage |
|---|---|---|---|
| class | 0 | 5 | 0.0% |
| constructor | 0 | 5 | 0.0% |
| function | 19 | 66 | 28.8% |
| method | 6 | 21 | 28.6% |
| module | 1 | 8 | 12.5% |
| struct | 0 | 4 | 0.0% |

## By module (lowest first)

| Module | Documented | Total | Coverage |
|---|---|---|---|
| [`beacon_sessions.go`](modules/beacon_sessions.go.md) | 0 | 11 | 0.0% |
| [`crypto.go`](modules/crypto.go.md) | 0 | 10 | 0.0% |
| [`handlers.go`](modules/handlers.go.md) | 0 | 11 | 0.0% |
| [`install.sh`](modules/install.sh.md) | 0 | 1 | 0.0% |
| [`main.go`](modules/main.go.md) | 0 | 1 | 0.0% |
| [`web/js/dashboard.js`](modules/web.js.dashboard.js.md) | 0 | 5 | 0.0% |
| [`app`](modules/app.py.md) | 25 | 68 | 36.8% |
| [`schemas.go`](modules/schemas.go.md) | 1 | 2 | 50.0% |

## Warnings

DOC001 undocumented public item, DOC002 parameter not documented, DOC003 documented parameter missing from the signature (stale doc), DOC004 return value not documented, DOC005 raised exception not documented.

DOC001: 83

- DOC001 `app.py:73` function setup_modern_theme is not documented
- DOC001 `app.py:172` class StatusBar is not documented
- DOC001 `app.py:173` constructor StatusBar.__init__ is not documented
- DOC001 `app.py:188` method StatusBar.update_status is not documented
- DOC001 `app.py:194` method StatusBar.update_time is not documented
- DOC001 `app.py:199` class ModernTreeview is not documented
- DOC001 `app.py:200` constructor ModernTreeview.__init__ is not documented
- DOC001 `app.py:241` method ModernTreeview.refresh_data is not documented
- DOC001 `app.py:253` method ModernTreeview.set_title is not documented
- DOC001 `app.py:256` class ModernConsole is not documented
- DOC001 `app.py:257` constructor ModernConsole.__init__ is not documented
- DOC001 `app.py:333` method ModernConsole.send_command is not documented
- DOC001 `app.py:387` method ModernConsole.add_text is not documented
- DOC001 `app.py:391` class ImplantCard is not documented
- DOC001 `app.py:392` constructor ImplantCard.__init__ is not documented
- DOC001 `app.py:554` method ImplantCard.on_card_click is not documented
- DOC001 `app.py:558` method ImplantCard.open_console is not documented
- DOC001 `app.py:562` method ImplantCard.open_files is not documented
- DOC001 `app.py:566` method ImplantCard.open_processes is not documented
- DOC001 `app.py:601` method ImplantCard.toggle_view is not documented
- DOC001 `app.py:611` method ImplantCard.show_table_view is not documented
- DOC001 `app.py:656` method ImplantCard.show_card_view is not documented
- DOC001 `app.py:662` function login is not documented
- DOC001 `app.py:699` function refresh_clients is not documented
- DOC001 `app.py:718` function select_client is not documented
- DOC001 `app.py:922` function is_client_active is not documented
- DOC001 `app.py:928` function load_latest_client_info_dict is not documented
- DOC001 `app.py:963` function refresh_table_view is not documented
- DOC001 `app.py:987` function create_table_view_frame is not documented
- DOC001 `app.py:1021` function toggle_global_view is not documented
- DOC001 `app.py:1115` class LogHandler is not documented
- DOC001 `app.py:1116` constructor LogHandler.__init__ is not documented
- DOC001 `app.py:1120` method LogHandler.on_modified is not documented
- DOC001 `app.py:1131` method LogHandler.process_log_file is not documented
- DOC001 `app.py:1163` function process_queue is not documented
- DOC001 `app.py:1181` function start_polling is not documented
- DOC001 `app.py:1190` function stop_polling is not documented
- DOC001 `app.py:1197` function auto_refresh_clients is not documented
- DOC001 `app.py:1206` function load_implants_data is not documented
- DOC001 `app.py:1218` function load_banners_data is not documented
- DOC001 `app.py:1226` function load_access_log is not documented
- DOC001 `app.py:1244` function upload_file is not documented
- DOC001 `app.py:1265` function create_modern_ui is not documented
- DOC001 `beacon_sessions.go:1` module beacon_sessions.go is not documented
- DOC001 `beacon_sessions.go:29` struct BeaconSessionStore is not documented
- DOC001 `beacon_sessions.go:34` function NewBeaconSessionStore is not documented
- DOC001 `beacon_sessions.go:46` function Create is not documented
- DOC001 `beacon_sessions.go:94` function Keys is not documented
- DOC001 `beacon_sessions.go:102` function BindClient is not documented
- DOC001 `beacon_sessions.go:119` function SealToBeacon is not documented
- DOC001 `beacon_sessions.go:130` function OpenFromBeacon is not documented
- DOC001 `beacon_sessions.go:140` function Drop is not documented
- DOC001 `beacon_sessions.go:146` function EncodeHandshakeResponse is not documented
- DOC001 `beacon_sessions.go:155` function BeaconNewCounter is not documented
- DOC001 `crypto.go:1` module crypto.go is not documented
- DOC001 `crypto.go:43` struct BeaconSessionKeys is not documented
- DOC001 `crypto.go:49` struct BeaconHybridResponder is not documented
- DOC001 `crypto.go:58` function Respond is not documented
- DOC001 `crypto.go:152` function BeaconSealFrame is not documented
- DOC001 `crypto.go:179` struct BeaconReplayWindow is not documented
- DOC001 `crypto.go:185` function NewBeaconReplayWindow is not documented
- DOC001 `crypto.go:192` function Accepts is not documented
- DOC001 `crypto.go:206` function Remember is not documented
- DOC001 `crypto.go:227` function BeaconOpenFrame is not documented
- DOC001 `handlers.go:1` module handlers.go is not documented
- DOC001 `handlers.go:46` function RegisterC2Routes is not documented
- DOC001 `handlers.go:87` function HandleBeaconHandshake is not documented
- DOC001 `handlers.go:111` function HandleLazyBeaconPoll is not documented
- DOC001 `handlers.go:139` function HandleLazyBeaconReport is not documented
- DOC001 `handlers.go:270` function HandleLogin is not documented
- DOC001 `handlers.go:298` function HandleGetConnectedClients is not documented
- DOC001 `handlers.go:318` function HandleIssueCommandLegacy is not documented
- DOC001 `handlers.go:327` function HandleIssueCommand is not documented
- DOC001 `handlers.go:403` function HandleListClients is not documented
- DOC001 `handlers.go:425` function HandleGetResults is not documented
- DOC001 `install.sh:1` module install.sh is not documented
- DOC001 `main.go:1` module main.go is not documented
- DOC001 `schemas.go:1` module schemas.go is not documented
- DOC001 `web/js/dashboard.js:1` module web/js/dashboard.js is not documented
- DOC001 `web/js/dashboard.js:10` function loadDashboard is not documented
- DOC001 `web/js/dashboard.js:36` function loadImplantsList is not documented
- DOC001 `web/js/dashboard.js:62` function openTerminal is not documented
- DOC001 `web/js/dashboard.js:66` function logout is not documented
