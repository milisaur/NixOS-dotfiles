{
  config,
  lib,
  ...
}: let
  cfg = config.milisaur.llm;
in {
  config = lib.mkIf (cfg.enable && cfg.webui.enable) {
    services.open-webui = {
      enable = true;
      host = "127.0.0.1";
      port = 8080;

      environment = {
        OLLAMA_BASE_URL = "http://127.0.0.1:${toString config.services.ollama.port}";
        ENABLE_OPENAI_API = "False";
        SCARF_NO_ANALYTICS = "True";
        DO_NOT_TRACK = "True";
        ANONYMIZED_TELEMETRY = "False";
      };
    };

    nixpkgs.overlays = [
      (final: prev: {
        pythonPackagesExtensions =
          prev.pythonPackagesExtensions
          ++ [
            (python-final: python-prev: {
              fpdf2 = python-prev.fpdf2.overridePythonAttrs (old: {
                disabledTests =
                  (old.disabledTests or [])
                  ++ [
                    "test_image_with_explicit_dimensions"
                  ];
              });
            })
          ];
      })
    ];
  };
}
