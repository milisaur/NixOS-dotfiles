{pkgs, ...}: {
  imports = [
    (import ../../../pkgs/scriptorium/nix/module.nix {
      packages = {};
    })
  ];

  services.scriptorium = {
    enable = true;
    habits.enable = true;
    tomorrow.apply = true;

    package = pkgs.buildGoModule {
      pname = "scriptorium";
      version = "0.3.0";
      src = ../../../pkgs/scriptorium;
      vendorHash = null;
      env.CGO_ENABLED = "1";
      doCheck = true;
      nativeCheckInputs = [pkgs.nodejs];
      postCheck = "node --test tests/*.test.cjs";
      meta.mainProgram = "scriptorium";
    };

    instance = "27b3b137-ac56-4a69-adbd-3aff939adf22";

    calendarURLFile = "/srv/data/scriptorium-secrets/calendar-url";
    habiticaUserFile = "/srv/data/scriptorium-secrets/habitica-user";
    habiticaKeyFile = "/srv/data/scriptorium-secrets/habitica-key";

    apply = true;
    deleteStale = false;
    timer.enable = true;
  };

  fileSystems."/var/lib/scriptorium" = {
    device = "/srv/data/scriptorium";
    fsType = "none";
    options = ["bind" "nofail"];
    depends = ["/srv/data"];
  };

  systemd.services.scriptorium.unitConfig = {
    RequiresMountsFor = "/srv/data /var/lib/scriptorium";
    ConditionPathIsMountPoint = "/var/lib/scriptorium";
  };

  systemd.services.scriptorium-sync.unitConfig = {
    RequiresMountsFor = "/srv/data /var/lib/scriptorium";
    ConditionPathIsMountPoint = "/var/lib/scriptorium";
  };
}
