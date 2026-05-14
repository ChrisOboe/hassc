{
  description = "hassc — Home Assistant Sensor/Control";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        src = ./.;
      in
      {
        packages.default = pkgs.buildGoModule {
          pname = "hassc";
          version = "0.1.0";
          inherit src;
          vendorHash = null;
        };

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go
            gopls
            golangci-lint
            nixpkgs-fmt
            statix
          ];
        };

        checks = {
          golangci-lint = pkgs.runCommand "hassc-golangci-lint"
            {
              nativeBuildInputs = [ pkgs.go pkgs.golangci-lint ];
              inherit src;
            }
            ''
              export HOME=$TMPDIR
              export CGO_ENABLED=0
              cd "$src"
              golangci-lint run ./...
              mkdir -p $out
              echo "lint ok" > $out/result
            '';

          nixfmt = pkgs.runCommand "hassc-nixfmt"
            {
              nativeBuildInputs = [ pkgs.nixpkgs-fmt ];
              inherit src;
            }
            ''
              nixpkgs-fmt --check "$src"/*.nix
              mkdir -p $out
              echo "fmt ok" > $out/result
            '';

          statix = pkgs.runCommand "hassc-statix"
            {
              nativeBuildInputs = [ pkgs.statix ];
              inherit src;
            }
            ''
              statix check "$src"
              mkdir -p $out
              echo "statix ok" > $out/result
            '';

          gotest = pkgs.buildGoModule {
            pname = "hassc-tests";
            version = "0.1.0";
            inherit src;
            vendorHash = null;
            doCheck = true;
            checkPhase = ''
              go test -mod=vendor -coverprofile=$TMPDIR/cover.out ./...
              go tool cover -func=$TMPDIR/cover.out
            '';
            installPhase = "mkdir -p $out";
          };
        };
      });
}
