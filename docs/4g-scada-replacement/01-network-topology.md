# Deliverable 1 — Network Topology, Cellular Failover, Latency & Bandwidth Budgeting

**Owner:** Network Architect · **Reviewers:** OT Security, Systems Engineering
**Status:** Design baseline

---

## 1. Design objectives

1. Replace 900 MHz RF bridges with **dual-carrier 4G LTE** backhaul to every remote SCADA endpoint.
2. Terminate all field traffic in **redundant, geographically separated head-ends** (PCC + BCC).
3. Preserve **sub-second control-loop** behavior for SCADA control/ACK paths.
4. Provide **deterministic, sub-5-second failover** across carriers and across head-ends.
5. Keep the entire overlay inside **AS393986** with provider-independent addressing — no field asset is ever directly reachable from the public internet.

---

## 2. End-to-end topology

```mermaid
flowchart LR
    subgraph FIELD["Remote SCADA Sites (xN)"]
        RTU["RTU / IED / Recloser\nDNP3 · Modbus/TCP"]
        GW["Cisco IR1101 Gateway\nTPM2 · Secure Boot\nIPsec spoke · local FW"]
        RTU --- GW
        GW -->|SIM A| CA1
        GW -->|SIM B| CB1
    end

    subgraph CELL["Carrier Cellular (Private APN)"]
        CA1["AT&T FirstNet\nBand 14 priority\nPrivate static APN"]
        CB1["Verizon WPN\nPrivate static APN"]
    end

    CA1 --> ICX["Private Interconnect\n(IPsec/MPLS to AS393986)"]
    CB1 --> ICX

    subgraph PCC["Primary Control Center"]
        PA1["Palo Alto NGFW (HA pair)\nApp-ID DNP3/Modbus\nThreat Prevention"]
        HUB1["FlexVPN Hub\nCat8000V / CSR\niBGP · BFD"]
        DMZ1["OT DMZ (L3.5)\nJump host · Patch · Syslog/SIEM · NTP · PKI RA"]
        SUR1["Survalent SCADA\nVMware / SimpliVity"]
        ICX --> PA1 --> HUB1 --> DMZ1 --> SUR1
    end

    subgraph BCC["Backup Control Center"]
        PA2["Palo Alto NGFW (HA pair)"]
        HUB2["FlexVPN Hub (standby)"]
        SUR2["Survalent (replica)\nVMware / SimpliVity"]
        ICX --> PA2 --> HUB2 --> SUR2
    end

    SUR1 <-->|SimpliVity replication\nSurvalent hot standby| SUR2
    HUB1 <-->|iBGP / state sync| HUB2
```

**ASCII fallback** (for terminals / `diagrams/topology.txt`):

```
[RTU/IED]──[IR1101]══SIM A══>(AT&T FirstNet)═╗
                  ╚══SIM B══>(Verizon WPN)═══╬══>(Private Interconnect)══>[PA NGFW HA]──[FlexVPN Hub]──[OT DMZ]──[Survalent @ PCC]
                                              ║                              │                                        ║
                                              ╚══════════════════════════════╧═══════════>[PA NGFW HA]──[Hub-standby]─[Survalent @ BCC]
```

### 2.1 Why a hub-and-spoke overlay (not site-to-site mesh)

- Field sites only ever talk to the SCADA master(s) at PCC/BCC — there is **no
  east-west traffic** between substations. A hub-and-spoke overlay matches the
  traffic model and minimizes the attack surface (no spoke-to-spoke reachability).
- FlexVPN/IKEv2 gives **per-spoke certificate identity**, dynamic routing, and
  clean per-spoke policy — each spoke is its own routed `/29`.
- Dual hubs (PCC + BCC) give head-end redundancy; iBGP local-preference makes PCC
  primary and BCC hot-standby with deterministic failover.

---

## 3. Addressing plan (illustrative — replace with AS393986 PI blocks)

