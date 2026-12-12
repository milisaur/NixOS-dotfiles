{
  config,
  pkgs,
  lib,
  hostName,
  ...
}: let
  p = import ./palette.nix;

  placement =
    {
      ankylosaurus = {
        screen = "S24F350";
        center = "HP 27o";
        anchor = "top right";
        offset = "${toString (p.gap.outer * 2)}px";
      };
    }
    .${
      hostName
    }
    or {
      screen = "0";
      center = "0";
      anchor = "center";
      offset = "0px";
    };

  sysinfoScript = pkgs.writeShellApplication {
    name = "eww-sysinfo";
    runtimeInputs = [pkgs.coreutils];
    text = builtins.readFile ./eww/sysinfo.sh;
  };

  powerScript = pkgs.writeShellApplication {
    name = "eww-power";
    runtimeInputs = [pkgs.coreutils];
    text = builtins.readFile ./eww/power.sh;
  };

  statsScript = pkgs.writeShellApplication {
    name = "eww-stats";
    runtimeInputs = [pkgs.coreutils];
    text = builtins.readFile ./eww/stats.sh;
  };

  ewwDesktop = pkgs.writeShellApplication {
    name = "eww-desktop";
    runtimeInputs = [pkgs.eww];
    text = ''
      dir="$HOME/.config/''${1:-eww}"
      eww -c "$HOME/.config/eww" kill >/dev/null 2>&1 || true
      eww -c "$HOME/.config/eww-uni" kill >/dev/null 2>&1 || true
      eww -c "$dir" open desktop \
        --arg ${lib.escapeShellArg "host=${lib.toUpper hostName}"} \
        --arg ${lib.escapeShellArg "screen=${placement.screen}"} \
        --arg ${lib.escapeShellArg "anchor=${placement.anchor}"} \
        --arg ${lib.escapeShellArg "offset=${placement.offset}"}
    '';
  };

  ewwAnkommen = pkgs.writeShellApplication {
    name = "eww-ankommen";
    runtimeInputs = [pkgs.eww];
    text = ''
      dir="$HOME/.config/eww-uni"
      case "''${1:-open}" in
        open)
          eww -c "$dir" open ankommen --arg ${lib.escapeShellArg "screen=${placement.center}"}
          ;;
        close)
          eww -c "$dir" close ankommen
          ;;
      esac
    '';
  };
in {
  home.packages = [pkgs.eww sysinfoScript powerScript statsScript ewwDesktop ewwAnkommen];

  xdg.configFile."eww/eww.yuck".source = ./eww/eww.yuck;

  xdg.configFile."eww/eww.scss".text = ''
    * {
      all: unset;
      font-family: "${p.font}";
      font-size: ${toString p.fontSize.ui}px;
      color: ${p.text};
    }

    .note {
      padding: 24px;
      min-width: 420px;
    }

    .note-title {
      font-size: ${toString p.fontSize.title}px;
      font-weight: 700;
      color: ${p.accent};
    }

    .note-number {
      font-size: ${toString p.fontSize.title}px;
      color: ${p.subtext};
    }

    .note-meta {
      margin-top: 4px;
      color: ${p.subtext};
    }

    .note-rule {
      min-height: 1px;
      margin: 12px 0;
      background-color: ${p.muted};
    }

    .metric {
      margin: 3px 0;
    }

    .metric-name {
      min-width: 96px;
      color: ${p.accent};
    }

    .metric-bar {
      margin-right: 14px;
    }

    .metric-bar trough {
      min-width: 140px;
      min-height: 4px;
      border-radius: 2px;
      background-color: ${p.surfaceBright};
    }

    .metric-bar progress {
      min-height: 4px;
      border-radius: 2px;
      background-color: ${p.accent};
    }

    .metric.warn .metric-bar progress {
      background-color: ${p.warning};
    }

    .metric.crit .metric-bar progress {
      background-color: ${p.critical};
    }

    .metric-extra {
      margin-left: 16px;
      color: ${p.subtext};
    }

    .metric-extra.warn {
      color: ${p.warning};
    }

    .metric-extra.crit {
      color: ${p.critical};
      font-weight: 700;
    }

    .metric-rate {
      min-width: 120px;
    }

    .arrival {
      padding: 32px 64px 40px 64px;
      background-color: rgba(${p.bg}, ${toString p.opacity.terminal});
      border: ${toString p.border}px solid ${p.accent};
      border-image: linear-gradient(45deg, ${p.accent}, ${p.accentLight}) 1;
      border-radius: 0;
    }

    .arrival-title {
      font-size: ${toString p.fontSize.ui}px;
      letter-spacing: 6px;
      color: ${p.subtext};
    }

    .arrival-time {
      font-size: 120px;
      font-weight: 700;
      color: ${p.text};
    }

    .arrival-bar trough {
      min-width: 400px;
      min-height: ${toString p.border}px;
      margin-top: 12px;
      background-color: ${p.surfaceBright};
    }

    .arrival-bar progress {
      min-height: ${toString p.border}px;
      background-image: linear-gradient(90deg, ${p.accent}, ${p.accentLight});
    }
  '';

  xdg.configFile."eww-uni/eww.yuck".source = ./eww/eww.yuck;

  xdg.configFile."eww-uni/eww.scss".text =
    builtins.replaceStrings
    [p.accent p.accentLight]
    [p.blue p.cyan]
    config.xdg.configFile."eww/eww.scss".text;

  wayland.windowManager.hyprland.extraConfig = ''
    hl.on("hyprland.start", function()
      hl.exec_cmd("eww-desktop")
    end)
  '';
}
