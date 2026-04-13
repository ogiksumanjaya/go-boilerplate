# Golang REST API Boilerplate — Step-by-Step Build Plan

> Clean Architecture · Secure by Default · Low Memory · Hot Reload

---

## Stack & Tools

| Komponen | Pilihan | Catatan |
|---|---|---|
| Language | Go 1.22+ | Gunakan `toolchain` directive di go.mod |
| Router | `go-chi/chi v5` | Lightweight, composable middleware |
| DB Driver | `jackc/pgx v5` | Native postgres, zero reflection |
| Cache | `redis/go-redis v9` | Built-in connection pool |
| Auth | `golang-jwt/jwt v5` | JWT access + refresh token |
| Logger | `rs/zerolog` | Zero-alloc structured logging |
| Config | `joho/godotenv` + `kelseyhightower/envconfig` | 12-factor |
| Validation | `go-playground/validator v10` | Tag-based, extensible |
| Migration | `golang-migrate/migrate v4` | CLI + embedded |
| Hot Reload | `air` (cosmtrek/air) | Auto-rebuild on file change |
| API Docs | `swaggo/swag` | Generate OpenAPI dari komentar |
| Linter | `golangci-lint` | Multi-linter runner |
| Nullable types | `guregu/null v6` | Pengganti `sql.NullXXX`, support JSON marshal/unmarshal |
| DI | Manual (wire opsional nanti) | Eksplisit, mudah dibaca |

---

## Struktur Folder Final

```
project-root/
├── cmd/
│   └── api/
│       └── main.go                  # Entry point, assembly semua layer
│
├── internal/
│   ├── entity/                      # Domain objects murni (no framework)
│   │   ├── user.go
│   │   └── errors.go                # AppError, domain error types
│   │
│   ├── dto/                         # Data Transfer Objects (req/resp)
│   │   └── user_dto.go
│   │
│   ├── usecase/                     # Business logic, interface-driven
│   │   ├── user_usecase.go
│   │   └── user_usecase_test.go
│   │
│   ├── repository/                  # Interface definitions (contracts)
│   │   └── user_repository.go
│   │
│   ├── handler/                     # HTTP handlers (delivery layer)
│   │   └── user_handler.go
│   │
│   ├── middleware/                  # HTTP middleware
│   │   ├── auth.go
│   │   ├── rate_limiter.go
│   │   ├── logger.go
│   │   ├── recovery.go
│   │   └── cors.go
│   │
│   └── infrastructure/             # Concrete implementations
│       ├── postgres/
│       │   └── user_repo.go         # Implementasi repository.UserRepository
│       ├── redis/
│       │   └── cache.go
│       └── httpserver/
│           └── router.go
│
├── pkg/                             # Reusable packages (boleh dipakai project lain)
│   ├── apierror/
│   │   └── apierror.go              # Standard error envelope
│   ├── response/
│   │   └── response.go              # JSON response wrapper
│   ├── token/
│   │   └── jwt.go                   # JWT helper
│   └── validator/
│       └── validator.go             # Custom validator wrapper
│
├── config/
│   └── config.go                    # Struct config + loader
│
├── migrations/                      # SQL migration files
│   ├── 000001_create_users_table.up.sql
│   └── 000001_create_users_table.down.sql
│
├── docs/                            # Swagger auto-generated (jangan edit manual)
│
├── scripts/
│   └── seed.go                      # Data seeder (opsional)
│
├── .air.toml                        # Konfigurasi hot reload
├── .env.example                     # Template environment variables
├── .env                             # Local env (gitignored)
├── .golangci.yml                    # Linter config
├── Dockerfile
├── docker-compose.yml               # App + Postgres + Redis
├── Makefile                         # Build, run, migrate, lint, test
└── go.mod / go.sum
```

---

## Phase 1 — Project Bootstrap

### Step 1.1 — Inisialisasi Go Module

```bash
mkdir my-api && cd my-api
go mod init github.com/username/my-api
```

Buat `go.mod` dengan versi minimum:

```
module github.com/username/my-api

go 1.22

toolchain go1.22.0
```

### Step 1.2 — Install Dependencies

```bash
go get github.com/go-chi/chi/v5
go get github.com/jackc/pgx/v5
go get github.com/redis/go-redis/v9
go get github.com/golang-jwt/jwt/v5
go get github.com/rs/zerolog
go get github.com/joho/godotenv
go get github.com/kelseyhightower/envconfig
go get github.com/go-playground/validator/v10
go get github.com/golang-migrate/migrate/v4
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file
go get github.com/swaggo/swag/cmd/swag@latest
go get github.com/swaggo/http-swagger
go get github.com/guregu/null/v6
```

Install CLI tools (global):

```bash
go install github.com/air-verse/air@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go install github.com/swaggo/swag/cmd/swag@latest
```

### Step 1.3 — Setup `.env.example`

```env
# App
APP_ENV=development
APP_PORT=8080
APP_NAME=my-api

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=secret
DB_NAME=my_api_db
DB_SSLMODE=disable
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME_MINUTES=15

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT
JWT_SECRET=your-super-secret-key-min-32-chars
JWT_ACCESS_TTL_MINUTES=15
JWT_REFRESH_TTL_DAYS=7

# Rate Limiter
RATE_LIMIT_RPS=100
RATE_LIMIT_BURST=20
```

