{
  pkgs,
  lib,
  hostName,
  ...
}: let
  p = import ./palette.nix;
in {
  home.packages = [pkgs.eww];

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
  '';

  wayland.windowManager.hyprland.settings.exec-once = [
    "eww open desktop --arg host=${lib.toUpper hostName}"
  ];
}
