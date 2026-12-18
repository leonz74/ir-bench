# IR-Bench Ablation Report

- **Generated**: `2026-12-18T17:34:47Z`
- **Scenarios**: 14 (pinned external public datasets with SHA-256 verification)
- **Binary**: `ir-workbench` (`investigate` black-box subprocess)
- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).

## 1. Mode Summary Comparison

| Mode | Recall (Verdict) | Signal Recall | Precision | FPR | F1 | MITRE Recall | Citation Validity | Mean Wall | Mean Tokens | Total Tokens | Errors |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `no-llm` | 72.7% (8/11) | 72.7% | 88.9% | 33.3% (1/3) | 0.800 | 45.5% | 60.8% | 0.73s | 0 | 0 | 0 |
| `delta` | 90.9% (10/11) | 90.9% | 90.9% | 33.3% (1/3) | 0.909 | 90.9% | 70.0% | 86.36s | 87880 | 1230318 | 0 |

## 2. LLM Ablation Delta vs `no-llm`

| Mode | Verdict Recall Δ | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Citation Validity Δ | Mean Latency Δ | Total Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `delta` | +18.2 pp | +18.2 pp | +0.0 pp | +45.5 pp | +9.2 pp | +85.63s | 1230318 |

## 3. Category Breakdown

### Mode: `no-llm`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.17s | 0 |
| `benign` | 3 | 0 | 1 | 2 | 0 | 1 | 0.0% | 0.0% | 33.3% | 0.23s | 0 |
| `credential_lateral` | 2 | 1 | 0 | 0 | 1 | 1 | 50.0% | 50.0% | 0.0% | 0.14s | 0 |
| `lolbins_obfuscation` | 4 | 3 | 0 | 0 | 1 | 1 | 75.0% | 75.0% | 0.0% | 0.54s | 0 |
| `web_network_c2` | 2 | 1 | 0 | 0 | 1 | 1 | 50.0% | 50.0% | 0.0% | 3.30s | 0 |

### Mode: `delta`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `anti_forensics_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 96.64s | 80573 |
| `benign` | 3 | 0 | 1 | 2 | 0 | 1 | 0.0% | 0.0% | 33.3% | 38.25s | 62581 |
| `credential_lateral` | 2 | 1 | 0 | 0 | 1 | 1 | 50.0% | 50.0% | 0.0% | 69.56s | 55492 |
| `lolbins_obfuscation` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 96.58s | 73720 |
| `web_network_c2` | 2 | 2 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 139.50s | 197496 |

## 4. Per-Scenario Matrix

| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Wall |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (49.7%) | 3 | 1 | 1 | 2/2 | 100.0% | T1070.001 | 0 | 0.07s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (23.5%) | 6 | 1 | 3 | 3/3 | 50.0% | T1003.001 | 0 | 0.17s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (59.8%) | 18 | 2 | 2 | 6/6 | 100.0% | T1547.001 | 0 | 0.26s |
| `benign-01-http-browsing` | `benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (28.3%) | 28 | 0 | 0 | 2/2 | 100.0% | n/a | 0 | 0.51s |
| `benign-02-tls-chrome-google` | `benign` | `no-llm` | BENIGN | `SUSPICIOUS_ACTIVITY` (28.3%) | 5 | 1 | 0 | 4/4 | 100.0% | n/a | 0 | 0.11s |
| `benign-03-ssh-normal-kex` | `benign` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | 0.07s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (51.5%) | 9 | 3 | 5 | 4/4 | 55.6% | T1003 | 0 | 0.17s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (15.0%) | 3 | 0 | 0 | 0/1 | 0.0% | miss (T1021.003,T1218.005) | 0 | 0.10s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (23.5%) | 3 | 1 | 0 | 3/3 | 100.0% | miss (T1218.010) | 0 | 0.09s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (23.5%) | 4 | 1 | 1 | 3/3 | 100.0% | miss (T1218) | 0 | 0.10s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (58.5%) | 9 | 2 | 2 | 6/6 | 45.5% | T1218.005,T1218.011 | 0 | 0.27s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 133 | 0 | 0 | 0/1 | 0.0% | miss (T1059.001,T1027) | 0 | 1.69s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `no-llm` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 211 | 0 | 0 | 0/1 | 0.0% | miss (T1071.004) | 0 | 0.92s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (36.1%) | 1 | 1 | 26 | 4/4 | 100.0% | miss (T1505.003) | 0 | 5.68s |
| `evasion-01-security-log-cleared` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (60.3%) | 3 | 3 | 1 | 6/6 | 100.0% | T1070.001 | 97883 | 55.55s |
| `evasion-02-byovd-zam64-memdump` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (49.8%) | 6 | 2 | 3 | 5/6 | 29.4% | T1003.001 | 45238 | 104.38s |
| `evasion-03-timestomp-sideload-persist` | `anti_forensics_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (60.0%) | 18 | 6 | 2 | 13/16 | 70.5% | T1070.006,T1574.002,T1547.001 | 98597 | 129.99s |
| `benign-01-http-browsing` | `benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (28.3%) | 28 | 0 | 0 | 2/2 | 100.0% | n/a | 110543 | 50.87s |
| `benign-02-tls-chrome-google` | `benign` | `delta` | BENIGN | `SUSPICIOUS_ACTIVITY` (28.3%) | 5 | 1 | 0 | 4/4 | 100.0% | n/a | 55418 | 38.56s |
| `benign-03-ssh-normal-kex` | `benign` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (14.6%) | 4 | 0 | 0 | 0/1 | 0.0% | n/a | 21782 | 25.31s |
| `cred-01-meterpreter-hashdump` | `credential_lateral` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (51.5%) | 9 | 3 | 5 | 4/4 | 55.6% | T1003 | 5799 | 17.50s |
| `lateral-01-dcom-mshta-lethalhta` | `credential_lateral` | `delta` | INTRUSION | `INCONCLUSIVE_EVIDENCE_GAP` (6.9%) | 3 | 0 | 0 | 0/4 | 66.7% | T1021.003,T1218.005 | 105186 | 121.62s |
| `lolbin-01-renamed-regsvr32` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (45.7%) | 3 | 2 | 0 | 4/4 | 100.0% | T1218.010 | 65313 | 46.46s |
| `lolbin-02-wuauclt-imageload` | `lolbins_obfuscation` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (49.8%) | 4 | 2 | 1 | 4/7 | 93.3% | miss (T1218) | 98061 | 158.00s |
| `lolbin-03-rundll32-mshta-schtask` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (58.5%) | 9 | 2 | 2 | 6/6 | 45.5% | T1218.005,T1218.011 | 13387 | 39.73s |
| `obfus-04-powershell-invoke-obfuscation` | `lolbins_obfuscation` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (58.2%) | 133 | 4 | 0 | 7/7 | 32.4% | T1059.001,T1027 | 118120 | 142.13s |
| `c2-01-dns-txt-tunneling` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (55.6%) | 211 | 2 | 0 | 6/7 | 86.7% | T1071.004 | 194024 | 136.66s |
| `web-01-tomcat-isp-webshell` | `web_network_c2` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (53.2%) | 1 | 5 | 26 | 16/23 | 100.0% | T1505.003 | 200967 | 142.34s |

