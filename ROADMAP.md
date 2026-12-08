# ROADMAP — stockroom

**Current phase: 2**

## Phase 1 — Skeleton
Concepts: project layout, `context`, OS signals, server timeouts, graceful shutdown
- [x] `go mod init`, add Gin
- [x] `internal/config`: `Config` struct + `Load()` from env, `ErrMissingConfig`
- [x] `internal/server`: `Server` wrapping our own `http.Server` (not `router.Run()`), with timeouts
- [x] `gin.New()` + `gin.Recovery()` (not `gin.Default()`)
- [x] `GET /healthz`
- [x] `main.go`: `signal.NotifyContext` + `srv.Shutdown(ctx)` with timeout
- [x] Verify: an in-flight 5s request completes after Ctrl+C

## Phase 2 — PostgreSQL
Concepts: connection pooling, migrations, repository pattern, sqlc
- [x] `docker-compose.yml` with Postgres (+ Redis for later)
- [x] `golang-migrate`: `users`, `roles`, `permissions`, `role_permissions`, `user_roles`
- [x] `pgxpool` setup with tuned pool config
- [x] sqlc config + user queries; `UserRepository`
- [x] `GET /readyz` checks DB

## Phase 3 — Authentication
Concepts: password hashing, JWT signing vs encryption, access/refresh tokens, rotation
- [ ] `auth/password.go`: hash + compare
- [ ] Register + login; `ErrInvalidCredentials` (no user enumeration)
- [ ] `auth/jwt.go`: issue/verify access tokens, custom claims
- [ ] Refresh tokens: random, hashed in DB, rotated on use, reuse detection
- [ ] Logout revokes refresh token

## Phase 4 — RBAC
Concepts: authentication vs authorisation, middleware chains, claim staleness
- [ ] Seed roles + permissions
- [ ] `Authenticate` middleware → puts user in `gin.Context`
- [ ] `RequirePermission(perm string)` middleware
- [ ] Decide: permissions from claims vs per-request lookup
- [ ] Admin role-management endpoints

## Phase 5 — Rate limiting (Redis)
Concepts: fixed vs sliding window vs token bucket, atomicity, key design
- [ ] Redis client setup; `/readyz` checks Redis
- [ ] Atomic limiter (Lua script)
- [ ] Apply to `/auth/*` keyed by IP and by email
- [ ] `429` + `Retry-After`; decide fail-open vs fail-closed when Redis is down

## Phase 6 — Response caching
Concepts: cache-aside, key design, TTLs, invalidation, stampedes
- [ ] Products + orders endpoints
- [ ] `CacheResponse` middleware for safe GET routes
- [ ] Invalidation on writes (versioned keys or targeted deletes)
- [ ] `singleflight` for stampede protection
- [ ] Prove no cross-user leakage

## Phase 7 — Hardening
Concepts: what breaks under load
- [ ] Pagination (keyset vs offset), DB indexes, `EXPLAIN ANALYZE`
- [ ] Request IDs + structured access logs
- [ ] Metrics (Prometheus) endpoint
- [ ] Body size limits, CORS (Cross-Origin Resource Sharing), security headers

## Phase 8 — Testing & load
- [ ] Unit tests for services
- [ ] Integration tests with testcontainers-go
- [ ] k6 load test: find the bottleneck, fix it, re-measure