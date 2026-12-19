# IR-Bench Ablation Report

- **Generated**: `2026-12-19T17:53:46Z`
- **Scenarios**: 30 (pinned external public datasets with SHA-256 verification)
- **Binary**: `ir-workbench` (`investigate` black-box subprocess)
- **Cost Basis**: Blended USD per 1M total tokens (assumes ~80% input / 20% output when separate counts are unavailable); override via --cost-per-1m-tokens.
- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).

## 1. SOCBench 4-Pillar Summary

| Mode | Recall | Signal | Precision | FPR | F1 | MITRE | Mean Cite | Wtd Cite | Claim Rate | Mean Wall | P50 Wall | P95 Wall | Mean Tokens | Total Tokens | Est. Cost (Mean/Total) | Errors |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `no-llm` | 70.0% (14/20) | 70.0% | 82.3% | 30.0% (3/10) | 0.757 | 50.0% | 58.5% | 75.2% | 77.9% | 1.15s | 0.21s | 4.11s | 0 | 0 | $0.0000 / $0.0000 | 0 |
| `delta` | 80.0% (16/20) | 80.0% | 84.2% | 30.0% (3/10) | 0.821 | 80.0% | 57.1% | 57.1% | 73.4% | 224.16s | 249.66s | 415.10s | 84198 | 2525954 | $0.0370 / $1.1114 | 2 |

## 2. LLM Ablation Delta vs `no-llm`

| Mode | Verdict Recall Δ | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Citation Validity Δ | Mean / P50 / P95 Latency Δ | Total Tokens | Est. Cost |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `delta` | +10.0 pp | +10.0 pp | +0.0 pp | +30.0 pp | -1.4 pp | +223.01s / +249.45s / +410.99s | 2525954 | $1.1114 |

## 3. Citation Failure Diagnostics (`VerifyMethod` / `VerifyDetail`)

### Mode: `no-llm` (53 unverified citation(s))

| VerifyMethod | Count | Share |
| :--- | ---: | ---: |
| `RAW_BYTES_MISMATCH` | 34 | 64.2% |
| `RESULT_QUOTE_MISMATCH` | 19 | 35.8% |

| VerifyMethod | VerifyDetail | Count | Scenarios |
| :--- | :--- | ---: | :--- |
| `RAW_BYTES_MISMATCH` | line range content mismatch in file_contents | 30 | `cloud-01-cloudtrail-stop-logging`, `linux-01-php2shell-auditd`, `linux-02-ssh-bruteforce-auditd` |
| `RESULT_QUOTE_MISMATCH` | result_quote not found verbatim in verified evidence snippet | 19 | `ai-02-mcp-config-hijack-lab`, `evasion-02-byovd-zam64-memdump`, `lolbin-03-rundll32-mshta-schtask` |
| `RAW_BYTES_MISMATCH` | line range exceeds non-truncated file_contents line count | 4 | `cloud-02-k8s-audit-secret-exfil` |

### Mode: `delta` (255 unverified citation(s))

| VerifyMethod | Count | Share |
| :--- | ---: | ---: |
| `RESULT_QUOTE_MISMATCH` | 145 | 56.9% |
| `RAW_BYTES_MISMATCH` | 110 | 43.1% |

| VerifyMethod | VerifyDetail | Count | Scenarios |
| :--- | :--- | ---: | :--- |
| `RESULT_QUOTE_MISMATCH` | result_quote not found verbatim in verified evidence snippet | 145 | `ai-01-nginx-prompt-injection`, `ai-02-mcp-config-hijack-lab`, `c2-01-dns-txt-tunneling`, `c2-02-dns-tunnel-iodine`, `c2-03-tls-malicious-c2`, `cloud-01-cloudtrail-stop-logging`, `evasion-01-security-log-cleared`, `evasion-02-byovd-zam64-memdump`, `evasion-03-timestomp-sideload-persist`, `lateral-01-dcom-mshta-lethalhta`, `linux-01-php2shell-auditd`, `lolbin-01-renamed-regsvr32`, `lolbin-02-wuauclt-imageload`, `lolbin-03-rundll32-mshta-schtask` |
| `RAW_BYTES_MISMATCH` | line range content mismatch in file_contents | 77 | `cloud-01-cloudtrail-stop-logging`, `cloud-03-k8s-privileged-pod`, `linux-01-php2shell-auditd` |
| `RAW_BYTES_MISMATCH` | line range exceeds non-truncated file_contents line count | 33 | `c2-01-dns-txt-tunneling`, `c2-02-dns-tunnel-iodine`, `c2-03-tls-malicious-c2`, `cloud-02-k8s-audit-secret-exfil` |

