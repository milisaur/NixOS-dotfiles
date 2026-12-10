{pkgs, ...}: let
  p = import ./palette.nix;
in {
  fonts.fontconfig.enable = true;

  home.packages = with pkgs; [
    nerd-fonts.${p.fontPackage}
    nerd-fonts.symbols-only
    atkinson-hyperlegible-next
    noto-fonts
    noto-fonts-color-emoji
    jetbrains-mono
  ];
}
