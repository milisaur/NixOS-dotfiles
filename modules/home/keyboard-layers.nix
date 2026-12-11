{
  pkgs,
  lib,
  ...
}: let
  p = import ./palette.nix;

  settings = builtins.toJSON {
    xkbcommon = "${pkgs.libxkbcommon}/lib/libxkbcommon.so.0";
    layout = "de";
    variant = "neo_qwertz";
    name = "NeoQwertz";
    colors = lib.filterAttrs (_: builtins.isString) p;
  };

  script = pkgs.writers.writePython3 "kbd-layers" {
    libraries = [pkgs.python3Packages.pygobject3];
    flakeIgnore = ["E501" "W503" "E203" "E402"];
  } (lib.replaceStrings ["@config@"] [settings] (builtins.readFile ./keyboard-layers/layers.py));

  kbd-layers = pkgs.stdenvNoCC.mkDerivation {
    pname = "kbd-layers";
    version = "1.0";
    dontUnpack = true;
    nativeBuildInputs = [pkgs.wrapGAppsHook4 pkgs.gobject-introspection];
    buildInputs = [pkgs.gtk4];
    installPhase = ''
      install -Dm755 ${script} $out/bin/kbd-layers
    '';
  };

  kbd-layers-toggle = pkgs.writeShellScriptBin "kbd-layers-toggle" ''
    if hyprctl clients | grep -q "class: dev.milisaur.KbdLayers"; then
      hyprctl dispatch 'hl.dsp.window.close({ window = "class:^(dev.milisaur.KbdLayers)$" })'
    else
      ${kbd-layers}/bin/kbd-layers "$@"
    fi
  '';
in {
  home.packages = [kbd-layers kbd-layers-toggle];

  wayland.windowManager.hyprland = {
    settings.window_rule = [
      {
        match.class = "^(dev.milisaur.KbdLayers)$";
        float = true;
        center = true;
        border_size = 0;
        rounding = 18;
      }
    ];

    extraConfig = ''
      hl.bind("SUPER + B", hl.dsp.exec_cmd("kbd-layers-toggle"))
      hl.bind("SUPER + SHIFT + B", hl.dsp.exec_cmd("kbd-layers-toggle 4"))
    '';
  };
}
