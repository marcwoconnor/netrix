# Deliverable 5 — Implementation Timeline & Risk Register

**Owner:** Project Manager · **Reviewers:** all roles
**Status:** Design baseline — for CAB intake
**Cutover principle:** parallel-run, site-by-site, **zero-downtime**

---

## 1. Phased timeline

Durations are planning estimates (calendar weeks) for `[N ≈ 40–120]` sites; tune to
the confirmed site count. Phases overlap where dependencies allow.

```mermaid
gantt
    title 4G Cellular SCADA Replacement — Program Timeline
    dateFormat  YYYY-MM-DD
    axisFormat  %b %y
    section Foundation
    Design finalize & CAB approval      :a1, 2026-07-01, 4w
    PKI standup (root/issuing/EST)      :a2, after a1, 4w
    Carrier contracts (FirstNet/WPN APN):a3, 2026-07-01, 6w
    Head-end build (NGFW/FlexVPN/BCC)   :a4, after a2, 4w
    section Pilot
    Lab integration & soak              :b1, after a4, 3w
    Pilot sites (3-5) parallel run      :b2, after b1, 4w
    Acceptance gate review              :milestone, after b2, 0d
    section Rollout
    Wave 1 (20%)                        :c1, after b2, 4w
    Wave 2 (40%)                        :c2, after c1, 5w
    Wave 3 (40%)                        :c3, after c2, 5w
    section Closeout
    900 MHz decommission & evidence     :d1, after c3, 3w
    Compliance binder & game day        :d2, after c3, 3w
```

### Phase detail & exit gates

| Phase | Key activities | Exit gate |
|-------|----------------|-----------|
| **0 Foundation** | Finalize design; CAB approval; PKI (offline root, issuing CA, EST RA); carrier private APN + priority; build PCC/BCC head-ends, NGFW policy, IaC repo | CAB sign-off; PKI issues a test LDevID; head-end HA verified |
| **1 Pilot** | Lab integration + 7-day soak; deploy 3–5 representative sites in **parallel run** (4G alongside live 900 MHz) | **Acceptance gate**: p95 one-way ≤ 150 ms, loss ≤ 0.5%, failover < 5 s, security controls verified |
| **2 Rollout** | Staged waves (20/40/40%); each site parallel-run → cutover → soak; IaC-driven provisioning; CMDB/CIP-002 auto-update | Per-site KPI gate before its RF bridge is decommissioned |
| **3 Closeout** | Decommission 900 MHz radios (logical isolate → physical removal); CIP-010 baseline retirement; assemble audit binder; first game day | All sites on 4G; compliance binder complete; DR exercised |

### Zero-downtime cutover (per site)

```
1. Pre-stage IR1101 (IDevID) + IaC golden config
2. Install gateway, enroll LDevID via EST (TPM-attested)
3. Bring up dual-carrier tunnels in VALIDATE mode (no production cutover)
4. 7-day soak — capture latency/jitter/loss/failover KPIs
5. KPI gate PASS → flip Survalent preferred path 900MHz → 4G
6. Soak on 4G with RF still physically present (instant rollback path)
7. Confirm stable → logically isolate, then physically remove 900 MHz radio
8. Update CMDB / CIP-002 inventory + CIP-010 baseline
```

No SCADA control outage occurs: the RF path remains the live fallback until the 4G
path passes its gate, and remains physically present for rollback through soak.

---

## 2. Milestones

| ID | Milestone | Gate criteria |
|----|-----------|---------------|
| M1 | Design & CAB approval | All 6 deliverables accepted; CAB ticket approved |
| M2 | PKI operational | Offline root secured; issuing CA + EST live; attested enrollment proven |
| M3 | Head-end ready | NGFW EAP policy + dual FlexVPN hubs + BCC replication verified |
| M4 | Pilot acceptance | KPI + security gates pass on 3–5 sites in parallel run |
| M5 | 50% rollout | Half of sites cut over and soaked clean |
| M6 | 100% rollout | All sites on 4G; last RF bridge isolated |
| M7 | Program close | 900 MHz decommissioned; compliance binder + game day complete |

---

## 3. Risk register

