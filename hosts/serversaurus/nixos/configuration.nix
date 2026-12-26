{pkgs, ...}: {
  imports = [
    ./hardware-configuration.nix
    ../../../modules/system/base.nix
    ../../../modules/system/server.nix
    ../../../modules/system/media-server.nix
    ./scriptorium.nix
    ./accord.nix
  ];

  networking.hostName = "serversaurus";

  fileSystems."/srv/data" = {
    device = "/dev/disk/by-label/data";
    fsType = "ext4";
    options = ["nofail"];
  };

  fileSystems."/mnt/disks/media1" = {
    device = "/dev/disk/by-label/media1";
    fsType = "ext4";
    options = ["nofail"];
  };

  fileSystems."/mnt/disks/media2" = {
    device = "/dev/disk/by-label/media2";
    fsType = "ext4";
    options = ["nofail"];
  };

  fileSystems."/mnt/disks/media3" = {
    device = "/dev/disk/by-label/media3";
    fsType = "ext4";
    options = ["nofail"];
  };

  fileSystems."/mnt/media" = {
    device = "/mnt/disks/media1:/mnt/disks/media2:/mnt/disks/media3";
    fsType = "fuse.mergerfs";
    depends = ["/mnt/disks/media1" "/mnt/disks/media2" "/mnt/disks/media3"];
    options = [
      "nofail"
      "allow_other"
      "category.create=mfs"
      "moveonenospc=true"
      "minfreespace=20G"
      "cache.files=partial"
      "dropcacheonclose=true"
      "fsname=mergerfs"
    ];
  };

  system.fsPackages = [pkgs.mergerfs];
}
