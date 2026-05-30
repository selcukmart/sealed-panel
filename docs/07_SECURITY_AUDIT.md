# Phase 7: Security Audit + Hardening

**Duration:** Ongoing
**Status:** Pending
**Dependencies:** All phases

---

## Objectives

- Security audit (internal + external)
- Penetration testing
- Dependency scanning
- Hardening based on findings
- Security documentation for users

---

## Tasks

### 7.1 Automated Security (ongoing)

- [ ] gosec in CI pipeline
- [ ] Trivy container scanning
- [ ] Dependency vulnerability scanning (govulncheck)
- [ ] SAST (static analysis security testing)
- [ ] Secret scanning in git history

### 7.2 Manual Audit Checklist

- [ ] Authentication bypass attempts
- [ ] Encryption key extraction attempts
- [ ] SQL injection (should be impossible with encrypted storage)
- [ ] Timing attacks on auth
- [ ] Memory dump analysis (are keys in memory longer than needed?)
- [ ] Network sniffing (is TLS enforced everywhere?)
- [ ] Session hijacking attempts
- [ ] Seal system: can shares be brute-forced?

### 7.3 Hardening

- [ ] Minimal container image (distroless or scratch)
- [ ] Read-only filesystem where possible
- [ ] No shell in production container
- [ ] Resource limits (CPU, memory) to prevent DoS
- [ ] Rate limiting on all endpoints
- [ ] Connection limits per IP
- [ ] Fail2ban equivalent for repeated auth failures

### 7.4 Documentation

- [ ] Security model document (public)
- [ ] Threat model document (public)
- [ ] Responsible disclosure policy
- [ ] Security contact information
- [ ] CVE handling process

---

## Compliance Targets (future)

| Standard | Relevance | Status |
|----------|-----------|--------|
| OWASP Top 10 | API security | Planned |
| SOC 2 Type II | Cloud security | Future |
| GDPR/DSGVO | By design (no PII stored) | Built-in |
| ISO 27001 | Information security | Experience from FLZR project |
