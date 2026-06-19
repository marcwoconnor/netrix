# Deliverable 3 — NERC CIP Compliance Mapping (Controls Matrix)

**Owner:** OT Security Engineer · **Reviewers:** Compliance, Network Architect, PM
**Status:** Design baseline — pre-audit evidence map
**Standards in scope:** CIP-002-5.1a, CIP-005-7, CIP-007-6, CIP-010-4 (CIP-011/013 referenced)

> **Purpose.** Map every in-scope NERC CIP requirement to the specific design
> control(s) in this package and the **evidence artifact** that demonstrates
> compliance. This is the spine of the CAB submission and the audit binder.
>
> **Impact-rating caveat.** Final applicability of Medium/Low-impact requirements
> depends on BrightRidge’s CIP-002 categorization of these BES Cyber Systems
> (see §1). The matrix below is written to the **conservative (Medium-impact with
> External Routable Connectivity)** assumption and should be trimmed to the actual
> rating during CAB review.

---

## 1. CIP-002 — BES Cyber System Categorization

| Req | Requirement (summary) | Design treatment | Evidence artifact |
|-----|----------------------|------------------|-------------------|
| **R1.1–R1.3** | Identify & categorize BES Cyber Systems (High/Med/Low) | Survalent master = **BES Cyber System** at PCC/BCC. Field IR1101 gateways + RTUs/IEDs categorized per associated facility (substation MW, IROL, etc.). Cellular gateways are **EACMS/PACS-adjacent** transport for the ESP. | Asset inventory + categorization worksheet; one-line/facility impact analysis |
| **R1** | Discrete list of each asset & its rating | CMDB entry per site: gateway serial, TPM ID, LDevID subject, SIMs, RTU list, `/29`, facility, impact rating | CMDB export (IaC-generated, Deliverable 5) |
| **R2** | 15-month review & CIP Senior Manager approval | Categorization reviewed at project close and on the 15-month cycle; change-driven re-review on site adds | Signed approval record; review log |

**Net effect of the project on CIP-002:** the inventory becomes *more* accurate and
machine-maintained (IaC/CMDB) than the manual 900 MHz bridge list it replaces.

---

## 2. CIP-005 — Electronic Security Perimeter(s)

| Req | Requirement (summary) | Design treatment | Evidence artifact |
|-----|----------------------|------------------|-------------------|
| **R1.1** | All applicable Cyber Assets within a defined ESP | ESP defined at PCC/BCC; field traffic enters only via the FlexVPN hub behind the Palo Alto **EAP** | ESP diagram (Deliverable 1/2); zone config |
| **R1.2** | All External Routable Connectivity through an EAP | Palo Alto NGFW is the sole EAP; default-deny, explicit DNP3/Modbus allow-list | NGFW policy export; rule-base review |
| **R1.3** | Inbound/outbound access permissions with reason | Documented allow-list (hub-subnet → Survalent on 20000/502 only) with business justification | Firewall rule documentation w/ justification column |
| **R1.4** | Authenticate dial-up (if any) | No dial-up; cellular bearers terminate in cert-auth IKEv2 | N/A statement + IKEv2 config |
| **R1.5** | Detect malicious inbound/outbound comms | App-ID + Threat Prevention/IPS (ICS signatures) at EAP | Threat profile config; alert samples |
| **R2.1** | IRA through an Intermediate System | DMZ jump host is the only IRA path to field gear | Jump-host arch + access-path doc |
| **R2.2** | Encrypt IRA end-to-end | TLS/SSH to jump host; IKEv2 (AES-256-GCM) onward | Crypto config; cipher inventory |
| **R2.3** | Multi-factor authentication for IRA | MFA enforced at jump host | IdP/MFA policy + auth logs |
| **R3** | Vendor remote access — active session monitoring & disable | Session recording on jump host; per-session enable/kill switch | Session recordings; access-control runbook |

**Key compliance gain:** CIP-005 R1.5 (malicious-comms detection) and R2.2
(encryption) were effectively **unmeetable** on cleartext 900 MHz; the 4G design
satisfies both by construction.

---

## 3. CIP-007 — System Security Management

