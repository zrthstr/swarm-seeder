{
  description = "swarm-seeder: seed weakly-seeded torrents from a swarm-health manifest";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (pkgs: rec {
        swarmseed = pkgs.buildGoModule {
          pname = "swarmseed";
          version = "0.1.0";
          src = self;
          vendorHash = null;
          subPackages = [ "cmd/swarmseed" ];
          env.CGO_ENABLED = "0";
          ldflags = [ "-s" "-w" ];
          meta = {
            description = "Seed weakly-seeded torrents from a swarm-health manifest";
            mainProgram = "swarmseed";
          };
        };
        default = swarmseed;
      });

      nixosModules.swarmseed = import ./nix/module.nix self;
      nixosModules.default = self.nixosModules.swarmseed;

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell { packages = [ pkgs.go pkgs.gopls ]; };
      });
    };
}
