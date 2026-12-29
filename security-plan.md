# security-plan.md — dependency and security update

**Status:** IMPLEMENTED 2026-12-29 on Go 1.27.5. All phases applied; see §9 for deviations
and the verification results. Nothing committed yet.

## 1. Why

`govulncheck` finds **5 vulnerabilities reachable from this code**. Three have no fix on the
current major line, so a major bump is the only fix:

| Vuln | Module | Today | Fix |
|---|---|---|---|
| GO-2026-6629, GO-2026-5970 | `golang.org/x/text` | v0.28.0 | `go get -u` (→ v0.45.0) |
| GO-2026-5004 — SQL injection via placeholder confusion | `jackc/pgx/v4` | v4.18.3 | migrate to `pgx/v5` |
| GO-2026-4518 — DoS | `jackc/pgproto3/v2` | v2.3.3 | gone with `pgx/v5` |
| GO-2025-3553 — DoS in header parsing | `golang-jwt/jwt` | v3.2.2 | migrate to `jwt/v5` (or drop, see §5) |

Yes — **JWT is in the update.** It is one of the three that cannot be patched in place.

The repo has 13 direct dependencies. 10 of them are dead code or replaceable by the standard
library. `viper` and `logrus` alone pull in about a dozen modules and are both in maintenance mode.

### Bugs found while checking (all pre-existing, all reproducible today)

| Where | Bug | Fixed in |
|---|---|---|
| `internal/config/configuration.go` | Defaults are set on the **global** viper, but an empty `viper.New()` is returned. `cfg.Get("app.version").(string)` → **server panics at startup** (`Server.go:56`). | Phase 3 |
| `internal/auth/jwtHandlers.go` | `nbf`/`iat` claims are `time.Time`. `VerifyAccessToken` rejects **every token the app issues** (v3: "Token is not valid yet"; v5: "invalid type for claim: nbf"). | Phase 5 |
| `internal/auth/jwtHandlers.go` | `TokenValid`: `if !token.Valid { return err }` — `err` is nil there, so an invalid token returns nil (= valid). Same pattern in `RefreshTokens`. | Phase 5 |
| `internal/auth/jwtHandlers.go` | `JwtMiddleware` never wired; `/health` branch calls `next` twice; never verifies a token. | Phase 2 (delete) |
| `internal/connector/pgxConnector.go` | Connection error → `return nil, nil` (error swallowed). Server would run with a nil pool. | Phase 1 |
| `internal/Server_test.go` | Uses package-level `appRouter` (nil) instead of local `r` → nil panic. | Phase 4 |
| `.env.example` | `HOST`, `PORT`, `NAME` match no config key (`server.host` → `SERVER_HOST`). | Phase 3 |

## 2. Goals

1. 0 reachable vulnerabilities (`govulncheck ./...` clean).
2. Go 1.27.5 (latest stable) in `go.mod`, Dockerfile, CI.
3. Standard library first. Direct deps **13 → 3**: `pgx/v5`, `golang.org/x/crypto`, `jwt/v5` (2 if JWT is hand-rolled — not recommended, §5).

## 3. Dependency verdicts