## 4. Category Breakdown

### Mode: `no-llm`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 1 | 0 | 0 | 1 | 1 | 50.0% | 50.0% | 0.0% | 0.22s | 0 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.16s | 0 |
| `benign` | 10 | 0 | 3 | 7 | 0 | 6 | 0.0% | 0.0% | 30.0% | 2.06s | 0 |
| `cloud_k8s_audit` | 3 | 2 | 0 | 0 | 1 | 1 | 66.7% | 66.7% | 0.0% | 0.19s | 0 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.13s | 0 |
| `linux_host_auditd` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.52s | 0 |
| `lolbins_obfuscation` | 4 | 3 | 0 | 0 | 1 | 1 | 75.0% | 75.0% | 0.0% | 0.56s | 0 |
| `web_network_c2` | 4 | 1 | 0 | 0 | 3 | 3 | 25.0% | 25.0% | 0.0% | 2.22s | 0 |

### Mode: `delta`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `ai_agent_mcp` | 2 | 1 | 0 | 0 | 1 | 1 | 50.0% | 50.0% | 0.0% | 326.79s | 141168 |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 266.88s | 99964 |
| `benign` | 10 | 0 | 3 | 7 | 0 | 6 | 0.0% | 0.0% | 30.0% | 87.40s | 39772 |
| `cloud_k8s_audit` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 275.58s | 129622 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 232.75s | 77590 |
| `linux_host_auditd` | 2 | 1 | 0 | 0 | 1 | 0 | 50.0% | 50.0% | 0.0% | 373.82s | 56751 |
| `lolbins_obfuscation` | 4 | 3 | 0 | 0 | 1 | 0 | 75.0% | 75.0% | 0.0% | 246.74s | 37835 |
| `web_network_c2` | 4 | 3 | 0 | 0 | 1 | 1 | 75.0% | 75.0% | 0.0% | 342.44s | 184280 |

## 5. Per-Scenario Matrix

| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Est. USD | Wall |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: | ---: |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (13.4%) | 1 | 0 | 0 | 0/1 | 0.0% | miss (T1059,T1190) | 0 | $0.0000 | 0.09s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (67.5%) | 17 | 8 | 7 | 19/19 | 86.7% | T1546,T1059.004 | 0 | $0.0000 | 0.35s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (49.7%) | 3 | 1 | 1 | 2/2 | 100.0% | T1070.001 | 0 | $0.0000 | 0.07s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (23.5%) | 6 | 1 | 3 | 3/3 | 50.0% | T1003.001 | 0 | $0.0000 | 0.18s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (59.8%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 | 0 | $0.0000 | 0.24s |
| `benign-01-http-browsing` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (28.3%) | 28 | 0 | 0 | 2/2 | 100.0% | n/a | 0 | $0.0000 | 0.51s |
| `benign-02-tls-chrome-google` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.09s |
| `benign-03-ssh-normal-kex` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.07s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `no-llm` | BENIGN | `SUSPICIOUS_ACTIVITY` (72.4%) | 27 | 4 | 0 | 13/13 | 100.0% | n/a | 0 | $0.0000 | 0.57s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `no-llm` | BENIGN | `SUSPICIOUS_ACTIVITY` (68.9%) | 24 | 5 | 0 | 16/16 | 100.0% | n/a | 0 | $0.0000 | 0.49s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (21.0%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 0 | $0.0000 | 0.13s |
| `benign-07-k8s-audit-normal` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (21.0%) | 3 | 0 | 0 | 1/2 | 100.0% | n/a | 0 | $0.0000 | 0.10s |
| `benign-08-enterprise-dns-normal` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 17.76s |
| `benign-09-enterprise-http-100continue` | `benign` | `no-llm` | BENIGN | `SUSPICIOUS_ACTIVITY` (28.3%) | 4 | 1 | 0 | 4/4 | 100.0% | n/a | 0 | $0.0000 | 0.12s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.3%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.71s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (78.9%) | 8 | 5 | 3 | 2/12 | 10.0% | T1562.008 | 0 | $0.0000 | 0.26s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (70.2%) | 4 | 2 | 1 | 4/7 | 50.0% | T1609 | 0 | $0.0000 | 0.15s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (22.2%) | 4 | 0 | 0 | 1/2 | 100.0% | miss (T1611,T1204) | 0 | $0.0000 | 0.15s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (51.5%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 | 0 | $0.0000 | 0.17s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (29.0%) | 3 | 1 | 1 | 2/2 | 100.0% | T1021.003 | 0 | $0.0000 | 0.09s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (57.5%) | 20 | 2 | 0 | 3/6 | 42.9% | T1059.004 | 0 | $0.0000 | 0.31s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (71.6%) | 43 | 5 | 3 | 9/12 | 69.2% | miss (T1110.001,T1078) | 0 | $0.0000 | 0.72s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (23.5%) | 3 | 1 | 0 | 3/3 | 100.0% | miss (T1218.010) | 0 | $0.0000 | 0.09s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (23.5%) | 4 | 1 | 1 | 3/3 | 100.0% | miss (T1218) | 0 | $0.0000 | 0.10s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (58.5%) | 9 | 2 | 2 | 6/6 | 45.5% | T1218.005,T1218.011 | 0 | $0.0000 | 0.25s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 133 | 0 | 0 | 0/1 | 0.0% | miss (T1059.001,T1027) | 0 | $0.0000 | 1.79s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 211 | 0 | 0 | 0/1 | 0.0% | miss (T1071.004) | 0 | $0.0000 | 0.94s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 5 | 0 | 0 | 0/1 | 0.0% | miss (T1071.004,T1048) | 0 | $0.0000 | 1.97s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 5 | 0 | 0 | 0/1 | 0.0% | miss (T1071.001,T1573) | 0 | $0.0000 | 0.09s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (36.1%) | 1 | 1 | 26 | 4/4 | 100.0% | miss (T1505.003) | 0 | $0.0000 | 5.86s |
| `ai-01-nginx-prompt-injection` | `ai_agent_mcp` | `delta` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (5.0%) | 1 | 0 | 0 | 0/19 | 94.4% | miss (T1059,T1190) | 135451 | $0.0596 | 332.13s |
| `ai-02-mcp-config-hijack-lab` | `ai_agent_mcp` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (49.9%) | 17 | 18 | 7 | 34/35 | 71.0% | T1546,T1059.004 | 146886 | $0.0646 | 321.45s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (57.2%) | 3 | 2 | 1 | 3/4 | 75.0% | T1070.001 | 90382 | $0.0398 | 205.02s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (48.6%) | 6 | 1 | 3 | 3/5 | 38.5% | T1003.001 | 75793 | $0.0333 | 248.63s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (58.0%) | 18 | 2 | 2 | 6/10 | 33.3% | T1070.006,T1574.002,T1547.001 | 133717 | $0.0588 | 347.00s |
| `benign-01-http-browsing` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (28.3%) | 28 | 0 | 0 | 2/2 | 100.0% | n/a | 101338 | $0.0446 | 103.59s |
| `benign-02-tls-chrome-google` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 30402 | $0.0134 | 46.11s |
| `benign-03-ssh-normal-kex` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 33633 | $0.0148 | 67.91s |
| `benign-04-linux-auth-auditd-normal` | `benign` | `delta` | BENIGN | `SUSPICIOUS_ACTIVITY` (72.4%) | 27 | 4 | 0 | 13/13 | 100.0% | n/a | 5639 | $0.0025 | 250.69s |
| `benign-05-linux-noisy-api-syslog` | `benign` | `delta` | BENIGN | `SUSPICIOUS_ACTIVITY` (68.9%) | 24 | 5 | 0 | 16/16 | 100.0% | n/a | 17053 | $0.0075 | 84.44s |
| `benign-06-aws-cloudtrail-normal` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (21.0%) | 6 | 0 | 0 | 2/3 | 100.0% | n/a | 31809 | $0.0140 | 59.97s |
| `benign-07-k8s-audit-normal` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (21.0%) | 3 | 0 | 0 | 1/2 | 100.0% | n/a | 21940 | $0.0097 | 28.11s |
| `benign-08-enterprise-dns-normal` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 14273 | 0 | 0 | 0/1 | 0.0% | n/a | 42461 | $0.0187 | 50.17s |
| `benign-09-enterprise-http-100continue` | `benign` | `delta` | BENIGN | `SUSPICIOUS_ACTIVITY` (28.3%) | 4 | 1 | 0 | 4/4 | 100.0% | n/a | 107548 | $0.0473 | 151.44s |
| `benign-10-mcp-clean-dev-workspace` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (5.0%) | 7 | 0 | 0 | 0/1 | 0.0% | n/a | 5892 | $0.0026 | 31.57s |
| `cloud-01-cloudtrail-stop-logging` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (78.9%) | 8 | 11 | 3 | 6/19 | 20.4% | T1562.008 | 77482 | $0.0341 | 301.29s |
| `cloud-02-k8s-audit-secret-exfil` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (75.7%) | 4 | 5 | 1 | 8/11 | 44.4% | T1609 | 129053 | $0.0568 | 201.66s |
| `cloud-03-k8s-privileged-pod` | `cloud_k8s_audit` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (75.8%) | 4 | 7 | 0 | 14/14 | 68.3% | T1611 | 182331 | $0.0802 | 323.78s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (51.5%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 | 19197 | $0.0084 | 56.38s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (51.3%) | 3 | 2 | 1 | 5/8 | 75.0% | T1021.003 | 135984 | $0.0598 | 409.11s |
| `linux-01-php2shell-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (64.5%) | 20 | 9 | 0 | 15/19 | 38.0% | T1505.003,T1059.004 | 113502 | $0.0499 | 327.64s |
| `linux-02-ssh-bruteforce-auditd` | `linux_host_auditd` | `delta` | INTRUSION | `ERROR` (0.0%) | 0 | 0 | 0 | 0/0 | 0.0% | miss (T1110.001,T1078) | 0 | $0.0000 | 420.00s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (51.4%) | 3 | 3 | 0 | 3/5 | 42.9% | T1218.010 | 67671 | $0.0298 | 202.90s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (21.5%) | 4 | 1 | 1 | 3/5 | 60.0% | miss (T1218) | 78264 | $0.0344 | 337.42s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (58.5%) | 9 | 2 | 2 | 6/6 | 45.5% | T1218.005,T1218.011 | 5406 | $0.0024 | 26.65s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `delta` | INTRUSION | `ERROR` (0.0%) | 0 | 0 | 0 | 0/0 | 0.0% | miss (T1059.001,T1027) | 0 | $0.0000 | 420.00s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (56.5%) | 211 | 2 | 0 | 6/7 | 39.1% | T1071.004 | 231878 | $0.1020 | 330.39s |
| `c2-02-dns-tunnel-iodine` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (46.1%) | 5 | 2 | 0 | 7/8 | 38.5% | T1071.004 | 193602 | $0.0852 | 273.85s |
| `c2-03-tls-malicious-c2` | `web_network_c2` | `delta` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (5.0%) | 5 | 0 | 0 | 0/4 | 14.3% | T1071.001 | 176492 | $0.0777 | 365.18s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (54.7%) | 1 | 9 | 26 | 21/21 | 100.0% | T1505.003 | 135148 | $0.0595 | 400.34s |

