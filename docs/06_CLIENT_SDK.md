# Phase 6: Client SDK (Web UI + CLI)

**Duration:** 2 weeks
**Status:** Pending
**Dependencies:** Phase 1, Phase 2, Phase 3

---

## Objectives

- Web UI for admin panel (the actual panel users interact with)
- CLI tool for automation and scripting
- Screen security features (blur, clear, stealth mode)
- Export controls (configurable print/copy/paste restrictions)

---

## Tasks

### 6.1 Web UI (7 days)

- [ ] Minimal frontend (Templ or vanilla JS, no heavy frameworks)
- [ ] Login flow (two-step, no PII visible)
- [ ] Dashboard with role-based menu
- [ ] Data viewer (encrypted data displayed only after auth)
- [ ] Seal request UI (request, provide share, status)
- [ ] Quick-blur button (keyboard shortcut: ESC)
- [ ] Quick-clear button (keyboard shortcut: Ctrl+Shift+X)
- [ ] Stealth mode (panel appears as calculator or notes app)
- [ ] Auto-logout countdown timer
- [ ] Dark mode by default

### 6.2 CLI Tool (3 days)

- [ ] `sealed-cli login` (two-step auth)
- [ ] `sealed-cli data create/get/list/delete`
- [ ] `sealed-cli seal request/provide/status`
- [ ] `sealed-cli admin users/roles`
- [ ] JSON and table output formats
- [ ] Config file for server URL and session token

### 6.3 Export Controls (1 day)

- [ ] CSS: disable print, disable text selection (configurable per role)
- [ ] JS: intercept copy/paste events (configurable)
- [ ] Watermark on screen (user nickname + timestamp)
- [ ] Screenshot detection (best effort, not foolproof)