| Dependency | Used in | Verdict | Why |
|---|---|---|---|
| `spf13/viper` (+ fsnotify, mapstructure, go-toml×2, afero, cast, pflag, gotenv, yaml/v3, locafero) | 6 files | **stdlib** — 15 flat keys, defaults + env only; no config file is ever read | `os.Getenv` + a struct, ~45 lines. Fixes the startup panic. |
| `sirupsen/logrus` | 15 files | **stdlib** — `log/slog` (Go 1.21+) | Same calls: `WithField`→`With`, JSON handler. Maintenance mode. |
| `gorilla/mux` | 2 files + 1 test | **stdlib** — `http.ServeMux` (Go 1.22+) | `"GET /v1/hello"` patterns; middleware = wrap handlers. |
| `asaskevich/govalidator` | 1 call, `mock.go:45` | **delete** | Called on `CallbackPayload`, which has no `valid:` tags → validates nothing today. |
| `jmoiron/sqlx` + `lib/pq` | `sqlxConnector.go` | **delete** | Only caller is commented out in `Server.go`. Dead code. |
| `gopkg.in/yaml.v2` | `multipart.go` | **delete** | `RequestDump` is not routed. Dead code. |
| `nelkinda/health-go` (+http-go, +mongo-driver graph = 20 phantom vulns in `go.sum`) | `health.go` | **stdlib** — `encoding/json`, ~20 lines | Same JSON shape; drop CPU/RAM probes (host metrics, Linux-only). |
| `gofrs/uuid` | 1 call (`jti`) | **stdlib** — `crypto/rand` | v4 UUID in 4 lines. |
| `matoous/go-nanoid/v2` | 1 call (request-id) | **stdlib** — `crypto/rand` | 8 random bytes hex. |
| `golang-jwt/jwt` v3 | `jwtHandlers.go` | **decision** (§5) | No JWT in stdlib. Recommend `jwt/v5` (1-line import). |
| `jackc/pgx` v4 | `pgxConnector.go` | **keep, bump to v5** | Stdlib `database/sql` still needs a driver; pgx is the Postgres driver. |
| `golang.org/x/crypto/argon2` | `argonHash.go` | **keep, bump** | Go-team maintained. Stdlib pbkdf2 would be a downgrade. |

## 4. Phases

### Phase 0 — Go 1.27

| File | Change |
|---|---|
| `go.mod` | `go 1.27.0`, `toolchain go1.27.5` (command: `go get go@1.27.0 toolchain@go1.27.5`) |
| `Dockerfile`, `.docker/Dockerfile` | `FROM golang:alpine` → `FROM golang:1.27-alpine` (two identical files) |
| all `.github/workflows/*.yml` | `setup-go@v2`/`^1.17` → `setup-go@v7`/`'1.27'`; `checkout@v2` → `@v7` (current majors) |

Risk: builders need Go ≥ 1.27 (`GOTOOLCHAIN=auto` downloads it for older installs).

### Phase 1 — Security bump (verified end-to-end in a scratch copy)

```
go get -u ./...
go get github.com/jackc/pgx/v5@latest github.com/golang-jwt/jwt/v5@latest
```

| File | Change (6 lines, 2 files) |
|---|---|
| `internal/connector/pgxConnector.go` | import `pgx/v4/pgxpool` → `pgx/v5/pgxpool`; `pgxpool.Connect` → `pgxpool.New` (Connect was removed in v5); add `conn.Ping(ctx)` — v5 `New` never connects, so without Ping a wrong DB config is not caught at startup (v4 did); fix `return nil, nil` → `return nil, err` |
| `internal/auth/jwtHandlers.go` | import `github.com/golang-jwt/jwt` → `github.com/golang-jwt/jwt/v5` |
| `go.mod`, `go.sum` | `go mod tidy` |

Result: pgx v5.14.1, jwt v5.4.0, x/crypto v0.62.0, x/text v0.45.0. **`govulncheck`: 5 → 0.**

Risk: pgx v5 against a real database is untested here (no DB available). Do not use `pgxpool.New2` — the docs say it is not yet covered by semver.

### Phase 2 — Delete dead code (no behavior change)

| Delete | Effect |
|---|---|
| `internal/connector/sqlxConnector.go` + `sqlConnector_test.go` | drops `sqlx`, `lib/pq`; removes 4 tests that need a live DB and fail today |
| `internal/handlers/multipart.go` | drops `yaml.v2` |
| `internal/helpers/BodyValidator.go` + its call in `mock.go:45-49` | drops `govalidator`; no validation is lost (none happens today) |
| `dropAllTblSQL`, `insertUserSQL`, `InsertDeviceSQL` in `connector.go` | only used by the deleted sqlx code |
| `walk()` in `router.go` | debug route printer; no stdlib equivalent needed |
| `JwtMiddleware` in `jwtHandlers.go` | unwired + buggy (§1). A real one can be added in Phase 5 if wanted |

If real request validation is wanted later: `net/mail` + explicit checks on `CallbackPayload`. Separate task.

### Phase 3 — Small stdlib swaps

