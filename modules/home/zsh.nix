{pkgs, ...}: let
  p = import ./palette.nix;
in {
  programs.fzf = {
    enable = true;
    enableZshIntegration = true;
  };
  programs.zsh = {
    enable = true;

    enableCompletion = true;
    autosuggestion.enable = true;
    syntaxHighlighting.enable = true;

    history = {
      size = 10000;
      save = 10000;
      path = "$HOME/.zsh_history";
      ignoreDups = true;
      ignoreSpace = true;
      share = true;
    };

    shellAliases = {
      nosleep = "systemd-inhibit --what=idle:sleep --why='manual override' sleep";
      battery = "upower -i $(upower -e | grep BAT)";
      gpu = "cat /sys/bus/pci/devices/0000:01:00.0/power/runtime_status";
      gpuwake = "cat /sys/bus/pci/devices/0000:01:00.0/power_state";
      watts = "upower -i $(upower -e | grep BAT) | grep energy-rate";
    };

    initContent = ''
      # ----- Prompt -----
      autoload -U colors && colors
      autoload -Uz vcs_info

      zstyle ':vcs_info:*' enable git
      zstyle ':vcs_info:git:*' formats ' %F{${p.blue}} %b%f'
      zstyle ':vcs_info:git:*' actionformats ' %F{${p.warning}} %b|%a%f'

          precmd() {
        vcs_info

        if [[ -n "$IN_NIX_SHELL" ]]; then
          nix_shell_info='%F{${p.blue}}❄ nix%f '
        else
          nix_shell_info=""
        fi
      }

      setopt PROMPT_SUBST
      PROMPT='$nix_shell_info%F{${p.subtextDim}}%n@%m%f %F{${p.accent}}%~%f''${vcs_info_msg_0_}
      %F{${p.subtext}}❯%f '

      # ----- Core Options -----
      setopt AUTO_CD
      setopt AUTO_PUSHD
      setopt PUSHD_IGNORE_DUPS
      setopt PUSHD_SILENT
      setopt HIST_IGNORE_DUPS
      setopt HIST_IGNORE_ALL_DUPS
      setopt HIST_FIND_NO_DUPS
      setopt HIST_REDUCE_BLANKS
      setopt SHARE_HISTORY
      setopt INTERACTIVE_COMMENTS
      setopt NO_BEEP

      # ----- Completion -----
      zstyle ':completion:*' menu select
      zstyle ':completion:*' matcher-list 'm:{a-z}={A-Za-z}'
      zstyle ':completion:*' verbose yes
      zstyle ':completion:*:descriptions' format '%F{${p.subtext}}-- %d --%f'
      zstyle ':completion:*:messages' format '%F{${p.subtext}}-- %d --%f'
      zstyle ':completion:*:warnings' format '%F{${p.subtext}}No matches found%f'
      zstyle ':completion:*' group-name ""

      # ----- Keybindings (Standard Emacs) -----
      bindkey -e

      # Bessere Wort-Navigation
      bindkey '^[[1;5C' forward-word
      bindkey '^[[1;5D' backward-word
      bindkey '^H' backward-kill-word
      bindkey '^[[3~' delete-char

      # ----- FZF Integration -----
      if command -v fzf >/dev/null 2>&1; then
        source <(${pkgs.fzf}/bin/fzf --zsh)

        # History Suche mit Ctrl + R (ersetzt die Standard-History-Suche)
        bindkey '^R' fzf-history-widget

        # Datei-Suche mit Ctrl + T (fügt Dateipfade ein)
        bindkey '^T' fzf-file-widget

        # Prozess-Suche mit Ctrl + X (sucht laufende Prozesse)
        bindkey '^X' fzf-cd-widget

        # Autosuggestion Annahme mit Ctrl + E (oder Right Arrow)
        bindkey '^E' autosuggest-accept
      fi
    '';
  };
}
