# Phase 3: Auto-Vanish + TTL Management

**Duration:** 1 week
**Status:** Pending
**Dependencies:** Phase 1, Phase 2

---

## Objectives

- Time-to-live for all data entries
- Cryptographic destruction (key deletion, not data deletion)
- User-configurable TTL per record
- System-wide default TTL
- Scheduled vanish worker (background goroutine)

---

## Tasks

### 3.1 TTL System (2 days)

- [ ] TTL field on all data records
- [ ] Default TTL from config (720h = 30 days)
- [ ] Per-record TTL override (set by creator)
- [ ] TTL extension (requires seal approval for sensitive data)

### 3.2 Cryptographic Destruction (2 days)

- [ ] Key destruction (delete encryption key, data becomes unrecoverable)
- [ ] Difference from deletion: data bytes remain but are meaningless
- [ ] Verification: attempt decrypt after vanish must fail
- [ ] Cascading vanish: sealed data shares also destroyed

### 3.3 Vanish Worker (1 day)

- [ ] Background goroutine checking expired records
- [ ] Configurable check interval (default: every 60 seconds)
- [ ] Batch processing (don't vanish one-by-one)
- [ ] Graceful shutdown awareness

---

## API Endpoints (Phase 3)

```
PUT    /api/v1/data/:id/ttl        Set/update TTL
GET    /api/v1/data/:id/ttl        Get remaining TTL
POST   /api/v1/data/:id/vanish     Force immediate vanish (requires seal)
GET    /api/v1/admin/vanish/queue   Upcoming vanish schedule (admin)
```
