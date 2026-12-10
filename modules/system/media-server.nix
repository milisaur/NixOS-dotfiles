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

  hardware.graphics = {
    enable = true;
    extraPackages = with pkgs; [
      intel-media-driver
      intel-compute-runtime-legacy1
    ];
  };

  users.groups.media = {};
  users.users.jellyfin.extraGroups = ["render" "video" "media"];
  users.users.mili.extraGroups = ["media"];

  systemd.tmpfiles.rules = [
    "d /mnt/media 2775 mili media -"
    "d /mnt/media/movies 2775 mili media -"
    "d /mnt/media/shows 2775 mili media -"
    "d /mnt/media/music 2775 mili media -"
  ];

  systemd.services.jellyfin.unitConfig.RequiresMountsFor = ["/mnt/media"];
}
