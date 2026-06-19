# Deliverable 2 — Security Architecture

**Owner:** OT Security Engineer · **Reviewers:** Network Architect, Systems Engineering, DevOps
**Status:** Design baseline
**Frameworks:** NERC CIP-005/007/010/011/013, NIST SP 800-82r3 (OT), NIST CNSA, IEC 62443

---

## 1. Security objectives & threat model

### 1.1 What we are defending against (vs. the 900 MHz baseline)

| Threat | 900 MHz bridge (today) | 4G design (target) |
|--------|------------------------|--------------------|
| Passive eavesdropping of DNP3/Modbus | **Open** — cleartext over RF | AES-256-GCM IPsec end-to-end |
| Command injection / replay | **Open** — no auth | Cert-auth IKEv2, GCM anti-replay, App-ID protocol enforcement |
| Rogue/spoofed endpoint | **Open** — IP-only identity | X.509 device identity + TPM-bound keys + attestation |
| Firmware tampering | **Open** — no integrity check | Secure boot, signed images, measured boot |
| Lateral movement field→field | Possible on flat RF | **Impossible** — hub-and-spoke, no spoke-to-spoke |
| No audit trail | **Open** | Centralized CIP-grade logging (CIP-007 R4) |

### 1.2 Trust boundaries (Purdue + ESP)

```
                         ┌──────────── NERC CIP Electronic Security Perimeter (ESP) ────────────┐
Field LAN (L0/L1)  →  IR1101 spoke (L2)  ══IPsec══>  Palo Alto NGFW (EAP, L3)  →  OT DMZ (L3.5)  →  Survalent (L4)
   untrusted RF-equivalent          cryptographic boundary           Electronic Access Point        BES Cyber System
```

- The **cellular network is treated as hostile transport** (zero-trust): even with
  a private APN, confidentiality and integrity are guaranteed by IPsec, not by the
  carrier.
- The **Palo Alto NGFW is the Electronic Access Point (EAP)** for the ESP
  (CIP-005 R1). All inbound field traffic is decrypted-at-perimeter conceptually
  (IPsec terminates at the FlexVPN hub behind the NGFW) and subject to App-ID and
  Threat Prevention before reaching the SCADA master.

---

## 2. Cellular link security

### 2.1 Private APN, not public internet

- Each carrier provisions a **private, named APN** mapped to a private interconnect
  (IPsec or MPLS) into AS393986. Field gateways receive **carrier-assigned private
  IPs**; they are **not internet-addressable** and cannot be scanned from the
  public internet.
- The APN is the **outer transport**; it is explicitly **not** relied upon for
  confidentiality. Defense-in-depth: even if a carrier misconfiguration exposed the
  APN, the payload remains AES-256-GCM encrypted and peers are mutually
  certificate-authenticated.

### 2.2 SIM / eSIM and bearer hardening

- **eSIM/eUICC** with carrier remote provisioning where supported; physical SIMs
  PIN-locked and inventory-tracked (CIP-010 asset baseline).
- Disable unused radio bands; lock to approved carrier PLMNs.
- SIM swap / IMSI-change alerting via carrier management API → SIEM (detects SIM
  cloning / theft).

---

## 3. Tunnel selection & rationale

### 3.1 Decision: FlexVPN (IKEv2) certificate-authenticated, CNSA crypto

| Option | Verdict | Rationale |
|--------|---------|-----------|
| **FlexVPN / IKEv2 (chosen)** | ✅ Selected | Per-spoke cert identity, dynamic routing (iBGP), RA-VPN-grade policy, strong CNSA suites, IOS-XE native, scales to hub redundancy |
| DMVPN Phase 3 | Alternate | Good scaling but NHRP/multipoint complexity unnecessary for pure hub-and-spoke; kept as fallback |
| MACsec | ✗ | L2-only, not routable over cellular |
| TLS/“SD-WAN” vendor overlay | ✗ here | Adds proprietary control plane and a new CIP asset class; IKEv2 is standards-based and auditable |
| Carrier MPLS only (no crypto) | ✗ | Fails CIP-005 R1.5 encryption intent and zero-trust; transport ≠ security |

### 3.2 Cryptographic profile (CNSA-aligned, see README §3.4)

```
IKEv2 proposal:
  encryption  aes-gcm-256
  prf         sha512
  group       20            ! ECDH P-384
IPsec transform-set:
  esp         aes-gcm-256
Peer auth:
  method      certificate   ! ECDSA P-384 (or RSA-3072 transitional)
  no pre-shared-keys in production
SA lifetime:
  rekey by time AND volume; anti-replay window enabled
```

- **No production PSKs.** PSKs are permitted only on an isolated bench during
  staging and are revoked before a gateway is field-authorized.
- **Perfect Forward Secrecy** via per-rekey ECDH so a future key compromise does
  not expose historical SCADA traffic.

---

## 4. Device identity, attestation & firmware integrity

This is the capability the 900 MHz bridges entirely lack and the strongest
security justification for the project.

### 4.1 Hardware root of trust

- IR1101 ships with **TPM 2.0** and **Cisco Secure Boot / Trust Anchor module**.
- **Secure boot** verifies the bootloader → OS signature chain; a tampered image
  fails to boot (CIP-010 integrity, CIP-007 malware-prevention intent).
- **Measured boot**: boot measurements extended into TPM PCRs.