### Step 1.4 — Setup `.air.toml` (Hot Reload)

```toml
root = "."
testdata_dir = "testdata"
tmp_dir = "tmp"

[build]
  args_bin = []
  bin = "./tmp/main"
  cmd = "go build -o ./tmp/main ./cmd/api/."
  delay = 1000
  exclude_dir = ["assets", "tmp", "vendor", "testdata", "docs"]
  exclude_file = []
  exclude_regex = ["_test.go"]
  exclude_unchanged = false
  follow_symlink = false
  full_bin = ""
  include_dir = []
  include_ext = ["go", "tpl", "tmpl", "html", "env"]
  include_file = []
  kill_delay = "0s"
  log = "build-errors.log"
  poll = false
  poll_interval = 0
  post_cmd = []
  pre_cmd = []
  rerun = false
  rerun_delay = 500
  send_interrupt = false
  stop_on_error = false

[color]
  app = ""
  build = "yellow"
  main = "magenta"
  runner = "green"
  watcher = "cyan"

[log]
  main_only = false
  time = false

[misc]
  clean_on_exit = false

[proxy]
  app_port = 0
  enabled = false
  proxy_port = 0

[screen]
  clear_on_rebuild = false
  keep_scroll = true
```

---

## Phase 2 — Config & Logger

### Step 2.1 — Struct Config (`config/config.go`)

```go
package config

import (
    "time"
    "github.com/joho/godotenv"
    "github.com/kelseyhightower/envconfig"
)

type Config struct {
    App      AppConfig
    DB       DBConfig
    Redis    RedisConfig
    JWT      JWTConfig
    RateLimit RateLimitConfig
}

type AppConfig struct {
    Env  string `envconfig:"APP_ENV"  default:"development"`
    Port string `envconfig:"APP_PORT" default:"8080"`
    Name string `envconfig:"APP_NAME" default:"my-api"`
}

type DBConfig struct {
    Host                string        `envconfig:"DB_HOST"     required:"true"`
    Port                string        `envconfig:"DB_PORT"     default:"5432"`
    User                string        `envconfig:"DB_USER"     required:"true"`
    Password            string        `envconfig:"DB_PASSWORD" required:"true"`
    Name                string        `envconfig:"DB_NAME"     required:"true"`
    SSLMode             string        `envconfig:"DB_SSLMODE"  default:"disable"`
    MaxOpenConns        int           `envconfig:"DB_MAX_OPEN_CONNS"           default:"25"`
    MaxIdleConns        int           `envconfig:"DB_MAX_IDLE_CONNS"           default:"5"`
    ConnMaxLifetime     time.Duration `envconfig:"DB_CONN_MAX_LIFETIME_MINUTES" default:"15m"`
}

type RedisConfig struct {
    Host     string `envconfig:"REDIS_HOST"     default:"localhost"`
    Port     string `envconfig:"REDIS_PORT"     default:"6379"`
    Password string `envconfig:"REDIS_PASSWORD" default:""`
    DB       int    `envconfig:"REDIS_DB"       default:"0"`
}

type JWTConfig struct {
    Secret         string        `envconfig:"JWT_SECRET"               required:"true"`
    AccessTTL      time.Duration `envconfig:"JWT_ACCESS_TTL_MINUTES"   default:"15m"`
    RefreshTTL     time.Duration `envconfig:"JWT_REFRESH_TTL_DAYS"     default:"168h"`
}

type RateLimitConfig struct {
    RPS   int `envconfig:"RATE_LIMIT_RPS"   default:"100"`
    Burst int `envconfig:"RATE_LIMIT_BURST" default:"20"`
}

func Load() (*Config, error) {
    _ = godotenv.Load() // Tidak error jika .env tidak ada (production pakai env langsung)
    var cfg Config
    if err := envconfig.Process("", &cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}
```

### Step 2.2 — Logger Setup (`pkg/logger/logger.go`)

```go
package logger

import (
    "os"
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

func Init(env string) {
    zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

    if env == "development" {
        log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
    } else {
        log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()
    }
}

func Get() *zerolog.Logger {
    return &log.Logger
}
```

---

## Phase 3 — `guregu/null` — Nullable Types

### Kenapa `guregu/null` bukan `*string` pointer?

| Cara | Problem |
|---|---|
| `sql.NullString{String: "hi", Valid: true}` | Verbose, JSON marshal ke `{"String":"hi","Valid":true}` bukan `"hi"` |
| `*string` pointer | Marshal ke `null` OK, tapi semantik ambigu: nil = belum di-set atau memang null? |
| `null.String` (guregu) | Marshal ke `"hi"` atau `null`, implement `sql.Scanner` + `driver.Valuer`, ada `.ValueOr()` |

### Cheat sheet penggunaan

```go
import "github.com/guregu/null/v6"

// Buat nilai valid
bio := null.StringFrom("Hello world")
bio.Valid        // true
bio.String       // "Hello world"
bio.ValueOr("") // "Hello world"

// Buat nilai null
bio := null.NewString("", false)
bio.Valid        // false
bio.ValueOr("Anonymous") // "Anonymous"

// JSON marshal
// null.StringFrom("hi") → "hi"
// null.NewString("", false) → null

// Dari request JSON (field tidak dikirim = null, field "null" = null, field "hi" = valid)
// Cocok untuk PATCH endpoint — hanya update field yang dikirim

// Tipe yang tersedia
null.String   // VARCHAR, TEXT
null.Int      // BIGINT (int64)
null.Int32    // INTEGER
null.Float    // DOUBLE PRECISION
null.Bool     // BOOLEAN
null.Time     // TIMESTAMPTZ

// Package zero — null dan zero dianggap sama
// "" → null, 0 → null (cocok untuk kolom dengan DEFAULT 0)
zero.String
zero.Int
```

