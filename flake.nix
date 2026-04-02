{
  description = "ammu - audio metadata management utility";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{flake-parts, ...}:
    flake-parts.lib.mkFlake {inherit inputs;} {
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];

      perSystem = {
        self',
        pkgs,
        ...
      }: let
        version = pkgs.lib.fileContents ./VERSION;
      in {
        packages.ammu = pkgs.buildGoModule {
          pname = "ammu";
          inherit version;
          src = ./.;

          vendorHash = null;

          subPackages = ["cmd/ammu"];

          ldflags = [
            "-X main.version=${version}"
          ];

          meta = {
            description = "Audio metadata management utility";
            homepage = "https://github.com/thatsneat-dev/ammu";
            license = pkgs.lib.licenses.mit;
            mainProgram = "ammu";
            platforms = pkgs.lib.platforms.unix;
          };
        };

        packages.default = self'.packages.ammu;

        devShells.default = pkgs.mkShellNoCC {
          packages = with pkgs; [
            go
            gopls
            gofumpt
            gotools
            golangci-lint
            govulncheck
            ffmpeg
            alejandra
            statix
            deadnix
          ];
        };

        apps.ammu = {
          type = "app";
          program = "${self'.packages.ammu}/bin/ammu";
          meta.description = "Audio metadata management utility";
        };

        apps.default = self'.apps.ammu;

        checks = {
          formatting = pkgs.runCommand "check-formatting" {
            nativeBuildInputs = with pkgs; [alejandra];
            src = ./.;
          } ''
            cd $src
            alejandra -c . 2>&1
            touch $out
          '';

          statix = pkgs.runCommand "check-statix" {
            nativeBuildInputs = with pkgs; [statix];
            src = ./.;
          } ''
            cd $src
            statix check .
            touch $out
          '';

          deadnix = pkgs.runCommand "check-deadnix" {
            nativeBuildInputs = with pkgs; [deadnix];
            src = ./.;
          } ''
            cd $src
            deadnix -f .
            touch $out
          '';
        };
      };
    };
}
