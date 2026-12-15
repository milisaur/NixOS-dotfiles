{
  lib,
  pkgs,
  ...
}: let
  pwJack = pkg:
    pkgs.symlinkJoin {
      name = "${pkg.pname or pkg.name}-pw-jack";
      paths = [pkg];
      nativeBuildInputs = [pkgs.makeWrapper];
      postBuild = ''
        for f in $out/bin/*; do
          wrapProgram "$f" --prefix LD_LIBRARY_PATH : ${pkgs.pipewire.jack}/lib
        done
      '';
    };
  lmms = pwJack pkgs.lmms;
  ardour = pwJack pkgs.ardour;
in {
  security.rtkit.enable = true;

  services.pipewire = {
    enable = true;
    alsa.enable = true;
    alsa.support32Bit = true;
    pulse.enable = true;
    jack.enable = true;

    extraConfig.pipewire."92-music" = {
      "context.properties" = {
        "default.clock.rate" = 48000;
        "default.clock.allowed-rates" = [44100 48000 96000];
        "default.clock.quantum" = 256;
        "default.clock.min-quantum" = 64;
        "default.clock.max-quantum" = 1024;
      };
    };
  };

  security.pam.loginLimits = [
    {
      domain = "@audio";
      item = "memlock";
      type = "-";
      value = "unlimited";
    }
    {
      domain = "@audio";
      item = "rtprio";
      type = "-";
      value = "95";
    }
    {
      domain = "@audio";
      item = "nofile";
      type = "soft";
      value = "99999";
    }
    {
      domain = "@audio";
      item = "nofile";
      type = "hard";
      value = "99999";
    }
  ];

  users.users.mili.extraGroups = ["audio"];

  environment.variables = let
    pluginPath = format:
      (lib.makeSearchPath format [
        "$HOME/.nix-profile/lib"
        "/run/current-system/sw/lib"
        "/etc/profiles/per-user/$USER/lib"
      ])
      + ":$HOME/.${format}";
  in {
    LV2_PATH = pluginPath "lv2";
    VST_PATH = pluginPath "vst";
    VST3_PATH = pluginPath "vst3";
    LADSPA_PATH = pluginPath "ladspa";
    DSSI_PATH = pluginPath "dssi";
    CLAP_PATH = pluginPath "clap";
  };

  environment.systemPackages = with pkgs; [
    lmms
    ardour
    musescore
    qpwgraph
    carla
    pipewire.jack

    surge-xt
    odin2
    dexed
    zynaddsubfx
    geonkick
    drumgizmo

    lsp-plugins
    x42-plugins
    dragonfly-reverb
    calf

    audacity
  ];
}
