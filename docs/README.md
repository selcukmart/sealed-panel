# Sealed Panel - Project Plan

**Author:** Selcuk Mart
**Date:** 30.05.2026
**Status:** Phase 0 - Planning
**License:** MIT (Open Source)

---

## Vision

A zero-knowledge admin panel where captured data has no value. Built for organizations where data exposure is not an inconvenience but a threat.

---

## Phases

| Phase | Title | Duration | Status |
|-------|-------|----------|--------|
| 0 | [Planning and Architecture](./00_PLANNING.md) | 1 week | In Progress |
| 1 | [Core API + Encrypted Storage + Auth](./01_CORE_API.md) | 2 weeks | Pending |
| 2 | [Seal System (Shamir's Secret Sharing)](./02_SEAL_SYSTEM.md) | 2 weeks | Pending |
| 3 | [Auto-Vanish + TTL Management](./03_AUTO_VANISH.md) | 1 week | Pending |
| 4 | [Kubernetes + Terraform Deployment](./04_KUBERNETES.md) | 2 weeks | Pending |
| 5 | [Vault Integration + Key Management](./05_VAULT.md) | 1 week | Pending |
| 6 | [Client SDK (Web UI + CLI)](./06_CLIENT_SDK.md) | 2 weeks | Pending |
| 7 | [Security Audit + Hardening](./07_SECURITY_AUDIT.md) | Ongoing | Pending |

---

## Technology Stack

| Component | Technology | Reason |
|-----------|-----------|--------|
| Language | Go 1.23 | Compiled, strong crypto stdlib, K8s native |
| HTTP Framework | Gin | Lightweight, fast, battle-tested |
| Database | SQLCipher (dev) / PostgreSQL + pgcrypto (prod) | Encrypted at rest |
| Key Management | HashiCorp Vault | Industry standard, Shamir built-in |
| Container | Docker + multi-stage build | Minimal attack surface (alpine) |
| Orchestration | Kubernetes (k3s / Hetzner managed) | Production-grade, auto-scaling |
| IaC | Terraform (Hetzner provider) | Reproducible infrastructure |
| CI/CD | GitHub Actions | Public repo, free for open source |
| Monitoring | Prometheus + Grafana | K8s native observability |

---

## Architecture Overview

```
Client (Web/CLI/Mobile)
    |
    | HTTPS + VPN enforced
    |
[Nginx Ingress / K8s]
    |
[API Gateway Middleware]
    |--- VPN check
    |--- Rate limiting
    |--- Auth validation
    |
[Sealed Panel API (Go)]
    |
    |--- /api/auth/*        Two-step authentication
    |--- /api/data/*         CRUD with encryption
    |--- /api/seal/*         Multi-party seal operations
    |--- /api/admin/*        Role-based admin operations
    |
[Encryption Layer]
    |--- AES-256-GCM (Layer 1)
    |--- Custom Cipher (Layer 2, pluggable)
    |
[Storage Layer]
    |--- SQLCipher / pgcrypto
    |--- UUID v7 primary keys
    |--- Encrypted at rest
    |
[Vault]
    |--- Encryption keys
    |--- Shamir shares
    |--- TLS certificates
```