### Pola di usecase layer

```go
// Mapping dari entity ke DTO response
func toUserResponse(u *entity.User) dto.UserResponse {
    return dto.UserResponse{
        ID:        u.ID,
        Name:      u.Name,
        Email:     u.Email,
        Role:      string(u.Role),
        Bio:       u.Bio,         // null.String langsung assign — tidak perlu konversi
        AvatarURL: u.AvatarURL,
        CreatedAt: u.CreatedAt.Format(time.RFC3339),
    }
}

// Update profile — hanya timpa field yang Valid
func (uc *userUseCase) UpdateProfile(ctx context.Context, id int64, req dto.UpdateProfileRequest) (*entity.User, error) {
    user, err := uc.userRepo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    if req.Name.Valid {
        user.Name = req.Name.String
    }
    if req.Bio.Valid {
        user.Bio = req.Bio  // null.String langsung
    }
    if req.AvatarURL.Valid {
        user.AvatarURL = req.AvatarURL
    }

    return uc.userRepo.Update(ctx, user)
}
```

---

## Phase 3 — Entity & DTO

### Step 3.1 — Entity (`internal/entity/user.go`)

Entity adalah representasi domain object murni. **Tidak ada JSON tag, tidak ada ORM tag, tidak ada framework.**

Gunakan `guregu/null` untuk field yang memang nullable di database — lebih ekspresif dari `*string` (pointer) dan lebih aman dari `sql.NullString` (verbose).

```go
package entity

import (
    "time"
    "github.com/guregu/null/v6"
)

type User struct {
    ID        int64
    Name      string
    Email     string
    Password  string      // hashed, never null
    Role      UserRole
    Bio       null.String // nullable: user belum tentu isi bio
    AvatarURL null.String // nullable: optional profile picture
    DeletedAt null.Time   // nullable: soft delete
    CreatedAt time.Time
    UpdatedAt time.Time
}

type UserRole string

const (
    RoleAdmin UserRole = "admin"
    RoleUser  UserRole = "user"
)

func (u *User) IsAdmin() bool {
    return u.Role == RoleAdmin
}

func (u *User) IsDeleted() bool {
    return u.DeletedAt.Valid
}
```

**Kapan pakai `null.X` vs pointer `*X`?**

| Situasi | Gunakan |
|---|---|
| Field nullable di DB, perlu JSON `null` | `null.String`, `null.Int`, dll |
| Field opsional di DB, JSON boleh absen | `null.String` dengan `,omitzero` |
| Field internal, tidak pernah ke JSON | `*string` pointer biasa |
| Field yang selalu ada | tipe native `string`, `int64`, dll |

### Step 3.2 — Domain Errors (`internal/entity/errors.go`)

```go
package entity

import "errors"

var (
    ErrUserNotFound      = errors.New("user not found")
    ErrEmailAlreadyTaken = errors.New("email already taken")
    ErrInvalidCredential = errors.New("invalid credential")
    ErrUnauthorized      = errors.New("unauthorized")
    ErrForbidden         = errors.New("forbidden")
)
```

### Step 3.3 — DTO (`internal/dto/user_dto.go`)

DTO dipakai di boundary antara handler dan usecase. Boleh punya JSON tag dan validation tag.

`null.String` di response DTO akan otomatis marshal ke JSON `null` jika kosong — tidak perlu kondisi manual.

```go
package dto

import "github.com/guregu/null/v6"

type RegisterRequest struct {
    Name     string `json:"name"     validate:"required,min=2,max=100"`
    Email    string `json:"email"    validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
    Email    string `json:"email"    validate:"required,email"`
    Password string `json:"password" validate:"required"`
}

// UpdateProfileRequest — semua field optional (PATCH semantics)
type UpdateProfileRequest struct {
    Name      null.String `json:"name"       validate:"omitempty,min=2,max=100"`
    Bio       null.String `json:"bio"        validate:"omitempty,max=500"`
    AvatarURL null.String `json:"avatar_url" validate:"omitempty,url"`
}

type UserResponse struct {
    ID        int64       `json:"id"`
    Name      string      `json:"name"`
    Email     string      `json:"email"`
    Role      string      `json:"role"`
    Bio       null.String `json:"bio"`        // → null jika kosong
    AvatarURL null.String `json:"avatar_url"` // → null jika kosong
    CreatedAt string      `json:"created_at"`
}

type TokenResponse struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    ExpiresIn    int64  `json:"expires_in"`
}

type PaginationQuery struct {
    Page  int `json:"page"  validate:"min=1"`
    Limit int `json:"limit" validate:"min=1,max=100"`
}
```

---

## Phase 4 — Repository Interface & UseCase

### Step 4.1 — Repository Interface (`internal/repository/user_repository.go`)

Interface didefinisikan di sini. Implementasinya ada di `infrastructure/postgres/`.

```go
package repository

import (
    "context"
    "github.com/username/my-api/internal/entity"
)

