# Sealed Panel

[![Go Version](https://img.shields.io/badge/go-%3E%3D1.23-blue.svg)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

A zero-knowledge admin panel where data remains meaningless even if stolen. Built with end-to-end encryption, multi-party seal authorization, and auto-expiring data.

## Core Principles

- **Zero Knowledge**: No personal identifiers (emails, names, IDs) stored in the system. Users are pseudonymous.
- **Data Meaninglessness**: Every database entry is encrypted. Captured data has no value without the decryption keys.
- **Multi-Party Seal**: Sensitive operations require authorization from multiple keyholders using Shamir's Secret Sharing.
- **Auto-Vanish**: Data can have a time-to-live. Expired data is cryptographically destroyed, not just deleted.
- **Panel Security Over Speed**: Security is never traded for performance.

## Architecture

```
sealed-panel/
  cmd/server/          Entry point
  internal/
    api/               REST API handlers (Gin)
    auth/              Two-step authentication, session management
    config/            Configuration loading
    crypto/            Encryption layers, custom cipher, key management
    middleware/         Auth middleware, VPN enforcement, rate limiting
    seal/              Multi-party seal (Shamir's Secret Sharing)
    storage/           Encrypted storage layer (SQLCipher / pgcrypto)
  deployments/
    docker/            Docker Compose setup
    k8s/               Kubernetes manifests + Helm chart
    terraform/         Hetzner Cloud IaC
  docs/                Architecture decisions, security model
  tests/               Integration and security tests
```

## Security Features

- **Encryption**: AES-256-GCM + ChaCha20-Poly1305 layered encryption with configurable custom cipher
- **Storage**: All data encrypted at rest (SQLCipher or PostgreSQL pgcrypto). No auto-increment IDs (UUID v7).
- **Authentication**: Two-step password login (no SMS/email 2FA by design, to avoid PII leakage)
- **Seal System**: Shamir's Secret Sharing for multi-party authorization. 3-of-5 keyholders required for sensitive data.
- **Auto-Vanish**: TTL-based cryptographic data destruction. Keys are destroyed, making data unrecoverable.
- **Access**: VPN/proxy layer enforced at network level. Direct access blocked.
- **Anonymity**: No user movement logging, no IP logging, no location tracking.
- **Screen Security**: Quick-blur and quick-clear API for client applications.
- **Stealth Mode**: Panel can present itself as a different application (client-side implementation).
- **Role System**: Degree-based hierarchical roles with profiled menu access.
- **Export Control**: Configurable print, copy-paste, and export restrictions per role.

## Quick Start

```bash
# Clone
git clone https://github.com/selcukmart/sealed-panel.git
cd sealed-panel

# Run with Docker
make docker-up

# Or run locally (requires Go 1.23+)
make run

# Run tests
make test
```

## Configuration

```yaml
# config.yaml
server:
  port: 8443
  tls: true

encryption:
  primary: aes-256-gcm
  secondary: chacha20-poly1305
  custom_cipher: true

seal:
  threshold: 3      # minimum keyholders needed
  total_shares: 5   # total keyholders

storage:
  driver: sqlcipher  # or pgcrypto
  encryption_key_source: vault

auth:
  steps: 2
  session_ttl: 15m
  auto_logout: 5m

security:
  vpn_required: true
  log_user_activity: false
  auto_vanish_default_ttl: 720h  # 30 days
```

## Roadmap

- [ ] Phase 1: Core API + encrypted storage + auth
- [ ] Phase 2: Seal system (Shamir's Secret Sharing)
- [ ] Phase 3: Auto-vanish + TTL management
- [ ] Phase 4: Kubernetes deployment + Terraform
- [ ] Phase 5: Vault integration + key management
- [ ] Phase 6: Client SDK (Web, CLI)
- [ ] Phase 7: Security audit + penetration testing

## Why This Exists

Most admin panels prioritize convenience. This one prioritizes the opposite: even if the database is stolen, the server is compromised, or an insider goes rogue, the data remains meaningless.

This is for organizations where data exposure is not an inconvenience but a threat.

## Contributing

Contributions welcome. Please read [CONTRIBUTING.md](docs/CONTRIBUTING.md) before submitting PRs.

Security vulnerabilities should be reported privately. Do not open public issues for security bugs.

## License

MIT License. See [LICENSE](LICENSE) for details.

## Author

Selcuk Mart - [@martselcuk](https://medium.com/@martselcuk)
