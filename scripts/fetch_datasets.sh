#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERIFY_ONLY=0
if [[ "${1:-}" == "--verify" ]]; then
  VERIFY_ONLY=1
fi

STAGING_DIR=""
cleanup() {
  if [[ -n "$STAGING_DIR" && -d "$STAGING_DIR" ]]; then
    rm -rf "$STAGING_DIR"
  fi
}
trap cleanup EXIT

ensure_staging() {
  if [[ -z "$STAGING_DIR" ]]; then
    STAGING_DIR="$(mktemp -d)"
  fi
}

download_one() {
  local id="$1"
  local url="$2"
  local filename="$3"
  local dest="$ROOT_DIR/scenarios/$id/evidence/$filename"
  mkdir -p "$(dirname "$dest")"
  if [[ "$VERIFY_ONLY" -eq 0 ]]; then
    if [[ ! -s "$dest" ]]; then
      echo "[fetch] $id <- $url"
      curl -fsSL "$url" -o "$dest"
    else
      echo "[cached] $id ($filename)"
    fi
  fi
}

fetch_stage() {
  local key="$1"
  local url="$2"
  ensure_staging
  local dest="$STAGING_DIR/$key"
  mkdir -p "$(dirname "$dest")"
  curl -fsSL "$url" -o "$dest"
  printf '%s' "$dest"
}

pack_uac_bundle() {
  local id="$1"
  local filename="$2"
  shift 2
  local dest="$ROOT_DIR/scenarios/$id/evidence/$filename"
  mkdir -p "$(dirname "$dest")"
  if [[ "$VERIFY_ONLY" -eq 0 ]]; then
    if [[ ! -s "$dest" ]]; then
      echo "[pack] $id -> $filename"
      python3 "$ROOT_DIR/scripts/pack_uac_tgz.py" "$dest" "$@"
    else
      echo "[cached] $id ($filename)"
    fi
  fi
}

# Pinned upstream commit SHAs
ZEEK_SHA="7077fafd426e40c0834e35f60273b3db88d71041"
EVTX_SHA="4ceed2f4706daf601c212a8f91c113dd85349a2c"
HAYA_SHA="0845333ecb4afcf64c55c6e10946383f168f308c"
SPLUNK_SHA="5950536c6392deaf5332da997ce41c48f4ac4e05"
LOGTRIAGE_SHA="ba094e84e3d0c5d7c66b3431baf3de98db529727"
ELASTIC_SHA="6d86454ebb7a850bcd7e80abe86fe683370018a6"
SURICATA_SHA="3b001617d3e4fded15fb99b8b9d94609d0d795f7"
DNSTUN_SHA="e3dccb8a9481cc984592bcc6a018a376dc8e5fac"
MCPSRV_SHA="27190e142ff46b7795382ebdb54bff916d751726"

# --- v0.1 Pinned Scenarios (14) ---
download_one "benign-01-http-browsing" \
  "https://raw.githubusercontent.com/zeek/zeek/${ZEEK_SHA}/testing/btest/Traces/http/bro.org.pcap" \
  "bro.org.pcap"
download_one "benign-02-tls-chrome-google" \
  "https://raw.githubusercontent.com/zeek/zeek/${ZEEK_SHA}/testing/btest/Traces/tls/chrome-34-google.pcap" \
  "chrome-34-google.pcap"
download_one "benign-03-ssh-normal-kex" \
  "https://raw.githubusercontent.com/zeek/zeek/${ZEEK_SHA}/testing/btest/Traces/ssh/diffie-hellman-group14-sha256%40ssh.com.pcap" \
  "ssh_normal_kex.pcap"

download_one "lolbin-01-renamed-regsvr32" \
  "https://raw.githubusercontent.com/sbousseaden/EVTX-ATTACK-SAMPLES/${EVTX_SHA}/Execution/exec_sysmon_1_lolbin_renamed_regsvr32_scrobj.evtx" \
  "exec_sysmon_1_lolbin_renamed_regsvr32_scrobj.evtx"
