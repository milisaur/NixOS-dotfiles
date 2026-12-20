{pkgs, ...}: let
  tidal = pkgs.tidal-hifi.overrideAttrs (old: {
    nativeBuildInputs =
      (old.nativeBuildInputs or [])
      ++ [
        pkgs.makeWrapper
      ];

    postFixup =
      (old.postFixup or "")
      + ''
        wrapProgram "$out/bin/tidal-hifi" \
          --add-flags "--disable-dev-shm-usage"
      '';
  });
in {
  home.packages = [tidal];
}