type UserRepository interface {
    FindByID(ctx context.Context, id int64) (*entity.User, error)
    FindByEmail(ctx context.Context, email string) (*entity.User, error)
    Save(ctx context.Context, user *entity.User) (*entity.User, error)
    Update(ctx context.Context, user *entity.User) (*entity.User, error)
    Delete(ctx context.Context, id int64) error
    List(ctx context.Context, offset, limit int) ([]*entity.User, int64, error)
}
```

### Step 4.2 — UseCase (`internal/usecase/user_usecase.go`)

```go
package usecase

import (
    "context"
    "github.com/username/my-api/internal/dto"
    "github.com/username/my-api/internal/entity"
    "github.com/username/my-api/internal/repository"
    "golang.org/x/crypto/bcrypt"
)

type UserUseCase interface {
    Register(ctx context.Context, req dto.RegisterRequest) (*entity.User, error)
    Login(ctx context.Context, req dto.LoginRequest) (*entity.User, error)
    GetByID(ctx context.Context, id int64) (*entity.User, error)
}

type userUseCase struct {
    userRepo repository.UserRepository
}

func NewUserUseCase(userRepo repository.UserRepository) UserUseCase {
    return &userUseCase{userRepo: userRepo}
}

func (uc *userUseCase) Register(ctx context.Context, req dto.RegisterRequest) (*entity.User, error) {
    existing, _ := uc.userRepo.FindByEmail(ctx, req.Email)
    if existing != nil {
        return nil, entity.ErrEmailAlreadyTaken
    }

    hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }

    user := &entity.User{
        Name:     req.Name,
        Email:    req.Email,
        Password: string(hashed),
        Role:     entity.RoleUser,
    }

    return uc.userRepo.Save(ctx, user)
}

func (uc *userUseCase) Login(ctx context.Context, req dto.LoginRequest) (*entity.User, error) {
    user, err := uc.userRepo.FindByEmail(ctx, req.Email)
    if err != nil {
        return nil, entity.ErrInvalidCredential
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
        return nil, entity.ErrInvalidCredential
    }

    return user, nil
}

func (uc *userUseCase) GetByID(ctx context.Context, id int64) (*entity.User, error) {
    return uc.userRepo.FindByID(ctx, id)
}
```

---

## Phase 5 — Infrastructure (Concrete Implementations)

### Step 5.1 — Postgres Connection (`internal/infrastructure/postgres/postgres.go`)

```go
package postgres

import (
    "context"
    "fmt"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/username/my-api/config"
)

func NewPool(cfg config.DBConfig) (*pgxpool.Pool, error) {
    dsn := fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=%s pool_max_conns=%d",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode, cfg.MaxOpenConns,
    )

    poolConfig, err := pgxpool.ParseConfig(dsn)
    if err != nil {
        return nil, err
    }

    pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
    if err != nil {
        return nil, err
    }

    if err := pool.Ping(context.Background()); err != nil {
        return nil, err
    }

    return pool, nil
}
```

### Step 5.2 — User Repository Implementation (`internal/infrastructure/postgres/user_repo.go`)

`pgx` kompatibel langsung dengan `null.String` dll karena tipe-tipe ini mengimplementasikan `sql.Scanner` dan `driver.Valuer`.

```go
package postgres

import (
    "context"
    "errors"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/guregu/null/v6"
    "github.com/username/my-api/internal/entity"
    "github.com/username/my-api/internal/repository"
)

type userRepository struct {
    db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) repository.UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) FindByID(ctx context.Context, id int64) (*entity.User, error) {
    const q = `
        SELECT id, name, email, password, role,
               bio, avatar_url, deleted_at, created_at, updated_at
        FROM users WHERE id = $1 AND deleted_at IS NULL`

    var u entity.User
    err := r.db.QueryRow(ctx, q, id).Scan(
        &u.ID, &u.Name, &u.Email, &u.Password, &u.Role,
        &u.Bio,        // null.String — auto handle NULL dari DB
        &u.AvatarURL,  // null.String
        &u.DeletedAt,  // null.Time
        &u.CreatedAt, &u.UpdatedAt,
    )
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, entity.ErrUserNotFound
    }
    return &u, err
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
    const q = `
        SELECT id, name, email, password, role,
               bio, avatar_url, deleted_at, created_at, updated_at
        FROM users WHERE email = $1 AND deleted_at IS NULL`

    var u entity.User
    err := r.db.QueryRow(ctx, q, email).Scan(
        &u.ID, &u.Name, &u.Email, &u.Password, &u.Role,
        &u.Bio, &u.AvatarURL, &u.DeletedAt,
        &u.CreatedAt, &u.UpdatedAt,
    )
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, entity.ErrUserNotFound
    }
    return &u, err
}

func (r *userRepository) Save(ctx context.Context, u *entity.User) (*entity.User, error) {
    const q = `
        INSERT INTO users (name, email, password, role, bio, avatar_url)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id, created_at, updated_at`
    err := r.db.QueryRow(ctx, q,
        u.Name, u.Email, u.Password, u.Role,
        u.Bio,       // null.String otomatis insert NULL jika tidak valid
        u.AvatarURL,
    ).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
    return u, err
}

