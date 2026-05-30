# Phase 2: Seal System (Shamir's Secret Sharing)

**Duration:** 2 weeks
**Status:** Pending
**Dependencies:** Phase 1

---

## Objectives

- Multi-party seal authorization using Shamir's Secret Sharing
- Configurable threshold (e.g., 3-of-5 keyholders needed)
- Seal request/approval workflow
- Sealed data CRUD (create sealed, request unseal, provide shares, access data)

---

## Tasks

### 2.1 Shamir Integration (3 days)

- [ ] Integrate hashicorp/vault/shamir package
- [ ] Split secret into N shares with threshold T
- [ ] Combine T shares to reconstruct secret
- [ ] Share distribution mechanism
- [ ] Share validation (prevent duplicate shares from same keyholder)

### 2.2 Seal Workflow (4 days)

- [ ] Create sealed data (encrypted + split key into shares)
- [ ] Request unseal (initiates approval process)
- [ ] Provide share (keyholder submits their share)
- [ ] Track collected shares (how many of T provided?)
- [ ] Auto-unseal when threshold reached
- [ ] Timeout for seal requests (configurable)
- [ ] Audit trail for seal operations (who sealed, who unsealed, when)

### 2.3 Sealed Data Storage (2 days)

- [ ] Sealed data model (encrypted blob + seal metadata)
- [ ] Share storage (encrypted shares per keyholder)
- [ ] Seal status tracking (pending, partially_unsealed, unsealed, expired)

### 2.4 Tests (1 day)

- [ ] Unit tests for Shamir split/combine
- [ ] Integration tests for full seal/unseal workflow
- [ ] Edge cases: duplicate shares, expired requests, insufficient shares

---

## API Endpoints (Phase 2)

```
POST   /api/v1/sealed              Create sealed data (requires degree >= 5)
GET    /api/v1/sealed              List sealed data (metadata only)
POST   /api/v1/sealed/:id/request  Request unseal
POST   /api/v1/sealed/:id/share    Provide keyholder share
GET    /api/v1/sealed/:id          Get data (only if unsealed)
GET    /api/v1/sealed/:id/status   Seal status (shares collected / threshold)
```
