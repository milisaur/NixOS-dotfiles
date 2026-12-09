{...}: {
  imports = [
    ./hardware-configuration.nix
    ../../../modules/system/base.nix
    ../../../modules/system/server.nix
    ../../../modules/system/media-server.nix
  ];

  networking.hostName = "serversaurus";
}
