{
  description = "milisaur dotfiles";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";

    nixpkgs-unstable.url = "github:NixOS/nixpkgs/nixos-unstable";

    home-manager.url = "github:nix-community/home-manager/release-26.11";
    home-manager.inputs.nixpkgs.follows = "nixpkgs";

    nixvim.url = "github:nix-community/nixvim/nixos-26.11";
    readest = {
      url = "git+https://github.com/readest/readest.git?submodules=1";
    };
  };

  outputs = inputs @ {
    self,
    nixpkgs,
    nixpkgs-unstable,
    home-manager,
    nixvim,
    ...
  }: let
    system = "x86_64-linux";

    pkgs = import nixpkgs {
      inherit system;
      config.allowUnfree = true;
    };

    pkgs-unstable = import nixpkgs-unstable {
      inherit system;
      config.allowUnfree = true;
    };

    mars-mips = pkgs.callPackage ./pkgs/mars-mips.nix {
      jdk8 = pkgs.jdk8;
    };

    asm-simulator = pkgs.callPackage ./pkgs/asm-simulator.nix {
      jdk21 = pkgs.jdk21;
    };

    hades = pkgs.callPackage ./pkgs/hades.nix {
      jdk8 = pkgs.jdk8;
    };

    mkHost = hostName:
      nixpkgs.lib.nixosSystem {
        inherit system;

        specialArgs = {
          inherit inputs hostName mars-mips asm-simulator hades pkgs-unstable;
        };

        modules = [
          ./hosts/${hostName}/nixos/configuration.nix

          home-manager.nixosModules.home-manager

          {
            home-manager.useGlobalPkgs = true;
            home-manager.useUserPackages = true;
            home-manager.backupFileExtension = "hm-backup";

            home-manager.extraSpecialArgs = {
              inherit inputs hostName mars-mips asm-simulator hades pkgs-unstable;
            };

            home-manager.users.mili =
              import ./hosts/${hostName}/home-manager/home.nix;
          }
        ];
      };
  in {
    formatter.${system} = pkgs.alejandra;

    nixosConfigurations = {
      ankylosaurus = mkHost "ankylosaurus";
      spinosaurus = mkHost "spinosaurus";
      serversaurus = mkHost "serversaurus";
      compsognathus = mkHost "compsognathus";
    };
  };
}
