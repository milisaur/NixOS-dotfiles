#!/usr/bin/env bash
set -euo pipefail

iface=${1:-}
if [[ -z $iface ]]; then
  while read -r name dest _; do
    if [[ $dest == 00000000 ]]; then
      iface=$name
      break
    fi
  done </proc/net/route
fi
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
  case $(<"$hw/name") in
  coretemp | k10temp) temp=$(($(<"$hw/temp1_input") / 1000)) ;;
  esac
done

gpu=0
gpu_temp=0
vram_used=0
vram_total=0
for card in /sys/class/drm/card[0-9]/device; do
  if [[ -r $card/gpu_busy_percent && -r $card/mem_info_vram_total ]]; then
    total=$(<"$card/mem_info_vram_total")
    if ((total > vram_total)); then
      vram_total=$total
      vram_used=$(<"$card/mem_info_vram_used")
      gpu=$(<"$card/gpu_busy_percent")
      for hw in "$card"/hwmon/hwmon*; do
        if [[ -r $hw/temp1_input ]]; then
          gpu_temp=$(($(<"$hw/temp1_input") / 1000))
        fi
      done
    fi
  fi
done
vram_perc=0
if ((vram_total > 0)); then
  vram_perc=$((vram_used * 100 / vram_total))
fi

mem_total=0
mem_avail=0
while read -r key value _; do
  case $key in
  MemTotal:) mem_total=$((value * 1024)) ;;
  MemAvailable:) mem_avail=$((value * 1024)) ;;
  esac
done </proc/meminfo
mem_used=$((mem_total - mem_avail))

mounts=(/)
while read -r _ target _; do
  if [[ $target == /run/media/* && " ${mounts[*]} " != *" $target "* ]]; then
    mounts+=("$target")
  fi
done </proc/mounts

disks=""
while read -r target avail size; do
  used=$((size - avail))
  name=${target##*/}
  if [[ $target == / ]]; then
    name=disk
  fi
  disks+="${disks:+,}{\"name\":\"${name,,}\",\"used\":$used,\"total\":$size,\"perc\":$((used * 100 / size))}"
done < <(df -B1 --output=target,avail,size "${mounts[@]}" | tail -n +2)

battery=0
if [[ -r /sys/class/power_supply/BAT0/capacity ]]; then
  battery=$(</sys/class/power_supply/BAT0/capacity)
fi

printf '{"cpu":%d,"temp":%d,"gpu":%d,"gpu_temp":%d,"vram_used":%d,"vram_total":%d,"vram_perc":%d,"mem_used":%d,"mem_total":%d,"mem_perc":%d,"disks":[%s],"down":%d,"up":%d,"battery":%d,"iface":"%s"}\n' \
  "$cpu" "$temp" \
  "$gpu" "$gpu_temp" "$vram_used" "$vram_total" "$vram_perc" \
  "$mem_used" "$mem_total" "$((mem_used * 100 / mem_total))" \
  "$disks" \
  "$down" "$up" "$battery" "$iface"
