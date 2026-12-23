flake: { config, lib, pkgs, ... }:
let
  cfg = config.services.scriptorium;
  package = cfg.package;
  settings = pkgs.writeText "scriptorium-config.json" (builtins.toJSON {
    listen = "127.0.0.1:${toString cfg.port}";
    database = "/var/lib/scriptorium/scriptorium.db";
    instance = cfg.instance;
    calendar_tag = cfg.calendarTag;
    calendar_sources_dir = "/var/lib/scriptorium/calendar-sources";
    quest_tag = cfg.questTag;
    meal_titles = cfg.mealTitles;
    habit_pause_dates = cfg.habits.pauseDates;
  });
  hardening = {
    User = "scriptorium";
    Group = "scriptorium";
    StateDirectory = "scriptorium";
    StateDirectoryMode = "0700";
    UMask = "0077";
    NoNewPrivileges = true;
    PrivateTmp = true;
    PrivateDevices = true;
    ProtectSystem = "strict";
    ProtectHome = true;
    ProtectKernelTunables = true;
    ProtectKernelModules = true;
    ProtectControlGroups = true;
    RestrictSUIDSGID = true;
    RestrictAddressFamilies = [ "AF_UNIX" "AF_INET" "AF_INET6" ];
  };
  kompassTools = pkgs.runCommand "scriptorium-kompass-tools" {} ''
    mkdir -p "$out"
    cp ${../web/kompass-core.js} "$out/kompass-core.js"
    cp ${../tools/kompass-tools.cjs} "$out/kompass-tools.cjs"
  '';
  syncArgs = lib.optionalString cfg.apply " --apply" + lib.optionalString cfg.deleteStale " --delete-stale";
