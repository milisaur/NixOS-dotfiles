{pkgs, ...}: {
  services.jellyfin = {
    enable = true;
    openFirewall = true;
    hardwareAcceleration = {
      enable = true;
      type = "vaapi";
      device = "/dev/dri/renderD128";
    };
  };

  services.audiobookshelf = {
    enable = true;
    host = "0.0.0.0";
    port = 13378;
    openFirewall = true;
  };

  hardware.graphics = {
    enable = true;
    extraPackages = with pkgs; [
      intel-media-driver
      intel-compute-runtime-legacy1
    ];
  };

  users.groups.media = {};
  users.users.jellyfin.extraGroups = ["render" "video" "media"];
  users.users.audiobookshelf.extraGroups = ["media"];
  users.users.mili.extraGroups = ["media"];

  systemd.tmpfiles.rules = [
    "d /mnt/media 2775 mili media -"
    "d /mnt/media/movies 2775 mili media -"
    "d /mnt/media/shows 2775 mili media -"
    "d /mnt/media/music 2775 mili media -"
    "d /mnt/media/audiobooks 2775 mili media -"
    "d /mnt/media/podcasts 2775 mili media -"
    "d /mnt/media/uni 2775 mili media -"
  ];

  systemd.services.jellyfin.unitConfig.RequiresMountsFor = ["/mnt/media"];
  systemd.services.audiobookshelf.unitConfig.RequiresMountsFor = ["/mnt/media"];
}
