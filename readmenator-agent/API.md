# API

## app.py
- `setup_modern_theme` (function) `app.py:73` `def setup_modern_theme()`
- `StatusBar.__init__` (method) `app.py:173` `def __init__(self, parent)`
- `StatusBar.update_status` (method) `app.py:188` `def update_status(self, text, connected)`
- `StatusBar.update_time` (method) `app.py:194` `def update_time(self)`
- `ModernTreeview.__init__` (method) `app.py:200` `def __init__(self, parent, columns, data_loader)`
- `ModernTreeview.refresh_data` (method) `app.py:241` `def refresh_data(self)`
- `ModernTreeview.set_title` (method) `app.py:253` `def set_title(self, title)`
- `ModernConsole.__init__` (method) `app.py:257` `def __init__(self, parent, client_id)`
- `ModernConsole.load_command_history` (method) `app.py:310` `def load_command_history(self)` -- Carga el historial de comandos desde el archivo .log del cliente
- `ModernConsole.send_command` (method) `app.py:333` `def send_command(self, client_id)`
- `ModernConsole.navigate_history_up` (method) `app.py:358` `def navigate_history_up(self, event)` -- Navegar hacia arriba en el historial de comandos
- `ModernConsole.navigate_history_down` (method) `app.py:372` `def navigate_history_down(self, event)` -- Navegar hacia abajo en el historial de comandos
- `ModernConsole.add_text` (method) `app.py:387` `def add_text(self, text, tag)`
- `ImplantCard.__init__` (method) `app.py:392` `def __init__(self, parent, client_id, on_select)`
- `ImplantCard.load_latest_client_info` (method) `app.py:489` `def load_latest_client_info(self)` -- Carga la información más reciente del cliente desde su archivo .log Y su archivo .json de configuración.
- `ImplantCard.update_status_indicator` (method) `app.py:539` `def update_status_indicator(self)` -- Actualiza el indicador de estado basado en la última actividad
- `ImplantCard.on_card_click` (method) `app.py:554` `def on_card_click(self, event)`
- `ImplantCard.open_console` (method) `app.py:558` `def open_console(self)`
- `ImplantCard.open_files` (method) `app.py:562` `def open_files(self)`
- `ImplantCard.open_processes` (method) `app.py:566` `def open_processes(self)`
- `ImplantCard.load_os_image` (method) `app.py:570` `def load_os_image(self, client_id)` -- Cargar imagen del sistema operativo basado en el client_id
- `ImplantCard.toggle_view` (method) `app.py:601` `def toggle_view(self)`
- `ImplantCard.show_table_view` (method) `app.py:611` `def show_table_view(self)`
- `ImplantCard.show_card_view` (method) `app.py:656` `def show_card_view(self)`
- `login` (function) `app.py:662` `def login()`
- `show_notification` (function) `app.py:683` `def show_notification(message, type)` -- Mostrar notificación en el sistema
- `refresh_clients` (function) `app.py:699` `def refresh_clients()`
- `select_client` (function) `app.py:718` `def select_client(client_id)`
- `create_beacon_tab` (function) `app.py:729` `def create_beacon_tab(client_id)` -- Crea una nueva pestaña para un beacon, con subpestañas de Consola e Intel.
- `load_implant_config` (function) `app.py:756` `def load_implant_config(client_id)` -- Carga la configuración del implant desde el archivo JSON.
- `create_intel_tab` (function) `app.py:769` `def create_intel_tab(parent, client_id)` -- Crea la pestaña de Inteligencia/Recon para un beacon específico.
- `create_section_header` (function) `app.py:850` `def create_section_header(parent, title)` -- Crea un encabezado de sección para la pestaña de Intel.
- `load_intel_data` (function) `app.py:857` `def load_intel_data(client_id)` -- Extrae y parsea datos de inteligencia del archivo .log del cliente.
- `is_client_active` (function) `app.py:922` `def is_client_active(client_id)`
- `load_latest_client_info_dict` (function) `app.py:928` `def load_latest_client_info_dict(client_id)`
- `refresh_table_view` (function) `app.py:963` `def refresh_table_view(tree)`
- `create_table_view_frame` (function) `app.py:987` `def create_table_view_frame(parent)`
- `on_table_select` (function) `app.py:1011` `def on_table_select(event)`
- `toggle_global_view` (function) `app.py:1021` `def toggle_global_view()`
- `create_section_header` (function) `app.py:1042` `def create_section_header(parent, title)` -- Crea un encabezado de sección para la pestaña de Intel.
- `load_intel_data` (function) `app.py:1049` `def load_intel_data(client_id)` -- Extrae y parsea datos de inteligencia del archivo .log del cliente.
- `LogHandler.__init__` (method) `app.py:1116` `def __init__(self, log_dir)`
- `LogHandler.on_modified` (method) `app.py:1120` `def on_modified(self, event)`
- `LogHandler.process_log_file` (method) `app.py:1131` `def process_log_file(self, client_id)`
- `process_queue` (function) `app.py:1163` `def process_queue()`
- `start_polling` (function) `app.py:1181` `def start_polling()`
- `stop_polling` (function) `app.py:1190` `def stop_polling()`
- `auto_refresh_clients` (function) `app.py:1197` `def auto_refresh_clients()`
- `load_implants_data` (function) `app.py:1206` `def load_implants_data()`
- `load_banners_data` (function) `app.py:1218` `def load_banners_data()`
- `load_access_log` (function) `app.py:1226` `def load_access_log()`
- `upload_file` (function) `app.py:1244` `def upload_file()`
- `create_modern_ui` (function) `app.py:1265` `def create_modern_ui()`
- `configure_canvas_width` (function) `app.py:1292` `def configure_canvas_width(event)`
- `configure_scroll_region` (function) `app.py:1342` `def configure_scroll_region(event)`
- `create_tools_grid` (function) `app.py:1427` `def create_tools_grid(parent)` -- Crear grid de herramientas
- `create_tool_card` (function) `app.py:1479` `def create_tool_card(parent, tool)` -- Crear card de herramienta
- `create_modern_menu` (function) `app.py:1503` `def create_modern_menu()` -- Crear menú moderno
- `setup_keyboard_shortcuts` (function) `app.py:1541` `def setup_keyboard_shortcuts()` -- Configurar atajos de teclado
- `export_logs` (function) `app.py:1551` `def export_logs()` -- Exportar logs a archivo
- `manage_payloads` (function) `app.py:1586` `def manage_payloads()` -- Ventana de gestión de payloads
- `show_statistics` (function) `app.py:1626` `def show_statistics()` -- Mostrar ventana de estadísticas
- `show_settings` (function) `app.py:1668` `def show_settings()` -- Mostrar ventana de configuración
- `show_help` (function) `app.py:1721` `def show_help()` -- Mostrar ayuda
- `show_about` (function) `app.py:1792` `def show_about()` -- Mostrar información del programa
- `on_closing` (function) `app.py:1804` `def on_closing()` -- Manejar cierre de aplicación
- `main` (function) `app.py:1811` `def main()` -- Función principal

