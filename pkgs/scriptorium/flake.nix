{
  description = "Scriptorium — private calendar and Habitica companion";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";
  outputs = { self, nixpkgs }: let
    systems = [ "x86_64-linux" "aarch64-linux" ];
    eachSystem = nixpkgs.lib.genAttrs systems;
  in {
    packages = eachSystem (system: let pkgs = import nixpkgs { inherit system; }; in {
      default = pkgs.buildGoModule {
        pname = "scriptorium";
        version = "0.2.2";
        src = pkgs.lib.cleanSource self;
        vendorHash = null;
        env.CGO_ENABLED = "1";
        doCheck = true;
        nativeCheckInputs = [ pkgs.nodejs ];
        postCheck = "node --test tests/*.test.cjs";
        meta.mainProgram = "scriptorium";
      };
    });
    checks = eachSystem (system: { build = self.packages.${system}.default; });
    nixosModules.default = import ./nix/module.nix self;
    devShells = eachSystem (system: let pkgs = import nixpkgs { inherit system; }; in {
      default = pkgs.mkShell { packages = [ pkgs.go pkgs.gcc pkgs.git ]; };
    });
  };
}
