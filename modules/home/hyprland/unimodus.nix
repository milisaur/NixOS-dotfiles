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
      if [[ "$action" == "movetoworkspace" ]]; then
        hyprctl dispatch "hl.dsp.window.move({ workspace = $n })"
      else
        hyprctl dispatch "hl.dsp.focus({ workspace = $n })"
      fi
    '';
  };

  uniraum = pkgs.writeShellApplication {
    name = "uniraum";
    runtimeInputs = with pkgs; [libnotify xdg-utils coreutils];
    text = ''
      ankommen="''${1:-7}"
      block="''${2:-70}"
      ankommen_datei="$XDG_RUNTIME_DIR/uniraum-ankommen"
      block_datei="$XDG_RUNTIME_DIR/uniraum-block"
      ziel="$HOME/.config/uniraum/naechstes"

      laeuft() {
        local ende
        [[ -f "$1" ]] || return 1
        read -r ende _ < "$1"
        (( ende > $(date +%s) ))
      }

      if [[ ! -f "$XDG_RUNTIME_DIR/unimodus" ]]; then
        notify-send "Uni" "Switch to uni mode first"
        exit 0
      fi

      if laeuft "$ankommen_datei" || laeuft "$block_datei"; then
        notify-send "Uni" "A block is already running"
        exit 0
      fi

      jetzt=$(date +%s)
      echo "$(( jetzt + ankommen * 60 )) $jetzt" > "$ankommen_datei"
      eww-ankommen open || true
      sleep "$((ankommen * 60))"
      eww-ankommen close || true
      rm -f "$ankommen_datei"

      notify-send -u critical "Uni" "Studytime"
      if [[ -s "$ziel" ]]; then
        xdg-open "$(head -n 1 "$ziel")" &
      fi

      jetzt=$(date +%s)
      echo "$(( jetzt + block * 60 )) $jetzt" > "$block_datei"
      sleep "$((block * 60))"
      rm -f "$block_datei"
      notify-send -u critical "Uni" "Block done"
    '';
  };

  uniraumCountdown = pkgs.writeShellApplication {
    name = "uniraum-countdown";
    runtimeInputs = [pkgs.coreutils];
    text = ''
      datei="$XDG_RUNTIME_DIR/uniraum-ankommen"
      rest=0
      anteil=0

      if [[ -f "$datei" ]]; then
        read -r ende start < "$datei"
        rest=$(( ende - $(date +%s) ))
        gesamt=$(( ende - start ))
        if (( rest < 0 )); then
          rest=0
        fi
        if (( gesamt > 0 )); then
          anteil=$(( rest * 100 / gesamt ))
        fi
      fi

      printf '{"time":"%02d:%02d","perc":%d}\n' $((rest / 60)) $((rest % 60)) "$anteil"
    '';
  };

  uniraumStatus = pkgs.writeShellApplication {
    name = "uniraum-status";
    runtimeInputs = [pkgs.coreutils];
    text = ''
      datei="$XDG_RUNTIME_DIR/uniraum-block"

      if [[ -f "$datei" ]]; then
        read -r ende _ < "$datei"
        rest=$(( ende - $(date +%s) ))
        if (( rest > 0 )); then
          printf '󰔛  %02d:%02d\n' $((rest / 60)) $((rest % 60))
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
      tastatur() {
        for cmd in /dev/input/ckb[1-9]*/cmd; do
          if [[ -w "$cmd" ]]; then
            echo "rgb $1" > "$cmd"
          fi
        done
      }

      state="$XDG_RUNTIME_DIR/unimodus"
      wallpaper="$HOME/.local/share/wallpapers/uni/uni.png"

      if [[ -f "$state" ]]; then
        rm -f "$state" "$XDG_RUNTIME_DIR/uniraum-ankommen" "$XDG_RUNTIME_DIR/uniraum-block"
        pkill -x uniraum || true
        hyprctl reload
        wallpaper-control restore || true
        pkill waybar || true
        setsid -f waybar >/dev/null 2>&1
        eww-desktop || true
        tastatur ff4000 || true
        hyprctl dispatch 'hl.dsp.focus({ workspace = 3 })'
        hyprctl dispatch 'hl.dsp.focus({ workspace = 2 })'
        hyprctl dispatch 'hl.dsp.focus({ workspace = 1 })'
        notify-send "Uni mode" "off"
      else
        touch "$state"
        hyprctl eval 'hl.config({ general = { col = { active_border = { colors = { "rgb(${hex p.blue})", "rgb(${hex p.cyan})" }, angle = 45 }, inactive_border = "rgb(${hex p.mutedDark})" }, gaps_out = 20 }, decoration = { rounding = 0 } })'
        if [[ -f "$wallpaper" ]]; then
          hyprctl hyprpaper wallpaper ", $wallpaper, cover"
        fi
        pkill waybar || true
        setsid -f waybar -c "$HOME/.config/waybar/uni.json" -s "$HOME/.config/waybar/uni.css" >/dev/null 2>&1
        eww-desktop eww-uni || true
        tastatur 7daea3 || true
        hyprctl dispatch 'hl.dsp.focus({ workspace = 13 })'
        hyprctl dispatch 'hl.dsp.focus({ workspace = 12 })'
        hyprctl dispatch 'hl.dsp.focus({ workspace = 11 })'
        notify-send "Uni mode" "on"
      fi
    '';
  };
in {
  home.packages = [ws uniraum uniraumCountdown uniraumStatus unimodus];

  wayland.windowManager.hyprland.extraConfig =
    ''
      hl.bind("SUPER + U", hl.dsp.exec_cmd("unimodus"))
      hl.bind("SUPER + SHIFT + U", hl.dsp.exec_cmd("uniraum"))
    ''
    + lib.concatStrings (lib.imap1 (i: k: ''
        hl.bind("SUPER + ${k}", hl.dsp.exec_cmd("ws workspace ${toString i}"))
        hl.bind("SUPER + SHIFT + ${k}", hl.dsp.exec_cmd("ws movetoworkspace ${toString i}"))
      '')
      keys);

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