## beacon_sessions.go
- `NewBeaconSessionStore` (function) `beacon_sessions.go:34` `func NewBeaconSessionStore(`
- `sweep` (function) `beacon_sessions.go:38` `func (s *BeaconSessionStore) sweep(`
- `Create` (function) `beacon_sessions.go:46` `func (s *BeaconSessionStore) Create(`
- `getLocked` (function) `beacon_sessions.go:76` `func (s *BeaconSessionStore) getLocked(`
- `get` (function) `beacon_sessions.go:88` `func (s *BeaconSessionStore) get(`
- `Keys` (function) `beacon_sessions.go:94` `func (s *BeaconSessionStore) Keys(`
- `BindClient` (function) `beacon_sessions.go:102` `func (s *BeaconSessionStore) BindClient(`
- `SealToBeacon` (function) `beacon_sessions.go:119` `func (s *BeaconSessionStore) SealToBeacon(`
- `OpenFromBeacon` (function) `beacon_sessions.go:130` `func (s *BeaconSessionStore) OpenFromBeacon(`
- `Drop` (function) `beacon_sessions.go:140` `func (s *BeaconSessionStore) Drop(`
- `EncodeHandshakeResponse` (function) `beacon_sessions.go:146` `func EncodeHandshakeResponse(`
- `BeaconNewCounter` (function) `beacon_sessions.go:155` `func BeaconNewCounter(`

## crypto.go
- `base64DecodeStrict` (function) `crypto.go:51` `func base64DecodeStrict(`
- `Respond` (function) `crypto.go:58` `func (r *BeaconHybridResponder) Respond(`
- `deriveBeaconSessionKeys` (function) `crypto.go:114` `func deriveBeaconSessionKeys(`
- `keyFor` (function) `crypto.go:138` `func (k *BeaconSessionKeys) keyFor(`
- `BeaconSealFrame` (function) `crypto.go:152` `func BeaconSealFrame(`
- `NewBeaconReplayWindow` (function) `crypto.go:185` `func NewBeaconReplayWindow(`
- `Accepts` (function) `crypto.go:192` `func (w *BeaconReplayWindow) Accepts(`
- `Remember` (function) `crypto.go:206` `func (w *BeaconReplayWindow) Remember(`
- `BeaconOpenFrame` (function) `crypto.go:227` `func BeaconOpenFrame(`

## handlers.go
- `RegisterC2Routes` (function) `handlers.go:46` `func RegisterC2Routes(`
- `HandleBeaconHandshake` (function) `handlers.go:87` `func HandleBeaconHandshake(`
- `HandleLazyBeaconPoll` (function) `handlers.go:111` `func HandleLazyBeaconPoll(`
- `HandleLazyBeaconReport` (function) `handlers.go:139` `func HandleLazyBeaconReport(`
- `touchClient` (function) `handlers.go:173` `func touchClient(`
- `pendingCommand` (function) `handlers.go:197` `func pendingCommand(`
- `recordResult` (function) `handlers.go:214` `func recordResult(`
- `HandleLogin` (function) `handlers.go:270` `func HandleLogin(`
- `HandleGetConnectedClients` (function) `handlers.go:298` `func HandleGetConnectedClients(`
- `HandleIssueCommandLegacy` (function) `handlers.go:318` `func HandleIssueCommandLegacy(`
- `HandleIssueCommand` (function) `handlers.go:327` `func HandleIssueCommand(`
- `enqueueCommand` (function) `handlers.go:341` `func enqueueCommand(`
- `writeLogCSV` (function) `handlers.go:360` `func writeLogCSV(`
- `HandleListClients` (function) `handlers.go:403` `func HandleListClients(`
- `HandleGetResults` (function) `handlers.go:425` `func HandleGetResults(`
- `truncate` (function) `handlers.go:455` `func truncate(`

## main.go
- `main` (function) `main.go:13` `func main(`

## schemas.go
- `InitializeCollections` (function) `schemas.go:10` `func InitializeCollections(` -- InitializeCollections crea las colecciones necesarias si no existen Usando la API de PocketBase v0.31.0

## web/js/dashboard.js
- `loadDashboard` (function) `web/js/dashboard.js:10`
- `loadImplantsList` (function) `web/js/dashboard.js:36`
- `openTerminal` (function) `web/js/dashboard.js:62`
- `logout` (function) `web/js/dashboard.js:66`
