# Concepts

Second-brain semantic layer: nouns map atomically to file sets (EXTRACTED); verbs aggregate structural edges (INFERRED).

| Concept | Files | Mentions | Top Files |
|---------|-------|----------|-----------|
| `beacon` | 4 | 23 | `app.py`, `beacon_sessions.go`, `crypto.go`, `handlers.go` |
| `open` | 4 | 6 | `app.py`, `beacon_sessions.go`, `crypto.go`, `web/js/dashboard.js` |
| `client` | 3 | 7 | `app.py`, `beacon_sessions.go`, `handlers.go` |
| `handshake` | 3 | 3 | `beacon_sessions.go`, `crypto.go`, `handlers.go` |
| `load` | 2 | 12 | `app.py`, `web/js/dashboard.js` |
| `create` | 2 | 10 | `app.py`, `beacon_sessions.go` |
| `log` | 2 | 8 | `app.py`, `handlers.go` |
| `command` | 2 | 6 | `app.py`, `handlers.go` |
| `crea` | 2 | 5 | `app.py`, `schemas.go` |
| `session` | 2 | 5 | `beacon_sessions.go`, `crypto.go` |
| `clients` | 2 | 4 | `app.py`, `handlers.go` |
| `get` | 2 | 4 | `beacon_sessions.go`, `handlers.go` |
| `frame` | 2 | 3 | `app.py`, `crypto.go` |
| `keys` | 2 | 3 | `beacon_sessions.go`, `crypto.go` |
| `new` | 2 | 3 | `beacon_sessions.go`, `crypto.go` |
| `implants` | 2 | 2 | `app.py`, `web/js/dashboard.js` |
| `list` | 2 | 2 | `handlers.go`, `web/js/dashboard.js` |
| `login` | 2 | 2 | `app.py`, `handlers.go` |
| `seal` | 2 | 2 | `beacon_sessions.go`, `crypto.go` |

## Dialectic Prompts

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