func (r *userRepository) Update(ctx context.Context, u *entity.User) (*entity.User, error) {
    const q = `
        UPDATE users SET name=$1, bio=$2, avatar_url=$3, updated_at=NOW()
        WHERE id=$4 AND deleted_at IS NULL
        RETURNING updated_at`
    err := r.db.QueryRow(ctx, q,
        u.Name, u.Bio, u.AvatarURL, u.ID,
    ).Scan(&u.UpdatedAt)
    return u, err
}

func (r *userRepository) SoftDelete(ctx context.Context, id int64) error {
    const q = `UPDATE users SET deleted_at=NOW() WHERE id=$1`
    _, err := r.db.Exec(ctx, q, id)
    return err
}

// ValueOr usage example — di service layer:
// displayName := user.Bio.ValueOr("No bio yet")
// → returns "No bio yet" jika Bio is NULL

// null.String constructor examples:
// null.StringFrom("hello")   → valid, value = "hello"
// null.NewString("", false)  → invalid (null)
// null.NewString("hi", true) → valid, value = "hi"
```

### Step 5.3 — Redis Connection (`internal/infrastructure/redis/redis.go`)

```go
package redis

import (
    "context"
    "fmt"
    "github.com/redis/go-redis/v9"
    "github.com/username/my-api/config"
)

func NewClient(cfg config.RedisConfig) (*redis.Client, error) {
    client := redis.NewClient(&redis.Options{
        Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
        Password: cfg.Password,
        DB:       cfg.DB,
    })

    if err := client.Ping(context.Background()).Err(); err != nil {
        return nil, err
    }

    return client, nil
}
```

---

## Phase 6 — Handler, Response & Error Handling

### Step 6.1 — Standard Response (`pkg/response/response.go`)

```go
package response

import (
    "encoding/json"
    "net/http"
)