| Scope | Block (example) | Notes |
|-------|-----------------|-------|
| Field overlay (inner) | `10.140.0.0/16` | One **/29** per site → 8,190 site capacity; static, deterministic |
| Site `S001` LAN | `10.140.0.8/29` | `.9` gateway, `.10–.13` RTU/IEDs |
| FlexVPN hub loopbacks | `10.140.255.0/29` | iBGP next-hops |
| PCC SCADA segment | `198.51.100.0/24` | RFC 5737 placeholder for PI space |
| BCC SCADA segment | `203.0.113.0/24` | RFC 5737 placeholder for PI space |
| Carrier APN handoff | `[carrier-provisioned]` | Private interconnect, not internet-routed |

Routing summary: each spoke advertises its `/29` over iBGP to both hubs.
PCC hub sets **higher local-preference**; BCC is standby. BFD (≤ 300 ms timers)
drives fast reconvergence. Field LANs are **never** redistributed to the
internet or to any provider eBGP session.

---

## 4. Cellular failover design

Failover operates at **three independent layers**, each with its own detection
and recovery, so no single failure mode strands a site.

| Layer | Failure detected | Mechanism | Recovery time |
|-------|------------------|-----------|---------------|
| **L1 — Radio/SIM** | Primary carrier RF loss, no PDP/PDN context | Dual-SIM/dual-radio on IR1101; carrier B raises a second bearer | 1–5 s (warm standby bearer) |
| **L2 — Tunnel** | IKEv2 peer dead | IKEv2 **DPD** + redundant SAs; tunnel re-established over surviving bearer | < 3 s after L1 |
| **L3 — Head-end** | PCC hub/firewall/SCADA loss | **iBGP + BFD**; spoke fails to BCC hub; Survalent hot standby promotes | < 5 s (network) + Survalent failover (see Deliverable 4) |

**Warm-standby bearer:** the secondary cellular interface keeps an established PDN
context (and optionally a low-priority IKEv2 SA) so failover is a route swap, not
a cold dial-up. This is the single biggest contributor to meeting the < 5 s target.

**FirstNet priority/preemption:** during regional emergencies (storms, grid
events) AT&T FirstNet Band 14 gives BrightRidge OT traffic **priority and
preemption**, mitigating the classic cellular-congestion failure mode that
disqualifies consumer LTE for SCADA.

```mermaid
stateDiagram-v2
    [*] --> PrimaryUp
    PrimaryUp --> CarrierB: SIM A bearer lost (DPD/IP SLA)
    CarrierB --> PrimaryUp: SIM A restored + dampening timer
    PrimaryUp --> BCCHub: PCC hub/SCADA unreachable (BFD)
    CarrierB --> BCCHub: PCC hub/SCADA unreachable (BFD)
    BCCHub --> PrimaryUp: PCC restored + operator-confirmed failback
```

> **Failback is dampened and operator-aware.** To avoid flapping, restoration of
> a primary path is held for a configurable dwell (e.g., 60–300 s) and head-end
> failback is operator-confirmed, aligning with utility change-control practice.

---

## 5. Latency budget (sub-second control loop)

The governing requirement is a **sub-second control loop**: an operator (or
automation) issues a control (e.g., open a recloser), and the SCADA master must
receive confirmation within the control window. We budget the **round-trip**
control+ACK path and show comfortable margin under 1,000 ms.

| Segment | One-way budget | Notes |
|---------|---------------:|-------|
| RTU/IED serial/IP processing | 5–15 ms | Device-dependent |
| Site LAN + IR1101 forwarding | 1–3 ms | Local switching |
| IPsec encrypt + QoS queue (IR1101) | 2–5 ms | Hardware crypto; EF queue |
| **LTE air interface + carrier core** | **30–70 ms** | Dominant term; FirstNet typical 40–60 ms |
| Private interconnect → PCC | 5–20 ms | Depends on carrier handoff distance |
| Palo Alto inspection + decrypt | 2–8 ms | App-ID/Threat, hardware offload |
| FlexVPN hub + SCADA stack | 3–10 ms | |
| **One-way total** | **≈ 48–131 ms** | Target ≤ 100 ms typical / ≤ 150 ms p95 ✅ |
| **Round-trip control + ACK** | **≈ 96–262 ms** | Target ≤ 250 ms p95 ✅ |

