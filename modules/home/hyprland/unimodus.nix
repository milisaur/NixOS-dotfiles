{
  config,
  pkgs,
  lib,
  ...
}: let
  p = import ../palette.nix;
  hex = lib.removePrefix "#";
  keys = ["1" "2" "3" "4" "5" "6" "7" "8" "9" "0"];

  ws = pkgs.writeShellApplication {
    name = "ws";
    runtimeInputs = [pkgs.hyprland];
    text = ''
      action="$1"
      n="$2"
      if [[ -f "$XDG_RUNTIME_DIR/unimodus" ]]; then
        n=$((n + 10))
      fi
      hyprctl dispatch "$action" "$n"
    '';
  };

  uniraum = pkgs.writeShellApplication {
    name = "uniraum";
    runtimeInputs = with pkgs; [libnotify xdg-utils coreutils];
    text = ''
      minuten="''${1:-7}"
      ende_datei="$XDG_RUNTIME_DIR/uniraum-ende"
      ziel="$HOME/.config/uniraum/naechstes"

      if [[ ! -f "$XDG_RUNTIME_DIR/unimodus" ]]; then
        notify-send "Uni" "Erst in den Uni-Modus wechseln"
        exit 0
      fi

      if [[ -f "$ende_datei" ]] && (( $(cat "$ende_datei") > $(date +%s) )); then
        notify-send "Uni" "Ankommen läuft schon"
        exit 0
      fi

      echo $(( $(date +%s) + minuten * 60 )) > "$ende_datei"
      notify-send "Uni" "Ankommen: $minuten Minuten"
      sleep "$((minuten * 60))"
      rm -f "$ende_datei"
      notify-send -u critical "Uni" "Studytime"

      if [[ -s "$ziel" ]]; then
        xdg-open "$(head -n 1 "$ziel")" &
      fi
    '';
  };

  uniraumStatus = pkgs.writeShellApplication {
    name = "uniraum-status";
    runtimeInputs = [pkgs.coreutils];
    text = ''
      ende_datei="$XDG_RUNTIME_DIR/uniraum-ende"

      if [[ -f "$ende_datei" ]]; then
        rest=$(( $(cat "$ende_datei") - $(date +%s) ))
        if (( rest > 0 )); then
          printf '󰔛  Ankommen %02d:%02d\n' $((rest / 60)) $((rest % 60))
          exit 0
        fi
      fi

      echo "󰑴  Uni"
    '';
  };

  unimodus = pkgs.writeShellApplication {
    name = "unimodus";
    runtimeInputs = with pkgs; [hyprland libnotify coreutils procps util-linux];
    text = ''
      state="$XDG_RUNTIME_DIR/unimodus"
      wallpaper="$HOME/.local/share/wallpapers/uni/uni.png"

      if [[ -f "$state" ]]; then
        rm -f "$state" "$XDG_RUNTIME_DIR/uniraum-ende"
        pkill -x uniraum || true
        hyprctl reload
        wallpaper-control restore || true
        pkill waybar || true
        setsid -f waybar >/dev/null 2>&1
        eww-desktop || true
        hyprctl dispatch workspace 3
        hyprctl dispatch workspace 2
        hyprctl dispatch workspace 1
        notify-send "Uni-Modus" "aus"
      else
        touch "$state"
        hyprctl keyword general:col.active_border "rgb(${hex p.blue}) rgb(${hex p.cyan}) 45deg"
        hyprctl keyword general:col.inactive_border "rgb(${hex p.mutedDark})"
        hyprctl keyword general:gaps_out 20
        hyprctl keyword decoration:rounding 0
        if [[ -f "$wallpaper" ]]; then
          hyprctl hyprpaper wallpaper ", $wallpaper, cover"
        fi
        pkill waybar || true
        setsid -f waybar -c "$HOME/.config/waybar/uni.json" -s "$HOME/.config/waybar/uni.css" >/dev/null 2>&1
        eww-desktop eww-uni || true
        hyprctl dispatch workspace 13
        hyprctl dispatch workspace 12
        hyprctl dispatch workspace 11
        notify-send "Uni-Modus" "an"
      fi
    '';
  };
in {
  home.packages = [ws uniraum uniraumStatus unimodus];

  wayland.windowManager.hyprland.settings.bind =
    [
      "$mod, U, exec, unimodus"
      "$mod SHIFT, U, exec, uniraum"
    ]
    ++ lib.imap1 (i: k: "$mod, ${k}, exec, ws workspace ${toString i}") keys
    ++ lib.imap1 (i: k: "$mod SHIFT, ${k}, exec, ws movetoworkspace ${toString i}") keys;

  programs.waybar.settings.mainBar."hyprland/workspaces".ignore-workspaces = ["^(1[1-9]|20)$"];

  xdg.configFile."waybar/uni.json".text = builtins.toJSON [
    (lib.recursiveUpdate config.programs.waybar.settings.mainBar {
      modules-center = ["clock" "custom/uniraum"];
      "hyprland/workspaces".ignore-workspaces = ["^([1-9]|10)$"];
      "custom/uniraum" = {
        exec = "${uniraumStatus}/bin/uniraum-status";
        interval = 1;
        tooltip = false;
      };
    })
  ];

  xdg.configFile."waybar/uni.css".text =
    builtins.replaceStrings
    [p.accent p.accentLight]
    [p.blue p.blueBright]
    config.programs.waybar.style;
}
