{pkgs, ...}: {
  imports = [
    ./hardware-configuration.nix
    ../../../modules/system/common.nix
    ../../../modules/system/desktop.nix
    ../../../modules/system/workstation.nix
    ../../../modules/system/android.nix
    ../../../modules/system/monospace.nix
    ../../../modules/system/llm
    ../../../modules/system/music.nix
  ];

  networking.hostName = "ankylosaurus";

  milisaur.llm = {
    enable = true;
    backend = "vulkan";
    models = ["llama3.2:3b"];
    syncModels = true;
    lumo.enable = true;
  };

  boot.kernelModules = ["kvm-amd"];

  i18n.extraLocaleSettings = {
    LC_ADDRESS = "de_DE.UTF-8";
    LC_IDENTIFICATION = "de_DE.UTF-8";
    LC_MEASUREMENT = "de_DE.UTF-8";
    LC_NAME = "de_DE.UTF-8";
    LC_MONETARY = "de_DE.UTF-8";
    LC_NUMERIC = "de_DE.UTF-8";
    LC_PAPER = "de_DE.UTF-8";
    LC_TELEPHONE = "de_DE.UTF-8";
    LC_TIME = "de_DE.UTF-8";
  };

  services.murmur = {
    enable = true;
    openFirewall = true;
  };

  users.users.mili.extraGroups = ["cdrom"];

  hardware.ckb-next = {
    enable = true;

    package = pkgs.ckb-next.overrideAttrs (old: {
      cmakeFlags =
        (old.cmakeFlags or [])
        ++ [
          "-DUSE_DBUS_MENU=0"
        ];
    });
  };

  environment.systemPackages = with pkgs; [
    bitwarden-desktop
    home-manager
    hyprpaper
    hyprshot
    kitty
    libnotify
    lxqt.lxqt-policykit
    lutris
    mako
    prismlauncher
    protonup-qt
    simple-scan
    wine
  ];
}
