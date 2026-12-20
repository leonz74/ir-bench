# IR-Bench Ablation Report

- **Generated**: `2026-12-20T13:50:03Z`
- **Scenarios**: 30 (pinned external public datasets with SHA-256 verification)
- **Binary**: `ir-workbench` (`investigate` black-box subprocess)
- **Cost Basis**: Blended USD per 1M total tokens (assumes ~80% input / 20% output when separate counts are unavailable); override via --cost-per-1m-tokens.
- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).

## 1. SOCBench 4-Pillar Summary

| Mode | Recall | Signal | Precision | FPR | F1 | MITRE | Chain | Mean Cite | Wtd Cite | Claim Rate | Mean Wall | P50 Wall | P95 Wall | Mean Tokens | Total Tokens | Est. Cost (Mean/Total) | Errors |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `no-llm` | 100.0% (20/20) | 100.0% | 100.0% | 0.0% (0/10) | 1.000 | 95.0% | 77.5% | 80.0% | 100.0% | 93.0% | 0.52s | 0.12s | 2.35s | 0 | 0 | $0.0000 / $0.0000 | 0 |
| `delta` | 100.0% (20/20) | 100.0% | 100.0% | 0.0% (0/10) | 1.000 | 95.0% | 80.0% | 80.0% | 100.0% | 85.3% | 31.16s | 15.82s | 91.43s | 11377 | 341304 | $0.0050 / $0.1502 | 0 |

## 2. LLM Ablation Delta vs `no-llm`

| Mode | Verdict Recall Δ | Multi-Hop Gain (F1 Δ) | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Chain Completeness Δ | Citation Validity Δ | Mean / P50 / P95 Latency Δ | Total Tokens | Est. Cost |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `delta` | +0.0 pp | +0.000 | +0.0 pp | +0.0 pp | +0.0 pp | +2.5 pp | +0.0 pp | +30.64s / +15.70s / +89.08s | 341304 | $0.1502 |

## 3. Citation Failure Diagnostics (`VerifyMethod` / `VerifyDetail`)

_No unverified citation entries reported across modes._

## 4. Category Breakdown

### Mode: `no-llm`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.11s | 0 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.38s | 0 |
| `benign` | 10 | 0 | 0 | 10 | 0 | 1 | 0.0% | 0.0% | 0.0% | 0.80s | 0 |
| `cloud_k8s_audit` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.15s | 0 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.06s | 0 |
| `linux_host_auditd` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.23s | 0 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.24s | 0 |
| `web_network_c2` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 1.10s | 0 |

### Mode: `delta`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 91.36s | 44942 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 33.27s | 4268 |
| `benign` | 10 | 0 | 0 | 10 | 0 | 1 | 0.0% | 0.0% | 0.0% | 9.14s | 4490 |
| `cloud_k8s_audit` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 20.88s | 894 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 34.64s | 10532 |
| `linux_host_auditd` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 83.52s | 35957 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 24.17s | 4186 |
| `web_network_c2` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 41.31s | 20327 |

## 5. Per-Scenario Matrix

| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Est. USD | Wall |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: | ---: |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 0 | 4/4 | 100.0% | T1059,T1190 (2/2) | 0 | $0.0000 | 0.07s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (67.5%) | 17 | 8 | 7 | 19/19 | 100.0% | T1546,T1059.004 (2/2) | 0 | $0.0000 | 0.14s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (79.5%) | 3 | 1 | 1 | 2/2 | 100.0% | T1070.001 (1/1) | 0 | $0.0000 | 0.05s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 6 | 1 | 3 | 3/3 | 100.0% | T1003.001 (1/2) | 0 | $0.0000 | 1.00s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 (1/3) | 0 | $0.0000 | 0.10s |
| `benign-01-http-browsing` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 28 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 1.15s |
| `benign-02-tls-chrome-google` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.05s |
| `benign-03-ssh-normal-kex` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.04s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (64.2%) | 27 | 0 | 0 | 3/4 | 100.0% | n/a | 0 | $0.0000 | 1.16s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (19.9%) | 24 | 0 | 0 | 3/4 | 100.0% | n/a | 0 | $0.0000 | 0.18s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 0 | $0.0000 | 0.08s |
| `benign-07-k8s-audit-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 4/5 | 100.0% | n/a | 0 | $0.0000 | 0.13s |
| `benign-08-enterprise-dns-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 4.71s |
| `benign-09-enterprise-http-100continue` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.06s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.42s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 8 | 5 | 3 | 16/16 | 100.0% | T1562.008 (1/1) | 0 | $0.0000 | 0.11s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (88.8%) | 11 | 4 | 3 | 10/10 | 100.0% | T1552.007,T1609 (2/2) | 0 | $0.0000 | 0.22s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (88.6%) | 5 | 2 | 0 | 8/8 | 100.0% | T1611 (1/2) | 0 | $0.0000 | 0.11s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (98.9%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 (1/1) | 0 | $0.0000 | 0.06s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 1 | 2/2 | 100.0% | T1021.003 (1/2) | 0 | $0.0000 | 0.05s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (57.5%) | 20 | 2 | 0 | 7/7 | 100.0% | T1059.004 (1/2) | 0 | $0.0000 | 0.14s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (70.1%) | 43 | 3 | 3 | 8/8 | 100.0% | miss (0/2: T1110.001,T1078) | 0 | $0.0000 | 0.31s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 0 | 3/3 | 100.0% | T1218.010 (1/1) | 0 | $0.0000 | 0.05s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 4 | 1 | 1 | 3/3 | 100.0% | T1218 (1/1) | 0 | $0.0000 | 0.06s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 9 | 2 | 2 | 6/6 | 100.0% | T1218.005,T1218.011 (2/3) | 0 | $0.0000 | 0.11s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (99.0%) | 133 | 7 | 0 | 8/8 | 100.0% | T1059.001,T1027 (2/2) | 0 | $0.0000 | 0.74s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 211 | 1 | 0 | 2/2 | 100.0% | T1071.004 (1/1) | 0 | $0.0000 | 0.39s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 5 | 1 | 0 | 2/2 | 100.0% | T1071.004 (1/2) | 0 | $0.0000 | 0.65s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 5 | 1 | 0 | 4/4 | 100.0% | T1071.001,T1573 (2/2) | 0 | $0.0000 | 0.05s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 26 | 4/4 | 100.0% | T1505.003 (1/1) | 0 | $0.0000 | 3.32s |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (49.9%) | 1 | 1 | 0 | 4/10 | 100.0% | T1059,T1190 (2/2) | 40812 | $0.0180 | 94.85s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (58.5%) | 17 | 12 | 7 | 23/25 | 100.0% | T1546,T1059.004 (2/2) | 49071 | $0.0216 | 87.87s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (95.7%) | 3 | 3 | 1 | 4/4 | 100.0% | T1070.001 (1/1) | 7935 | $0.0035 | 21.32s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 6 | 1 | 3 | 3/3 | 100.0% | T1003.001 (1/2) | 3814 | $0.0017 | 72.20s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 (1/3) | 1055 | $0.0005 | 6.28s |
| `benign-01-http-browsing` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 28 | 0 | 0 | 0/1 | 0.0% | n/a | 5406 | $0.0024 | 6.69s |
| `benign-02-tls-chrome-google` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 2599 | $0.0011 | 5.54s |
| `benign-03-ssh-normal-kex` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 2573 | $0.0011 | 12.94s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (64.2%) | 27 | 0 | 0 | 3/4 | 100.0% | n/a | 4210 | $0.0019 | 8.66s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (19.9%) | 24 | 0 | 0 | 3/4 | 100.0% | n/a | 3437 | $0.0015 | 4.94s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 2791 | $0.0012 | 5.44s |
| `benign-07-k8s-audit-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 4/5 | 100.0% | n/a | 3094 | $0.0014 | 16.54s |
| `benign-08-enterprise-dns-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 16395 | $0.0072 | 15.39s |
| `benign-09-enterprise-http-100continue` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 2882 | $0.0013 | 6.83s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 1517 | $0.0007 | 8.46s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 8 | 5 | 3 | 16/16 | 100.0% | T1562.008 (1/1) | 0 | $0.0000 | 45.15s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (88.8%) | 11 | 4 | 3 | 10/10 | 100.0% | T1552.007,T1609 (2/2) | 1451 | $0.0006 | 14.48s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (88.6%) | 5 | 2 | 0 | 8/8 | 100.0% | T1611 (1/2) | 1231 | $0.0005 | 3.00s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (98.9%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 (1/1) | 1107 | $0.0005 | 6.01s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (86.8%) | 3 | 2 | 1 | 5/6 | 100.0% | T1021.003,T1218.005 (2/2) | 19956 | $0.0088 | 63.27s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (63.9%) | 20 | 4 | 0 | 9/10 | 100.0% | T1059.004 (1/2) | 26525 | $0.0117 | 72.69s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (70.6%) | 43 | 3 | 3 | 8/13 | 100.0% | miss (0/2: T1110.001,T1078) | 45389 | $0.0200 | 94.34s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 3 | 2 | 0 | 5/5 | 100.0% | T1218.010 (1/1) | 5478 | $0.0024 | 16.24s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (52.6%) | 4 | 1 | 1 | 3/4 | 100.0% | T1218 (1/1) | 8015 | $0.0035 | 68.78s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 9 | 2 | 2 | 6/6 | 100.0% | T1218.005,T1218.011 (2/3) | 953 | $0.0004 | 5.08s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (99.0%) | 133 | 7 | 0 | 8/8 | 100.0% | T1059.001,T1027 (2/2) | 2299 | $0.0010 | 6.56s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (98.3%) | 211 | 2 | 0 | 5/5 | 100.0% | T1071.004 (1/1) | 42181 | $0.0186 | 36.32s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (92.2%) | 5 | 2 | 0 | 4/4 | 100.0% | T1071.004 (1/2) | 11529 | $0.0051 | 22.78s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (52.6%) | 5 | 1 | 0 | 4/5 | 100.0% | T1071.001,T1573 (2/2) | 15367 | $0.0068 | 58.14s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (98.8%) | 1 | 3 | 26 | 10/10 | 100.0% | T1505.003 (1/1) | 12232 | $0.0054 | 48.01s |

