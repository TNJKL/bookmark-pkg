# Bookmark Shared Package (`bookmark-pkg`)

[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Coverage Status](https://img.shields.io/badge/Coverage-70%25%2B-success?style=flat&logo=codecov)](https://github.com/TNJKL/bookmark-pkg)

`bookmark-pkg` is a central Go shared library providing core infrastructure abstractions, security middlewares, standardized response builders, database utilities, and rate-limiting components across microservices (such as `user-service` and `bookmark-service`).

---

##  Architecture & Package Overview

```
bookmark-pkg/
├── middlewares/       # Security & Rate Limiting Gin HTTP Middlewares
├── ratelimit/         # Redis Rate Limit Repository & Pipeline Engine
└── pkg/
    ├── dbutils/       # Database Error Mapping & Constraint Classifier
    ├── jwtutils/      # RSA Public/Private Key JWT Signer & Verifier
    ├── logger/        # Zero-allocation Structured Logging (Zerolog)
    ├── redis/         # Redis Client Factory & Miniredis Mock Fixtures
    ├── requestutils/  # Strongly-Typed Request Binding & JWT Claim Extractor
    ├── response/      # Uniform HTTP Response Schemas & Validation Formatters
    ├── sqldb/         # GORM PostgreSQL Driver, Migrator & SQLite Test Fixtures
    └── utils/         # Base62, Bcrypt Hasher, Prefix Routing, Key Generators
```

---

## Features & Component Index

### 1. HTTP Middlewares (`/middlewares`)
- **`JWTAuth`**: Validates Authorization Bearer headers using RSA Public Keys and injects parsed `jwt.MapClaims` into the Gin context.
- **`RateLimit`**: Sliding-window rate limiter per user ID built on top of Redis pipeline transactions (`INCR` + `EXPIRE`).

### 2. Rate Limiter Engine (`/ratelimit`)
- **`Repo`**: Interface defining `IncreaseRateLimit` and `GetCurrentRateLimit`.
- **`NewRedisRepo`**: High-performance Redis repository supporting pipeline transactions and defensive null-checking.

### 3. JWT & Security (`/pkg/jwtutils`)
- **`JWTGenerator`**: RSA Private Key (`.private.key`) token generator supporting configurable expiration.
- **`JWTValidator`**: RSA Public Key (`.public.key`) token verifier returning validated `jwt.MapClaims`.

### 4. Database & ORM Utilities (`/pkg/dbutils` & `/pkg/sqldb`)
- **`CatchDBError`**: Translates raw PostgreSQL/SQLite unique constraint violations and missing records into domain errors (`ErrRecordNotFound`, `ErrDuplicationUsername`, `ErrDuplicationEmail`).
- **`sqldb.NewClient`**: PostgreSQL connection builder with connection pooling.
- **`sqldb.InitMockDB`**: In-memory SQLite fixture generator for ultra-fast unit/integration tests.

### 5. Redis Infrastructure (`/pkg/redis`)
- **`redis.NewClient`**: Production Redis client initializer.
- **`redis.InitMockRedis`**: Embedded `miniredis` test helper for isolated unit tests without requiring a real Redis instance.

### 6. Request & Response Processing (`/pkg/requestutils` & `/pkg/response`)
- **`BindInputFromRequest[T]`**: Generic JSON/Query/URI binder with automatic `validator/v10` struct validation.
- **`GetUserIDFromRequest`**: Safely extracts the user ID (`sub`) from JWT context claims.
- **`InputFieldError`**: Formats struct validation errors into standardized JSON error messages.

### 7. Helper Utilities (`/pkg/utils`)
- **`base62`**: Base62 integer encoder/decoder with XOR secret masking (`0x3E9A7F2D`).
- **`hash`**: Bcrypt password hashing (`Hash`) and comparison (`Compare`).
- **`prefix`**: Disjoint Prefix Router (`a-h` for Redis Cache, `i-z` for PostgreSQL Bookmarks).
- **`string`**: Cryptographically secure random key generator (`KeyGenerator`).
- **`panic`**: Panic wrapper utilities (`NoErr`, `NoErrWithMsg`).

---

##  Installation

Add the library to your Go microservice module:

```bash
go get github.com/TNJKL/bookmark-pkg@v1.0.0
```

---

## Testing & Code Coverage

Run all unit tests across all packages:

```bash
go test ./...
```

Run test suite with coverage report generation:

```bash
make test
```
