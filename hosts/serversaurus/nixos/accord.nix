{ ... }: {
  users.groups.accord = {};
  users.users.accord = {
    isSystemUser = true;
    group = "accord";
  };

  systemd.tmpfiles.rules = [
    "d /srv/data/accord 0700 accord accord -"
  ];

  systemd.services.accord-backend = {
    description = "Accord private nudge backend";
    wantedBy = ["multi-user.target"];
    wants = ["network-online.target"];
    after = ["network-online.target"];

    unitConfig = {
      RequiresMountsFor = "/srv/data";
      ConditionPathIsMountPoint = "/srv/data";
    };

    environment = {
      ACCORD_DB = "/srv/data/accord/accord.sqlite";
      ACCORD_PORT = "8788";
      ACCORD_FIREBASE_PROJECT = "accord-c7a69";
      GOOGLE_APPLICATION_CREDENTIALS =
        "%d/firebase-admin.json";
    };

    serviceConfig = {
      User = "accord";
      Group = "accord";
      ExecStart = "/srv/data/accord-bin/accord-backend";

      LoadCredential = [
        "firebase-admin.json:/srv/data/accord-secrets/firebase-admin.json"
      ];

      Restart = "on-failure";
      RestartSec = 5;
      UMask = "0077";
      NoNewPrivileges = true;
      PrivateTmp = true;
      ProtectSystem = "strict";
      ProtectHome = true;
      ReadWritePaths = ["/srv/data/accord"];
    };
  };
}
