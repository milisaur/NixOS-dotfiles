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
in {
  home.packages = [pkgs.eww sysinfoScript];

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
  '';

  wayland.windowManager.hyprland.settings.exec-once = [
    "eww open desktop --arg host=${lib.toUpper hostName}"
  ];
}
