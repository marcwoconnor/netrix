# Deliverable 4 — Disaster Recovery & Failover Procedures

**Owner:** Systems Engineer · **Reviewers:** Network Architect, OT Security, DevOps
**Status:** Design baseline
**Aligns to:** NERC CIP-009 (Recovery), CIP-010 (config backup)

---

## 1. Objectives & metrics

| Tier | Scenario | RTO | RPO |
|------|----------|-----|-----|
| T0 | Single carrier / single bearer loss | **< 5 s** (automatic) | 0 (no data loss; warm bearer) |
| T1 | Single field gateway hardware failure | **< 4 h** (spare swap) | 0 (config from IaC/backup) |
| T2 | PCC head-end component (NGFW/hub) failure | **< 5 s** (HA / iBGP) | 0 |
| T3 | Full PCC loss → BCC promotion | **< 15 min** to control | ≤ 5 min SCADA data (replication) |
| T4 | PKI / issuing-CA loss | **< 8 h** (HSM restore) | 0 (offline root intact) |

RTO/RPO targets are placeholders pending BrightRidge’s **Operating Plan** and BCC
capabilities; the architecture is built to beat these comfortably for T0–T2.

---

## 2. Failover layers (operational view)

This complements the topology failover design (Deliverable 1 §4) with **operator
procedures and verification steps**.

### 2.1 T0 — Carrier/bearer failover (automatic)

**Detection:** IKEv2 DPD + IP SLA probe on primary SIM fails.
**Action (automatic):** IR1101 promotes warm-standby bearer (carrier B); IKEv2 SA
re-establishes; iBGP re-advertises `/29`.
**Operator role:** none required; NOC receives an informational alert.
**Verification:** SIEM shows `bearer-failover` event + restored DNP3 polling within
5 s; KPI dashboard confirms latency back within budget.
**Failback:** dampened (60–300 s dwell) and automatic when primary restored.

### 2.2 T2 — PCC head-end component (automatic)

**NGFW failure:** HA pair fails over (sub-second, session-synced).
**FlexVPN hub failure:** spokes’ iBGP/BFD withdraws PCC hub; BCC hub (higher cost,
standby) takes over.
**Operator role:** acknowledge alert; open ticket; no manual control action.

### 2.3 T3 — Full PCC loss → BCC promotion (orchestrated)

```mermaid
sequenceDiagram
    participant NOC
    participant BFD as Network (BFD/iBGP)
    participant SUR as Survalent (BCC)
    participant SV as SimpliVity (BCC)
    Note over BFD: PCC unreachable detected
    BFD->>BFD: Spokes converge to BCC FlexVPN hub (<5s)
    NOC->>SUR: Confirm/trigger SCADA hot-standby promotion
    SUR->>SV: BCC instance becomes primary (replicated state)
    SUR-->>NOC: Control restored at BCC (target <15 min)
    Note over NOC: Declare DR per CIP-009 plan; begin incident log
```

**Runbook (abbreviated):**
1. NOC confirms PCC outage (not a monitoring false-positive) via independent check.
2. Network already converged to BCC hub (T2 mechanism) — verify spokes online at BCC.
3. Promote Survalent BCC instance (hot standby) to primary; verify alarm/control.
4. Validate a **read-only point poll** then a **controlled test point** before
   declaring full control authority.
5. Declare DR per CIP-009; start incident/evidence log (feeds CIP-008).
6. Communicate to operations & management per BrightRidge IR/comms plan.

### 2.4 T4 — PKI recovery

- **Offline root CA** remains air-gapped and intact → trust anchor never lost.
- Restore **issuing CA** from HSM-backed encrypted backup; resume EST enrollment.
- During outage, **existing LDevIDs keep working** (tunnels stay up); only *new
  enrollments / revocation publishing* pause. Stand up an interim CRL/OCSP from
  backup to maintain revocation checking.

---

## 3. Backup & restore (CIP-009 / CIP-010)

| Item | Method | Frequency | Store |
|------|--------|-----------|-------|
| IR1101 configs | IaC source of truth (Git) + nightly device pull | On change + nightly | Version control + offline copy |
| NGFW / FlexVPN hub configs | Automated export | On change + daily | Version control |
| Survalent application/DB | Native backup + SimpliVity snapshots | Per ops policy (≤ 5 min RPO replication) | PCC + BCC + offline |
| PKI issuing CA | HSM backup | On issuance batch | Secure offline vault |
| SIEM / logs | Retained per CIP-007 R4 | Continuous | Tamper-evident archive |

**Restore validation:** quarterly restore test of (a) a gateway config to a spare,
(b) Survalent to BCC, (c) issuing-CA to standby — results logged as CIP-009 evidence.

### 3.1 Field gateway replacement (T1) — zero-touch

1. Spare IR1101 pre-staged with IDevID; **EST enrollment** issues a fresh LDevID
   bound to its own TPM on first boot (old device’s LDevID **revoked**).
2. IaC pushes the site’s golden config (`/29`, QoS, ESP policy) — **no manual CLI**.
3. Tunnel + iBGP come up; KPI gate confirms latency/loss before returning to service.
4. CMDB/CIP-002 inventory auto-updated with new serial/TPM/cert (CIP-010 baseline).

> Target T1 RTO **< 4 h** is dominated by truck-roll/travel, not config — the IaC +
> EST flow makes the technical swap a few minutes.

---

## 4. Failover orchestration & automation (DevOps)

- **Detection → action** is automated at the network layer (DPD/BFD/iBGP, NGFW HA);
  Survalent T3 promotion is a **deliberate, human-confirmed** step (avoids
  split-brain control authority — a safety requirement, not a limitation).
- **Runbooks as code:** Ansible playbooks for spare provisioning, config restore,
  PKI re-enrollment, and a guided BCC-promotion checklist.
- **Game days:** semi-annual failover exercises (carrier kill, PCC-isolation,
  gateway-swap) with timed RTO/RPO capture → CIP-009 evidence + continuous
  improvement.

---

## 5. Split-brain & safety guards

| Hazard | Guard |
|--------|-------|
| Both PCC & BCC asserting control | Survalent single-active-master model; BCC promotion gated by NOC confirmation + PCC-isolation verification |
| Flapping primary path | Failback dampening + operator-confirmed head-end failback |
| Stale config on restored gateway | IaC is source of truth; restore always re-applies golden baseline |
| Revoked-but-reachable gateway | OCSP/CRL checked on every IKEv2 SA; revoked cert = no tunnel |

---

## 6. DR readiness checklist (pre-go-live)

- [ ] BCC Survalent replication verified at ≤ 5 min RPO
- [ ] iBGP/BFD failover to BCC hub demonstrated < 5 s in lab + pilot
- [ ] Carrier failover (kill SIM A) demonstrated < 5 s on every pilot site
- [ ] Spare-gateway zero-touch swap demonstrated end-to-end
- [ ] Issuing-CA restore demonstrated; offline root verified air-gapped
- [ ] First game day completed; RTO/RPO captured against §1 targets
- [ ] CIP-009 recovery plan updated to reference these procedures
