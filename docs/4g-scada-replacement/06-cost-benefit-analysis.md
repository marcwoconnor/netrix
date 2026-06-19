# Deliverable 6 — Cost-Benefit Analysis vs. 900 MHz

**Owner:** Project Manager · **Reviewers:** Network Architect, OT Security, Finance
**Status:** Design baseline — **parameterized model** (replace bracketed inputs with BrightRidge actuals)

> **How to use this document.** All dollar figures are **illustrative planning
> placeholders** in `[…]` or clearly labeled example tables. The value is the
> *model structure* — categories, formulas, and the qualitative/compliance value
> drivers. Drop in BrightRidge’s actual site count and rates to produce the board-
> ready number.

---

## 1. Cost model structure

```
Net Value (5-yr) = (Avoided 900 MHz cost + Risk/penalty avoidance + Operational benefit)
                   − (4G CapEx + 4G 5-yr OpEx)
```

Assume **N sites** (model uses `N = 60` as a worked example) over a **5-year** horizon.

---

## 2. Current-state 900 MHz cost (baseline to be replaced)

| Category | Driver | Example (N=60) |
|----------|--------|----------------|
| Aging radio maintenance | EOL repairs, dwindling spares, vendor premium | `[$ / yr]` e.g. $90k/yr |
| Tower/antenna/site upkeep | RF alignment, licensing, lightning/grounding | `[$ / yr]` e.g. $40k/yr |
| Spectrum / licensing (if licensed band) | FCC license fees | `[$ / yr]` e.g. $15k/yr |
| Truck rolls for RF faults | Higher fault rate on EOL gear | `[$ / yr]` e.g. $60k/yr |
| **Carried compliance/security risk** | Cleartext, no logging, unpatchable (quantified in §4) | (see §4) |
| **5-yr 900 MHz run cost (ex-risk)** | | **≈ $1.025M** (example) |

> The 900 MHz path also carries **un-booked liability**: standing CIP exposure and
> an uninsurable cyber attack surface. §4 monetizes this.

---

## 3. Target-state 4G cost

### 3.1 CapEx (one-time)

| Item | Unit | Example (N=60) |
|------|------|----------------|
| IR1101 gateways (+5% spares) | `[$/unit]` e.g. $2,500 × 63 | $157,500 |
| Site install / enclosure / antenna | `[$/site]` e.g. $1,200 × 60 | $72,000 |
| Head-end: NGFW (have/upgrade) + FlexVPN hubs (PCC+BCC) | lump | `[$]` e.g. $120,000 |
| PKI (HSM, issuing CA, EST) | lump | `[$]` e.g. $80,000 |
| Engineering / integration / vendor PS | lump | `[$]` e.g. $200,000 |
| **Total CapEx** | | **≈ $629,500** (example) |

### 3.2 OpEx (annual)

| Item | Driver | Example (N=60) |
|------|--------|----------------|
| Cellular data plans (dual-carrier, priority APN) | `[$/site/mo × 2 carriers]` e.g. $45 × 60 | $32,400/yr |
| FirstNet priority feature | per-line | `[$]` e.g. $6,000/yr |
| Monitoring / SIEM ingest incremental | licensing | `[$]` e.g. $20,000/yr |
| Maintenance / support contracts | gateways + head-end | `[$]` e.g. $25,000/yr |
| **Annual OpEx** | | **≈ $83,400/yr → $417k / 5 yr** (example) |

### 3.3 5-year total cost of ownership (example)

| | 900 MHz (run) | 4G (CapEx + 5-yr OpEx) |
|--|:--:|:--:|
| 5-yr TCO (ex-risk) | ≈ $1.025M | ≈ $1.047M |

On **hard infrastructure cost alone**, 5-yr TCO is roughly **break-even** in this
example — *the financial case is carried by risk/compliance avoidance and
reliability value below.* This is the honest framing: 4G is not primarily a
cost-cutting play, it is a **risk-elimination and compliance play** that is
cost-neutral on infrastructure.

---

## 4. Risk & compliance value (the decisive driver)

| Value driver | Basis | Indicative magnitude |
|--------------|-------|----------------------|
| **NERC CIP penalty avoidance** | Violations can reach **up to ~$1M per day, per violation**. The 900 MHz estate sits in standing non-compliance on CIP-005 R1.5 (encryption), CIP-007 R4 (logging), CIP-007 R2 (patching). Even a modest expected-penalty estimate dwarfs the infrastructure delta. | `[expected value]` — e.g. a single sustained finding settled at $250k–$1M+ |
| **Cyber-incident avoidance** | Eliminates cleartext command-injection / replay on field control. Avoided cost of an OT incident (response, forced outage, regulatory, reputational) | `[$]` — utility OT incidents routinely $1M+ |
| **Reliability / outage reduction** | Fewer EOL-radio faults; dual-carrier resilience; faster fault localization via monitoring | `[$/yr]` in avoided truck rolls + SAIDI/SAIFI impact |
| **Audit efficiency** | IaC baselines + central evidence cut audit prep labor vs. manual 900 MHz evidence | `[$/yr]` staff time |
| **Future-proofing** | 4G/5G platform supports added telemetry, DER, AMI backhaul, IEC 61850 — 900 MHz cannot | strategic option value |

**Conclusion:** with risk/compliance avoidance included, the project is strongly
**net-positive** even under conservative penalty-probability assumptions. The
infrastructure cost is approximately break-even; the **CIP penalty exposure and
cyber risk on the unsecured 900 MHz estate is the dominant term** and resolving it
is effectively mandatory regardless of the cost delta.

---

## 5. Sensitivity levers

| Lever | Effect on case |
|-------|----------------|
| Site count `N` | CapEx and data-plan OpEx scale ~linearly; head-end/PKI fixed cost amortizes better at higher N |
| Data-plan rate | Largest OpEx lever; pooled/critical-infra plans materially reduce it |
| Reuse existing Palo Alto / SimpliVity | Cuts head-end CapEx significantly |
| Sites needing fiber augmentation (R-03) | Adds cost at affected sites; identified in pilot before commitment |
| Penalty-probability assumption | Dominant swing factor in §4; even low probabilities justify the spend given the cap |

---

## 6. Recommendation

Proceed. The decision is **not** primarily financial — on infrastructure TCO the
options are near break-even over five years. The decision is driven by:

1. **Compliance:** converts standing CIP-005/007/010 exposure into evidenced controls.
2. **Security:** removes an unauthenticated, cleartext control-plane attack surface on critical OT.
3. **Reliability & strategy:** dual-carrier resilience plus a platform for future OT/grid-edge needs.

Recommend funding at the example envelope (`~$630k CapEx + ~$83k/yr OpEx` for
N=60, **to be refined with BrightRidge actuals**) and executing the phased,
zero-downtime rollout in Deliverable 5.
