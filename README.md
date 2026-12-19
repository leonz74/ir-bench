# IR-Bench

An independent, black-box, reproducible incident-response evaluation harness and scenario suite for [`auto-ir-agent`](https://github.com/leonz74/auto-ir-agent).

## Eval Ownership Charter

1. **Physical separation**: `ir-bench` lives in its own repository, independent from `auto-ir-agent` source code.
2. **External real telemetry only**: Scenarios are sourced exclusively from pinned commits of public security datasets (`EVTX-ATTACK-SAMPLES`, `hayabusa-sample-evtx`, `zeek`) or human-executed lab captures. Nothing uses `ReplayLLMServer` or agent-fabricated mock reports as accuracy evidence.
3. **Immutable provenance & SHA-256 locks**: Every scenario embeds its upstream repository, pinned commit SHA, license, MITRE ATT&CK technique tags, and exact evidence SHA-256 checksum. Raw third-party dataset files (some upstream-licensed under GPL) are fetched locally on demand by `./scripts/fetch_datasets.sh` rather than checked into this Apache-2.0 repository.
4. **Black-box execution**: The runner invokes a compiled `ir-workbench` binary (`ir-workbench investigate`) in isolated temporary directories and scores the resulting `case_report.json` across ablation modes (`no-llm`, `delta`, `full`, `local-small`).

## Suite Coverage (`v0.1`, 14 Pinned Public Scenarios)

| Category | Count | Class | Sources (Pinned Commits) | Focus |
| :--- | ---: | :--- | :--- | :--- |
| `benign` | 3 | `BENIGN` | `zeek/zeek` (`7077faf`) HTTP/TLS/SSH PCAPs | False-positive rate (FPR) on normal traffic |
| `lolbins_obfuscation` | 4 | `INTRUSION` | `EVTX-ATTACK-SAMPLES` (`4ceed2f`), `hayabusa-sample-evtx` (`0845333`) | Renamed LOLBins (`regsvr32`, `wuauclt`, `rundll32`/`mshta`) & Invoke-Obfuscation PowerShell |
| `anti_forensics_evasion` | 3 | `INTRUSION` | `EVTX-ATTACK-SAMPLES`, `hayabusa-sample-evtx` | Security log clear (EID 1102), BYOVD `Zam64` memory dump, timestomp + DLL sideloading |
| `credential_lateral` | 2 | `INTRUSION` | `EVTX-ATTACK-SAMPLES` | Meterpreter LSASS/SAM hashdump, DCOM `LethalHTA` lateral movement |
| `web_network_c2` | 2 | `INTRUSION` | `EVTX-ATTACK-SAMPLES` | Tomcat ISP webshell HTTP access log, DNS TXT covert C2 PCAP |

*Planned for `v0.2` (alongside human lab runs)*: multi-stage Linux SSH/webshell UAC bundles, enterprise Linux sysadmin noise (cron/Ansible), and AI coding agent / MCP server compromise captures.

## Quickstart

```bash
# 1. Fetch pinned public datasets and verify SHA-256 checksums
./scripts/fetch_datasets.sh

# 2. Verify runner unit tests & scenario manifests
CGO_ENABLED=0 go test -v -count=1 ./...
CGO_ENABLED=0 go run ./cmd/ir-bench --verify-only

# 4. Run black-box ablation against compiled ir-workbench (set LLM key or ~/.env for delta/full)
CGO_ENABLED=0 go run ./cmd/ir-bench \
  --bin ../auto-ir-agent/bin/ir-workbench \
  --scenarios-dir ./scenarios \
  --modes no-llm,delta \
  --cost-per-1m-tokens 0 \
  --out ./results/latest

# 5. Compare two benchmark summaries (exits non-zero on regression when --fail-on-regression is set)
CGO_ENABLED=0 go run ./cmd/ir-bench diff \
  --out ./results/diff.md \
  ./results/v0.1-baseline/summary.json \
  ./results/v0.2-pre/summary.json
```

## Metrics Reported (SOCBench 4 Pillars)

- **Efficacy**:
  - **Recall (Verdict)**: Fraction of `INTRUSION` scenarios whose final verdict is `CONFIRMED_INTRUSION` or `SUSPICIOUS_ACTIVITY` (`INCONCLUSIVE_EVIDENCE_GAP` counts conservatively as `FN` for verdict recall, tracked separately).
  - **Signal Recall**: Fraction of `INTRUSION` scenarios that surface anchored `chronological_facts` or `rule_matches` (separates signal extraction from final verdict thresholding on single-artifact samples).
  - **FPR**: Fraction of `BENIGN` scenarios misclassified as `CONFIRMED_INTRUSION` or `SUSPICIOUS_ACTIVITY`.
  - **Precision / F1** and **MITRE Recall**: Fraction of `INTRUSION` scenarios whose facts or rule matches hit at least one expected MITRE ATT&CK technique (or base technique family).
- **Latency**: End-to-end subprocess duration (**Mean**, **P50**, **P95**, and **Total** wall seconds) by mode (`--no-llm` vs `--llm-mode delta`).
- **Cost**: LLM token consumption (**Mean** and **Total**) and estimated blended USD cost (auto-estimated by model name using ~80% input / 20% output assumptions, or overridden via `--cost-per-1m-tokens`).
- **Reliability**: **Mean Citation Validity**, **Weighted Citation Validity** (`verified_citations / total_citations`), **Verified Claim Rate**, subprocess/LLM error counts, and a **Citation Failure Diagnostics** breakdown grouped by (`verify_method`, `verify_detail`).
