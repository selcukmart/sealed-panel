# Phase 5: Vault Integration + Key Management

**Duration:** 1 week
**Status:** Pending
**Dependencies:** Phase 2, Phase 4

---

## Objectives

- HashiCorp Vault for all key management
- Transit secrets engine for encryption/decryption
- Shamir unseal for Vault itself
- Key rotation policies
- Dynamic database credentials

---

## Tasks

### 5.1 Vault Setup (2 days)

- [ ] Vault deployment on K8s (Helm chart)
- [ ] Auto-unseal with Hetzner KMS or transit unseal
- [ ] Audit logging enabled
- [ ] Access policies per service

### 5.2 Transit Engine (2 days)

- [ ] Encryption keys stored in Vault transit
- [ ] Application calls Vault API for encrypt/decrypt
- [ ] Key rotation policy (automatic, configurable interval)
- [ ] Named keys per data category

### 5.3 Dynamic Credentials (1 day)

- [ ] Database credentials rotated by Vault
- [ ] Short-lived credentials (TTL-based)
- [ ] No hardcoded DB passwords anywhere
