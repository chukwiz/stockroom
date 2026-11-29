# stockroom — Project Brief

## 1. What I'm building
A **high-traffic product-catalogue and orders REST API** in Go with Gin.

The domain is chosen deliberately: catalogue **reads vastly outnumber writes**, so response caching pays off, and the roles split cleanly. The domain can change later; the architecture is the point.

### Learning goals
- Production-grade Go API structure and request life cycle
- PostgreSQL with raw SQL (pgx + sqlc), migrations, connection pooling, indexing
- Authentication with JWT (JSON Web Token): access + refresh tokens, rotation, revocation
- Authorisation with RBAC (Role-Based Access Control): roles → permissions
- Redis for rate limiting (auth endpoints) and response caching
- What actually breaks under load, and how to prove the system handles it

## 2. Roles (RBAC)
| Role       | Can do                                                                   |
| ---------- | ------------------------------------------------------------------------ |
| `customer` | Browse products; create and view **own** orders                          |
| `manager`  | Everything customer can + create/update/delete products, view all orders |
| `admin`    | Everything + manage users and their roles                                |

Permissions are granular strings checked per route, e.g. `products:read`, `products:write`, `orders:read:own`, `orders:read:all`, `users:manage`. Roles are bundles of permissions.

## 3. Request flow
```
Client → Gin router
       → RequestID + Logger + Recovery middleware
       → RateLimit middleware        (auth routes only, Redis)
       → Authenticate middleware     (verify JWT access token)
       → RequirePermission middleware (RBAC check)
       → CacheResponse middleware    (Redis, safe GET routes only)
       → Handler → Service → Repository → PostgreSQL
```

## 4. Requirements

### Functional
1. `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`
2. Access token (~15 min) + refresh token (~7 days), refresh token **rotated on every use** and stored server-side (hashed) so logout/revocation works
3. Permission-based RBAC enforced per route via middleware
4. Product CRUD (Create, Read, Update, Delete) with pagination and filtering
5. Orders belonging to a user; customers see only their own
6. Admin endpoints to assign/revoke roles

### Non-functional (the "high-traffic" part)
1. **Rate limiting** on `/auth/*`, keyed by IP address **and** by email (blocks brute-force and credential stuffing). Must be atomic (Lua script or `MULTI`), return `429 Too Many Requests` with `Retry-After`.
2. **Response caching**: cache-aside, sensible TTLs (Time To Live), explicit invalidation on writes, stampede protection with `golang.org/x/sync/singleflight`.
3. Connection pooling: `pgxpool` for PostgreSQL, pooled Redis client.
4. Timeouts everywhere: HTTP server (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`), DB queries, Redis calls.
5. Graceful shutdown on `SIGTERM`/`SIGINT`.
6. Structured logging (`log/slog`) with request IDs.
7. `/healthz` (liveness) and `/readyz` (readiness: DB + Redis reachable).
8. Stateless instances — horizontally scalable behind a load balancer.

## 5. Key design decisions and known pitfalls
- **Caching authenticated responses leaks data.** Cache public/shared data freely (e.g. product lists). For per-user data, the user ID must be part of the cache key — or don't cache it.
- **JWTs aren't revocable by default.** Hence short access-token TTL + server-side refresh tokens. Logout = revoke refresh token.
- **Roles inside a JWT go stale** until the token expires. Decide in Phase 4: permissions from token claims (fast, stale up to 15 min) vs. looked up per request with Redis caching (fresh, extra cost).
- **Naive rate limiting is racy.** `GET` → `INCR` → `EXPIRE` breaks under concurrency; must be atomic.
- **Gin's `router.Run()`** gives no timeouts or graceful shutdown — wrap Gin in our own `http.Server`.
- **Password hashing is deliberately slow** — it's also a CPU DoS (Denial of Service) vector, which is another reason auth routes are rate limited.

## 6. Stack
| Concern     | Choice                            | Why                                                                                     |
| ----------- | --------------------------------- | --------------------------------------------------------------------------------------- |
| HTTP        | Gin                               | Fast router, middleware chains                                                          |
| DB driver   | `pgx/v5` + `sqlc`                 | Real SQL, type-safe generated Go, faster/clearer than an ORM (Object-Relational Mapper) |
| Migrations  | `golang-migrate`                  | Versioned up/down SQL                                                                   |
| Passwords   | `bcrypt` / `argon2id`             | Slow, salted hashing                                                                    |
| JWT         | `golang-jwt/jwt/v5`               | Standard library for Go                                                                 |
| Redis       | `go-redis/v9`                     | Lua scripting for atomic ops                                                            |
| Config      | Env vars → `Config` struct        | 12-factor                                                                               |
| Logging     | `log/slog`                        | Standard library                                                                        |
| Local infra | Docker Compose                    | One command for Postgres + Redis                                                        |
| Testing     | `testing` + testcontainers-go, k6 | Real dependencies in tests; prove load handling                                         |

## 7. Target layout
```
stockroom/
├── cmd/api/main.go           # wiring only
├── internal/
│   ├── config/               # Config, Load()
│   ├── server/               # http.Server + Gin, routes, Start/Shutdown
│   ├── handler/              # HTTP handlers
│   ├── middleware/           # requestid, logger, auth, rbac, ratelimit, cache
│   ├── service/              # business logic
│   ├── repository/           # SQL access (sqlc output)
│   ├── auth/                 # jwt.go, password.go
│   └── cache/                # Redis wrapper, key builders
├── migrations/
├── docs/PROJECT_BRIEF.md
├── ROADMAP.md
├── CLAUDE.md
├── docker-compose.yml
├── .env.example
└── Makefile
```