# `app`

> Source: [app.py:1](../../app.py#L1) | language `py` | coverage 36.8% | [API index](../index.md)

app.py

Autor: Gris Iscomeback
Correo electrónico: grisiscomeback[at]gmail[dot]com
Fecha de creación: xx/xx/xxxx
Licencia: GPL v3

Descripción:

## Contents

- **Classes:** [`StatusBar`](#statusbar), [`ModernTreeview`](#moderntreeview), [`ModernConsole`](#modernconsole), [`ImplantCard`](#implantcard), [`LogHandler`](#loghandler)
- **Functions:** [`setup_modern_theme`](#setup_modern_theme), [`login`](#login), [`show_notification`](#show_notification), [`refresh_clients`](#refresh_clients), [`select_client`](#select_client), [`create_beacon_tab`](#create_beacon_tab), [`load_implant_config`](#load_implant_config), [`create_intel_tab`](#create_intel_tab), [`create_section_header`](#create_section_header), [`load_intel_data`](#load_intel_data), [`is_client_active`](#is_client_active), [`load_latest_client_info_dict`](#load_latest_client_info_dict), [`refresh_table_view`](#refresh_table_view), [`create_table_view_frame`](#create_table_view_frame), [`toggle_global_view`](#toggle_global_view), [`create_section_header`](#create_section_header), [`load_intel_data`](#load_intel_data), [`process_queue`](#process_queue), [`start_polling`](#start_polling), [`stop_polling`](#stop_polling), [`auto_refresh_clients`](#auto_refresh_clients), [`load_implants_data`](#load_implants_data), [`load_banners_data`](#load_banners_data), [`load_access_log`](#load_access_log), [`upload_file`](#upload_file), [`create_modern_ui`](#create_modern_ui), [`create_tools_grid`](#create_tools_grid), [`create_tool_card`](#create_tool_card), [`create_modern_menu`](#create_modern_menu), [`setup_keyboard_shortcuts`](#setup_keyboard_shortcuts), [`export_logs`](#export_logs), [`manage_payloads`](#manage_payloads), [`show_statistics`](#show_statistics), [`show_settings`](#show_settings), [`show_help`](#show_help), [`show_about`](#show_about), [`on_closing`](#on_closing), [`main`](#main)
- **Constants:** [`API_BASE`](#api_base), [`USERNAME`](#username), [`PASSWORD`](#password), [`SESSIONS_DIR`](#sessions_dir), [`LOG_DIR`](#log_dir), [`COLORS`](#colors)

## Type Diagram

```mermaid
classDiagram
    direction LR
    class StatusBar
    StatusBar : __init__()
    StatusBar : update_status()
    StatusBar : update_time()
    class ModernTreeview
    ModernTreeview : __init__()
    ModernTreeview : refresh_data()
    ModernTreeview : set_title()
    class ModernConsole
    ModernConsole : __init__()
    ModernConsole : load_command_history()
    ModernConsole : send_command()
    ModernConsole : navigate_history_up()
    ModernConsole : navigate_history_down()
    ModernConsole : add_text()
    class ImplantCard
    ImplantCard : __init__()
    ImplantCard : load_latest_client_info()
    ImplantCard : update_status_indicator()
    ImplantCard : on_card_click()
    ImplantCard : open_console()
    ImplantCard : open_files()
    ImplantCard : open_processes()
    ImplantCard : load_os_image()
    ImplantCard : toggle_view()
    ImplantCard : show_table_view()
    ImplantCard : show_card_view()
    class LogHandler
    LogHandler : __init__()
    LogHandler : on_modified()
    LogHandler : process_log_file()
```

## Call Graph

Solid arrows stay in this module, dashed arrows leave it.

```mermaid
flowchart LR
    n_app_py__StatusBar___init__(["StatusBar.__init__"])
    n_app_py__StatusBar_update_time(["StatusBar.update_time"])
    n_app_py__ModernTreeview___init__(["ModernTreeview.__init__"])
    n_app_py__ModernTreeview_refresh_data(["ModernTreeview.refresh_data"])
    n_app_py__ModernConsole___init__(["ModernConsole.__init__"])
    n_app_py__ModernConsole_load_command_history(["ModernConsole.load_command_history"])
    n_app_py__ModernConsole_send_command(["ModernConsole.send_command"])
    n_app_py__ModernConsole_add_text(["ModernConsole.add_text"])
    n_app_py__ImplantCard___init__(["ImplantCard.__init__"])
    n_app_py__ImplantCard_load_latest_client_info(["ImplantCard.load_latest_client_info"])
    n_app_py__ImplantCard_load_os_image(["ImplantCard.load_os_image"])
    n_app_py__ImplantCard_update_status_indicator(["ImplantCard.update_status_indicator"])
    n_app_py__ImplantCard_toggle_view(["ImplantCard.toggle_view"])
    n_app_py__ImplantCard_show_card_view(["ImplantCard.show_card_view"])
    n_app_py__ImplantCard_show_table_view(["ImplantCard.show_table_view"])
    n_app_py__login(["login"])
    n_app_py__refresh_clients(["refresh_clients"])
    n_app_py__show_notification(["show_notification"])
    n_app_py__start_polling(["start_polling"])
    n_app_py__select_client(["select_client"])
    n_app_py__create_beacon_tab(["create_beacon_tab"])
    n_app_py__create_intel_tab(["create_intel_tab"])
    n_app_py__create_section_header(["create_section_header"])
    n_app_py__load_implant_config(["load_implant_config"])
    n_app_py__load_intel_data(["load_intel_data"])
    n_app_py__refresh_table_view(["refresh_table_view"])
    n_app_py__is_client_active(["is_client_active"])
    n_app_py__load_latest_client_info_dict(["load_latest_client_info_dict"])
    n_app_py__StatusBar___init__ --> n_app_py__StatusBar_update_time
    n_app_py__ModernTreeview___init__ --> n_app_py__ModernTreeview_refresh_data
    n_app_py__ModernConsole___init__ --> n_app_py__ModernConsole_load_command_history
    n_app_py__ModernConsole___init__ --> n_app_py__ModernConsole_send_command
    n_app_py__ModernConsole_send_command --> n_app_py__ModernConsole_add_text
    n_app_py__ImplantCard___init__ --> n_app_py__ImplantCard_load_latest_client_info
    n_app_py__ImplantCard___init__ --> n_app_py__ImplantCard_load_os_image
    n_app_py__ImplantCard___init__ --> n_app_py__ImplantCard_update_status_indicator
    n_app_py__ImplantCard_toggle_view --> n_app_py__ImplantCard_show_card_view
    n_app_py__ImplantCard_toggle_view --> n_app_py__ImplantCard_show_table_view
    n_app_py__login --> n_app_py__refresh_clients
    n_app_py__login --> n_app_py__show_notification
    n_app_py__login --> n_app_py__start_polling
    n_app_py__refresh_clients --> n_app_py__ImplantCard___init__
    n_app_py__refresh_clients --> n_app_py__show_notification
    n_app_py__select_client --> n_app_py__create_beacon_tab
    n_app_py__select_client --> n_app_py__show_notification
    n_app_py__create_beacon_tab --> n_app_py__ModernConsole___init__
    n_app_py__create_beacon_tab --> n_app_py__create_intel_tab
    n_app_py__create_intel_tab --> n_app_py__create_section_header
    n_app_py__create_intel_tab --> n_app_py__load_implant_config
    n_app_py__create_intel_tab --> n_app_py__load_intel_data
    n_app_py__refresh_table_view --> n_app_py__is_client_active
    n_app_py__refresh_table_view --> n_app_py__load_latest_client_info_dict
```

## Classes

<a id="statusbar"></a>

### `StatusBar`

`class` | [app.py:172](../../app.py#L172)

```python
class StatusBar(ttk.Frame)
```

Bases: `ttk.Frame`

**Members**

| Member | Kind | Summary |
|---|---|---|
| [`__init__`](#statusbar-__init__) | constructor |  |
| [`update_status`](#statusbar-update_status) | method |  |
| [`update_time`](#statusbar-update_time) | method |  |

<a id="statusbar-__init__"></a>

#### `StatusBar.__init__`

`constructor` | [app.py:173](../../app.py#L173)

```python
def __init__(self, parent)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |

*Calls:* [`StatusBar.update_time`](#statusbar-update_time)

*Called by:* [`create_modern_ui`](#create_modern_ui)

<a id="statusbar-update_status"></a>

#### `StatusBar.update_status`

`method` | [app.py:188](../../app.py#L188)

```python
def update_status(self, text, connected=False)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `text` |  |  |  |
| `connected` |  | `False` |  |

<a id="statusbar-update_time"></a>

#### `StatusBar.update_time`

`method` | [app.py:194](../../app.py#L194)

```python
def update_time(self)
```

*Called by:* [`StatusBar.__init__`](#statusbar-__init__)

---

<a id="moderntreeview"></a>

### `ModernTreeview`

`class` | [app.py:199](../../app.py#L199)

```python
class ModernTreeview(ttk.Frame)
```

Bases: `ttk.Frame`

**Members**

| Member | Kind | Summary |
|---|---|---|
| [`__init__`](#moderntreeview-__init__) | constructor |  |
| [`refresh_data`](#moderntreeview-refresh_data) | method |  |
| [`set_title`](#moderntreeview-set_title) | method |  |

<a id="moderntreeview-__init__"></a>

#### `ModernTreeview.__init__`

`constructor` | [app.py:200](../../app.py#L200)

```python
def __init__(self, parent, columns, data_loader=None)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |
| `columns` |  |  |  |
| `data_loader` |  | `None` |  |

*Calls:* [`ModernTreeview.refresh_data`](#moderntreeview-refresh_data)

*Called by:* [`create_modern_ui`](#create_modern_ui)

<a id="moderntreeview-refresh_data"></a>

#### `ModernTreeview.refresh_data`

`method` | [app.py:241](../../app.py#L241)

```python
def refresh_data(self)
```

*Called by:* [`ModernTreeview.__init__`](#moderntreeview-__init__)

<a id="moderntreeview-set_title"></a>

#### `ModernTreeview.set_title`

`method` | [app.py:253](../../app.py#L253)

```python
def set_title(self, title)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `title` |  |  |  |

*Called by:* [`create_modern_ui`](#create_modern_ui)

---

<a id="modernconsole"></a>

### `ModernConsole`

`class` | [app.py:256](../../app.py#L256)

```python
class ModernConsole(ttk.Frame)
```

Bases: `ttk.Frame`

**Members**

| Member | Kind | Summary |
|---|---|---|
| [`__init__`](#modernconsole-__init__) | constructor |  |
| [`load_command_history`](#modernconsole-load_command_history) | method | Carga el historial de comandos desde el archivo .log del cliente |
| [`send_command`](#modernconsole-send_command) | method |  |
| [`navigate_history_up`](#modernconsole-navigate_history_up) | method | Navegar hacia arriba en el historial de comandos |
| [`navigate_history_down`](#modernconsole-navigate_history_down) | method | Navegar hacia abajo en el historial de comandos |
| [`add_text`](#modernconsole-add_text) | method |  |

<a id="modernconsole-__init__"></a>

#### `ModernConsole.__init__`

`constructor` | [app.py:257](../../app.py#L257)

```python
def __init__(self, parent, client_id=None)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |
| `client_id` |  | `None` |  |

*Calls:* [`ModernConsole.load_command_history`](#modernconsole-load_command_history), [`ModernConsole.send_command`](#modernconsole-send_command)

*Called by:* [`create_beacon_tab`](#create_beacon_tab), [`create_modern_ui`](#create_modern_ui)

<a id="modernconsole-load_command_history"></a>

#### `ModernConsole.load_command_history`

`method` | [app.py:310](../../app.py#L310)

```python
def load_command_history(self)
```

Carga el historial de comandos desde el archivo .log del cliente

*Called by:* [`ModernConsole.__init__`](#modernconsole-__init__)

<a id="modernconsole-send_command"></a>

#### `ModernConsole.send_command`

`method` | [app.py:333](../../app.py#L333)

```python
def send_command(self, client_id)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Calls:* [`ModernConsole.add_text`](#modernconsole-add_text)

*Called by:* [`ModernConsole.__init__`](#modernconsole-__init__)

<a id="modernconsole-navigate_history_up"></a>

#### `ModernConsole.navigate_history_up`

`method` | [app.py:358](../../app.py#L358)

```python
def navigate_history_up(self, event)
```

Navegar hacia arriba en el historial de comandos

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `event` |  |  |  |

<a id="modernconsole-navigate_history_down"></a>

#### `ModernConsole.navigate_history_down`

`method` | [app.py:372](../../app.py#L372)

```python
def navigate_history_down(self, event)
```

Navegar hacia abajo en el historial de comandos

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `event` |  |  |  |

<a id="modernconsole-add_text"></a>

#### `ModernConsole.add_text`

`method` | [app.py:387](../../app.py#L387)

```python
def add_text(self, text, tag=None)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `text` |  |  |  |
| `tag` |  | `None` |  |

*Called by:* [`ModernConsole.send_command`](#modernconsole-send_command)

---

<a id="implantcard"></a>

### `ImplantCard`

`class` | [app.py:391](../../app.py#L391)

```python
class ImplantCard(ttk.Frame)
```

Bases: `ttk.Frame`

**Members**

| Member | Kind | Summary |
|---|---|---|
| [`__init__`](#implantcard-__init__) | constructor |  |
| [`load_latest_client_info`](#implantcard-load_latest_client_info) | method | Carga la información más reciente del cliente desde su archivo .log Y su archivo .json de configuración. |
| [`update_status_indicator`](#implantcard-update_status_indicator) | method | Actualiza el indicador de estado basado en la última actividad |
| [`on_card_click`](#implantcard-on_card_click) | method |  |
| [`open_console`](#implantcard-open_console) | method |  |
| [`open_files`](#implantcard-open_files) | method |  |
| [`open_processes`](#implantcard-open_processes) | method |  |
| [`load_os_image`](#implantcard-load_os_image) | method | Cargar imagen del sistema operativo basado en el client_id |
| [`toggle_view`](#implantcard-toggle_view) | method |  |
| [`show_table_view`](#implantcard-show_table_view) | method |  |
| [`show_card_view`](#implantcard-show_card_view) | method |  |

<a id="implantcard-__init__"></a>

#### `ImplantCard.__init__`

`constructor` | [app.py:392](../../app.py#L392)

```python
def __init__(self, parent, client_id, on_select=None)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |
| `client_id` |  |  |  |
| `on_select` |  | `None` |  |

*Calls:* [`ImplantCard.load_latest_client_info`](#implantcard-load_latest_client_info), [`ImplantCard.load_os_image`](#implantcard-load_os_image), [`ImplantCard.update_status_indicator`](#implantcard-update_status_indicator)

*Called by:* [`refresh_clients`](#refresh_clients)

<a id="implantcard-load_latest_client_info"></a>

#### `ImplantCard.load_latest_client_info`

`method` | [app.py:489](../../app.py#L489)

```python
def load_latest_client_info(self)
```

Carga la información más reciente del cliente desde su archivo .log Y su archivo .json de configuración.

*Called by:* [`ImplantCard.__init__`](#implantcard-__init__)

<a id="implantcard-update_status_indicator"></a>

#### `ImplantCard.update_status_indicator`

`method` | [app.py:539](../../app.py#L539)

```python
def update_status_indicator(self)
```

Actualiza el indicador de estado basado en la última actividad

*Called by:* [`ImplantCard.__init__`](#implantcard-__init__)

<a id="implantcard-on_card_click"></a>

#### `ImplantCard.on_card_click`

`method` | [app.py:554](../../app.py#L554)

```python
def on_card_click(self, event)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `event` |  |  |  |

<a id="implantcard-open_console"></a>

#### `ImplantCard.open_console`

`method` | [app.py:558](../../app.py#L558)

```python
def open_console(self)
```

<a id="implantcard-open_files"></a>

#### `ImplantCard.open_files`

`method` | [app.py:562](../../app.py#L562)

```python
def open_files(self)
```

<a id="implantcard-open_processes"></a>

#### `ImplantCard.open_processes`

`method` | [app.py:566](../../app.py#L566)

```python
def open_processes(self)
```

<a id="implantcard-load_os_image"></a>

#### `ImplantCard.load_os_image`

`method` | [app.py:570](../../app.py#L570)

```python
def load_os_image(self, client_id)
```

Cargar imagen del sistema operativo basado en el client_id

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Called by:* [`ImplantCard.__init__`](#implantcard-__init__)

<a id="implantcard-toggle_view"></a>

#### `ImplantCard.toggle_view`

`method` | [app.py:601](../../app.py#L601)

```python
def toggle_view(self)
```

*Calls:* [`ImplantCard.show_card_view`](#implantcard-show_card_view), [`ImplantCard.show_table_view`](#implantcard-show_table_view)

<a id="implantcard-show_table_view"></a>

#### `ImplantCard.show_table_view`

`method` | [app.py:611](../../app.py#L611)

```python
def show_table_view(self)
```

*Called by:* [`ImplantCard.toggle_view`](#implantcard-toggle_view)

<a id="implantcard-show_card_view"></a>

#### `ImplantCard.show_card_view`

`method` | [app.py:656](../../app.py#L656)

```python
def show_card_view(self)
```

*Called by:* [`ImplantCard.toggle_view`](#implantcard-toggle_view)

---

<a id="loghandler"></a>

### `LogHandler`

`class` | [app.py:1115](../../app.py#L1115)

```python
class LogHandler(FileSystemEventHandler)
```

Bases: `FileSystemEventHandler`

**Members**

| Member | Kind | Summary |
|---|---|---|
| [`__init__`](#loghandler-__init__) | constructor |  |
| [`on_modified`](#loghandler-on_modified) | method |  |
| [`process_log_file`](#loghandler-process_log_file) | method |  |

<a id="loghandler-__init__"></a>

#### `LogHandler.__init__`

`constructor` | [app.py:1116](../../app.py#L1116)

```python
def __init__(self, log_dir)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `log_dir` |  |  |  |

*Called by:* [`start_polling`](#start_polling)

<a id="loghandler-on_modified"></a>

#### `LogHandler.on_modified`

`method` | [app.py:1120](../../app.py#L1120)

```python
def on_modified(self, event)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `event` |  |  |  |

*Calls:* [`LogHandler.process_log_file`](#loghandler-process_log_file)

<a id="loghandler-process_log_file"></a>

#### `LogHandler.process_log_file`

`method` | [app.py:1131](../../app.py#L1131)

```python
def process_log_file(self, client_id)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Called by:* [`LogHandler.on_modified`](#loghandler-on_modified)

---

## Functions

<a id="setup_modern_theme"></a>

### `setup_modern_theme`

`function` | [app.py:73](../../app.py#L73)

```python
def setup_modern_theme()
```

*Called by:* [`create_modern_ui`](#create_modern_ui)

---

<a id="login"></a>

### `login`

`function` | [app.py:662](../../app.py#L662)

```python
def login()
```

*Calls:* [`refresh_clients`](#refresh_clients), [`show_notification`](#show_notification), [`start_polling`](#start_polling)

*Called by:* [`setup_keyboard_shortcuts`](#setup_keyboard_shortcuts)

---

<a id="show_notification"></a>

### `show_notification`

`function` | [app.py:683](../../app.py#L683)

```python
def show_notification(message, type='info')
```

Mostrar notificación en el sistema

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `message` |  |  |  |
| `type` |  | `'info'` |  |

*Called by:* [`create_modern_ui`](#create_modern_ui), [`export_logs`](#export_logs), [`load_access_log`](#load_access_log), [`load_banners_data`](#load_banners_data), [`load_implants_data`](#load_implants_data), [`login`](#login), [`process_queue`](#process_queue), [`refresh_clients`](#refresh_clients), [`refresh_table_view`](#refresh_table_view), [`select_client`](#select_client), [`upload_file`](#upload_file)

---

<a id="refresh_clients"></a>

### `refresh_clients`

`function` | [app.py:699](../../app.py#L699)

```python
def refresh_clients()
```

*Calls:* [`ImplantCard.__init__`](#implantcard-__init__), [`show_notification`](#show_notification)

*Called by:* [`login`](#login), [`setup_keyboard_shortcuts`](#setup_keyboard_shortcuts), [`toggle_global_view`](#toggle_global_view)

---

<a id="select_client"></a>

### `select_client`

`function` | [app.py:718](../../app.py#L718)

```python
def select_client(client_id)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Calls:* [`create_beacon_tab`](#create_beacon_tab), [`show_notification`](#show_notification)

*Called by:* [`create_table_view_frame`](#create_table_view_frame)

---

<a id="create_beacon_tab"></a>

### `create_beacon_tab`

`function` | [app.py:729](../../app.py#L729)

```python
def create_beacon_tab(client_id)
```

Crea una nueva pestaña para un beacon, con subpestañas de Consola e Intel.

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Calls:* [`ModernConsole.__init__`](#modernconsole-__init__), [`create_intel_tab`](#create_intel_tab)

*Called by:* [`select_client`](#select_client)

---

<a id="load_implant_config"></a>

### `load_implant_config`

`function` | [app.py:756](../../app.py#L756)

```python
def load_implant_config(client_id)
```

Carga la configuración del implant desde el archivo JSON.

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Called by:* [`create_intel_tab`](#create_intel_tab)

---

<a id="create_intel_tab"></a>

### `create_intel_tab`

`function` | [app.py:769](../../app.py#L769)

```python
def create_intel_tab(parent, client_id)
```

Crea la pestaña de Inteligencia/Recon para un beacon específico.

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |
| `client_id` |  |  |  |

*Calls:* [`create_section_header`](#create_section_header), [`load_implant_config`](#load_implant_config), [`load_intel_data`](#load_intel_data)

*Called by:* [`create_beacon_tab`](#create_beacon_tab)

---

<a id="create_section_header"></a>

### `create_section_header`

`function` | [app.py:1042](../../app.py#L1042)

```python
def create_section_header(parent, title)
```

Crea un encabezado de sección para la pestaña de Intel.

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |
| `title` |  |  |  |

*Called by:* [`create_intel_tab`](#create_intel_tab)

---

<a id="load_intel_data"></a>

### `load_intel_data`

`function` | [app.py:1049](../../app.py#L1049)

```python
def load_intel_data(client_id)
```

Extrae y parsea datos de inteligencia del archivo .log del cliente.

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Called by:* [`create_intel_tab`](#create_intel_tab)

---

<a id="is_client_active"></a>

### `is_client_active`

`function` | [app.py:922](../../app.py#L922)

```python
def is_client_active(client_id)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Called by:* [`refresh_table_view`](#refresh_table_view)

---

<a id="load_latest_client_info_dict"></a>

### `load_latest_client_info_dict`

`function` | [app.py:928](../../app.py#L928)

```python
def load_latest_client_info_dict(client_id)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Called by:* [`refresh_table_view`](#refresh_table_view)

---

<a id="refresh_table_view"></a>

### `refresh_table_view`

`function` | [app.py:963](../../app.py#L963)

```python
def refresh_table_view(tree)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `tree` |  |  |  |

*Calls:* [`is_client_active`](#is_client_active), [`load_latest_client_info_dict`](#load_latest_client_info_dict), [`show_notification`](#show_notification)

*Called by:* [`create_table_view_frame`](#create_table_view_frame)

---

<a id="create_table_view_frame"></a>

### `create_table_view_frame`

`function` | [app.py:987](../../app.py#L987)

```python
def create_table_view_frame(parent)
```

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |

*Calls:* [`refresh_table_view`](#refresh_table_view), [`select_client`](#select_client)

*Called by:* [`toggle_global_view`](#toggle_global_view)

---

<a id="toggle_global_view"></a>

### `toggle_global_view`

`function` | [app.py:1021](../../app.py#L1021)

```python
def toggle_global_view()
```

*Calls:* [`create_table_view_frame`](#create_table_view_frame), [`refresh_clients`](#refresh_clients)

---

<a id="create_section_header"></a>

### `create_section_header`

`function` | [app.py:1042](../../app.py#L1042)

```python
def create_section_header(parent, title)
```

Crea un encabezado de sección para la pestaña de Intel.

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |
| `title` |  |  |  |

*Called by:* [`create_intel_tab`](#create_intel_tab)

---

<a id="load_intel_data"></a>

### `load_intel_data`

`function` | [app.py:1049](../../app.py#L1049)

```python
def load_intel_data(client_id)
```

Extrae y parsea datos de inteligencia del archivo .log del cliente.

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `client_id` |  |  |  |

*Called by:* [`create_intel_tab`](#create_intel_tab)

---

<a id="process_queue"></a>

### `process_queue`

`function` | [app.py:1163](../../app.py#L1163)

```python
def process_queue()
```

*Calls:* [`show_notification`](#show_notification)

---

<a id="start_polling"></a>

### `start_polling`

`function` | [app.py:1181](../../app.py#L1181)

```python
def start_polling()
```

*Calls:* [`LogHandler.__init__`](#loghandler-__init__)

*Called by:* [`login`](#login)

---

<a id="stop_polling"></a>

### `stop_polling`

`function` | [app.py:1190](../../app.py#L1190)

```python
def stop_polling()
```

*Called by:* [`on_closing`](#on_closing)

---

<a id="auto_refresh_clients"></a>

### `auto_refresh_clients`

`function` | [app.py:1197](../../app.py#L1197)

```python
def auto_refresh_clients()
```

---

<a id="load_implants_data"></a>

### `load_implants_data`

`function` | [app.py:1206](../../app.py#L1206)

```python
def load_implants_data()
```

*Calls:* [`show_notification`](#show_notification)

---

<a id="load_banners_data"></a>

### `load_banners_data`

`function` | [app.py:1218](../../app.py#L1218)

```python
def load_banners_data()
```

*Calls:* [`show_notification`](#show_notification)

---

<a id="load_access_log"></a>

### `load_access_log`

`function` | [app.py:1226](../../app.py#L1226)

```python
def load_access_log()
```

*Calls:* [`show_notification`](#show_notification)

---

<a id="upload_file"></a>

### `upload_file`

`function` | [app.py:1244](../../app.py#L1244)

```python
def upload_file()
```

*Calls:* [`show_notification`](#show_notification)

*Called by:* [`setup_keyboard_shortcuts`](#setup_keyboard_shortcuts)

---

<a id="create_modern_ui"></a>

### `create_modern_ui`

`function` | [app.py:1265](../../app.py#L1265)

```python
def create_modern_ui()
```

*Calls:* [`ModernConsole.__init__`](#modernconsole-__init__), [`ModernTreeview.__init__`](#moderntreeview-__init__), [`ModernTreeview.set_title`](#moderntreeview-set_title), [`StatusBar.__init__`](#statusbar-__init__), [`create_modern_menu`](#create_modern_menu), [`create_tools_grid`](#create_tools_grid), [`setup_keyboard_shortcuts`](#setup_keyboard_shortcuts), [`setup_modern_theme`](#setup_modern_theme), [`show_notification`](#show_notification)

*Called by:* [`main`](#main)

---

<a id="create_tools_grid"></a>

### `create_tools_grid`

`function` | [app.py:1427](../../app.py#L1427)

```python
def create_tools_grid(parent)
```

Crear grid de herramientas

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |

*Calls:* [`create_tool_card`](#create_tool_card)

*Called by:* [`create_modern_ui`](#create_modern_ui)

---

<a id="create_tool_card"></a>

### `create_tool_card`

`function` | [app.py:1479](../../app.py#L1479)

```python
def create_tool_card(parent, tool)
```

Crear card de herramienta

**Parameters**

| Name | Type | Default | Description |
|---|---|---|---|
| `parent` |  |  |  |
| `tool` |  |  |  |

*Called by:* [`create_tools_grid`](#create_tools_grid)

---

<a id="create_modern_menu"></a>

### `create_modern_menu`

`function` | [app.py:1503](../../app.py#L1503)

```python
def create_modern_menu()
```

Crear menú moderno

*Called by:* [`create_modern_ui`](#create_modern_ui)

---

<a id="setup_keyboard_shortcuts"></a>

### `setup_keyboard_shortcuts`

`function` | [app.py:1541](../../app.py#L1541)

```python
def setup_keyboard_shortcuts()
```

Configurar atajos de teclado

*Calls:* [`export_logs`](#export_logs), [`login`](#login), [`on_closing`](#on_closing), [`refresh_clients`](#refresh_clients), [`upload_file`](#upload_file)

*Called by:* [`create_modern_ui`](#create_modern_ui)

---

<a id="export_logs"></a>

### `export_logs`

`function` | [app.py:1551](../../app.py#L1551)

```python
def export_logs()
```

Exportar logs a archivo

*Calls:* [`show_notification`](#show_notification)

*Called by:* [`setup_keyboard_shortcuts`](#setup_keyboard_shortcuts)

---

<a id="manage_payloads"></a>

### `manage_payloads`

`function` | [app.py:1586](../../app.py#L1586)

```python
def manage_payloads()
```

Ventana de gestión de payloads

---

<a id="show_statistics"></a>

### `show_statistics`

`function` | [app.py:1626](../../app.py#L1626)

```python
def show_statistics()
```

Mostrar ventana de estadísticas

---

<a id="show_settings"></a>

### `show_settings`

`function` | [app.py:1668](../../app.py#L1668)

```python
def show_settings()
```

Mostrar ventana de configuración

---

<a id="show_help"></a>

### `show_help`

`function` | [app.py:1721](../../app.py#L1721)

```python
def show_help()
```

Mostrar ayuda

---

<a id="show_about"></a>

### `show_about`

`function` | [app.py:1792](../../app.py#L1792)

```python
def show_about()
```

Mostrar información del programa

---

<a id="on_closing"></a>

### `on_closing`

`function` | [app.py:1804](../../app.py#L1804)

```python
def on_closing()
```

Manejar cierre de aplicación

*Calls:* [`stop_polling`](#stop_polling)

*Called by:* [`setup_keyboard_shortcuts`](#setup_keyboard_shortcuts)

---

<a id="main"></a>

### `main`

`function` | [app.py:1811](../../app.py#L1811)

```python
def main()
```

Función principal

*Calls:* [`create_modern_ui`](#create_modern_ui)

---

## Constants

<a id="api_base"></a>

### `API_BASE`

`constant` | [app.py:29](../../app.py#L29)

```python
API_BASE = 'https://127.0.0.1:4444'
```

---

<a id="username"></a>

### `USERNAME`

`constant` | [app.py:30](../../app.py#L30)

```python
USERNAME = 'LazyOwn@local.local'
```

---

<a id="password"></a>

### `PASSWORD`

`constant` | [app.py:31](../../app.py#L31)

```python
PASSWORD = 'LazyOwn'
```

---

<a id="sessions_dir"></a>

### `SESSIONS_DIR`

`constant` | [app.py:32](../../app.py#L32)

```python
SESSIONS_DIR = './sessions'
```

---

<a id="log_dir"></a>

### `LOG_DIR`

`constant` | [app.py:33](../../app.py#L33)

```python
LOG_DIR = SESSIONS_DIR
```

---

<a id="colors"></a>

### `COLORS`

`constant` | [app.py:56](../../app.py#L56)

```python
COLORS
```

---
