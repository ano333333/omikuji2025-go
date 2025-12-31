{
  description = "Go backend server for omikuji2025";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            gotools
            go-tools
            sqlite
          ];

          shellHook = ''
            echo "Go development environment loaded"
            echo "Go version: $(go version)"
            echo "SQLite version: $(sqlite3 --version)"
            echo ""
            echo "Available commands:"
            echo "  nix run . -- Run the server"
            echo "  go run . -- Run directly with go"
            echo "  go build -- Build the binary"
          '';
        };

        packages.default = pkgs.buildGoModule {
          pname = "omikuji2025-go";
          version = "0.1.0";
          src = ./.;

          vendorHash = null;

          meta = with pkgs.lib; {
            description = "Go backend server for omikuji2025";
            license = licenses.mit;
          };
        };

        apps.default = {
          type = "app";
          program = "${self.packages.${system}.default}/bin/omikuji2025-go";
        };
      }
    );
}
