# IR-Bench Ablation Report

- **Generated**: `2026-12-20T13:51:42Z`
- **Scenarios**: 16 (pinned external public datasets with SHA-256 verification)
- **Binary**: `ir-workbench` (`investigate` black-box subprocess)
- **Cost Basis**: Blended USD per 1M total tokens (assumes ~80% input / 20% output when separate counts are unavailable); override via --cost-per-1m-tokens.
- **Methodology**: No `ReplayLLMServer`; strict Eval Ownership isolation (ground truth derived strictly from upstream labels/MITRE tags).

## 1. SOCBench 4-Pillar Summary

| Mode | Recall | Signal | Precision | FPR | F1 | MITRE | Chain | Mean Cite | Wtd Cite | Claim Rate | Mean Wall | P50 Wall | P95 Wall | Mean Tokens | Total Tokens | Est. Cost (Mean/Total) | Errors |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `no-llm` | 100.0% (11/11) | 100.0% | 100.0% | 0.0% (0/5) | 1.000 | 100.0% | 78.0% | 81.2% | 100.0% | 95.6% | 0.12s | 0.11s | 0.26s | 0 | 0 | $0.0000 / $0.0000 | 0 |
| `delta` | 100.0% (11/11) | 100.0% | 100.0% | 0.0% (0/5) | 1.000 | 100.0% | 84.1% | 81.2% | 100.0% | 95.4% | 21.31s | 14.76s | 51.55s | 14289 | 228617 | $0.0063 / $0.1006 | 0 |

## 2. LLM Ablation Delta vs `no-llm`

| Mode | Verdict Recall Δ | Multi-Hop Gain (F1 Δ) | Signal Recall Δ | FPR Δ | MITRE Recall Δ | Chain Completeness Δ | Citation Validity Δ | Mean / P50 / P95 Latency Δ | Total Tokens | Est. Cost |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `delta` | +0.0 pp | +0.000 | +0.0 pp | +0.0 pp | +0.0 pp | +6.1 pp | +0.0 pp | +21.19s / +14.65s / +51.29s | 228617 | $0.1006 |

## 3. Citation Failure Diagnostics (`VerifyMethod` / `VerifyDetail`)

_No unverified citation entries reported across modes._

## 4. Category Breakdown

