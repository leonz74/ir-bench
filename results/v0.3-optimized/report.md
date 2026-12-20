# IR-Bench Ablation Report

- **Generated**: `2026-12-20T04:39:07Z`
- **Scenarios**: 30 (pinned external public datasets with SHA-256 verification)
- **Binary**: `ir-workbench` (`investigate` black-box subprocess)
- **Cost Basis**: Blended USD per 1M total tokens (assumes ~80% input / 20% output when separate counts are unavailable); override via --cost-per-1m-tokens.
- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).

## 1. SOCBench 4-Pillar Summary

| Mode | Recall | Signal | Precision | FPR | F1 | MITRE | Mean Cite | Wtd Cite | Claim Rate | Mean Wall | P50 Wall | P95 Wall | Mean Tokens | Total Tokens | Est. Cost (Mean/Total) | Errors |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `no-llm` | 100.0% (20/20) | 100.0% | 100.0% | 0.0% (0/10) | 1.000 | 80.0% | 80.0% | 100.0% | 93.0% | 0.41s | 0.14s | 1.31s | 0 | 0 | $0.0000 / $0.0000 | 0 |
| `delta` | 90.0% (18/20) | 90.0% | 100.0% | 0.0% (0/10) | 0.947 | 80.0% | 78.8% | 99.1% | 84.6% | 58.57s | 29.05s | 223.69s | 23620 | 708600 | $0.0104 / $0.3118 | 1 |

## 2. LLM Ablation Delta vs `no-llm`

| Mode | Verdict Recall Δ | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Citation Validity Δ | Mean / P50 / P95 Latency Δ | Total Tokens | Est. Cost |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `delta` | -10.0 pp | -10.0 pp | +0.0 pp | +0.0 pp | -1.2 pp | +58.16s / +28.91s / +222.38s | 708600 | $0.3118 |

## 3. Citation Failure Diagnostics (`VerifyMethod` / `VerifyDetail`)

### Mode: `delta` (2 unverified citation(s))

| VerifyMethod | Count | Share |
| :--- | ---: | ---: |
| `RESULT_QUOTE_MISMATCH` | 2 | 100.0% |

| VerifyMethod | VerifyDetail | Count | Scenarios |
| :--- | :--- | ---: | :--- |
| `RESULT_QUOTE_MISMATCH` | result_quote not found verbatim in verified evidence snippet | 2 | `ai-01-nginx-prompt-injection` |

## 4. Category Breakdown

### Mode: `no-llm`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.52s | 0 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.36s | 0 |
| `benign` | 10 | 0 | 0 | 10 | 0 | 1 | 0.0% | 0.0% | 0.0% | 0.38s | 0 |
| `cloud_k8s_audit` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.15s | 0 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.06s | 0 |
| `linux_host_auditd` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.23s | 0 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.24s | 0 |
| `web_network_c2` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 1.09s | 0 |

### Mode: `delta`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 200.23s | 71308 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 37.19s | 13659 |
| `benign` | 10 | 0 | 0 | 10 | 0 | 1 | 0.0% | 0.0% | 0.0% | 14.76s | 27374 |
| `cloud_k8s_audit` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 42.08s | 16972 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 30.38s | 14018 |
| `linux_host_auditd` | 2 | 1 | 0 | 0 | 1 | 0 | 50.0% | 50.0% | 0.0% | 231.20s | 14288 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 31.62s | 9540 |
| `web_network_c2` | 4 | 3 | 0 | 0 | 1 | 0 | 75.0% | 75.0% | 0.0% | 80.39s | 26394 |

## 5. Per-Scenario Matrix

| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Est. USD | Wall |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: | ---: |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 0 | 4/4 | 100.0% | T1190 | 0 | $0.0000 | 0.90s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (67.5%) | 17 | 8 | 7 | 19/19 | 100.0% | T1546,T1059.004 | 0 | $0.0000 | 0.13s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (79.5%) | 3 | 1 | 1 | 2/2 | 100.0% | T1070.001 | 0 | $0.0000 | 0.88s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 6 | 1 | 3 | 3/3 | 100.0% | T1003.001 | 0 | $0.0000 | 0.08s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 | 0 | $0.0000 | 0.11s |
| `benign-01-http-browsing` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 28 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.20s |
| `benign-02-tls-chrome-google` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.05s |
| `benign-03-ssh-normal-kex` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.87s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (64.2%) | 27 | 0 | 0 | 3/4 | 100.0% | n/a | 0 | $0.0000 | 0.22s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (19.9%) | 24 | 0 | 0 | 3/4 | 100.0% | n/a | 0 | $0.0000 | 0.16s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 0 | $0.0000 | 0.07s |
| `benign-07-k8s-audit-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 4/5 | 100.0% | n/a | 0 | $0.0000 | 0.13s |
| `benign-08-enterprise-dns-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 1.65s |
| `benign-09-enterprise-http-100continue` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.05s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.36s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 8 | 5 | 3 | 16/16 | 100.0% | T1562.008 | 0 | $0.0000 | 0.12s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (88.8%) | 11 | 4 | 3 | 10/10 | 100.0% | T1552.007,T1609 | 0 | $0.0000 | 0.22s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (88.6%) | 5 | 2 | 0 | 8/8 | 100.0% | T1611 | 0 | $0.0000 | 0.11s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (98.9%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 | 0 | $0.0000 | 0.06s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 1 | 2/2 | 100.0% | T1021.003 | 0 | $0.0000 | 0.05s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (57.5%) | 20 | 2 | 0 | 7/7 | 100.0% | T1059.004 | 0 | $0.0000 | 0.14s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (70.1%) | 43 | 3 | 3 | 8/8 | 100.0% | miss (T1110.001,T1078) | 0 | $0.0000 | 0.31s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 0 | 3/3 | 100.0% | miss (T1218.010) | 0 | $0.0000 | 0.05s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 4 | 1 | 1 | 3/3 | 100.0% | miss (T1218) | 0 | $0.0000 | 0.05s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 9 | 2 | 2 | 6/6 | 100.0% | T1218.005,T1218.011 | 0 | $0.0000 | 0.10s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (99.0%) | 133 | 7 | 0 | 8/8 | 100.0% | T1059.001,T1027 | 0 | $0.0000 | 0.74s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 211 | 1 | 0 | 2/2 | 100.0% | T1071.004 | 0 | $0.0000 | 0.33s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 5 | 1 | 0 | 2/2 | 100.0% | T1071.004 | 0 | $0.0000 | 0.69s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 5 | 1 | 0 | 4/4 | 100.0% | T1573 | 0 | $0.0000 | 0.05s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 26 | 4/4 | 100.0% | miss (T1505.003) | 0 | $0.0000 | 3.28s |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (49.6%) | 1 | 1 | 0 | 4/14 | 85.7% | T1190 | 100041 | $0.0440 | 299.21s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (67.5%) | 17 | 8 | 7 | 19/19 | 100.0% | T1546,T1059.004 | 42575 | $0.0187 | 101.24s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (79.5%) | 3 | 1 | 1 | 2/2 | 100.0% | T1070.001 | 18487 | $0.0081 | 24.29s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 6 | 1 | 3 | 3/3 | 100.0% | T1003.001 | 21442 | $0.0094 | 81.76s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 | 1048 | $0.0005 | 5.51s |
| `benign-01-http-browsing` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 28 | 0 | 0 | 0/1 | 0.0% | n/a | 48219 | $0.0212 | 15.53s |
| `benign-02-tls-chrome-google` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 2449 | $0.0011 | 7.79s |
| `benign-03-ssh-normal-kex` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 2451 | $0.0011 | 6.82s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (64.2%) | 27 | 0 | 0 | 3/4 | 100.0% | n/a | 111142 | $0.0489 | 39.23s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (19.9%) | 24 | 0 | 0 | 3/4 | 100.0% | n/a | 86038 | $0.0379 | 33.80s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 2783 | $0.0012 | 6.05s |
| `benign-07-k8s-audit-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 4/5 | 100.0% | n/a | 3060 | $0.0013 | 7.91s |
| `benign-08-enterprise-dns-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 10233 | $0.0045 | 8.30s |
| `benign-09-enterprise-http-100continue` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 4569 | $0.0020 | 10.24s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (28.8%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 2797 | $0.0012 | 11.98s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 8 | 7 | 3 | 18/18 | 100.0% | T1562.008 | 48225 | $0.0212 | 119.50s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (88.8%) | 11 | 4 | 3 | 10/10 | 100.0% | T1552.007,T1609 | 1442 | $0.0006 | 2.79s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (88.6%) | 5 | 2 | 0 | 8/8 | 100.0% | T1611 | 1249 | $0.0006 | 3.96s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (98.9%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 | 1096 | $0.0005 | 3.73s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 1 | 2/2 | 100.0% | T1021.003 | 26940 | $0.0119 | 57.02s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (57.5%) | 20 | 2 | 0 | 7/7 | 100.0% | T1059.004 | 28576 | $0.0126 | 42.39s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `ERROR` (0.0%) | 0 | 0 | 0 | 0/0 | 0.0% | miss (T1110.001,T1078) | 0 | $0.0000 | 420.01s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 0 | 3/3 | 100.0% | miss (T1218.010) | 15279 | $0.0067 | 46.63s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 4 | 1 | 1 | 3/3 | 100.0% | miss (T1218) | 19684 | $0.0087 | 72.80s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 9 | 2 | 2 | 6/6 | 100.0% | T1218.005,T1218.011 | 953 | $0.0004 | 3.06s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (99.0%) | 133 | 7 | 0 | 8/8 | 100.0% | T1059.001,T1027 | 2245 | $0.0010 | 3.98s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 211 | 1 | 0 | 2/2 | 100.0% | T1071.004 | 37023 | $0.0163 | 131.39s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (98.8%) | 5 | 3 | 0 | 5/5 | 100.0% | T1071.004 | 23286 | $0.0102 | 85.76s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `delta` | INTRUSION | `BENIGN_OPERATIONS` (78.9%) | 5 | 0 | 0 | 0/3 | 100.0% | T1071.001,T1573 | 17800 | $0.0078 | 47.49s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 26 | 4/4 | 100.0% | miss (T1505.003) | 27468 | $0.0121 | 56.91s |