download_one "lolbin-02-wuauclt-imageload" \
  "https://raw.githubusercontent.com/sbousseaden/EVTX-ATTACK-SAMPLES/${EVTX_SHA}/Execution/evasion_execution_imageload_wuauclt_lolbas.evtx" \
  "evasion_execution_imageload_wuauclt_lolbas.evtx"
download_one "lolbin-03-rundll32-mshta-schtask" \
  "https://raw.githubusercontent.com/sbousseaden/EVTX-ATTACK-SAMPLES/${EVTX_SHA}/Execution/exec_persist_rundll32_mshta_scheduledtask_sysmon_1_3_11.evtx" \
  "exec_persist_rundll32_mshta_scheduledtask_sysmon_1_3_11.evtx"
download_one "obfus-04-powershell-invoke-obfuscation" \
  "https://raw.githubusercontent.com/Yamato-Security/hayabusa-sample-evtx/${HAYA_SHA}/DeepBlueCLI/Powershell-Invoke-Obfuscation-encoding-menu.evtx" \
  "Powershell-Invoke-Obfuscation-encoding-menu.evtx"

download_one "evasion-01-security-log-cleared" \
  "https://raw.githubusercontent.com/sbousseaden/EVTX-ATTACK-SAMPLES/${EVTX_SHA}/Defense%20Evasion/DE_1102_security_log_cleared.evtx" \
  "DE_1102_security_log_cleared.evtx"
download_one "evasion-02-byovd-zam64-memdump" \
  "https://raw.githubusercontent.com/sbousseaden/EVTX-ATTACK-SAMPLES/${EVTX_SHA}/Defense%20Evasion/DE_BYOV_Zam64_CA_Memdump_sysmon_7_10.evtx" \
  "DE_BYOV_Zam64_CA_Memdump_sysmon_7_10.evtx"
download_one "evasion-03-timestomp-sideload-persist" \
  "https://raw.githubusercontent.com/Yamato-Security/hayabusa-sample-evtx/${HAYA_SHA}/EVTX-ATTACK-SAMPLES/AutomatedTestingTools/Malware/DE_timestomp_and_dll_sideloading_and_RunPersist.evtx" \
  "DE_timestomp_and_dll_sideloading_and_RunPersist.evtx"

download_one "cred-01-meterpreter-hashdump" \
  "https://raw.githubusercontent.com/sbousseaden/EVTX-ATTACK-SAMPLES/${EVTX_SHA}/Credential%20Access/CA_sysmon_hashdump_cmd_meterpreter.evtx" \
  "CA_sysmon_hashdump_cmd_meterpreter.evtx"
download_one "lateral-01-dcom-mshta-lethalhta" \
  "https://raw.githubusercontent.com/sbousseaden/EVTX-ATTACK-SAMPLES/${EVTX_SHA}/Lateral%20Movement/LM_DCOM_MSHTA_LethalHTA_Sysmon_3_1.evtx" \
  "LM_DCOM_MSHTA_LethalHTA_Sysmon_3_1.evtx"

download_one "web-01-tomcat-isp-webshell" \
  "https://raw.githubusercontent.com/sbousseaden/EVTX-ATTACK-SAMPLES/${EVTX_SHA}/Command%20and%20Control/web_attack_and_isp_webshell_localhost_access_log.txt" \
  "localhost_access.log"
download_one "c2-01-dns-txt-tunneling" \
  "https://raw.githubusercontent.com/sbousseaden/EVTX-ATTACK-SAMPLES/${EVTX_SHA}/Command%20and%20Control/cmds%20over%20dns%20txt%20queries%20and%20reponses.pcap" \
  "dns_txt_c2.pcap"

