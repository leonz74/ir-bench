# IR-Bench Ablation Report

- **Generated**: `2026-12-20T08:23:58Z`
- **Scenarios**: 30 (pinned external public datasets with SHA-256 verification)
- **Binary**: `ir-workbench` (`investigate` black-box subprocess)
- **Cost Basis**: Blended USD per 1M total tokens (assumes ~80% input / 20% output when separate counts are unavailable); override via --cost-per-1m-tokens.
- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).

## 1. SOCBench 4-Pillar Summary

| Mode | Recall | Signal | Precision | FPR | F1 | MITRE | Chain | Mean Cite | Wtd Cite | Claim Rate | Mean Wall | P50 Wall | P95 Wall | Mean Tokens | Total Tokens | Est. Cost (Mean/Total) | Errors |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `no-llm` | 100.0% (20/20) | 100.0% | 100.0% | 0.0% (0/10) | 1.000 | 95.0% | 77.5% | 80.0% | 100.0% | 93.0% | 0.49s | 0.14s | 2.05s | 0 | 0 | $0.0000 / $0.0000 | 0 |
| `delta` | 100.0% (20/20) | 100.0% | 100.0% | 0.0% (0/10) | 1.000 | 100.0% | 85.0% | 80.0% | 100.0% | 83.3% | 30.73s | 10.12s | 104.16s | 23743 | 712290 | $0.0104 / $0.3134 | 0 |

## 2. LLM Ablation Delta vs `no-llm`

| Mode | Verdict Recall Δ | Multi-Hop Gain (F1 Δ) | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Chain Completeness Δ | Citation Validity Δ | Mean / P50 / P95 Latency Δ | Total Tokens | Est. Cost |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `delta` | +0.0 pp | +0.000 | +0.0 pp | +0.0 pp | +5.0 pp | +7.5 pp | +0.0 pp | +30.24s / +9.98s / +102.11s | 712290 | $0.3134 |

## 3. Citation Failure Diagnostics (`VerifyMethod` / `VerifyDetail`)

_No unverified citation entries reported across modes._

## 4. Category Breakdown

### Mode: `no-llm`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.10s | 0 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.29s | 0 |
| `benign` | 10 | 0 | 0 | 10 | 0 | 1 | 0.0% | 0.0% | 0.0% | 0.62s | 0 |
| `cloud_k8s_audit` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.36s | 0 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.06s | 0 |
| `linux_host_auditd` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.24s | 0 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.41s | 0 |
| `web_network_c2` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 1.04s | 0 |

### Mode: `delta`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 102.89s | 88247 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 41.50s | 20619 |
| `benign` | 10 | 0 | 0 | 10 | 0 | 1 | 0.0% | 0.0% | 0.0% | 6.72s | 3924 |
| `cloud_k8s_audit` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 18.49s | 15049 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 33.88s | 18214 |
| `linux_host_auditd` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 91.04s | 97372 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 23.13s | 10512 |
| `web_network_c2` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 31.65s | 29082 |

## 5. Per-Scenario Matrix

| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Est. USD | Wall |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: | ---: |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 0 | 4/4 | 100.0% | T1059,T1190 (2/2) | 0 | $0.0000 | 0.06s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (67.5%) | 17 | 8 | 7 | 19/19 | 100.0% | T1546,T1059.004 (2/2) | 0 | $0.0000 | 0.14s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (79.5%) | 3 | 1 | 1 | 2/2 | 100.0% | T1070.001 (1/1) | 0 | $0.0000 | 0.05s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 6 | 1 | 3 | 3/3 | 100.0% | T1003.001 (1/2) | 0 | $0.0000 | 0.08s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 (1/3) | 0 | $0.0000 | 0.74s |
| `benign-01-http-browsing` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 28 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.23s |
| `benign-02-tls-chrome-google` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.05s |
| `benign-03-ssh-normal-kex` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.04s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (64.2%) | 27 | 0 | 0 | 3/4 | 100.0% | n/a | 0 | $0.0000 | 0.24s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (19.9%) | 24 | 0 | 0 | 3/4 | 100.0% | n/a | 0 | $0.0000 | 0.18s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 0 | $0.0000 | 0.08s |
| `benign-07-k8s-audit-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 4/5 | 100.0% | n/a | 0 | $0.0000 | 0.13s |
| `benign-08-enterprise-dns-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 4.78s |
| `benign-09-enterprise-http-100continue` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.06s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.42s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 8 | 5 | 3 | 16/16 | 100.0% | T1562.008 (1/1) | 0 | $0.0000 | 0.11s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (88.8%) | 11 | 4 | 3 | 10/10 | 100.0% | T1552.007,T1609 (2/2) | 0 | $0.0000 | 0.85s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (88.6%) | 5 | 2 | 0 | 8/8 | 100.0% | T1611 (1/2) | 0 | $0.0000 | 0.11s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (98.9%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 (1/1) | 0 | $0.0000 | 0.06s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 1 | 2/2 | 100.0% | T1021.003 (1/2) | 0 | $0.0000 | 0.05s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (57.5%) | 20 | 2 | 0 | 7/7 | 100.0% | T1059.004 (1/2) | 0 | $0.0000 | 0.15s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (70.1%) | 43 | 3 | 3 | 8/8 | 100.0% | miss (0/2: T1110.001,T1078) | 0 | $0.0000 | 0.32s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 0 | 3/3 | 100.0% | T1218.010 (1/1) | 0 | $0.0000 | 0.69s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 4 | 1 | 1 | 3/3 | 100.0% | T1218 (1/1) | 0 | $0.0000 | 0.06s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 9 | 2 | 2 | 6/6 | 100.0% | T1218.005,T1218.011 (2/3) | 0 | $0.0000 | 0.11s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (99.0%) | 133 | 7 | 0 | 8/8 | 100.0% | T1059.001,T1027 (2/2) | 0 | $0.0000 | 0.77s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 211 | 1 | 0 | 2/2 | 100.0% | T1071.004 (1/1) | 0 | $0.0000 | 0.39s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 5 | 1 | 0 | 2/2 | 100.0% | T1071.004 (1/2) | 0 | $0.0000 | 0.68s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 5 | 1 | 0 | 4/4 | 100.0% | T1071.001,T1573 (2/2) | 0 | $0.0000 | 0.05s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 26 | 4/4 | 100.0% | T1505.003 (1/1) | 0 | $0.0000 | 3.03s |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (49.6%) | 1 | 1 | 0 | 4/12 | 100.0% | T1059,T1190 (2/2) | 121369 | $0.0534 | 117.30s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (56.9%) | 17 | 13 | 7 | 27/29 | 100.0% | T1546,T1059.004 (2/2) | 55125 | $0.0243 | 88.47s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (92.1%) | 3 | 2 | 1 | 3/4 | 100.0% | T1070.001 (1/1) | 34409 | $0.0151 | 60.67s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (91.4%) | 6 | 2 | 3 | 6/7 | 100.0% | T1003.001 (1/2) | 26388 | $0.0116 | 59.48s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 (1/3) | 1059 | $0.0005 | 4.36s |
| `benign-01-http-browsing` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 28 | 0 | 0 | 0/1 | 0.0% | n/a | 5380 | $0.0024 | 9.57s |
| `benign-02-tls-chrome-google` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 2614 | $0.0011 | 4.16s |
| `benign-03-ssh-normal-kex` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 2551 | $0.0011 | 8.90s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (64.2%) | 27 | 0 | 0 | 3/4 | 100.0% | n/a | 4190 | $0.0018 | 6.57s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (19.9%) | 24 | 0 | 0 | 3/4 | 100.0% | n/a | 3430 | $0.0015 | 4.84s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 2798 | $0.0012 | 5.06s |
| `benign-07-k8s-audit-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 4/5 | 100.0% | n/a | 3102 | $0.0014 | 6.47s |
| `benign-08-enterprise-dns-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 10758 | $0.0047 | 10.66s |
| `benign-09-enterprise-http-100continue` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 2889 | $0.0013 | 4.36s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 1529 | $0.0007 | 6.58s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 8 | 9 | 3 | 22/22 | 100.0% | T1562.008 (1/1) | 42464 | $0.0187 | 48.49s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (88.8%) | 11 | 4 | 3 | 10/10 | 100.0% | T1552.007,T1609 (2/2) | 1438 | $0.0006 | 3.83s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (88.6%) | 5 | 2 | 0 | 8/8 | 100.0% | T1611 (1/2) | 1246 | $0.0005 | 3.15s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (98.9%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 (1/1) | 1105 | $0.0005 | 3.92s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (86.8%) | 3 | 2 | 1 | 5/6 | 100.0% | T1021.003,T1218.005 (2/2) | 35324 | $0.0155 | 63.83s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (63.8%) | 20 | 2 | 0 | 7/8 | 100.0% | T1059.004 (1/2) | 42035 | $0.0185 | 65.09s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (70.9%) | 43 | 7 | 3 | 17/28 | 100.0% | T1110.001,T1078 (2/2) | 152710 | $0.0672 | 116.99s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 3 | 2 | 0 | 7/7 | 100.0% | T1218.010 (1/1) | 15286 | $0.0067 | 22.11s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (95.4%) | 4 | 2 | 1 | 4/5 | 100.0% | T1218 (1/1) | 23559 | $0.0104 | 60.99s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 9 | 2 | 2 | 6/6 | 100.0% | T1218.005,T1218.011 (2/3) | 949 | $0.0004 | 4.60s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (99.0%) | 133 | 7 | 0 | 8/8 | 100.0% | T1059.001,T1027 (2/2) | 2256 | $0.0010 | 4.82s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (92.2%) | 211 | 2 | 0 | 5/5 | 100.0% | T1071.004 (1/1) | 40983 | $0.0180 | 35.78s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (92.2%) | 5 | 2 | 0 | 4/4 | 100.0% | T1071.004 (1/2) | 19226 | $0.0085 | 20.19s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (87.6%) | 5 | 2 | 0 | 5/5 | 100.0% | T1071.001,T1573 (2/2) | 18838 | $0.0083 | 27.86s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (98.8%) | 1 | 3 | 26 | 10/10 | 100.0% | T1505.003 (1/1) | 37280 | $0.0164 | 42.78s |

