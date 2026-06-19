# 4G Cellular SCADA Network Replacement — Project Package

**Utility:** BrightRidge (TVA-affiliated public power utility)
**Program:** Decommission legacy 900 MHz unsecured IP/Ethernet bridges → authenticated 4G LTE cellular SCADA backhaul
**Autonomous System:** AS393986 (provider-independent address space)
**SCADA Platform:** Survalent on VMware vSphere / HPE SimpliVity hyperconverged infrastructure
**Perimeter Security:** Palo Alto Networks NGFW
**Compliance Regime:** NERC CIP (CIP-002, CIP-005, CIP-007, CIP-010 in scope; CIP-011/013 referenced)
**Document status:** Design baseline — for engineering review and Change Advisory Board (CAB) intake

---

## 1. Why this project exists

The existing 900 MHz licensed/unlicensed IP/Ethernet radio bridges that backhaul
remote SCADA endpoints (substation RTUs, recloser controllers, capacitor banks,
regulators) are **end-of-life** and carry material cyber and reliability risk:

- **No transport-layer cryptography.** Bridges forward DNP3/Modbus in cleartext.
  Anyone with a compatible radio in RF range can observe and, in the worst case,
  inject or replay control traffic.
- **No device identity or attestation.** Bridges are addressed by IP only; there
  is no cryptographic proof that an endpoint is a legitimate BrightRidge asset.
- **No central audit trail.** Link events, configuration changes, and access are
  not logged to a NERC CIP–grade evidence store.
- **EOL hardware.** No vendor firmware patches, no security fixes, and a shrinking
  spares pool — a CIP-007 patch-management and CIP-010 baseline problem.

The target architecture replaces RF bridges with **dual-carrier 4G LTE gateways**
terminating **certificate-authenticated IKEv2/IPsec tunnels** into redundant
control-center head-ends, with full QoS for sub-second control loops, real-time
monitoring, and CIP-grade logging.

> **Scope note.** This package is a **design and validation deliverable** — network
> topology, security architecture, compliance mapping, DR/failover procedures,
> implementation timeline, risk register, and cost-benefit analysis. It is vendor-
> and value-parameterized so BrightRidge engineering can substitute site counts,
> carrier contracts, and real address blocks before procurement and CAB approval.

---

## 2. Deliverable index

| # | Deliverable | File |
|---|-------------|------|
| 1 | Network topology, cellular failover, latency & bandwidth budgeting | [`01-network-topology.md`](01-network-topology.md) |
| 2 | Security architecture (cellular encryption, tunnel selection, attestation) | [`02-security-architecture.md`](02-security-architecture.md) |
| 3 | NERC CIP compliance mapping (controls matrix) | [`03-nerc-cip-compliance-matrix.md`](03-nerc-cip-compliance-matrix.md) |
| 4 | Disaster recovery & failover procedures | [`04-disaster-recovery-failover.md`](04-disaster-recovery-failover.md) |
| 5 | Implementation timeline & risk register | [`05-implementation-timeline-risk-register.md`](05-implementation-timeline-risk-register.md) |
| 6 | Cost-benefit analysis vs. 900 MHz | [`06-cost-benefit-analysis.md`](06-cost-benefit-analysis.md) |

Supporting diagrams live in [`diagrams/`](diagrams/).

---

## 3. Shared design basis (single source of truth)

All deliverables reference these parameters. **Bracketed `[…]` values are
placeholders** for BrightRidge-specific inputs. Example IP space uses
RFC 5737 / RFC 1918 documentation ranges and must be replaced with real
AS393986 PI allocations before deployment.

### 3.1 Sites and assets

| Parameter | Design value |
|-----------|--------------|
| Remote SCADA sites (field) | `[N ≈ 40–120]` substations, reclosers, cap banks, regulators |
| Control centers | Primary Control Center (PCC) + Backup Control Center (BCC), geographically separated |
| Field endpoint protocols | DNP3 (TCP/20000, serial-over-IP), Modbus/TCP (502), occasional IEC 61850 |
| SCADA master | Survalent SCADA on VMware/SimpliVity at PCC, replicated to BCC |

### 3.2 Cellular transport

