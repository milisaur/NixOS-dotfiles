{pkgs, ...}: let
  hyprctl = "${pkgs.hyprland}/bin/hyprctl";
  notify = "${pkgs.libnotify}/bin/notify-send";

  batteryHypr = pkgs.writeShellScriptBin "battery-hypr" ''
    set -u
        if [ "''${1:-}" != "--force" ]; then
      sleep 2
    fi

    STATE="battery"
    for supply in /sys/class/power_supply/*; do
      if [ "$(cat "$supply/type" 2>/dev/null)" = "Mains" ] && [ "$(cat "$supply/online" 2>/dev/null)" = "1" ]; then
        STATE="ac"
      fi
    done

    STATE_FILE="''${XDG_RUNTIME_DIR:-/tmp}/battery-hypr-state"
    if [ "''${1:-}" != "--force" ] && [ "$(cat "$STATE_FILE" 2>/dev/null)" = "$STATE" ]; then
      exit 0
    fi
    echo "$STATE" > "$STATE_FILE"

    if [ "$STATE" = "battery" ]; then
      ${hyprctl} eval 'hl.monitor({ output = "eDP-1", mode = "1920x1080@60", position = "auto", scale = "1" })'
      ${hyprctl} eval 'hl.config({ animations = { enabled = false }, decoration = { blur = { enabled = false } } })'
      ${hyprctl} keyword decoration:blur:enabled false
      ${notify} -a power -t 4000 "🔋 Battery mode" "60 Hz · animations off · blur off"
    else
           ${hyprctl} eval 'hl.monitor({ output = "eDP-1", mode = "1920x1080@144", position = "auto", scale = "1" })'
      ${hyprctl} eval 'hl.config({ animations = { enabled = true }, decoration = { blur = { enabled = true } } })'      ${hyprctl} keyword decoration:blur:enabled true
      ${notify} -a power -t 4000 "🔌 AC mode" "144 Hz · animations on · blur on"
    fi
  '';
in {
  home.packages = with pkgs; [
    upower
    libnotify
    batteryHypr
  ];

  wayland.windowManager.hyprland.extraConfig = ''
    hl.exec_cmd("${batteryHypr}/bin/battery-hypr --force")
  '';

  systemd.user.services.battery-hypr = {
    Unit.Description = "Apply Hyprland battery/AC settings";

    Service = {
      Type = "oneshot";
      ExecStart = "${batteryHypr}/bin/battery-hypr --force";
    };
  };
}