| File | Change |
|---|---|
| `internal/config/configuration.go` | `Config` struct + `getenv(key, default)` helper; `config.Load()` sets a package-level `config.C`. Same keys, same env names (`.`→`_`, upper-case: `JWT_ACCESSKEY`, `PSQL_HOST`, …). |
| `logger.go`, `ContextStart.go`, `jwtHandlers.go`, `pgxConnector.go`, `Server.go` | `viper.GetString("jwt.accessKey")` → `config.C.JWT.AccessKey`, etc. `cfg *viper.Viper` params → removed |
| `.env.example` | real names (`SERVER_HOST`, `SERVER_PORT`, `JWT_ACCESSKEY`, …) |
| `internal/handlers/health.go` | stdlib JSON handler: `{"status":"pass","version":"1","releaseId":"…","checks":{"uptime":[…],"hostname":[…]}}` |
| `jwtHandlers.go` | `uuid.NewV4()` → 16 bytes `crypto/rand`, version/variant bits, hex-format (4 lines) |
| `ContextStart.go` | `gonanoid.New()` → `hex.EncodeToString(8 random bytes)` |

Drops: viper (+10 indirect), health-go (+http-go + mongo-driver graph), uuid, nanoid.
Side effect: **the server starts** (startup panic fixed by using one config object).

Open: `server.timeout.write/read` have defaults but are never read (`Server.go` hardcodes 15 s). Wire them into `http.Server` (2 lines, same values) or drop the keys — your call.

### Phase 4 — `logrus` → `slog`, `mux` → `ServeMux` (mechanical, ~17 files)

