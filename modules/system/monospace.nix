{pkgs, ...}: let
  p = import ../home/palette.nix;
in {
  fonts = {
    packages = with pkgs; [
      nerd-fonts.${p.fontPackage}
      nerd-fonts.iosevka-term
      nerd-fonts.monaspace
      nerd-fonts.commit-mono
      nerd-fonts.fira-code
      nerd-fonts.caskaydia-cove
      nerd-fonts.blex-mono
      noto-fonts-color-emoji
      atkinson-hyperlegible-next
    ];

    fontconfig = {
      defaultFonts = {
        monospace = [p.font];
        sansSerif = [p.fontUi];
        serif = [p.fontUi];
        emoji = ["Noto Color Emoji"];
      };
    };
  };
}
