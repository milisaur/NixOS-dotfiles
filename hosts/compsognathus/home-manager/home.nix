{inputs, ...}: {
  imports = [
    inputs.nixvim.homeModules.nixvim
    ../../../modules/home/zsh.nix
    ../../../modules/home/nvim
    ../../../modules/home/yazi/yazi.nix
  ];

  home.username = "mili";
  home.homeDirectory = "/home/mili";
  home.stateVersion = "26.11";

  programs.home-manager.enable = true;
}
