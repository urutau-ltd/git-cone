{
  description = "git-cone - a security-hardened hard fork of soft-serve";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
      pkgsFor = system: nixpkgs.legacyPackages.${system};
    in
    {
      packages = forAllSystems (system:
        let
          pkgs = pkgsFor system;
        in
        {
          git-cone = pkgs.callPackage ./default.nix {
            commit = self.shortRev or self.dirtyShortRev or "unknown";
            date = self.lastModifiedDate or "unknown";
          };
          default = self.packages.${system}.git-cone;
        });

      apps = forAllSystems (system: {
        git-cone = {
          type = "app";
          program = "${self.packages.${system}.git-cone}/bin/cone";
        };
        default = self.apps.${system}.git-cone;
      });

      devShells = forAllSystems (system:
        let
          pkgs = pkgsFor system;
        in
        {
          default = pkgs.mkShell {
            inputsFrom = [ self.packages.${system}.git-cone ];
            packages = with pkgs; [
              go
              gopls
              gotools
              golangci-lint
              govulncheck
              gofumpt
              git
              git-lfs
              openssh
              sqlite
              curl
              jq
              gnumake
            ];
          };
        });
    };
}
