{inputs, ...}: {
  imports = [
    inputs.nixvim.homeModules.nixvim
    ../../../modules/home/dev.nix
    ../../../modules/home/gpg.nix
    ../../../modules/home/r.nix
    ../../../modules/home/zsh.nix
    ../../../modules/home/nvim
    ../../../modules/home/kitty.nix
    ../../../modules/home/hyprland/base.nix
    ../../../modules/home/hyprland/spinosaurus.nix
    ../../../modules/home/waybar.nix
    ../../../modules/home/eww.nix
    ../../../modules/home/fonts.nix
    ../../../modules/home/rofi.nix
    ../../../modules/home/hyprland/wallpaper.nix
    ../../../modules/home/hyprland/lock.nix
    ../../../modules/home/hyprland/idle.nix
    ../../../modules/home/mako.nix
    ../../../modules/home/gaming.nix
    ../../../modules/home/dosbox.nix
    ../../../modules/home/yazi/yazi.nix
    ../../../modules/home/editing.nix
    ../../../modules/home/quarto.nix
    ../../../modules/home/debug.nix
    ../../../modules/home/laptop-hyprland-power.nix
    ../../../modules/home/dark.nix
    ../../../modules/home/zathura.nix
    ../../../modules/home/hyprland/hyprsunset.nix
    ../../../modules/home/java.nix
    ../../../modules/home/writing.nix
    ../../../modules/home/joplin.nix
    ../../../modules/home/zettlr.nix
    ../../../modules/home/obs.nix
    ../../../modules/home/monospace.nix
    ../../../modules/home/cli-colors.nix
    ../../../modules/home/keyboard-layers.nix
    ../../../modules/home/jellyfin.nix
    ../../../modules/home/tidal.nix
    ../../../modules/home/swayimg.nix
    ../../../modules/home/mpv.nix
    ../../../modules/home/git.nix
  ];

  home.username = "mili";
  home.homeDirectory = "/home/mili";
  home.stateVersion = "25.11"; # Please read the comment before changing.

  home.sessionVariables = {
    TERMINAL = "kitty";
  };

  programs.home-manager.enable = true;
}
