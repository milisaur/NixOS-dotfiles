{
  pkgs,
  mars-mips,
  asm-simulator,
  hades,
  ...
}: {
  home.packages = with pkgs; [
    # Git
    git
    gh
    lazygit

    # Security
    gnupg
    gnome-keyring
    seahorse

    # CLI tools
    bat
    btop
    fd
    file
    fzf
    jq
    nano
    ripgrep
    tree
    yazi
    zoxide

    # Network
    bind
    curl
    wget

    # System tools
    brightnessctl
    libnotify
    parted
    playerctl
    usbutils
    wev

    (writeShellApplication {
      name = "tresor";
      runtimeInputs = [cryptomator-cli];
      text = ''
        mkdir -p "$HOME/tresor"
        read -rsp "Passwort: " pw
        echo
        printf '%s\n' "$pw" | cryptomator-cli unlock \
          --password:stdin \
          --mounter=org.cryptomator.frontend.fuse.mount.LinuxFuseMountProvider \
          --mountPoint="$HOME/tresor" \
          "$HOME/Nextcloud/tresor"
      '';
    })

    # Archives
    unzip
    zip

    # Media
    ffmpeg
    imagemagick
    imv
    poppler
    ueberzugpp

    # Nix
    alejandra

    # Rust
    rustc
    cargo
    rustfmt
    clippy

    # Go
    go
    gopls
    gotools
    golangci-lint

    # Python
    python3
    pyright

    # Java
    jdk25
    maven

    # Web development
    nodejs_24
    wrangler

    # Computer science
    asm-simulator
    hades
    mars-mips

    # Studying and writing
    anki
    texliveFull
    texstudio
    freeplane

    # Compatibility
    steam-run
  ];

  programs.direnv = {
    enable = true;
    nix-direnv.enable = true;
  };
}