Scoring: Likelihood (L) × Impact (I) on 1–5; Score = L×I. **Owner** is accountable
for the response.

| ID | Risk | L | I | Score | Response (mitigation / contingency) | Owner |
|----|------|:-:|:-:|:----:|-------------------------------------|-------|
| **R-01** | Cellular latency/jitter exceeds sub-second loop at some sites | 2 | 5 | 10 | Per-site soak + KPI gate **before** decommission; FirstNet priority; QoS EF; fall back to keeping RF or add fiber (R-03) | Net Arch |
| **R-02** | Carrier outage (single carrier regional) | 2 | 4 | 8 | Dual-carrier dual-SIM; warm-standby bearer; FirstNet priority for grid events | Net Arch |
| **R-03** | Cellular dead zones / poor coverage at remote sites | 3 | 4 | 12 | Pre-deploy RF coverage survey per carrier; flag low-coverage sites for fiber/fixed wireless/licensed microwave; optional satellite for Tier-1 | Net Arch / Sys Eng |
| **R-04** | PKI compromise or issuing-CA outage | 1 | 5 | 5 | Offline HSM root; short-lived LDevIDs; monitored issuance; documented restore (Deliverable 4 T4) | OT Sec |
| **R-05** | Cutover causes SCADA control disruption | 2 | 5 | 10 | Parallel-run, KPI-gated, instant RF rollback; never remove RF before 4G validated | PM / Sys Eng |
| **R-06** | NERC CIP non-compliance during transition (mixed estate) | 2 | 5 | 10 | Maintain evidence for both estates during overlap; CIP-010 baselines updated per site; CAB-tracked | OT Sec / PM |
| **R-07** | Supply-chain / firmware tampering (CIP-013) | 2 | 4 | 8 | Authorized procurement; signed-firmware verification on receipt & boot; vendor security feed; spares pre-vetted | OT Sec / DevOps |
| **R-08** | Carrier contract/APN provisioning delay | 3 | 3 | 9 | Start carrier engagement in Phase 0 week 1; dual-vendor negotiation; lab on temp APN to de-risk schedule | PM |
| **R-09** | Stolen/lost field gateway | 2 | 3 | 6 | TPM non-exportable keys; immediate OCSP/CRL revoke; SIM lock/remote wipe; tamper-evident enclosure | OT Sec |
| **R-10** | Data-plan overage / cost surprise | 3 | 2 | 6 | Bandwidth budget (Deliverable 1 §6) sizes plans; scavenger-class bulk; usage alerting; pooled data plan | DevOps / PM |
| **R-11** | Skills/staffing gap (FlexVPN/PKI/IaC) | 3 | 3 | 9 | Vendor PS engagement; runbooks-as-code; cross-training; knowledge transfer in pilot | PM |
| **R-12** | IOS-XE / IKEv2 zero-day during rollout | 2 | 4 | 8 | CIP-007 35-day patch process; NGFW virtual-patch IPS; rapid re-image; staged rings | OT Sec / DevOps |
| **R-13** | Scope creep (adding IEC 61850 / new sites mid-flight) | 3 | 2 | 6 | Change control via CAB; freeze scope per wave; defer adds to a follow-on phase | PM |

**Heat-map priorities (Score ≥ 10):** R-03, R-01, R-05, R-06 — these get explicit
gate criteria in the timeline and weekly tracking in program status.

---

## 4. Change management & governance

- Every config is an **IaC change → PR → review → CAB → deploy** (ties to CIP-010 R1.2).
- **Per-wave go/no-go** with the acceptance gate criteria from §1.
- **Rollback authority:** Systems Engineer may invoke per-site rollback to RF at any
  time during soak without further approval (safety-first).
- **Status cadence:** weekly program status; risk register reviewed bi-weekly;
  milestone reviews at each gate.

---

## 5. Dependencies & assumptions

- Confirmed site list, coordinates, and per-carrier coverage data (input to R-03).
- Real AS393986 PI address blocks allocated.
- Carrier contracts for **private APN + priority/preemption** executed in Phase 0.
- BCC capable of hosting Survalent hot standby with ≤ 5 min replication RPO.
- Sufficient IR1101 spares (≥ 5% of fleet) pre-staged for T1 swaps.
