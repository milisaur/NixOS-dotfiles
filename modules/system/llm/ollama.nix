{
  config,
  lib,
  pkgs,
  ...
}: let
  cfg = config.milisaur.llm;
in {
  config = lib.mkIf cfg.enable {
    services.ollama = {
      enable = true;
      package =
        {
          cpu = pkgs.ollama;
          cuda = pkgs.ollama-cuda;
          vulkan = pkgs.ollama-vulkan;
        }
        .${
          cfg.backend
        };
      host = "127.0.0.1";
      port = 11434;
      openFirewall = false;

      loadModels = cfg.models;
      syncModels = cfg.syncModels;

      environmentVariables =
        {
          OLLAMA_NUM_PARALLEL = "1";
          OLLAMA_MAX_LOADED_MODELS = "1";
          OLLAMA_CONTEXT_LENGTH = toString cfg.contextLength;
          OLLAMA_KEEP_ALIVE = "5m";
        }
        // lib.optionalAttrs (cfg.backend == "vulkan") {
          OLLAMA_VULKAN = "1";
        };
    };
  };
}
