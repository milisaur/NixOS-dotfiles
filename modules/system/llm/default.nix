{lib, ...}: {
  imports = [
    ./ollama.nix
    ./webui.nix
    ./lumo.nix
  ];

  options.milisaur.llm = {
    enable = lib.mkEnableOption "local LLMs with Ollama";

    backend = lib.mkOption {
      type = lib.types.enum ["cpu" "cuda" "vulkan"];
      default = "cpu";
      description = "Hardware backend Ollama runs on.";
    };

    models = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["llama3.2:3b"];
      description = "Models Ollama downloads automatically after starting.";
    };

    syncModels = lib.mkEnableOption "removing every model that is not listed in models";

    contextLength = lib.mkOption {
      type = lib.types.ints.positive;
      default = 4096;
      description = "Default context length in tokens.";
    };

    webui.enable = lib.mkEnableOption "Open WebUI on 127.0.0.1:8080";

    lumo.enable = lib.mkEnableOption "the Lumo desktop app";
  };
}
