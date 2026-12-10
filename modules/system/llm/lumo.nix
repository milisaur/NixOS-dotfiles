{
  config,
  lib,
  pkgs,
  ...
}: let
  cfg = config.milisaur.llm;
in {
  config = lib.mkIf cfg.lumo.enable {
    environment.systemPackages = [
      (pkgs.callPackage ../../../pkgs/lumo.nix {})
    ];

    services.gnome.gnome-keyring.enable = true;
  };
}
