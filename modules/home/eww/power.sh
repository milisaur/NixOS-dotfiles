#!/usr/bin/env bash
set -euo pipefail

bat=/sys/class/power_supply/BAT0

if [[ ! -d $bat ]]; then
  printf '{"status":"","watts":"0.0","remaining":""}\n'
  exit 0
fi

status=$(cat "$bat/status")
current=$(cat "$bat/current_now")
voltage=$(cat "$bat/voltage_now")
charge=$(cat "$bat/charge_now")
full=$(cat "$bat/charge_full")

current=${current#-}

deciwatts=$((current * voltage / 100000000000))
watts="$((deciwatts / 10)).$((deciwatts % 10))"

remaining=""
if ((current > 0)); then
  case "$status" in
  Discharging) minutes=$((charge * 60 / current)) ;;
  Charging) minutes=$(((full - charge) * 60 / current)) ;;
  *) minutes=0 ;;
  esac
  if ((minutes > 0)); then
    remaining="$((minutes / 60)) h $((minutes % 60)) min"
  fi
fi

printf '{"status":"%s","watts":"%s","remaining":"%s"}\n' \
  "${status,,}" "$watts" "$remaining"