| Parameter | Design value |
|-----------|--------------|
| Primary carrier | AT&T **FirstNet** (Band 14 priority/preemption for public-safety/critical-infra) |
| Secondary carrier | Verizon **Private Network / Wireless Private Network (WPN)** |
| APN | **Private static APN per carrier** — no public-internet routing; carrier delivers traffic to BrightRidge via private interconnect (IPsec/MPLS) |
| Field gateway | Cisco **IR1101** ruggedized router (IOS-XE), dual cellular (5G/LTE Cat-7+ pluggable), **TPM 2.0**, secure boot, hardware crypto |
| SIM strategy | **Dual-SIM, dual-carrier** per gateway; eSIM where supported |

### 3.3 Tunneling & routing

| Parameter | Design value |
|-----------|--------------|
| Overlay | **FlexVPN (IKEv2)** spoke-to-hub, certificate-authenticated; DMVPN Phase 3 considered as alternative |
| Head-end (hub) | Redundant Catalyst 8000V / CSR1000V FlexVPN hubs at PCC and BCC, fronted by Palo Alto NGFW |
| Routing | **iBGP over FlexVPN** inside AS393986; field /29s advertised to dual hubs; deterministic primary/standby via local-pref + BFD |
| Failover signaling | IKEv2 dead-peer detection (DPD) + **BFD** + IP SLA path probes; sub-second to single-digit-second reconvergence |

### 3.4 Cryptographic baseline (CNSA-aligned)

| Function | Algorithm |
|----------|-----------|
| IKEv2/IPsec data | AES-256-GCM |
| Integrity / PRF | SHA-384 / SHA-512 |
| Key exchange | ECDH **P-384** (DH group 20) |
| Peer authentication | **X.509 certificates** (ECDSA P-384 or RSA-3072), no pre-shared keys in production |
| PKI | Offline root CA + online issuing CA; **EST (RFC 7030)** enrollment with TPM-bound keys |

### 3.5 Performance targets (control-loop driven)

| Metric | Target | Rationale |
|--------|--------|-----------|
| One-way field→PCC latency | **≤ 100 ms** typical, ≤ 150 ms p95 | Sub-second control loop budget (see §latency budget in Deliverable 1) |
| Round-trip control command | **≤ 250 ms** p95 | Operator-issued control + ACK well within 1 s |
| Jitter | ≤ 30 ms | DNP3 timeout stability |
| Packet loss | ≤ 0.5% | Avoid DNP3 retransmit storms |
| Per-site sustained data | 64 kbps–1 Mbps | DNP3 polling + unsolicited reporting + telemetry |
| Failover (carrier loss) | **< 5 s** to restored control | Operator-acceptable per [BrightRidge ops policy] |

### 3.6 Reference Purdue model placement

```
Level 0/1  Field devices: RTUs, IEDs, recloser/regulator controllers
Level 2    Site cellular gateway (IR1101) — IPsec spoke, local firewall/ACL
   ── 4G LTE (dual carrier, private APN) ──
Level 3    FlexVPN hub + Palo Alto NGFW (ESP enforcement, App-ID DNP3/Modbus)
Level 3.5  OT DMZ: jump/Intermediate System, patch repo, log collector, NTP, PKI RA
Level 4    Survalent SCADA on VMware/SimpliVity (PCC), replicated to BCC
```

---

## 4. How to read this package

1. **Architects** start with Deliverable 1 (topology) and 2 (security).
2. **OT security / compliance** start with Deliverable 3 (CIP matrix), cross-referencing 2.
3. **Systems / DevOps** start with Deliverable 4 (DR/failover) and the automation notes in 2 & 4.
4. **Project / management** start with Deliverable 5 (timeline/risk) and 6 (cost-benefit).

---

## 5. RACI (summary)

| Workstream | Net Arch | OT Sec | Sys Eng | DevOps | PM |
|-----------|:--:|:--:|:--:|:--:|:--:|
| Topology / routing | **R/A** | C | C | C | I |
| Security architecture / PKI | C | **R/A** | C | C | I |
| NERC CIP evidence | C | **R/A** | C | C | C |
| Virtualization / failover | C | C | **R/A** | C | I |
| IaC / monitoring | C | C | C | **R/A** | I |
| Timeline / risk / CAB | I | C | C | C | **R/A** |

R = Responsible · A = Accountable · C = Consulted · I = Informed
