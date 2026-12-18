#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERIFY_ONLY=0
if [[ "${1:-}" == "--verify" ]]; then
  VERIFY_ONLY=1
fi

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

ZEEK_SHA="7077fafd426e40c0834e35f60273b3db88d71041"
EVTX_SHA="4ceed2f4706daf601c212a8f91c113dd85349a2c"
HAYA_SHA="0845333ecb4afcf64c55c6e10946383f168f308c"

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

if [[ -f "$ROOT_DIR/scenarios/checksums.sha256" ]]; then
  echo "[verify] checking SHA-256 checksums..."
  (cd "$ROOT_DIR" && shasum -a 256 -c scenarios/checksums.sha256)
fi