### 4.2 Device identity & enrollment (PKI)

```mermaid
flowchart TD
    ROOT["Offline Root CA\n(air-gapped, HSM-backed)"]
    ISS["Online Issuing CA\n(HSM, in OT DMZ)"]
    RA["EST/SCEP Registration Authority\n(OT DMZ, L3.5)"]
    GW["IR1101\nTPM-bound keypair\n(IDevID → LDevID)"]
    ROOT --> ISS --> RA
    GW -->|EST enroll, TPM-attested CSR| RA
    RA -->|LDevID cert| GW
    GW -->|IKEv2 cert auth| HUB["FlexVPN Hub"]
```

- Each gateway holds a **manufacturer IDevID (802.1AR)**; BrightRidge issues an
  **LDevID** via **EST (RFC 7030)** with the private key **generated in and
  non-exportable from the TPM**.
- The CSR is **attested** (TPM quote) so the issuing CA proves the key lives in
  genuine hardware before signing — prevents enrolling a cloned/software peer.
- **Certificate lifecycle:** short-lived LDevIDs (e.g., 1 year) with automated
  re-enrollment; **OCSP/CRL** checked by the FlexVPN hub on every IKEv2 SA so a
  decommissioned/stolen gateway is revoked centrally and immediately.

### 4.3 Firmware integrity & supply chain (CIP-010 / CIP-013)

- Only **vendor-signed firmware** from a BrightRidge-controlled repo (OT DMZ) is
  installed; signatures verified on download and at boot.
- **Golden baselines** captured per device class; deviations detected by
  config-monitoring (Deliverable 4 / CIP-010 R1–R2).
- Supply-chain controls (CIP-013): procurement from authorized channels, firmware
  hash verification on receipt, vendor security-notification subscription.

---

## 5. Perimeter & segmentation (Palo Alto NGFW)

- **EAP enforcement (CIP-005 R1):** explicit allow-list policy — only the FlexVPN
  hub subnet may reach the Survalent master on DNP3 (20000) / Modbus (502);
  default-deny everything else.
- **App-ID** for `dnp3` / `modbus` so traffic is enforced as the *protocol it
  claims to be*, not just by port — blocks tunneled exfil and protocol abuse.
- **Threat Prevention / IPS** signatures for ICS protocols; **anti-spyware** and
  vulnerability protection in OT-tuned, alert-first then block mode.
- **Zone model:** `FIELD-OVERLAY` → `OT-DMZ` → `SCADA-CORE`, with the DMZ hosting
  jump host, patch repo, syslog/SIEM forwarder, NTP, and PKI RA. No direct
  Field→SCADA-CORE path.
- **Interactive Remote Access (CIP-005 R2):** engineers reach field gear **only**
  through the DMZ **Intermediate System (jump host)** with **MFA**, session
  recording, and encryption — never directly to a spoke.

---

## 6. Logging, monitoring & detection (feeds CIP-007 R4)

| Source | Signal | Destination |
|--------|--------|-------------|
| IR1101 | IKEv2 up/down, cert events, config change, secure-boot status | Syslog → SIEM (DMZ) |
| Palo Alto | Traffic, threat, decrypt, App-ID denies | SIEM |
| FlexVPN hub | BGP/BFD/SA state, OCSP failures | SIEM + NMS |
| Carrier API | SIM/IMSI change, bearer events, data anomalies | SIEM |
| Survalent/VMware | App and host security events | SIEM |

- **Real-time KPIs** (latency/jitter/loss/failover) from Deliverable 1 §5.1 stream
  to the NOC dashboard and alert on threshold breach.
- **Security use-cases:** cert/OCSP failure spikes, unexpected SA from unknown
  cert, App-ID protocol violations, SIM-swap events, baseline drift.
- **Log retention** per NERC CIP (≥ 90 days online, longer archival) with tamper-
  evident storage (CIP-007 R4, CIP-011 info protection).

---

## 7. Zero-downtime cutover security posture

During parallel run (Deliverable 5), the 900 MHz path and the 4G path coexist.
Security controls during transition:

1. The 4G path is brought up **in monitor/validate mode** alongside the live RF
   bridge; SCADA continues on RF until acceptance gates pass.
2. The new ESP/EAP policy is staged and **shadow-evaluated** before enforcement.
3. Cutover flips the SCADA master’s preferred path to 4G; RF bridge is **logically
   isolated, then physically decommissioned** (CIP-010 baseline update + asset
   retirement evidence).
4. **No window exists where field traffic is unencrypted on 4G** — the tunnel is
   established and validated before any production data rides it.

---

## 8. Residual risks & compensating controls

| Residual risk | Compensating control |
|---------------|----------------------|
| Carrier core compromise | IPsec confidentiality/integrity independent of carrier |
| Stolen gateway | TPM non-exportable keys + immediate OCSP/CRL revocation + SIM lock/wipe |
| PKI/issuing-CA compromise | Offline root, HSM-protected issuing CA, short-lived LDevIDs, monitored issuance |
| Zero-day in IKEv2/IOS-XE | CIP-007 patch process, NGFW virtual-patch IPS, rapid revoke/re-image |
| Insider misuse of IRA | MFA, jump-host session recording, least-privilege, SIEM alerting |

See Deliverable 3 for the formal control-by-control NERC CIP mapping and
Deliverable 5 R-04/R-07 for PKI and supply-chain risk tracking.