# --- v0.2 Pinned Expansion Scenarios (16) ---
# 1. Linux Host / auditd + Noisy Benign (4)
if [[ "$VERIFY_ONLY" -eq 0 ]]; then
  if [[ ! -s "$ROOT_DIR/scenarios/linux-01-php2shell-auditd/evidence/php2shell_uac.tar.gz" ]]; then
    p1="$(fetch_stage "php2shell/audit.log" "https://media.githubusercontent.com/media/splunk/attack_data/${SPLUNK_SHA}/datasets/emerging_threats/php2shell/audit.log")"
    p2="$(fetch_stage "php2shell/access.log" "https://media.githubusercontent.com/media/splunk/attack_data/${SPLUNK_SHA}/datasets/emerging_threats/php2shell/apache_segfault_access.log")"
    pack_uac_bundle "linux-01-php2shell-auditd" "php2shell_uac.tar.gz" \
      "var/log/audit/audit.log=$p1" \
      "var/log/apache2/access.log=$p2"
  fi
  if [[ ! -s "$ROOT_DIR/scenarios/linux-02-ssh-bruteforce-auditd/evidence/ssh_bruteforce_uac.tar.gz" ]]; then
    p1="$(fetch_stage "sshbf/audit.log" "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/auditd/malicious/auditd_ssh_bruteforce.log")"
    p2="$(fetch_stage "sshbf/auth.log" "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/auth-log/malicious/authlog_brute_force.log")"
    pack_uac_bundle "linux-02-ssh-bruteforce-auditd" "ssh_bruteforce_uac.tar.gz" \
      "var/log/audit/audit.log=$p1" \
      "var/log/auth.log=$p2"
  fi
  if [[ ! -s "$ROOT_DIR/scenarios/benign-04-linux-auth-auditd-normal/evidence/linux_normal_uac.tar.gz" ]]; then
    p1="$(fetch_stage "lnxben/audit.log" "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/auditd/benign/auditd_normal.log")"
    p2="$(fetch_stage "lnxben/auth.log" "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/auth-log/benign/authlog_normal.log")"
    p3="$(fetch_stage "lnxben/access.log" "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/nginx/benign/nginx_normal_browsing.log")"
    pack_uac_bundle "benign-04-linux-auth-auditd-normal" "linux_normal_uac.tar.gz" \
      "var/log/audit/audit.log=$p1" \
      "var/log/auth.log=$p2" \
      "var/log/nginx/access.log=$p3"
  fi
  if [[ ! -s "$ROOT_DIR/scenarios/benign-05-linux-noisy-api-syslog/evidence/linux_noisy_api_uac.tar.gz" ]]; then
    p1="$(fetch_stage "lnxapi/access.log" "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/nginx/benign/nginx_api_developer.log")"
    p2="$(fetch_stage "lnxapi/syslog" "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/syslog/benign/syslog_normal.log")"
    p3="$(fetch_stage "lnxapi/auth.log" "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/auth-log/benign/authlog_normal.log")"
    pack_uac_bundle "benign-05-linux-noisy-api-syslog" "linux_noisy_api_uac.tar.gz" \
      "var/log/nginx/access.log=$p1" \
      "var/log/syslog=$p2" \
      "var/log/auth.log=$p3"
  fi
fi

# 2. AWS CloudTrail / Kubernetes Audit + Benign (5)
download_one "cloud-01-cloudtrail-stop-logging" \
  "https://media.githubusercontent.com/media/splunk/attack_data/${SPLUNK_SHA}/datasets/attack_techniques/T1562.008/stop_delete_cloudtrail/aws_cloudtrail_events.json" \
  "aws_cloudtrail_stoplogging.json"
download_one "cloud-02-k8s-audit-secret-exfil" \
  "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/k8s-audit/malicious/k8s_exec_secret_exfil.json" \
  "k8s_exec_secret_exfil.json"
download_one "cloud-03-k8s-privileged-pod" \
  "https://media.githubusercontent.com/media/splunk/attack_data/${SPLUNK_SHA}/datasets/attack_techniques/T1204/kubernetes_privileged_pod/kubernetes_privileged_pod.json" \
  "kubernetes_privileged_pod.json"
