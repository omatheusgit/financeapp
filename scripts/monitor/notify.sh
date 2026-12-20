#!/usr/bin/env bash
# Send an alert through every configured channel. Always logs to stderr (so it reaches journalctl).
#
#   scripts/monitor/notify.sh "<title>" "<message>"
#
# Channels (all optional, settings come from the environment, see docs/runbooks/monitoring.md):
#   NOTIFY_NTFY_URL    full ntfy topic URL, for example https://ntfy.sh/<long-random-topic>. POST with
#                      Priority high. NOTIFY_NTFY_TOKEN is sent as a Bearer token when set. Public ntfy
#                      topics are readable by anyone who knows the name: use a long random one. Messages
#                      carry only check names and status, never financial data.
#   Windows toast      when powershell.exe is on PATH (WSL) and NOTIFY_WINDOWS is not 0. The text goes to
#                      PowerShell through environment variables, never inside the command string.
#   NOTIFY_LOG_FILE    also append one line per alert to this file.
# A channel that fails is logged and skipped; the script exits 0 unless it is called wrongly.

set -uo pipefail

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >&2; }

[ "$#" -eq 2 ] || { log "usage: notify.sh \"<title>\" \"<message>\""; exit 2; }
# A header must stay on one line.
title="${1//[$'\r\n']/ }"
message="$2"

log "ALERT: $title: ${message//$'\n'/ | }"
if [ -n "${NOTIFY_LOG_FILE:-}" ]; then
  printf '%s %s: %s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" "$title" "${message//$'\n'/ | }" >> "$NOTIFY_LOG_FILE" 2>/dev/null || true
fi

if [ -n "${NOTIFY_NTFY_URL:-}" ]; then
  if command -v curl >/dev/null 2>&1; then
    args=(-fsS --max-time 15 -H "Title: $title" -H "Priority: high" -H "Tags: warning" --data-binary "$message")
    if [ -n "${NOTIFY_NTFY_TOKEN:-}" ]; then
      # Through a config file descriptor so the token is not visible in the process list.
      curl "${args[@]}" -K <(printf 'header = "Authorization: Bearer %s"\n' "$NOTIFY_NTFY_TOKEN") "$NOTIFY_NTFY_URL" >/dev/null \
        || log "ntfy: send failed"
    else
      curl "${args[@]}" "$NOTIFY_NTFY_URL" >/dev/null || log "ntfy: send failed"
    fi
  else
    log "ntfy: curl not found"
  fi
fi

if [ "${NOTIFY_WINDOWS:-1}" != 0 ] && command -v powershell.exe >/dev/null 2>&1; then
  # Fixed command text; title and message arrive as environment variables shared through WSLENV.
  ps_cmd='$s = New-Object -ComObject WScript.Shell; [void]$s.Popup($env:FA_NOTIFY_MSG, 20, $env:FA_NOTIFY_TITLE, 48)'
  FA_NOTIFY_TITLE="$title" FA_NOTIFY_MSG="$message" WSLENV="${WSLENV:+$WSLENV:}FA_NOTIFY_TITLE:FA_NOTIFY_MSG" \
    timeout 30 powershell.exe -NoProfile -NonInteractive -Command "$ps_cmd" >/dev/null 2>&1 \
    || log "windows popup: failed (ignored)"
fi
exit 0
