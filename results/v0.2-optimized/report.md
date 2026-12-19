# IR-Bench Ablation Report

- **Generated**: `2026-12-19T18:22:47Z`
- **Scenarios**: 30 (pinned external public datasets with SHA-256 verification)
- **Binary**: `ir-workbench` (`investigate` black-box subprocess)
- **Cost Basis**: Blended USD per 1M total tokens (assumes ~80% input / 20% output when separate counts are unavailable); override via --cost-per-1m-tokens.
- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).

## 1. SOCBench 4-Pillar Summary

| Mode | Recall | Signal | Precision | FPR | F1 | MITRE | Mean Cite | Wtd Cite | Claim Rate | Mean Wall | P50 Wall | P95 Wall | Mean Tokens | Total Tokens | Est. Cost (Mean/Total) | Errors |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `no-llm` | 100.0% (20/20) | 100.0% | 100.0% | 0.0% (0/10) | 1.000 | 80.0% | 76.7% | 97.1% | 88.6% | 0.33s | 0.13s | 1.39s | 0 | 0 | $0.0000 / $0.0000 | 0 |
| `delta` | 95.0% (19/20) | 95.0% | 100.0% | 0.0% (0/10) | 0.974 | 85.0% | 70.1% | 85.9% | 75.5% | 101.04s | 51.97s | 287.29s | 35553 | 1066604 | $0.0156 / $0.4693 | 0 |

## 2. LLM Ablation Delta vs `no-llm`

| Mode | Verdict Recall Δ | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Citation Validity Δ | Mean / P50 / P95 Latency Δ | Total Tokens | Est. Cost |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `delta` | -5.0 pp | -5.0 pp | +0.0 pp | +5.0 pp | -6.6 pp | +100.71s / +51.84s / +285.90s | 1066604 | $0.4693 |

## 3. Citation Failure Diagnostics (`VerifyMethod` / `VerifyDetail`)

### Mode: `no-llm` (6 unverified citation(s))

| VerifyMethod | Count | Share |
| :--- | ---: | ---: |
| `RAW_BYTES_MISMATCH` | 6 | 100.0% |

| VerifyMethod | VerifyDetail | Count | Scenarios |
| :--- | :--- | ---: | :--- |
| `RAW_BYTES_MISMATCH` | line range content mismatch in file_contents | 6 | `cloud-03-k8s-privileged-pod` |

### Mode: `delta` (42 unverified citation(s))

| VerifyMethod | Count | Share |
| :--- | ---: | ---: |
| `RESULT_QUOTE_MISMATCH` | 36 | 85.7% |
| `RAW_BYTES_MISMATCH` | 6 | 14.3% |

| VerifyMethod | VerifyDetail | Count | Scenarios |
| :--- | :--- | ---: | :--- |
| `RESULT_QUOTE_MISMATCH` | result_quote not found verbatim in verified evidence snippet | 36 | `ai-01-nginx-prompt-injection`, `ai-02-mcp-config-hijack-lab`, `c2-01-dns-txt-tunneling`, `evasion-01-security-log-cleared`, `linux-01-php2shell-auditd`, `linux-02-ssh-bruteforce-auditd`, `lolbin-02-wuauclt-imageload` |
| `RAW_BYTES_MISMATCH` | line range content mismatch in file_contents | 6 | `cloud-03-k8s-privileged-pod` |

## 4. Category Breakdown

### Mode: `no-llm`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.12s | 0 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.09s | 0 |
| `benign` | 10 | 0 | 0 | 10 | 0 | 1 | 0.0% | 0.0% | 0.0% | 0.33s | 0 |
| `cloud_k8s_audit` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.18s | 0 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.07s | 0 |
| `linux_host_auditd` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.27s | 0 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.27s | 0 |
| `web_network_c2` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.98s | 0 |

### Mode: `delta`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 1 | 0 | 0 | 1 | 0 | 50.0% | 50.0% | 0.0% | 304.36s | 129785 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 67.63s | 20446 |
| `benign` | 10 | 0 | 0 | 10 | 0 | 1 | 0.0% | 0.0% | 0.0% | 23.27s | 32714 |
| `cloud_k8s_audit` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 79.67s | 17285 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 83.20s | 14970 |
| `linux_host_auditd` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 281.64s | 68790 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 132.68s | 13018 |
| `web_network_c2` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 121.88s | 36778 |

## 5. Per-Scenario Matrix

| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Est. USD | Wall |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: | ---: |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 0 | 4/4 | 100.0% | T1190 | 0 | $0.0000 | 0.08s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (67.5%) | 17 | 8 | 7 | 19/19 | 100.0% | T1546,T1059.004 | 0 | $0.0000 | 0.15s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (79.5%) | 3 | 1 | 1 | 2/2 | 100.0% | T1070.001 | 0 | $0.0000 | 0.06s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 6 | 1 | 3 | 3/3 | 100.0% | T1003.001 | 0 | $0.0000 | 0.09s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 | 0 | $0.0000 | 0.12s |
| `benign-01-http-browsing` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 28 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.23s |
| `benign-02-tls-chrome-google` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.05s |
| `benign-03-ssh-normal-kex` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.04s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (64.2%) | 27 | 0 | 0 | 3/4 | 100.0% | n/a | 0 | $0.0000 | 0.24s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (19.9%) | 24 | 0 | 0 | 3/4 | 100.0% | n/a | 0 | $0.0000 | 0.19s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 0 | $0.0000 | 0.08s |
| `benign-07-k8s-audit-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 4/5 | 100.0% | n/a | 0 | $0.0000 | 0.14s |
| `benign-08-enterprise-dns-normal` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 1.86s |
| `benign-09-enterprise-http-100continue` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.06s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.43s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 8 | 5 | 3 | 16/16 | 100.0% | T1562.008 | 0 | $0.0000 | 0.13s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (88.8%) | 11 | 4 | 3 | 10/10 | 100.0% | T1552.007,T1609 | 0 | $0.0000 | 0.28s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (88.6%) | 5 | 2 | 0 | 0/6 | 0.0% | T1611 | 0 | $0.0000 | 0.12s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (98.9%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 | 0 | $0.0000 | 0.07s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 1 | 2/2 | 100.0% | T1021.003 | 0 | $0.0000 | 0.06s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (57.5%) | 20 | 2 | 0 | 7/7 | 100.0% | T1059.004 | 0 | $0.0000 | 0.16s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (70.1%) | 43 | 3 | 3 | 8/8 | 100.0% | miss (T1110.001,T1078) | 0 | $0.0000 | 0.37s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 3 | 1 | 0 | 3/3 | 100.0% | miss (T1218.010) | 0 | $0.0000 | 0.06s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 4 | 1 | 1 | 3/3 | 100.0% | miss (T1218) | 0 | $0.0000 | 0.06s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 9 | 2 | 2 | 6/6 | 100.0% | T1218.005,T1218.011 | 0 | $0.0000 | 0.12s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (99.0%) | 133 | 7 | 0 | 8/8 | 100.0% | T1059.001,T1027 | 0 | $0.0000 | 0.82s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 211 | 1 | 0 | 2/2 | 100.0% | T1071.004 | 0 | $0.0000 | 0.39s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 5 | 1 | 0 | 2/2 | 100.0% | T1071.004 | 0 | $0.0000 | 0.75s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 5 | 1 | 0 | 4/4 | 100.0% | T1573 | 0 | $0.0000 | 0.06s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 26 | 4/4 | 100.0% | miss (T1505.003) | 0 | $0.0000 | 2.72s |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `delta` | INTRUSION | `BENIGN_OPERATIONS` (44.1%) | 1 | 0 | 0 | 0/18 | 76.5% | T1190 | 169645 | $0.0746 | 330.70s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (67.2%) | 17 | 12 | 7 | 24/26 | 97.9% | T1546,T1059.004 | 89925 | $0.0396 | 278.02s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (78.5%) | 3 | 1 | 1 | 2/3 | 66.7% | T1070.001 | 35839 | $0.0158 | 120.37s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 6 | 1 | 3 | 3/3 | 100.0% | T1003.001 | 20033 | $0.0088 | 61.89s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 | 5466 | $0.0024 | 20.63s |
| `benign-01-http-browsing` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 28 | 0 | 0 | 0/1 | 0.0% | n/a | 49357 | $0.0217 | 16.39s |
| `benign-02-tls-chrome-google` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 6638 | $0.0029 | 24.54s |
| `benign-03-ssh-normal-kex` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 3142 | $0.0014 | 9.15s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (64.2%) | 27 | 0 | 0 | 3/4 | 100.0% | n/a | 124011 | $0.0546 | 56.14s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (8.3%) | 24 | 0 | 0 | 3/4 | 100.0% | n/a | 85000 | $0.0374 | 47.80s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 3726 | $0.0016 | 8.01s |
| `benign-07-k8s-audit-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 4/5 | 100.0% | n/a | 4075 | $0.0018 | 11.06s |
| `benign-08-enterprise-dns-normal` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 39751 | $0.0175 | 24.78s |
| `benign-09-enterprise-http-100continue` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 6454 | $0.0028 | 13.56s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 4987 | $0.0022 | 21.23s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 8 | 7 | 3 | 18/18 | 100.0% | T1562.008 | 41355 | $0.0182 | 197.78s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (88.8%) | 11 | 4 | 3 | 10/10 | 100.0% | T1552.007,T1609 | 4599 | $0.0020 | 18.14s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (88.6%) | 5 | 2 | 0 | 0/6 | 0.0% | T1611 | 5900 | $0.0026 | 23.08s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (98.9%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 | 2586 | $0.0011 | 9.39s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (87.6%) | 3 | 2 | 1 | 5/5 | 100.0% | T1021.003 | 27354 | $0.0120 | 157.01s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (56.5%) | 20 | 2 | 0 | 7/8 | 88.9% | T1059.004 | 50509 | $0.0222 | 268.41s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (70.6%) | 43 | 4 | 3 | 10/13 | 75.8% | miss (T1110.001,T1078) | 87072 | $0.0383 | 294.87s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (98.9%) | 3 | 3 | 0 | 8/8 | 100.0% | T1218.010 | 15362 | $0.0068 | 260.79s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (81.2%) | 4 | 2 | 1 | 4/5 | 88.9% | miss (T1218) | 26874 | $0.0118 | 233.73s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.4%) | 9 | 2 | 2 | 6/6 | 100.0% | T1218.005,T1218.011 | 6081 | $0.0027 | 25.55s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (99.0%) | 133 | 7 | 0 | 8/8 | 100.0% | T1059.001,T1027 | 3753 | $0.0017 | 10.67s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (80.3%) | 211 | 1 | 0 | 2/5 | 9.1% | T1071.004 | 65959 | $0.0290 | 264.54s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (82.1%) | 5 | 1 | 0 | 2/2 | 100.0% | T1071.004 | 20121 | $0.0089 | 57.56s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (54.1%) | 5 | 1 | 0 | 4/4 | 100.0% | T1573 | 21964 | $0.0097 | 69.50s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 1 | 1 | 26 | 4/4 | 100.0% | miss (T1505.003) | 39066 | $0.0172 | 95.93s |