type Envelope struct {
    Success bool        `json:"success"`
    Message string      `json:"message,omitempty"`
    Data    interface{} `json:"data,omitempty"`
    Error   *ErrorBody  `json:"error,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

type ErrorBody struct {
    Code    string            `json:"code"`
    Message string            `json:"message"`
    Details map[string]string `json:"details,omitempty"`
}

type Meta struct {
    Page       int   `json:"page"`
    Limit      int   `json:"limit"`
    TotalItems int64 `json:"total_items"`
    TotalPages int   `json:"total_pages"`
}

func JSON(w http.ResponseWriter, status int, payload Envelope) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(payload) // Streaming langsung, tidak alloc buffer
}

func Success(w http.ResponseWriter, status int, data interface{}) {
    JSON(w, status, Envelope{Success: true, Data: data})
}

func Fail(w http.ResponseWriter, status int, code, message string) {
    JSON(w, status, Envelope{
        Success: false,
        Error:   &ErrorBody{Code: code, Message: message},
    })
}
```

### Step 6.2 — AppError & Error Mapper (`pkg/apierror/apierror.go`)

```go
package apierror

import (
    "errors"
    "net/http"
    "github.com/username/my-api/internal/entity"
)

type AppError struct {
    HTTPStatus int
    Code       string
    Message    string
    Err        error
}

func (e *AppError) Error() string { return e.Message }
func (e *AppError) Unwrap() error { return e.Err }

// MapDomainError — translate entity errors ke HTTP errors
func MapDomainError(err error) (int, string, string) {
    switch {
    case errors.Is(err, entity.ErrUserNotFound):
        return http.StatusNotFound, "USER_NOT_FOUND", "User not found"
    case errors.Is(err, entity.ErrEmailAlreadyTaken):
        return http.StatusConflict, "EMAIL_TAKEN", "Email already registered"
    case errors.Is(err, entity.ErrInvalidCredential):
        return http.StatusUnauthorized, "INVALID_CREDENTIAL", "Invalid email or password"
    case errors.Is(err, entity.ErrUnauthorized):
        return http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"
    case errors.Is(err, entity.ErrForbidden):
        return http.StatusForbidden, "FORBIDDEN", "Access denied"
    default:
        return http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred"
    }
}
```

### Step 6.3 — Handler (`internal/handler/user_handler.go`)

```go
package handler

import (
    "encoding/json"
    "net/http"
    "github.com/username/my-api/internal/dto"
    "github.com/username/my-api/internal/usecase"
    "github.com/username/my-api/pkg/apierror"
    "github.com/username/my-api/pkg/response"
    "github.com/username/my-api/pkg/validator"
)

type UserHandler struct {
    uc        usecase.UserUseCase
    validator *validator.Validator
}

func NewUserHandler(uc usecase.UserUseCase, v *validator.Validator) *UserHandler {
    return &UserHandler{uc: uc, validator: v}
}

// Register godoc
// @Summary     Register user baru
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       body body dto.RegisterRequest true "Register payload"
// @Success     201 {object} response.Envelope
// @Failure     400,409,500 {object} response.Envelope
// @Router      /auth/register [post]
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
    var req dto.RegisterRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        response.Fail(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body")
        return
    }

    if errs := h.validator.Validate(req); errs != nil {
        // Return validation errors per field
        response.JSON(w, http.StatusUnprocessableEntity, response.Envelope{
            Success: false,
            Error:   &response.ErrorBody{Code: "VALIDATION_ERROR", Message: "Validation failed", Details: errs},
        })
        return
    }

    user, err := h.uc.Register(r.Context(), req)
    if err != nil {
        status, code, msg := apierror.MapDomainError(err)
        response.Fail(w, status, code, msg)
        return
    }

    response.Success(w, http.StatusCreated, toUserResponse(user))
}
```

---

## Phase 7 — Middleware

### Step 7.1 — JWT Auth Middleware (`internal/middleware/auth.go`)

```go
package middleware

import (
    "context"
    "net/http"
    "strings"
    "github.com/username/my-api/pkg/token"
    "github.com/username/my-api/pkg/response"
)

type contextKey string
const UserIDKey contextKey = "user_id"

func Auth(tokenSvc *token.JWT) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            authHeader := r.Header.Get("Authorization")
            if !strings.HasPrefix(authHeader, "Bearer ") {
                response.Fail(w, http.StatusUnauthorized, "MISSING_TOKEN", "Authorization token required")
                return
            }

            claims, err := tokenSvc.ValidateAccessToken(strings.TrimPrefix(authHeader, "Bearer "))
            if err != nil {
                response.Fail(w, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid or expired token")
                return
            }

            ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

### Step 7.2 — Rate Limiter (`internal/middleware/rate_limiter.go`)

```go
package middleware

import (
    "net/http"
    "sync"
    "time"
    "golang.org/x/time/rate"
    "github.com/username/my-api/pkg/response"
)

type ipLimiter struct {
    limiter  *rate.Limiter
    lastSeen time.Time
}

type RateLimiter struct {
    mu       sync.Mutex
    limiters map[string]*ipLimiter
    rps      rate.Limit
    burst    int
}

func NewRateLimiter(rps, burst int) *RateLimiter {
    rl := &RateLimiter{
        limiters: make(map[string]*ipLimiter),
        rps:      rate.Limit(rps),
        burst:    burst,
    }
    go rl.cleanup()
    return rl
}

func (rl *RateLimiter) cleanup() {
    for {
        time.Sleep(5 * time.Minute)
        rl.mu.Lock()
        for ip, il := range rl.limiters {
            if time.Since(il.lastSeen) > 10*time.Minute {
                delete(rl.limiters, ip)
            }
        }
        rl.mu.Unlock()
    }
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ip := r.RemoteAddr
        rl.mu.Lock()
        if _, ok := rl.limiters[ip]; !ok {
            rl.limiters[ip] = &ipLimiter{limiter: rate.NewLimiter(rl.rps, rl.burst)}
        }
        rl.limiters[ip].lastSeen = time.Now()
        limiter := rl.limiters[ip].limiter
        rl.mu.Unlock()

        if !limiter.Allow() {
            response.Fail(w, http.StatusTooManyRequests, "RATE_LIMIT", "Too many requests")
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

---

## Phase 8 — Router & Server

### Step 8.1 — Router (`internal/infrastructure/httpserver/router.go`)

```go
package httpserver

import (
    "net/http"
    "github.com/go-chi/chi/v5"
    chimiddleware "github.com/go-chi/chi/v5/middleware"
    "github.com/username/my-api/internal/handler"
    "github.com/username/my-api/internal/middleware"
    httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(
    userHandler *handler.UserHandler,
    authMiddleware func(http.Handler) http.Handler,
    rateLimiter *middleware.RateLimiter,
) http.Handler {
    r := chi.NewRouter()

    // Global middleware
    r.Use(chimiddleware.RequestID)
    r.Use(chimiddleware.RealIP)
    r.Use(chimiddleware.Recoverer)
    r.Use(middleware.Logger)
    r.Use(middleware.SecurityHeaders)
    r.Use(rateLimiter.Middleware)

    // Health check
    r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"status":"ok"}`))
    })

    // Swagger docs (development only)
    r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json")))

    // API v1
    r.Route("/api/v1", func(r chi.Router) {
        // Public routes
        r.Post("/auth/register", userHandler.Register)
        r.Post("/auth/login",    userHandler.Login)
        r.Post("/auth/refresh",  userHandler.RefreshToken)

        // Protected routes
        r.Group(func(r chi.Router) {
            r.Use(authMiddleware)
            r.Get("/users/me",       userHandler.GetProfile)
            r.Put("/users/me",       userHandler.UpdateProfile)
        })
    })

    return r
}
```

### Step 8.2 — Server dengan Graceful Shutdown (`cmd/api/main.go`)

```go
package main

import (
    "context"
    "fmt"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/rs/zerolog/log"
    "github.com/username/my-api/config"
    "github.com/username/my-api/internal/handler"
    "github.com/username/my-api/internal/infrastructure/httpserver"
    infraPostgres "github.com/username/my-api/internal/infrastructure/postgres"
    infraRedis "github.com/username/my-api/internal/infrastructure/redis"
    "github.com/username/my-api/internal/middleware"
    "github.com/username/my-api/internal/usecase"
    "github.com/username/my-api/pkg/logger"
    "github.com/username/my-api/pkg/token"
    "github.com/username/my-api/pkg/validator"

    _ "github.com/username/my-api/docs" // swagger embed
)

