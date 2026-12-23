# Add the flake input: scriptorium.url = "path:/absolute/path/to/scriptorium";
# Add inputs.scriptorium.nixosModules.default to your system's modules.
{ ... }: {
  services.scriptorium = {
    enable = true;
    instance = "mili-library-01"; # choose once, keep stable
    calendarURLFile = "/run/secrets/scriptorium-calendar-url";
    habiticaUserFile = "/run/secrets/scriptorium-habitica-user";
    habiticaKeyFile = "/run/secrets/scriptorium-habitica-key";
    apply = false;
    deleteStale = false;
  };
}