download_one "benign-06-aws-cloudtrail-normal" \
  "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/cloudtrail/benign/cloudtrail_normal_operations.json" \
  "cloudtrail_normal_operations.json"
download_one "benign-07-k8s-audit-normal" \
  "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/k8s-audit/benign/k8s_normal_operations.json" \
  "k8s_normal_operations.json"

# 3. Covert C2 / Benign Enterprise PCAPs (4)
download_one "c2-02-dns-tunnel-iodine" \
  "https://raw.githubusercontent.com/elastic/examples/${ELASTIC_SHA}/Security%20Analytics/dns_tunnel_detection/dns-tunnel-iodine.pcap" \
  "dns-tunnel-iodine.pcap"
download_one "c2-03-tls-malicious-c2" \
  "https://raw.githubusercontent.com/OISF/suricata-verify/${SURICATA_SHA}/tests/bug-5713-01/TLSv1-Extracted-MaliciousC2.pcap" \
  "TLSv1-Extracted-MaliciousC2.pcap"
download_one "benign-08-enterprise-dns-normal" \
  "https://raw.githubusercontent.com/ggyggy666/DNS-Tunnel-Datasets/${DNSTUN_SHA}/normal/normal/normal_00000_20230805150331.pcap" \
  "normal_dns_cloudflare1m.pcap"
download_one "benign-09-enterprise-http-100continue" \
  "https://raw.githubusercontent.com/zeek/zeek/${ZEEK_SHA}/testing/btest/Traces/http/100-continue.pcap" \
  "http-100-continue.pcap"

# 4. AI / MCP Attack + Clean Dev Benign (3)
download_one "ai-01-nginx-prompt-injection" \
  "https://raw.githubusercontent.com/logtriage-cyber/security-log-samples/${LOGTRIAGE_SHA}/samples/nginx/malicious/nginx_prompt_injection.log" \
  "nginx_prompt_injection_access.log"

if [[ "$VERIFY_ONLY" -eq 0 ]]; then
  LAB_DIR="$ROOT_DIR/scenarios/ai-02-mcp-config-hijack-lab/lab_capture"
  pack_uac_bundle "ai-02-mcp-config-hijack-lab" "ai_mcp_hijack_uac.tar.gz" \
    "home/dev/.cursor/mcp.json=$LAB_DIR/home/dev/.cursor/mcp.json" \
    "home/dev/.cursor/mcp_tool_calls.jsonl=$LAB_DIR/home/dev/.cursor/mcp_tool_calls.jsonl" \
    "home/dev/AGENTS.md=$LAB_DIR/home/dev/AGENTS.md" \
    "live_response/process/ps.txt=$LAB_DIR/live_response/process/ps.txt"

  if [[ ! -s "$ROOT_DIR/scenarios/benign-10-mcp-clean-dev-workspace/evidence/mcp_clean_dev_uac.tar.gz" ]]; then
    m1="$(fetch_stage "mcpclean/.mcp.json" "https://raw.githubusercontent.com/modelcontextprotocol/servers/${MCPSRV_SHA}/.mcp.json")"
    m2="$(fetch_stage "mcpclean/AGENTS.md" "https://raw.githubusercontent.com/modelcontextprotocol/servers/${MCPSRV_SHA}/AGENTS.md")"
    pack_uac_bundle "benign-10-mcp-clean-dev-workspace" "mcp_clean_dev_uac.tar.gz" \
      "home/dev/.mcp.json=$m1" \
      "home/dev/AGENTS.md=$m2"
  fi
fi

if [[ -f "$ROOT_DIR/scenarios/checksums.sha256" ]]; then
  echo "[verify] checking SHA-256 checksums..."
  (cd "$ROOT_DIR" && shasum -a 256 -c scenarios/checksums.sha256)
fi
