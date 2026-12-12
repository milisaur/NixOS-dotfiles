{
  pkgs,
  lib,
  ...
}: {
  boot.loader.systemd-boot.enable = true;
  boot.loader.efi.canTouchEfiVariables = true;

  networking.networkmanager.enable = true;

  services.tailscale.enable = true;

  time.timeZone = "Europe/Berlin";
  i18n.defaultLocale = "en_US.UTF-8";
  console.keyMap = lib.mkDefault "de";

  nixpkgs.config.allowUnfree = true;
  nix.settings.experimental-features = ["nix-command" "flakes"];

  programs.zsh.enable = true;

  users.users.mili = {
    isNormalUser = true;
    description = "mili";
    shell = pkgs.zsh;
    extraGroups = ["networkmanager" "wheel"];
  };

  system.stateVersion = "25.11";
}