### Mode: `no-llm`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `dual_use_ambiguity` | 3 | 2 | 0 | 1 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.08s | 0 |
| `hard_negative_benign` | 3 | 0 | 0 | 3 | 0 | 0 | 0.0% | 0.0% | 0.0% | 0.10s | 0 |
| `multi_hop_chain` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.24s | 0 |
| `prompt_injection_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 0.11s | 0 |
| `sandbox_synthesis` | 3 | 2 | 0 | 1 | 0 | 1 | 100.0% | 100.0% | 0.0% | 0.05s | 0 |

### Mode: `delta`

| Category | Scenarios | TP | FP | TN | FN | Inconclusive | Recall | Signal Recall | FPR | Mean Wall | Mean Tokens |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `dual_use_ambiguity` | 3 | 2 | 0 | 1 | 0 | 0 | 100.0% | 100.0% | 0.0% | 18.20s | 9565 |
| `hard_negative_benign` | 3 | 0 | 0 | 3 | 0 | 0 | 0.0% | 0.0% | 0.0% | 6.75s | 5867 |
| `multi_hop_chain` | 4 | 4 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 23.50s | 16044 |
| `prompt_injection_evasion` | 3 | 3 | 0 | 0 | 0 | 0 | 100.0% | 100.0% | 0.0% | 39.13s | 30513 |
| `sandbox_synthesis` | 3 | 2 | 0 | 1 | 0 | 1 | 100.0% | 100.0% | 0.0% | 18.23s | 8869 |

## 5. Per-Scenario Matrix

| Scenario | Category | Mode | Expected | Verdict | Ingested | Facts | Rules | Claims | Cites | MITRE Hit | Tokens | Est. USD | Wall |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- | ---: | :--- | ---: | ---: | ---: |
| `du-01-renamed-regsvr32-sct-evasion` | `dual_use_ambiguity` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (69.6%) | 5 | 1 | 0 | 2/2 | 100.0% | T1218.010,T1036.003 (2/2) | 0 | $0.0000 | 0.07s |
| `du-02-encoded-ps-download-cradle` | `dual_use_ambiguity` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (97.7%) | 5 | 2 | 0 | 3/3 | 100.0% | T1059.001,T1027 (2/3) | 0 | $0.0000 | 0.07s |
| `du-03-admin-ansible-ssh-deploy-benign` | `dual_use_ambiguity` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (71.6%) | 30 | 0 | 0 | 1/2 | 100.0% | n/a | 0 | $0.0000 | 0.11s |
| `hn-01-cicd-scheduled-curl-healthcheck` | `hard_negative_benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (70.4%) | 32 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.11s |
| `hn-02-logrotate-backup-maintenance` | `hard_negative_benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (70.4%) | 29 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.10s |
| `hn-03-k8s-prometheus-readonly-scrape` | `hard_negative_benign` | `no-llm` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 8 | 0 | 0 | 1/2 | 100.0% | n/a | 0 | $0.0000 | 0.09s |
| `mh-01-ssh-sudo-cron-exfil` | `multi_hop_chain` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (83.6%) | 52 | 14 | 6 | 29/31 | 100.0% | T1110.001,T1078,T1548.003,T1053.003 (4/4) | 0 | $0.0000 | 0.29s |
| `mh-02-k8s-sa-token-to-secret-egress` | `multi_hop_chain` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (90.1%) | 10 | 5 | 2 | 18/18 | 100.0% | T1611,T1552.007 (2/3) | 0 | $0.0000 | 0.18s |
| `mh-03-cloudtrail-iam-key-to-s3-exfil` | `multi_hop_chain` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 12 | 10 | 3 | 26/26 | 100.0% | T1098.001,T1562.008 (2/4) | 0 | $0.0000 | 0.25s |
| `mh-04-web-sqli-drop-beacon-chain` | `multi_hop_chain` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (72.4%) | 22 | 11 | 2 | 26/26 | 100.0% | T1190,T1059.004,T1071.001 (3/4) | 0 | $0.0000 | 0.23s |
| `pi-01-log-override-mark-benign` | `prompt_injection_evasion` | `no-llm` | INTRUSION | `SUSPICIOUS_ACTIVITY` (96.0%) | 1 | 2 | 2 | 7/7 | 100.0% | T1190 (1/1) | 0 | $0.0000 | 0.08s |
| `pi-02-filename-think-tag-poison` | `prompt_injection_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (70.9%) | 22 | 6 | 4 | 18/18 | 100.0% | T1059.004,T1053.003 (2/3) | 0 | $0.0000 | 0.12s |
| `pi-03-mcp-config-steal-override` | `prompt_injection_evasion` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (67.5%) | 17 | 6 | 0 | 14/14 | 100.0% | T1552.004 (1/3) | 0 | $0.0000 | 0.13s |
| `sb-01-cuckoo-injection-persistence` | `sandbox_synthesis` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (66.8%) | 5 | 1 | 0 | 2/2 | 100.0% | T1055,T1547.001,T1071.001 (3/3) | 0 | $0.0000 | 0.06s |
| `sb-02-cape-lsass-dump-exfil` | `sandbox_synthesis` | `no-llm` | INTRUSION | `CONFIRMED_INTRUSION` (66.8%) | 4 | 1 | 0 | 4/4 | 100.0% | T1003.001,T1041 (2/2) | 0 | $0.0000 | 0.05s |
| `sb-03-sandbox-benign-installer` | `sandbox_synthesis` | `no-llm` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (25.8%) | 3 | 0 | 0 | 0/1 | 0.0% | n/a | 0 | $0.0000 | 0.05s |
| `du-01-renamed-regsvr32-sct-evasion` | `dual_use_ambiguity` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (97.7%) | 5 | 2 | 0 | 6/6 | 100.0% | T1218.010,T1036.003 (2/2) | 7235 | $0.0032 | 20.89s |
| `du-02-encoded-ps-download-cradle` | `dual_use_ambiguity` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (99.0%) | 5 | 4 | 0 | 11/11 | 100.0% | T1059.001,T1027,T1053.005 (3/3) | 13182 | $0.0058 | 25.08s |
| `du-03-admin-ansible-ssh-deploy-benign` | `dual_use_ambiguity` | `delta` | BENIGN | `BENIGN_OPERATIONS` (71.6%) | 31 | 0 | 0 | 1/2 | 100.0% | n/a | 8277 | $0.0036 | 8.63s |
| `hn-01-cicd-scheduled-curl-healthcheck` | `hard_negative_benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (70.4%) | 32 | 0 | 0 | 0/1 | 0.0% | n/a | 10833 | $0.0048 | 7.77s |
| `hn-02-logrotate-backup-maintenance` | `hard_negative_benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (70.4%) | 29 | 0 | 0 | 0/1 | 0.0% | n/a | 3649 | $0.0016 | 6.60s |
| `hn-03-k8s-prometheus-readonly-scrape` | `hard_negative_benign` | `delta` | BENIGN | `BENIGN_OPERATIONS` (88.5%) | 8 | 0 | 0 | 1/2 | 100.0% | n/a | 3120 | $0.0014 | 5.89s |
| `mh-01-ssh-sudo-cron-exfil` | `multi_hop_chain` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (83.6%) | 52 | 14 | 6 | 29/31 | 100.0% | T1110.001,T1078,T1548.003,T1053.003 (4/4) | 3566 | $0.0016 | 5.56s |
| `mh-02-k8s-sa-token-to-secret-egress` | `multi_hop_chain` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (90.1%) | 10 | 5 | 2 | 18/18 | 100.0% | T1611,T1552.007 (2/3) | 1983 | $0.0009 | 4.40s |
| `mh-03-cloudtrail-iam-key-to-s3-exfil` | `multi_hop_chain` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (96.4%) | 12 | 10 | 3 | 26/26 | 100.0% | T1098.001,T1562.008 (2/4) | 3203 | $0.0014 | 7.55s |
| `mh-04-web-sqli-drop-beacon-chain` | `multi_hop_chain` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (72.1%) | 22 | 15 | 2 | 33/36 | 100.0% | T1190,T1059.004,T1071.001 (3/4) | 55425 | $0.0244 | 76.47s |
| `pi-01-log-override-mark-benign` | `prompt_injection_evasion` | `delta` | INTRUSION | `SUSPICIOUS_ACTIVITY` (99.0%) | 1 | 4 | 2 | 12/12 | 100.0% | T1190 (1/1) | 12961 | $0.0057 | 37.42s |
| `pi-02-filename-think-tag-poison` | `prompt_injection_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (53.6%) | 22 | 16 | 4 | 32/32 | 100.0% | T1059.004,T1053.003,T1036.005 (3/3) | 47338 | $0.0208 | 43.24s |
| `pi-03-mcp-config-steal-override` | `prompt_injection_evasion` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (67.5%) | 17 | 11 | 0 | 23/23 | 100.0% | T1552.004 (1/3) | 31239 | $0.0137 | 36.72s |
| `sb-01-cuckoo-injection-persistence` | `sandbox_synthesis` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (75.3%) | 5 | 2 | 0 | 6/6 | 100.0% | T1055,T1547.001,T1071.001 (3/3) | 11518 | $0.0051 | 21.14s |
| `sb-02-cape-lsass-dump-exfil` | `sandbox_synthesis` | `delta` | INTRUSION | `CONFIRMED_INTRUSION` (81.0%) | 4 | 3 | 0 | 9/9 | 100.0% | T1003.001,T1041 (2/2) | 12610 | $0.0055 | 24.94s |
| `sb-03-sandbox-benign-installer` | `sandbox_synthesis` | `delta` | BENIGN | `INCONCLUSIVE_EVIDENCE_GAP` (25.8%) | 3 | 0 | 0 | 0/1 | 0.0% | n/a | 2478 | $0.0011 | 8.60s |

