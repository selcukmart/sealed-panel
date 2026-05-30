# Phase 0: Planning and Architecture

**Duration:** 1 week
**Status:** In Progress
**Dependencies:** None

---

## Objectives

- Define the security model and threat scenarios
- Document all encryption layers and key management
- Define the API contract (OpenAPI spec)
- Define the database schema (encrypted fields mapping)
- Define the role and permission hierarchy
- Set up CI/CD pipeline (GitHub Actions)
- Finalize technology decisions

---

## Tasks

### 0.1 Security Model Document

- [ ] Define threat model (who are the adversaries?)
- [ ] Define data classification (what is sensitive, what is metadata?)
- [ ] Define trust boundaries (what trusts what?)
- [ ] Document encryption architecture (layers, key rotation, algorithms)
- [ ] Document the "data meaninglessness" guarantee
- [ ] Define what happens when: server stolen, DB leaked, insider attack, key compromised

### 0.2 API Design

- [ ] Define REST endpoints (OpenAPI 3.0 spec)
- [ ] Authentication flow (two-step password)
- [ ] Seal operations flow (request seal, provide share, unseal)
- [ ] Data CRUD with auto-vanish TTL
- [ ] Role management endpoints
- [ ] Screen security endpoints (blur, clear)
- [ ] Health check and status endpoints

### 0.3 Database Schema

- [ ] Users table (pseudonymous: nickname + numeric postfix only)
- [ ] Roles and permissions tables (degree-based hierarchy)
- [ ] Sealed data table (encrypted blob + metadata)
- [ ] Seal shares table (distributed key fragments)
- [ ] Sessions table (with TTL)
- [ ] Vanish schedule table (TTL tracking)
- [ ] All primary keys: UUID v7
- [ ] All data fields: encrypted

### 0.4 CI/CD Pipeline

- [ ] GitHub Actions workflow: test, lint, build
- [ ] golangci-lint configuration
- [ ] Test coverage reporting
- [ ] Docker image build and push (GitHub Container Registry)
- [ ] Security scanning (gosec, trivy)

### 0.5 Development Environment

- [ ] Docker Compose for local development
- [ ] Makefile targets documented
- [ ] Pre-commit hooks (fmt, vet, lint)
- [ ] Contributing guidelines

---

## Decisions to Make

| Decision | Options | Status |
|----------|---------|--------|
| Primary DB for production | PostgreSQL + pgcrypto vs CockroachDB | Pending |
| Custom cipher implementation | XOR-rotate (simple) vs custom Feistel network | Pending |
| Session storage | In-memory vs Redis (encrypted) | Pending |
| API versioning | URL prefix (/v1/) vs header | Pending |
| UUID version | v4 (random) vs v7 (time-sortable) | Leaning v7 |
