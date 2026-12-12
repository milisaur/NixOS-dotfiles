{pkgs, ...}: let
  p = import ./palette.nix;
in {
  gtk.font = {
    name = p.fontUi;
    size = p.fontSize.text;
    package = pkgs.atkinson-hyperlegible-next;
  };

  dconf.settings."org/gnome/desktop/interface" = {
    font-name = "${p.fontUi} ${toString p.fontSize.text}";
    document-font-name = "${p.fontUi} ${toString p.fontSize.text}";
    monospace-font-name = "${p.font} ${toString p.fontSize.text}";
  };

  programs.zathura.options.font = "${p.fontUi} ${toString p.fontSize.text}";

  wayland.windowManager.hyprland.settings.config.group.groupbar.font_family = p.font;
}