// @title           My API
// @version         1.0
// @description     REST API Boilerplate
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
    // Config
    cfg, err := config.Load()
    if err != nil {
        log.Fatal().Err(err).Msg("failed to load config")
    }

    // Logger
    logger.Init(cfg.App.Env)

    // DB
    db, err := infraPostgres.NewPool(cfg.DB)
    if err != nil {
        log.Fatal().Err(err).Msg("failed to connect to postgres")
    }
    defer db.Close()

    // Redis
    rdb, err := infraRedis.NewClient(cfg.Redis)
    if err != nil {
        log.Fatal().Err(err).Msg("failed to connect to redis")
    }
    defer rdb.Close()

    // Token service
    tokenSvc := token.NewJWT(cfg.JWT)

    // Validator
    v := validator.New()

    // Repository layer
    userRepo := infraPostgres.NewUserRepository(db)

    // UseCase layer
    userUC := usecase.NewUserUseCase(userRepo)

    // Handler layer
    userHandler := handler.NewUserHandler(userUC, v)

    // Middleware
    authMw := middleware.Auth(tokenSvc)
    rateLimiter := middleware.NewRateLimiter(cfg.RateLimit.RPS, cfg.RateLimit.Burst)

    // Router
    router := httpserver.NewRouter(userHandler, authMw, rateLimiter)

    // HTTP Server
    srv := &http.Server{
        Addr:         fmt.Sprintf(":%s", cfg.App.Port),
        Handler:      router,
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 30 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Start
    go func() {
        log.Info().Str("port", cfg.App.Port).Msg("server started")
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal().Err(err).Msg("server error")
        }
    }()

    // Graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    log.Info().Msg("shutting down server...")
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        log.Error().Err(err).Msg("server forced to shutdown")
    }

    log.Info().Msg("server exited")
}
```

---

## Phase 9 — Migration & Database

### Step 9.1 — Migration Files

**`migrations/000001_create_users_table.up.sql`**
```sql
CREATE TYPE user_role AS ENUM ('admin', 'user');