| Req | Requirement (summary) | Design treatment | Evidence artifact |
|-----|----------------------|------------------|-------------------|
| **R1.1** | Enable only needed logical ports | IR1101 & NGFW hardened: only IKE/ESP/BGP/BFD/mgmt; unused services off | Port/service baseline (CIP-010 link) |
| **R1.2** | Protect physical I/O ports | Console/USB lockdown on gateways; tamper-evident enclosures at sites | Hardening standard; site photos |
| **R2.1–R2.4** | Patch management: source, eval (35 days), apply/mitigate | Vendor patch feed → 35-day evaluation → staged deploy via IaC (Ansible) or documented mitigation | Patch-source list; eval records; deployment logs |
| **R3.1–R3.3** | Malicious code prevention | Secure boot + signed firmware (gateways); NGFW threat prevention; signature update process | Secure-boot status; AV/IPS update logs |
| **R4.1–R4.4** | Security event monitoring, logging, retention, review | Central SIEM ingests gateways/NGFW/hub/SCADA; alerting on security events; ≥ 90-day online retention; periodic review | SIEM config; log-retention policy; review records |
| **R5.1–R5.7** | System access control: identity, default creds, passwords, lockout | No default creds; per-device accounts via TACACS+/AAA; password complexity & lockout; cert-based machine auth | AAA config; account inventory; credential-change records |

**Key compliance gain:** CIP-007 R4 (logging/monitoring) had **no central evidence
source** for 900 MHz bridges; every 4G component now logs to a CIP-grade store.

---

## 4. CIP-010 — Configuration Change Management & Vulnerability Assessments

| Req | Requirement (summary) | Design treatment | Evidence artifact |
|-----|----------------------|------------------|-------------------|
| **R1.1** | Develop baseline config (OS, software, ports, custom sw) | Golden baseline per device class, expressed as **IaC** (Terraform/Ansible) | Baseline definitions in version control |
| **R1.2** | Authorize & document changes vs. baseline | Git-backed change workflow → CAB approval → deploy; every change is a reviewed PR | PR history; CAB tickets |
| **R1.3** | Update baseline within 30 days of change | Pipeline updates baseline on merge; drift report reconciles | Baseline change log (auto-dated) |
| **R1.4–R1.5** | Verify security controls not adversely affected; test in a test env | Pre-deploy validation in lab/staging mirror before field push | Test results; staging evidence |
| **R2.1** | Monitor for unauthorized config changes (35-day) | Config-drift monitoring (NMS/Ansible check-mode + NGFW config audit) alerts on deviation | Drift-detection reports; alert log |
| **R3.1–R3.4** | Vulnerability assessments (15-month / 36-month active) | Scheduled VA against gateways/NGFW/SCADA in test env; remediation tracking | VA reports; remediation register |
| **R4** | Transient Cyber Assets & Removable Media | Engineering laptops/USB at field sites governed by TCA program; jump-host preferred over local TCA | TCA policy; scan records |

**Key compliance gain:** baselines and change control move from **manual/ad-hoc**
(900 MHz) to **version-controlled IaC with automated drift detection** — a step
change in CIP-010 defensibility.

---

## 5. Referenced standards (in-scope by adjacency)

| Standard | Relevance to this project | Where addressed |
|----------|---------------------------|-----------------|
| **CIP-011** (Information Protection) | BES Cyber System Info in configs, diagrams, logs must be protected & sanitized on disposal | Log/store protection (Deliverable 2 §6); media handling on gateway retirement |
| **CIP-013** (Supply Chain Risk Mgmt) | Procurement of gateways/firmware/SIMs; vendor security notifications | Deliverable 2 §4.3; Risk R-07 |
| **CIP-008** (Incident Response) | Detection events feed IR plan | SIEM use-cases → existing BrightRidge IR plan (out of package scope) |
| **CIP-009** (Recovery) | Backup/restore of gateway & SCADA configs | Deliverable 4 (DR) |

---

## 6. Compliance summary — before vs. after

| CIP requirement theme | 900 MHz baseline | 4G design |
|-----------------------|:----------------:|:---------:|
| ESP encryption (CIP-005 R1.5) | ❌ cleartext | ✅ AES-256-GCM |
| EAP / access control (CIP-005 R1.2-1.3) | ⚠️ weak | ✅ NGFW default-deny + App-ID |
| Device authentication | ❌ IP-only | ✅ X.509 + TPM attestation |
| Central logging (CIP-007 R4) | ❌ none | ✅ SIEM, retained |
| Patch management (CIP-007 R2) | ❌ EOL, unpatchable | ✅ supported, 35-day process |
| Baseline & change control (CIP-010) | ⚠️ manual | ✅ IaC + drift detection |
| Malicious-code prevention (CIP-007 R3) | ❌ none | ✅ secure boot + NGFW |

> **Bottom line for compliance:** the project converts multiple **standing
> potential violations** on the 900 MHz infrastructure into **affirmatively
> evidenced controls**, materially reducing CIP enforcement exposure (see
> Deliverable 6 for the penalty-avoidance value).
