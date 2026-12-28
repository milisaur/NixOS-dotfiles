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
    ../../../modules/home/hyprland/ankylosaurus.nix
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
    ../../../modules/home/editing.nix
    ../../../modules/home/yazi/yazi.nix
    ../../../modules/home/dark.nix
    ../../../modules/home/obs.nix
    ../../../modules/home/zathura.nix
    ../../../modules/home/hyprland/hyprsunset.nix
    ../../../modules/home/quarto.nix
    ../../../modules/home/android.nix
    ../../../modules/home/java.nix
    ./robocode.nix
    ../../../modules/home/writing.nix
    ../../../modules/home/joplin.nix
    ../../../modules/home/zettlr.nix
    ../../../modules/home/cli-colors.nix
    ../../../modules/home/monospace.nix
    ../../../modules/home/keyboard-layers.nix
    ../../../modules/home/jellyfin.nix
    ../../../modules/home/tidal.nix
    ../../../modules/home/podcasts.nix
    ../../../modules/home/cd-ripping.nix
    ../../../modules/home/mpv.nix
    ../../../modules/home/swayimg.nix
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
