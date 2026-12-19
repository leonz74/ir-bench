# IR-Bench Ablation Report

- **Generated**: `2026-12-19T06:12:42Z`
- **Scenarios**: 14 (pinned external public datasets with SHA-256 verification)
- **Binary**: `ir-workbench` (`investigate` black-box subprocess)
- **Cost Basis**: Blended USD per 1M total tokens (assumes ~80% input / 20% output when separate counts are unavailable); override via --cost-per-1m-tokens.
- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).

## 1. SOCBench 4-Pillar Summary

| Mode | Recall | Signal | Precision | FPR | F1 | MITRE | Mean Cite | Wtd Cite | Claim Rate | Mean Wall | P50 Wall | P95 Wall | Mean Tokens | Total Tokens | Est. Cost (Mean/Total) | Errors |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `no-llm` | 81.8% (9/11) | 81.8% | 100.0% | 0.0% (0/3) | 0.900 | 54.5% | 64.0% | 73.7% | 89.7% | 0.71s | 0.17s | 3.07s | 0 | 0 | $0.0000 / $0.0000 | 0 |
| `delta` | 100.0% (11/11) | 100.0% | 100.0% | 0.0% (0/3) | 1.000 | 100.0% | 65.0% | 61.3% | 80.9% | 77.33s | 73.05s | 161.58s | 78598 | 1100378 | $0.0346 / $0.4842 | 0 |

## 2. LLM Ablation Delta vs `no-llm`

| Mode | Verdict Recall Δ | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Citation Validity Δ | Mean / P50 / P95 Latency Δ | Total Tokens | Est. Cost |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `delta` | +18.2 pp | +18.2 pp | +0.0 pp | +45.5 pp | +1.0 pp | +76.62s / +72.88s / +158.51s | 1100378 | $0.4842 |

## 3. Citation Failure Diagnostics (`VerifyMethod` / `VerifyDetail`)

### Mode: `no-llm` (15 unverified citation(s))

| VerifyMethod | Count | Share |
| :--- | ---: | ---: |
| `RESULT_QUOTE_MISMATCH` | 15 | 100.0% |

| VerifyMethod | VerifyDetail | Count | Scenarios |
| :--- | :--- | ---: | :--- |
| `RESULT_QUOTE_MISMATCH` | result_quote not found verbatim in verified evidence snippet | 15 | `evasion-02-byovd-zam64-memdump`, `lolbin-03-rundll32-mshta-schtask` |

### Mode: `delta` (99 unverified citation(s))

| VerifyMethod | Count | Share |
| :--- | ---: | ---: |
| `RESULT_QUOTE_MISMATCH` | 98 | 99.0% |
| `RAW_BYTES_MISMATCH` | 1 | 1.0% |

| VerifyMethod | VerifyDetail | Count | Scenarios |
| :--- | :--- | ---: | :--- |
| `RESULT_QUOTE_MISMATCH` | result_quote not found verbatim in verified evidence snippet | 98 | `c2-01-dns-txt-tunneling`, `evasion-01-security-log-cleared`, `evasion-02-byovd-zam64-memdump`, `evasion-03-timestomp-sideload-persist`, `lateral-01-dcom-mshta-lethalhta`, `lolbin-01-renamed-regsvr32`, `lolbin-03-rundll32-mshta-schtask`, `obfus-04-powershell-invoke-obfuscation` |
| `RAW_BYTES_MISMATCH` | line range exceeds non-truncated file_contents line count | 1 | `c2-01-dns-txt-tunneling` |

## 4. Category Breakdown

### Mode: `no-llm`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.16s | 0 |
| `benign` | 3 | 0 | 0 | 3 | 0 | 2 | 0.0% | 0.0% | 0.0% | 0.21s | 0 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.13s | 0 |
| `lolbins_obfuscation` | 4 | 3 | 0 | 0 | 1 | 1 | 75.0% | 75.0% | 0.0% | 0.53s | 0 |
| `web_network_c2` | 2 | 1 | 0 | 0 | 1 | 1 | 50.0% | 50.0% | 0.0% | 3.26s | 0 |

