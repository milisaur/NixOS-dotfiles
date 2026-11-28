#!/usr/bin/env bash
set -euo pipefail

link=$(readlink /nix/var/nix/profiles/system)
generation="${link#system-}"
generation="${generation%-link}"

version=$(cut -d. -f1,2 /run/current-system/nixos-version)
kernel=$(uname -r)

seconds=$(cut -d. -f1 /proc/uptime)
days=$((seconds / 86400))
hours=$((seconds % 86400 / 3600))
minutes=$((seconds % 3600 / 60))

if ((days > 0)); then
  up="${days} d ${hours} h"
elif ((hours > 0)); then
  up="${hours} h ${minutes} min"
else
  up="${minutes} min"
fi

printf '{"generation":"%s","nixos":"%s","kernel":"%s","uptime":"%s"}\n' \
  "$generation" "$version" "$kernel" "$up"
