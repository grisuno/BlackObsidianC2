# Architecture

## Internal Dependencies

- (no internal resolved imports)

## External Imports

- `app.py` -> PIL, csv, datetime, json, os, queue, re, requests, threading, time, tkinter, watchdog.events, watchdog.observers
- `beacon_sessions.go` -> crypto/rand, encoding/base64, encoding/binary, errors, sync, time
- `crypto.go` -> crypto/aes, crypto/cipher, crypto/ecdh, crypto/hkdf, crypto/mlkem, crypto/rand, crypto/sha256, encoding/base64, encoding/binary, encoding/json, errors, fmt
- `handlers.go` -> encoding/csv, encoding/json, fmt, github.com/pocketbase/dbx, github.com/pocketbase/pocketbase, github.com/pocketbase/pocketbase/apis, github.com/pocketbase/pocketbase/core, io, net/http, os, path/filepath, regexp, strings, time
- `main.go` -> crypto/tls, github.com/pocketbase/pocketbase, github.com/pocketbase/pocketbase/core, log, net/http, os, path/filepath
- `schemas.go` -> github.com/pocketbase/pocketbase, github.com/pocketbase/pocketbase/core