| Change | Notes |
|---|---|
| `log.SetFormatter(JSONFormatter)` → `slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})))` | levels: trace→`slog.LevelDebug-4`, fatal→`slog.LevelError` (slog has neither) |
| `log.WithField("module","x")` → `slog.With("module","x")` | 15 files, mostly the import line |
| 14 call sites with extra args (`logf.Error("err: ", err)`) → named attrs (`logf.Error("err", "err", err)` | slog needs key/value pairs; lone args log as `!BADKEY` |
| `mux.NewRouter()` → `http.NewServeMux()`; `v1.HandleFunc("/hello", h).Methods("GET")` → `mux.HandleFunc("GET /v1/hello", h)` | 10 routes, 1:1 |
| `r.Use(ContextStart, MyLogger, ContextEnd)` → `Handler: ContextStart(MyLogger(ContextEnd(mux)))` | mux `Use` order is outermost-first; keep it |
| `router.Router.Router *mux.Router` → `*http.ServeMux`; `Server_test.go` rewritten on the local router | fixes the nil `appRouter` test |

Risk: JSON log format changes — level becomes upper-case (`INFO`), key order differs. A `ReplaceAttr` can lower-case the level if a consumer needs it. `/web` now redirects to `/web/` (ServeMux subtree rule).

### Phase 5 — JWT fixes (same file as Phase 1)

| Fix | Lines |
|---|---|
| `atC["nbf"] = time.Now().Unix()`, `atC["iat"] = …Unix()` | 2 |
| `TokenValid` / `RefreshTokens`: return a real error when `!token.Valid` | 2 |
| `jwt.Parse(…, jwt.WithValidMethods([]string{"HS256"}))` — belt and braces next to the existing HMAC type check | 2 |
| Test: `GenerateTokenPair` → `VerifyAccessToken` round-trip, plus an expired-token case | new `jwtHandlers_test.go` |
| Optional: refuse to start if `jwt.accessKey`/`refreshKey` are still the `sample_key` default | fail fast, ~5 lines |

## 5. JWT decision

**A. Keep `github.com/golang-jwt/jwt/v5` (recommended).** One-line import change. Maintained
fork; `exp`/`nbf`/`iat` validation and algorithm checks are done for us. Cost: 1 direct dep, 0 indirect.

**B. Hand-rolled HS256 with stdlib** (`crypto/hmac`, `crypto/sha256`, `encoding/base64`,
`encoding/json`). ~70 lines + tests. Must pin alg to HS256 (reject `none`/RSA confusion), check
`exp`/`nbf`/`iat`, compare with `hmac.Equal`, use raw unpadded base64url. This is not "stdlib
where possible" — stdlib has no JWT — it is writing a JWT library and owning every edge case.

## 6. Verification

Per phase:

```
go build ./... && go vet ./... && ~/go/bin/staticcheck ./...
go test ./...                      # after Phase 2 only internal/TestAll stays red; Phase 4 fixes it
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
go mod tidy && git diff --exit-code go.mod go.sum
```

End of all phases, additionally:

```
PSQL_HOST=… go run ./cmd           # server must start against a reachable DB and fail fast without one
docker build -f .docker/Dockerfile .   # Go 1.27 image builds
grep -c "^require" go.mod          # 2 blocks: 3 direct + ~6 indirect
```

## 7. Risks and shortcuts

- **pgx v5 runtime** is untested without a database. The `connector` package has no passing tests today either.
- **Log format** changes in Phase 4. Tell anyone who parses logs.
- **Health JSON** loses CPU/RAM probes in Phase 3. They read `/proc` and report the host, not the app.
- `static/static.go` (embedded swagger, unrouted, imported by nothing) uses logrus. Default: port to slog (1 line) in Phase 4. Alternative: delete `static/` — your call.
- Stale CI files (`.travis.yml`, `appveyor.yml`, `.circleci`, `.gitlab-ci.yml`, `bitbucket-pipelines.yml`, `azure-pipelines.yml`) pin Go 1.14–1.16 or `latest`. Default: untouched; only GitHub Actions is updated.
- `Dockerfile` `HEALTHCHECK … CMD curl` runs on `FROM scratch`, which has no `curl` → always unhealthy. Not touched here.
- `health-go` is the reason `go.sum` lists mongo-driver etc. Phase 3 removes it; until then `govulncheck` reports those 20 as "not called".

## 8. Out of scope (named, not done)

- Real request validation for `CallbackPayload`/`ConsumerDetails` (tags exist on `ConsumerDetails`, call is commented out).
- Serving `/docs` swagger UI.
- `static/web/web.go` — `// go:embed` has a space, so `StaticWeb` is an empty FS; `DoWebStatic` is an empty func.

## 9. Implementation notes

- **Deps:** 13 direct → 3: `github.com/golang-jwt/jwt/v5` v5.4.0, `github.com/jackc/pgx/v5` v5.14.1,
  `golang.org/x/crypto` v0.62.0. Indirect: 20 → 8 (pgx/jwt deps only).
- **JWT:** option A (`jwt/v5`) chosen. Phase 5 fixes + `internal/auth/jwtHandlers_test.go`
  (round-trip, refresh, tampered, expired). The optional "refuse to start on `sample_key`" was not added.
- **govalidator:** it was *not* a no-op for `connector.NewUser` (that struct has `valid:` tags and
  `AddUser` validated against them). The same checks now live in `internal/handlers/validate.go`
  (`net/mail`, digits-only mobile, password ≥ 8). `CallbackPayload` and `Device` had no tags →
  calls removed with no behavior change.
- **pgx:** `pgxpool.New` + `Ping`, `return nil, err` fixed. `pgxRepo` is now assigned so shutdown
  closes the pool (it was nil before). `StartServer` exits 1 when initialization fails.
- **Router:** exact root registered as `"/{$}"` so unknown paths still 404 (plain `"/"` in
  `http.ServeMux` is a catch-all). `/web` now redirects to `/web/` (ServeMux subtree rule).
  `internal/router/router_test.go` covers routes and method handling.
- **Logging:** `logger.Setup()` / `logger.ConfigureLogging()` now actually wire `SERVER_LOG_LEVEL`
  (`ConfigureLogging` was never called before). Request-scoped loggers are created with
  `slog.With` at call time; package-level `slog.With` vars would capture the default handler
  before `main` installs the JSON one.
- **Timeouts:** `SERVER_TIMEOUT_WRITE` / `SERVER_TIMEOUT_READ` now feed `http.Server`.
- **Verification:** `go build ./...`, `go vet ./...`, `staticcheck ./...`, `go test -race ./...`,
  `govulncheck ./...` (0 vulnerabilities), `go mod tidy` clean, `docker build -f .docker/Dockerfile .`
  succeeds on `golang:1.27-alpine`. Server fails fast (exit 1) when Postgres is unreachable.
- **Not verified:** pgx v5 against a live database (none available in this environment).