### Mode: `delta`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 105.87s | 77183 |
| `benign` | 3 | 0 | 0 | 3 | 0 | 2 | 0.0% | 0.0% | 0.0% | 20.87s | 52910 |
| `credential_lateral` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 77.37s | 71920 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 73.78s | 47512 |
| `web_network_c2` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 126.29s | 188105 |

## 5. Per-Scenario Matrix

| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Est. USD | Wall |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: | ---: |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (49.7%) | 3 | 1 | 1 | 2/2 | 100.0% | T1070.001 | 0 | $0.0000 | 0.07s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (23.5%) | 6 | 1 | 3 | 3/3 | 50.0% | T1003.001 | 0 | $0.0000 | 0.17s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (59.8%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 | 0 | $0.0000 | 0.23s |
| `benign-01-http-browsing` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (28.3%) | 28 | 0 | 0 | 2/2 | 100.0% | n/a | 0 | $0.0000 | 0.49s |
| `benign-02-tls-chrome-google` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.09s |
| `benign-03-ssh-normal-kex` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.06s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (51.5%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 | 0 | $0.0000 | 0.16s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (29.0%) | 3 | 1 | 1 | 2/2 | 100.0% | T1021.003 | 0 | $0.0000 | 0.09s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (23.5%) | 3 | 1 | 0 | 3/3 | 100.0% | miss (T1218.010) | 0 | $0.0000 | 0.08s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (23.5%) | 4 | 1 | 1 | 3/3 | 100.0% | miss (T1218) | 0 | $0.0000 | 0.09s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (58.5%) | 9 | 2 | 2 | 6/6 | 45.5% | T1218.005,T1218.011 | 0 | $0.0000 | 0.24s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 133 | 0 | 0 | 0/1 | 0.0% | miss (T1059.001,T1027) | 0 | $0.0000 | 1.70s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 211 | 0 | 0 | 0/1 | 0.0% | miss (T1071.004) | 0 | $0.0000 | 0.90s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (36.1%) | 1 | 1 | 26 | 4/4 | 100.0% | miss (T1505.003) | 0 | $0.0000 | 5.61s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (48.2%) | 3 | 1 | 1 | 2/4 | 50.0% | T1070.001 | 81918 | $0.0360 | 80.53s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (51.5%) | 6 | 3 | 3 | 8/8 | 87.0% | T1003.001 | 40996 | $0.0180 | 53.23s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (59.1%) | 18 | 3 | 2 | 7/13 | 56.2% | T1070.006,T1574.002,T1547.001 | 108635 | $0.0478 | 183.86s |
| `benign-01-http-browsing` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (28.3%) | 28 | 0 | 0 | 2/2 | 100.0% | n/a | 111193 | $0.0489 | 42.47s |
| `benign-02-tls-chrome-google` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 5 | 0 | 0 | 0/1 | 0.0% | n/a | 24722 | $0.0109 | 9.76s |
| `benign-03-ssh-normal-kex` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 22815 | $0.0100 | 10.37s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (51.5%) | 9 | 3 | 5 | 4/4 | 100.0% | T1003 | 2142 | $0.0009 | 5.15s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (56.6%) | 3 | 3 | 1 | 6/8 | 76.9% | T1021.003 | 141697 | $0.0623 | 149.58s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (49.6%) | 3 | 2 | 0 | 4/5 | 87.5% | T1218.010 | 41614 | $0.0183 | 90.30s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (51.5%) | 4 | 3 | 1 | 6/6 | 100.0% | T1218 | 36243 | $0.0159 | 65.56s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (58.5%) | 9 | 2 | 2 | 6/6 | 45.5% | T1218.005,T1218.011 | 6107 | $0.0027 | 19.30s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (57.4%) | 133 | 2 | 0 | 3/4 | 76.7% | T1059.001,T1027 | 106086 | $0.0467 | 119.97s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (52.7%) | 211 | 1 | 0 | 5/6 | 29.6% | T1071.004 | 188654 | $0.0830 | 109.49s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (53.9%) | 1 | 6 | 26 | 19/21 | 100.0% | T1505.003 | 187556 | $0.0825 | 143.09s |

