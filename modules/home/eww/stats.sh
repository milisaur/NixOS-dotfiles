#!/usr/bin/env bash
set -euo pipefail

iface=${1:-}
state="${XDG_RUNTIME_DIR:-/tmp}/eww-stats"

read -r _ user nice system idle iowait irq softirq steal _ </proc/stat
cpu_total=$((user + nice + system + idle + iowait + irq + softirq + steal))
cpu_idle=$((idle + iowait))

rx=0
tx=0
if [[ -n $iface && -d /sys/class/net/$iface ]]; then
  rx=$(<"/sys/class/net/$iface/statistics/rx_bytes")
  tx=$(<"/sys/class/net/$iface/statistics/tx_bytes")
fi

now=$(date +%s%6N)

cpu=0
down=0
up=0
if [[ -r $state ]]; then
  read -r p_total p_idle p_rx p_tx p_now <"$state"
  d_total=$((cpu_total - p_total))
  d_time=$((now - p_now))
  if ((d_total > 0)); then
    cpu=$((100 * (d_total - (cpu_idle - p_idle)) / d_total))
  fi
  if ((d_time > 0)); then
    down=$(((rx - p_rx) * 1000000 / d_time))
    up=$(((tx - p_tx) * 1000000 / d_time))
  fi
  if ((down < 0)); then down=0; fi
  if ((up < 0)); then up=0; fi
fi
echo "$cpu_total $cpu_idle $rx $tx $now" >"$state"

temp=0
for hw in /sys/class/hwmon/hwmon*; do
  if [[ $(<"$hw/name") == coretemp ]]; then
    temp=$(($(<"$hw/temp1_input") / 1000))
  fi
done

mem_total=0
mem_avail=0
while read -r key value _; do
  case $key in
  MemTotal:) mem_total=$((value * 1024)) ;;
  MemAvailable:) mem_avail=$((value * 1024)) ;;
  esac
done </proc/meminfo
mem_used=$((mem_total - mem_avail))

read -r disk_avail disk_total < <(df -B1 --output=avail,size / | tail -n 1)
disk_used=$((disk_total - disk_avail))

battery=0
if [[ -r /sys/class/power_supply/BAT0/capacity ]]; then
  battery=$(</sys/class/power_supply/BAT0/capacity)
fi

printf '{"cpu":%d,"temp":%d,"mem_used":%d,"mem_total":%d,"mem_perc":%d,"disk_used":%d,"disk_total":%d,"disk_perc":%d,"down":%d,"up":%d,"battery":%d}\n' \
  "$cpu" "$temp" \
  "$mem_used" "$mem_total" "$((mem_used * 100 / mem_total))" \
  "$disk_used" "$disk_total" "$((disk_used * 100 / disk_total))" \
  "$down" "$up" "$battery"
