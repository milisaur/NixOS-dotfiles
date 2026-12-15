{pkgs, ...}: {
  services.openssh = {
    enable = true;
    settings = {
      PasswordAuthentication = false;
      KbdInteractiveAuthentication = false;
      PermitRootLogin = "no";
    };
  };

  users.users.mili.openssh.authorizedKeys.keys = [
    "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIKxmKYkzoeHQmzc4mPDHVUBavpPoeAVwg4iwscIYEGm9 mili@ankylosaurus"
    "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAII13lok4KBGum29r1/pBNgoM56RKU8XgEOAmMIeXbSrR milisaur@proton.me"
  ];

  services.tailscale.enable = true;

  systemd.targets.sleep.enable = false;
  systemd.targets.suspend.enable = false;
  systemd.targets.hibernate.enable = false;
  systemd.targets.hybrid-sleep.enable = false;

  services.smartd.enable = true;

  nix.settings.trusted-users = ["root" "mili"];
  nix.gc = {
    automatic = true;
    dates = "weekly";
    options = "--delete-older-than 14d";
  };
  nix.optimise.automatic = true;

  environment.systemPackages = with pkgs; [
    git
    htop
    kitty.terminfo
    python3
    rsync
    smartmontools
    tmux
  ];
}
