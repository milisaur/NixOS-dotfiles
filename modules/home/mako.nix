{...}: let
  p = import ./palette.nix;
in {
  services.mako = {
    enable = true;

    settings = {
      background-color = "${p.bg}dd";
      text-color = p.text;
      border-color = p.accent;

      border-size = 2;
      border-radius = 12;

      padding = "12";
      margin = "12";

      default-timeout = 5000;

      font = "${p.font} 11";

      icons = 1;
      max-icon-size = 32;

      "app-name=uniraum" = {
        background-color = "${p.bg}d9";
        border-color = p.blue;
        border-radius = 0;
        padding = "16,32";
        text-alignment = "center";
        format = "<span color='${p.subtext}' letter_spacing='6144'>%s</span>\\n<span size='xx-large' weight='bold'>%b</span>";
      };

      "mode=do-not-disturb" = {
        invisible = 1;
      };
    };
  };
}
