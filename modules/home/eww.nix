{
  pkgs,
  lib,
  hostName,
  ...
}: let
  p = import ./palette.nix;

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
in {
  home.packages = [pkgs.eww sysinfoScript powerScript statsScript];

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
      min-width: 64px;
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

    .metric-extra {
      margin-left: 16px;
      color: ${p.subtext};
    }

        .metric-rate {
      min-width: 120px;
    }
  '';

  wayland.windowManager.hyprland.settings.exec-once = [
    "eww open desktop --arg host=${lib.toUpper hostName}"
  ];
}
