# Concepts

Nouns map atomically to file sets (EXTRACTED); verbs aggregate structural edges (INFERRED).

- `beacon` | files=4 | mentions=23 | `app.py`, `beacon_sessions.go`, `crypto.go`, `handlers.go`
- `open` | files=4 | mentions=6 | `app.py`, `beacon_sessions.go`, `crypto.go`, `web/js/dashboard.js`
- `client` | files=3 | mentions=7 | `app.py`, `beacon_sessions.go`, `handlers.go`
- `handshake` | files=3 | mentions=3 | `beacon_sessions.go`, `crypto.go`, `handlers.go`
- `load` | files=2 | mentions=12 | `app.py`, `web/js/dashboard.js`
- `create` | files=2 | mentions=10 | `app.py`, `beacon_sessions.go`
- `log` | files=2 | mentions=8 | `app.py`, `handlers.go`
- `command` | files=2 | mentions=6 | `app.py`, `handlers.go`
- `crea` | files=2 | mentions=5 | `app.py`, `schemas.go`
- `session` | files=2 | mentions=5 | `beacon_sessions.go`, `crypto.go`
- `clients` | files=2 | mentions=4 | `app.py`, `handlers.go`
- `get` | files=2 | mentions=4 | `beacon_sessions.go`, `handlers.go`
- `frame` | files=2 | mentions=3 | `app.py`, `crypto.go`
- `keys` | files=2 | mentions=3 | `beacon_sessions.go`, `crypto.go`
- `new` | files=2 | mentions=3 | `beacon_sessions.go`, `crypto.go`
- `implants` | files=2 | mentions=2 | `app.py`, `web/js/dashboard.js`
- `list` | files=2 | mentions=2 | `handlers.go`, `web/js/dashboard.js`
- `login` | files=2 | mentions=2 | `app.py`, `handlers.go`
- `seal` | files=2 | mentions=2 | `beacon_sessions.go`, `crypto.go`

## Dialectic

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