**Margin analysis:** even at the pessimistic p95 (~262 ms RTT) there is ~740 ms
of headroom inside a 1,000 ms loop for SCADA application processing, operator
display refresh, and DNP3 confirmation. Sites that cannot meet p95 on cellular
(coverage-challenged) are flagged for **fixed/fiber augmentation** (see Risk
Register R-03) rather than forced onto a marginal radio.

### 5.1 Validation method (pre-cutover)

- 7-day **soak test** per pilot site capturing one-way latency (PTP/owamp-style),
  jitter, loss, and bearer-failover events.
- Acceptance gate: **p95 one-way ≤ 150 ms, loss ≤ 0.5%, failover < 5 s** before a
  site is approved to decommission its 900 MHz bridge.
- Continuous post-cutover monitoring feeds the same KPIs into the NOC/SIEM
  (see Deliverable 2 §monitoring and Deliverable 4).

---

## 6. Bandwidth budgeting

SCADA payloads are small; the design is **latency- and availability-bound, not
throughput-bound**. Budget covers steady-state polling plus operational bursts.

| Traffic class | Per-site rate | Notes |
|---------------|--------------:|-------|
| DNP3 polling (integrity + class scans) | 5–30 kbps | Poll cycle 2–10 s typical |
| DNP3 unsolicited reporting | bursty, < 50 kbps peak | Event-driven |
| Telemetry / device health | 5–20 kbps | SNMP/streaming telemetry |
| Time sync (NTP/PTP-ish) | < 1 kbps | |
| Remote access (IRA via jump host) | on-demand, ≤ 2 Mbps | Rare, scheduled, logged |
| Firmware/config push | bursty, rate-limited | Off-peak, QoS scavenger class |
| **Sustained engineering budget** | **64 kbps–1 Mbps** | Cat-7+ LTE provides ≫ headroom |

**QoS model (DiffServ, end-to-end, mirrored field↔head-end):**

| Class | DSCP | Use | Treatment |
|-------|------|-----|-----------|
| Control / DNP3 ops | EF (46) | Control, ACK, unsolicited | Priority queue, policed |
| Network control | CS6 | BGP/BFD/IKE/DPD | Protected |
| Management/telemetry | AF21 | Monitoring, syslog | Assured |
| Bulk (firmware/backups) | AF11/CS1 | Updates | Scavenger, off-peak |

Cellular data plans are sized to the **bulk + burst** envelope, not the trickle
of SCADA polling; see Deliverable 6 for plan sizing and cost.

---

## 7. Resiliency summary

| Failure | Survives? | How |
|---------|:--:|-----|
| One carrier regional outage | ✅ | Dual-carrier; surviving SIM |
| One cellular gateway radio failure | ✅ | Dual radio module |
| PCC firewall failure | ✅ | NGFW HA pair |
| PCC FlexVPN hub failure | ✅ | iBGP to BCC hub |
| Entire PCC loss | ✅ | BCC head-end + Survalent hot standby |
| Carrier congestion (storm) | ✅* | FirstNet priority/preemption (*primary carrier) |
| Single-site cellular dead zone | ⚠️ | Flag for fiber/fixed augmentation (R-03) |
| Loss of both carriers at a site | ❌ | Accepted risk; same as legacy single-radio; mitigated by site selection + optional satellite for Tier-1 sites |

---

## 8. Open items for BrightRidge input

- Confirmed **site count, GPS coordinates, and predicted RF coverage** per carrier (drives R-03).
- Real **AS393986 PI blocks** to replace illustrative addressing.
- Carrier contract terms for **private APN + priority/preemption** (FirstNet) and SLA.
- Whether any **Tier-1 sites** warrant a third path (satellite/Starlink or licensed microwave).