CREATE TABLE users (
    id         BIGSERIAL    PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    email      VARCHAR(255) NOT NULL UNIQUE,
    password   VARCHAR(255) NOT NULL,
    role       user_role    NOT NULL DEFAULT 'user',
    bio        TEXT,                          -- nullable: null.String
    avatar_url VARCHAR(500),                  -- nullable: null.String
    deleted_at TIMESTAMPTZ,                   -- nullable: null.Time (soft delete)
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email      ON users(email);
CREATE INDEX idx_users_deleted_at ON users(deleted_at) WHERE deleted_at IS NULL;

-- Auto-update updated_at
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_set_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
```

**`migrations/000001_create_users_table.down.sql`**
```sql
DROP TRIGGER IF EXISTS users_set_updated_at ON users;
DROP FUNCTION IF EXISTS set_updated_at();
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS user_role;
```

---

## Phase 10 — Makefile Lengkap

```makefile
# ============================================================
# Golang REST API Boilerplate — Makefile
# ============================================================

APP_NAME    := my-api
MAIN_PATH   := ./cmd/api/.
BUILD_DIR   := ./bin
MIGRATE_CLI := migrate
DB_URL      := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

# Load .env jika ada
ifneq (,$(wildcard .env))
    include .env
    export
endif

.PHONY: all build run dev clean \
        migrate-up migrate-down migrate-create migrate-force migrate-version migrate-drop \
        test test-cover lint fmt \
        docker-up docker-down docker-logs \
        swagger help

## ─── Build & Run ────────────────────────────────────────────

all: build

## Build binary ke ./bin/
build:
	@echo "==> Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "==> Binary: $(BUILD_DIR)/$(APP_NAME)"

## Run binary yang sudah di-build
run: build
	@echo "==> Running $(APP_NAME)..."
	$(BUILD_DIR)/$(APP_NAME)

## Hot reload dengan Air (install: go install github.com/air-verse/air@latest)
dev:
	@echo "==> Starting hot reload with Air..."
	air

## Hapus build artifacts
clean:
	@echo "==> Cleaning..."
	rm -rf $(BUILD_DIR) ./tmp

## ─── Migration ──────────────────────────────────────────────

## Jalankan semua migration yang belum diapply
migrate-up:
	@echo "==> Running migrations UP..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" up

## Rollback 1 step migration
migrate-down:
	@echo "==> Running migrations DOWN (1 step)..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" down 1

## Rollback semua migration
migrate-down-all:
	@echo "==> Running migrations DOWN ALL..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" down -all

## Buat migration baru: make migrate-create NAME=add_posts_table
migrate-create:
	@echo "==> Creating migration: $(NAME)"
	$(MIGRATE_CLI) create -ext sql -dir ./migrations -seq $(NAME)

## Tampilkan versi migration saat ini
migrate-version:
	@echo "==> Current migration version:"
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" version

## Force set versi migration (gunakan saat dirty state): make migrate-force VERSION=1
migrate-force:
	@echo "==> Force setting migration version to $(VERSION)..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" force $(VERSION)

## Drop semua tabel (HATI-HATI: menghapus semua data!)
migrate-drop:
	@echo "==> Dropping all tables (DANGEROUS)..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" drop -f

## ─── Testing ────────────────────────────────────────────────

## Jalankan semua tests
test:
	@echo "==> Running tests..."
	go test ./... -race -timeout 60s

## Test dengan coverage report
test-cover:
	@echo "==> Running tests with coverage..."
	go test ./... -race -coverprofile=coverage.out -covermode=atomic
	go tool cover -html=coverage.out -o coverage.html
	@echo "==> Coverage report: coverage.html"

## Test hanya satu package: make test-pkg PKG=./internal/usecase/...
test-pkg:
	go test $(PKG) -v -race

## ─── Code Quality ───────────────────────────────────────────

## Jalankan golangci-lint
lint:
	@echo "==> Running linter..."
	golangci-lint run ./...

## Format semua Go files
fmt:
	@echo "==> Formatting code..."
	gofmt -s -w .
	goimports -w .

## Tidy go.mod dan go.sum
tidy:
	@echo "==> Tidying modules..."
	go mod tidy

## Cek vulnerabilities
vuln:
	@echo "==> Checking vulnerabilities..."
	govulncheck ./...

## ─── API Docs (Swagger) ─────────────────────────────────────

## Generate swagger docs dari komentar
swagger:
	@echo "==> Generating Swagger docs..."
	swag init -g ./cmd/api/main.go -o ./docs

## ─── Docker ─────────────────────────────────────────────────

## Jalankan semua service (app + postgres + redis)
docker-up:
	@echo "==> Starting Docker services..."
	docker compose up -d --build

## Hentikan semua service
docker-down:
	@echo "==> Stopping Docker services..."
	docker compose down

## Hentikan dan hapus semua volumes (data hilang!)
docker-down-clean:
	@echo "==> Stopping Docker services and removing volumes..."
	docker compose down -v

## Lihat logs semua service
docker-logs:
	docker compose logs -f

## Lihat logs hanya service app
docker-logs-app:
	docker compose logs -f app

## Masuk ke container app
docker-exec:
	docker compose exec app sh

## Build Docker image saja
docker-build:
	docker build -t $(APP_NAME):latest .

## ─── Utility ────────────────────────────────────────────────

## Cek semua tools yang dibutuhkan sudah ter-install
check-tools:
	@echo "==> Checking required tools..."
	@which air          || echo "MISSING: air          (go install github.com/air-verse/air@latest)"
	@which migrate      || echo "MISSING: migrate      (go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest)"
	@which swag         || echo "MISSING: swag         (go install github.com/swaggo/swag/cmd/swag@latest)"
	@which golangci-lint|| echo "MISSING: golangci-lint (go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)"
	@echo "==> Done."

## Print semua Makefile commands
help:
	@echo ""
	@echo "$(APP_NAME) — Available commands:"
	@echo ""
	@grep -E '^##' Makefile | sed 's/## /  /' | sed 's/^  make /  /'
	@echo ""
```

---

## Phase 11 — Docker Setup

### `Dockerfile` (Multi-stage, minimal image)

```dockerfile
# ── Stage 1: Build ──────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/api ./cmd/api/.

# ── Stage 2: Run ─────────────────────────────────────────────
FROM scratch

WORKDIR /app

# Copy essentials dari builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /app/bin/api .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

ENTRYPOINT ["/app/api"]
```

### `docker-compose.yml`

```yaml
version: "3.9"

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      APP_ENV: development
      APP_PORT: 8080
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: secret
      DB_NAME: my_api_db
      DB_SSLMODE: disable
      REDIS_HOST: redis
      REDIS_PORT: 6379
      JWT_SECRET: change-this-secret-key-min-32-chars
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    restart: unless-stopped

  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: secret
      POSTGRES_DB: my_api_db
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redisdata:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  pgdata:
  redisdata:
```

---

## Phase 12 — Linter Config

### `.golangci.yml`

```yaml
linters:
  enable:
    - errcheck
    - gosimple
    - govet
    - ineffassign
    - staticcheck
    - unused
    - gofmt
    - goimports
    - revive
    - gosec
    - bodyclose
    - contextcheck
    - noctx
    - sqlclosecheck
    - unparam

linters-settings:
  gosec:
    severity: medium
    confidence: medium
  revive:
    rules:
      - name: exported
        severity: warning

issues:
  exclude-rules:
    - path: "_test.go"
      linters:
        - gosec
        - errcheck
```

---

## Checklist Build Order

```
[ ] Phase 1  — go mod init, install deps, .env.example, .air.toml
[ ] Phase 2  — config/config.go, pkg/logger
[ ] Phase 3  — internal/entity, internal/dto
[ ] Phase 4  — internal/repository (interface), internal/usecase
[ ] Phase 5  — internal/infrastructure/postgres, redis
[ ] Phase 6  — pkg/response, pkg/apierror, pkg/validator, internal/handler
[ ] Phase 7  — internal/middleware (auth, rate_limiter, logger, cors)
[ ] Phase 8  — internal/infrastructure/httpserver/router, cmd/api/main.go
[ ] Phase 9  — migrations SQL files
[ ] Phase 10 — Makefile
[ ] Phase 11 — Dockerfile, docker-compose.yml
[ ] Phase 12 — .golangci.yml
[ ] Final    — make docker-up, make migrate-up, make dev
```

---

## Quick Start (setelah semua file dibuat)

```bash
# 1. Copy dan isi env
cp .env.example .env

# 2. Cek semua tools tersedia
make check-tools

# 3. Jalankan Postgres + Redis
make docker-up

# 4. Jalankan migration
make migrate-up

# 5. Generate swagger docs
make swagger

# 6. Jalankan app dengan hot reload
make dev

# 7. Test endpoint
curl http://localhost:8080/health
curl http://localhost:8080/swagger/index.html
```

---

*Generated for: Golang REST API Boilerplate — Clean Architecture*
