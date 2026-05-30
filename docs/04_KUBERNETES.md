# Phase 4: Kubernetes + Terraform Deployment

**Duration:** 2 weeks
**Status:** Pending
**Dependencies:** Phase 1

---

## Objectives

- Kubernetes manifests for all components
- Helm chart for configurable deployment
- Terraform for Hetzner Cloud infrastructure
- Network policies (VPN enforcement at cluster level)
- TLS termination at ingress

---

## Tasks

### 4.1 Kubernetes Manifests (3 days)

- [ ] App Deployment (sealed-panel Go binary)
- [ ] DB StatefulSet (PostgreSQL with pgcrypto)
- [ ] ConfigMap (non-sensitive config)
- [ ] Secrets (managed by Vault, not K8s secrets)
- [ ] Service + Ingress (TLS, cert-manager)
- [ ] NetworkPolicy (VPN CIDR only)
- [ ] PersistentVolumeClaim (encrypted storage)
- [ ] Kustomize overlays: staging, production

### 4.2 Helm Chart (2 days)

- [ ] Chart.yaml, values.yaml
- [ ] Configurable replicas, resources, TTLs
- [ ] Subchart for PostgreSQL (bitnami/postgresql)
- [ ] Subchart for Vault (hashicorp/vault)
- [ ] Ingress with annotations for cert-manager

### 4.3 Terraform (3 days)

- [ ] Hetzner Cloud provider setup
- [ ] K8s cluster (k3s or Hetzner managed)
- [ ] Node pools (cx21 or cx31)
- [ ] Firewall rules (allow VPN CIDR only)
- [ ] Load balancer
- [ ] DNS records
- [ ] Remote state backend (Hetzner Object Storage or S3)
- [ ] Terraform modules for reusability

### 4.4 CI/CD Enhancement (2 days)

- [ ] GitHub Actions: build Docker image
- [ ] Push to GitHub Container Registry (ghcr.io)
- [ ] Deploy to staging K8s (kubectl apply or helm upgrade)
- [ ] Deploy to production (manual approval gate)
- [ ] Rollback mechanism

---

## Infrastructure Budget

| Resource | Spec | Monthly Cost |
|----------|------|-------------|
| K8s nodes (3x) | Hetzner CX21 (2 vCPU, 4GB) | ~30 EUR |
| Load Balancer | Hetzner LB11 | ~6 EUR |
| Volume Storage | 20GB SSD | ~2 EUR |
| Object Storage | Terraform state | ~1 EUR |
| **Total** | | **~39 EUR/month** |
