# Phase 1: Core API + Encrypted Storage + Auth

**Duration:** 2 weeks
**Status:** Pending
**Dependencies:** Phase 0

---

## Objectives

- Working REST API with Gin framework
- Encrypted SQLCipher storage layer
- Two-step authentication (password + PIN)
- UUID v7 for all primary keys
- Pseudonymous user system (nickname + numeric postfix)
- Role-based access control with degree hierarchy
- Auto-logout after inactivity

---

## Tasks

### 1.1 HTTP Server Setup (2 days)

- [ ] Gin router with TLS
- [ ] Middleware chain: recovery, logger (no PII), CORS, auth
- [ ] Health check endpoint (/health)
- [ ] Graceful shutdown
- [ ] Configuration loading from YAML
- [ ] Request/response DTOs

### 1.2 Storage Layer (3 days)

- [ ] SQLCipher integration (CGO required)
- [ ] Repository pattern (interface-based, swappable backends)
- [ ] Encrypted field helpers (encrypt before write, decrypt after read)
- [ ] UUID v7 generation for all IDs
- [ ] Migration system (golang-migrate or custom)
- [ ] No auto-increment IDs anywhere

### 1.3 User System (2 days)

- [ ] User registration (nickname + 3 digit postfix, no PII)
- [ ] Nickname validation (no real names, emails, phone numbers)
- [ ] Password hashing (Argon2id)
- [ ] User listing (admin only, pseudonymous)

### 1.4 Two-Step Authentication (2 days)

- [ ] Step 1: nickname + password
- [ ] Step 2: PIN (set during registration)
- [ ] Session token generation (opaque, not JWT to avoid client-side data)
- [ ] Session TTL (configurable, default 15 min)
- [ ] Auto-logout after inactivity (configurable, default 5 min)
- [ ] No SMS, no email, no phone (by design: avoids PII leakage)

### 1.5 Role System (1 day)

- [ ] Degree-based hierarchy (e.g., degree 1 = viewer, degree 5 = admin, degree 10 = superadmin)
- [ ] Role assignments per user
- [ ] Middleware: check degree for each endpoint
- [ ] Menu profile system (which menu items visible per degree)

### 1.6 Tests (ongoing)

- [ ] Unit tests for crypto, auth, storage
- [ ] Integration tests for API endpoints
- [ ] Minimum 80% coverage target

---

## API Endpoints (Phase 1)

```
POST   /api/v1/auth/register      Register (nickname + password + PIN)
POST   /api/v1/auth/login/step1   First factor (nickname + password)
POST   /api/v1/auth/login/step2   Second factor (PIN)
POST   /api/v1/auth/logout        Invalidate session
GET    /api/v1/auth/session        Session status

GET    /api/v1/users/me            Current user profile
PUT    /api/v1/users/me            Update profile

GET    /api/v1/admin/users         List users (admin, degree >= 5)
PUT    /api/v1/admin/users/:id/role   Assign role (admin)

GET    /health                      Health check
```
