# Gotchas

## God Nodes (high connectivity)

These files have the most connections. Changes here have high blast radius.

- `app.py` (score: 7.20)
- `handlers.go` (score: 1.70)
- `beacon_sessions.go` (score: 1.40)
- `crypto.go` (score: 1.30)
- `web/js/dashboard.js` (score: 0.40)
- `main.go` (score: 0.10)
- `schemas.go` (score: 0.10)
- `install.sh` (score: 0.00)

## Hotspots (complexity + centrality)

- `app.py` -- complexity: 1.0, centrality: 0.8, combined: 0.9
- `web/js/dashboard.js` -- complexity: 0.1, centrality: 1.0, combined: 0.6
- `handlers.go` -- complexity: 0.2, centrality: 0.6, combined: 0.5
- `crypto.go` -- complexity: 0.2, centrality: 0.5, combined: 0.4
- `beacon_sessions.go` -- complexity: 0.2, centrality: 0.3, combined: 0.2
- `main.go` -- complexity: 0.0, centrality: 0.3, combined: 0.2
- `schemas.go` -- complexity: 0.0, centrality: 0.1, combined: 0.1
- `install.sh` -- complexity: 0.0, centrality: 0.0, combined: 0.0

## Dataflow Issues (INFERRED, review each lead)

- `app.py:590` `load_os_image` [UNCHECKED_ALLOC] `img`: Result of allocator stored in `img` is never checked against NULL.
