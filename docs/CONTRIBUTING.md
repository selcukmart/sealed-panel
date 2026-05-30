# Contributing to Sealed Panel

## Security First

If you find a security vulnerability, do NOT open a public issue. Contact the maintainer privately.

## Development Setup

```bash
# Prerequisites: Go 1.23+, Docker, Make

git clone https://github.com/selcukmart/sealed-panel.git
cd sealed-panel
make build
make test
```

## Pull Request Process

1. Fork the repo
2. Create a feature branch (`feat/your-feature`)
3. Write tests for new functionality
4. Ensure all tests pass (`make test`)
5. Run linter (`make lint`)
6. Submit PR with clear description

## Commit Convention

```
feat: add seal request endpoint
fix: prevent duplicate shares in unseal flow
docs: update Phase 2 task list
test: add integration tests for auth flow
refactor: extract encryption into separate package
```

## Code Standards

- All exported functions must have doc comments
- No hardcoded secrets or credentials
- All data must go through the encryption layer
- No logging of PII (user IDs, IPs, nicknames in production logs)
- Tests required for all new packages
