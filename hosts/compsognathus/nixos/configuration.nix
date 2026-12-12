{lib, ...}: {
  imports = [
    ./hardware-configuration.nix
    ../../../modules/system/base.nix
    ../../../modules/system/server.nix
  ];

  networking.hostName = "compsognathus";

  boot.loader.systemd-boot.enable = lib.mkForce false;
  boot.loader.efi.canTouchEfiVariables = lib.mkForce false;
  boot.loader.grub = {
    enable = true;
    device = "/dev/sda";
  };

  console.useXkbConfig = true;
  services.xserver.xkb = {
    layout = "de";
    variant = "neo_qwertz";
  };

  system.stateVersion = lib.mkForce "26.11";
}