in {
  options.services.scriptorium = {
    enable = lib.mkEnableOption "Scriptorium";
    package = lib.mkOption { type = lib.types.package; default = flake.packages.${pkgs.stdenv.hostPlatform.system}.default; };
    port = lib.mkOption { type = lib.types.port; default = 8787; };
    instance = lib.mkOption { type = lib.types.str; description = "Stable unique installation ID. Do not change after first apply."; };
    calendarURLFile = lib.mkOption { type = lib.types.str; description = "Runtime secret file path, not a Nix path."; };
    habiticaUserFile = lib.mkOption { type = lib.types.str; description = "Runtime secret file path."; };
    habiticaKeyFile = lib.mkOption { type = lib.types.str; description = "Runtime secret file path."; };
    calendarTag = lib.mkOption { type = lib.types.str; default = "📅 Kalender"; };
    questTag = lib.mkOption { type = lib.types.str; default = "⚡ Quest"; };
    mealTitles = lib.mkOption { type = lib.types.listOf lib.types.str; default = [ "Breakfast" "Lunch" "Dinner" "Frühstück" "Mittagessen" "Abendessen" ]; };
    apply = lib.mkOption { type = lib.types.bool; default = false; description = "Allow timer to write remote tasks. Preview by default."; };
    tomorrow = {
      enable = lib.mkOption { type = lib.types.bool; default = true; description = "Prepare next-day Habitica to-dos at 20:05 Europe/Berlin."; };
      apply = lib.mkOption { type = lib.types.bool; default = false; description = "Explicitly allow the evening sync to write Habitica tasks; independent of the daytime sync."; };
    };
    deleteStale = lib.mkOption { type = lib.types.bool; default = false; description = "Include guarded same-day stale task deletions."; };
    reports.enable = lib.mkOption { type = lib.types.bool; default = true; description = "Generate a private weekly report locally on Sunday evening."; };
    moodactylImport = {
      enable = lib.mkOption { type = lib.types.bool; default = false; description = "Import an existing Moodactyl CSV/JSON export file locally every 15 minutes. Requires a separately configured private export transport."; };
      file = lib.mkOption { type = lib.types.str; default = "/srv/data/moodactyl-inbox/export.json"; description = "Absolute runtime export file readable by the scriptorium service user; not a Nix store secret."; };
    };
    habits = {
      enable = lib.mkOption { type = lib.types.bool; default = false; description = "Collect private Habitica habit/daily analytics (read-only network requests)."; };
      pauseDates = lib.mkOption { type = lib.types.listOf lib.types.str; default = []; description = "Berlin/Habitica day labels (YYYY-MM-DD) excluded from Daily analytics; no Habitica changes."; };
    };
    timer.enable = lib.mkOption { type = lib.types.bool; default = true; };
  };
  config = lib.mkIf cfg.enable {
    assertions = [
      { assertion = builtins.match "[a-zA-Z0-9_-]{8,64}" cfg.instance != null; message = "services.scriptorium.instance must be 8–64 safe characters."; }
      { assertion = !cfg.moodactylImport.enable || lib.hasPrefix "/" cfg.moodactylImport.file; message = "Moodactyl import requires an absolute runtime path."; }
      { assertion = lib.all (p: lib.hasPrefix "/" p && !(lib.hasPrefix "/nix/store/" p)) [ cfg.calendarURLFile cfg.habiticaUserFile cfg.habiticaKeyFile ]; message = "Scriptorium secret files must be absolute runtime paths outside the Nix store."; }
    ];
    users.groups.scriptorium = {};
    users.users.scriptorium = { isSystemUser = true; group = "scriptorium"; };
    systemd.services.scriptorium = {
      description = "Scriptorium private dashboard";
      wantedBy = [ "multi-user.target" ];
      serviceConfig = hardening // {
        ExecStart = "${lib.getExe package} serve -config ${settings}";
        Restart = "on-failure";
      };
    };
    systemd.services.scriptorium-sync = {
      description = "Scriptorium calendar and Habitica synchronization";
      after = [ "network-online.target" ];
      wants = [ "network-online.target" ];
      serviceConfig = hardening // {
        Type = "oneshot";
        LoadCredential = [
          "calendar-url:${cfg.calendarURLFile}"
          "habitica-user:${cfg.habiticaUserFile}"
          "habitica-key:${cfg.habiticaKeyFile}"
        ];
        ExecStart = "${lib.getExe package} sync -config ${settings}${syncArgs}";
        TimeoutStartSec = "11min";
      };
    };
    systemd.services.scriptorium-tomorrow = lib.mkIf cfg.tomorrow.enable {
      description = "Scriptorium next-day Habitica preparation";
      after = [ "network-online.target" ];
      wants = [ "network-online.target" ];
      # Preserve host-specific mount safeguards from the existing sync unit.
      unitConfig = lib.filterAttrs (name: _: builtins.elem name [ "RequiresMountsFor" "ConditionPathIsMountPoint" ]) config.systemd.services.scriptorium-sync.unitConfig;
      serviceConfig = hardening // {
        Type = "oneshot";
        LoadCredential = [
          "calendar-url:${cfg.calendarURLFile}"
          "habitica-user:${cfg.habiticaUserFile}"
          "habitica-key:${cfg.habiticaKeyFile}"
        ];
        ExecStart = "${lib.getExe package} sync -config ${settings} -tomorrow${lib.optionalString cfg.tomorrow.apply " --apply"}";
        TimeoutStartSec = "11min";
      };
    };
    systemd.timers.scriptorium-tomorrow = lib.mkIf (cfg.timer.enable && cfg.tomorrow.enable) {
      description = "Prepare tomorrow's Habitica to-dos";
      wantedBy = [ "timers.target" ];
      timerConfig = {
        OnCalendar = "*-*-* 20:05:00 Europe/Berlin";
        Persistent = false;
        Unit = "scriptorium-tomorrow.service";
      };
    };
    systemd.services.scriptorium-habits = lib.mkIf cfg.habits.enable {
      description = "Scriptorium private Habit Observatory collection";
      after = [ "network-online.target" ];
      wants = [ "network-online.target" ];
      unitConfig = (lib.filterAttrs (name: _: builtins.elem name [ "RequiresMountsFor" "ConditionPathIsMountPoint" ]) config.systemd.services.scriptorium-sync.unitConfig) // {
        RequiresMountsFor = config.systemd.services.scriptorium-sync.unitConfig.RequiresMountsFor or "/var/lib/scriptorium";
      };
      serviceConfig = hardening // {
        Type = "oneshot";
        LoadCredential = [
          "habitica-user:${cfg.habiticaUserFile}"
          "habitica-key:${cfg.habiticaKeyFile}"
        ];
        ExecStart = "${lib.getExe package} habits -config ${settings}";
        TimeoutStartSec = "3min";
      };
    };
    systemd.timers.scriptorium-habits = lib.mkIf (cfg.habits.enable && cfg.timer.enable) {
      description = "Collect local Habit Observatory history";
      wantedBy = [ "timers.target" ];
      timerConfig = {
        OnCalendar = "*-*-* *:15,45:00 Europe/Berlin";
        OnBootSec = "3min";
        Persistent = true;
        Unit = "scriptorium-habits.service";
      };
    };
    systemd.services.scriptorium-context = {
      description = "Scriptorium read-only calendar context";
      after = [ "network-online.target" ];
      wants = [ "network-online.target" ];
      unitConfig.RequiresMountsFor = "/var/lib/scriptorium";
      serviceConfig = hardening // {
        Type = "oneshot";
        LoadCredential = [ "calendar-url:${cfg.calendarURLFile}" ];
        ExecStart = "${lib.getExe package} context -config ${settings}";
        TimeoutStartSec = "10min";
      };
    };
    systemd.timers.scriptorium-context = {
      description = "Refresh private calendar context";
      wantedBy = [ "timers.target" ];
      timerConfig = { OnBootSec = "2min"; OnCalendar = "*-*-* *:00/30:00 Europe/Berlin"; Persistent = true; Unit = "scriptorium-context.service"; };
    };
    systemd.services.scriptorium-report = lib.mkIf cfg.reports.enable {
      description = "Scriptorium private weekly report";
      after = [ "scriptorium.service" ];
      requires = [ "scriptorium.service" ];
      environment = { SCRIPTORIUM_PORT = toString cfg.port; SCRIPTORIUM_REPORT_DIR = "/var/lib/scriptorium/reports"; };
      unitConfig.RequiresMountsFor = "/var/lib/scriptorium";
      serviceConfig = hardening // {
        Type = "oneshot";
        ExecStart = "${pkgs.nodejs}/bin/node ${kompassTools}/kompass-tools.cjs report";
        TimeoutStartSec = "2min";
      };
    };
    systemd.timers.scriptorium-report = lib.mkIf cfg.reports.enable {
      description = "Generate Scriptorium weekly report";
      wantedBy = [ "timers.target" ];
      timerConfig = { OnCalendar = "Sun *-*-* 18:00:00 Europe/Berlin"; Persistent = true; Unit = "scriptorium-report.service"; };
    };
    systemd.services.scriptorium-moodactyl-import = lib.mkIf cfg.moodactylImport.enable {
      description = "Scriptorium private Moodactyl file import";
      after = [ "scriptorium.service" ];
      requires = [ "scriptorium.service" ];
      environment = { SCRIPTORIUM_PORT = toString cfg.port; MOODACTYL_FILE = cfg.moodactylImport.file; };
      unitConfig = { RequiresMountsFor = "/var/lib/scriptorium"; ConditionPathExists = cfg.moodactylImport.file; };
      serviceConfig = hardening // {
        Type = "oneshot";
        ExecStart = "${pkgs.nodejs}/bin/node ${kompassTools}/kompass-tools.cjs import";
        TimeoutStartSec = "2min";
      };
    };
    systemd.timers.scriptorium-moodactyl-import = lib.mkIf cfg.moodactylImport.enable {
      description = "Check for a private Moodactyl export";
      wantedBy = [ "timers.target" ];
      timerConfig = { OnCalendar = "*-*-* *:00/15:00 Europe/Berlin"; Persistent = true; Unit = "scriptorium-moodactyl-import.service"; };
    };
    systemd.timers.scriptorium-sync = lib.mkIf cfg.timer.enable {
      description = "Scriptorium daily sync";
      wantedBy = [ "timers.target" ];
      timerConfig = {
        OnCalendar = map (t: "*-*-* ${t}:00 Europe/Berlin") [ "05:50" "12:50" "14:50" "19:50" ];
        Persistent = true;
        Unit = "scriptorium-sync.service";
      };
    };
  };
}
