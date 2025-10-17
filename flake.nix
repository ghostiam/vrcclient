{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";

    # For upgrade use `nix flake update <inputs name>`
    go-enum = {
      # https://github.com/abice/go-enum
      url = "github:abice/go-enum";
      flake = false;
    };
    golangci-lint = {
      # https://github.com/golangci/golangci-lint
      type = "github";
      owner = "golangci";
      repo = "golangci-lint";
      #      rev = "2f6a2f41948d57d4d837a8c89c071f739d5434e6";
      ref = "v2.5.0";
      flake = false;
    };
  };

  outputs =
    inputs@{
      nixpkgs,
      flake-utils,
      ...
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        golangci-lint_version = "2.5.0";

        pkgs = import nixpkgs { inherit system; };
        go = pkgs.go_1_25;
        buildGoModule = pkgs.buildGoModule.override { inherit go; };

        go-enum = buildGoModule rec {
          pname = "go-enum";
          version = "${src.shortRev}-${src.lastModifiedDate}";
          src = inputs.go-enum;
          vendorHash = "sha256-zHfFMnCa/fv/FtXVOh4LumMt5hr/svhvDa1rQKk8oXI=";

          ldflags = [
            "-s"
            "-X main.goVersion=${go.version}"
            "-X main.version=${version}"
            "-X main.commit=${src.shortRev}"
            "-X main.date=${src.lastModifiedDate}"
            "-extldflags '-static'"
          ];
        };
        golangci-lint = buildGoModule rec {
          pname = "golangci-lint";
          version = "${golangci-lint_version}";
          src = inputs.golangci-lint;
          vendorHash = "sha256-QEYbFz7SJxLMblkNqaRLDn/PO+mtSPvNYiEUmZh0sLQ=";

          subPackages = [ "cmd/golangci-lint" ];

          nativeBuildInputs = [ pkgs.installShellFiles ];

          ldflags = [
            "-s"
            "-X main.goVersion=${go.version}"
            "-X main.version=${version}"
            "-X main.commit=${src.shortRev}"
            "-X main.date=${src.lastModifiedDate}"
          ];

          postInstall = ''
            for shell in bash zsh fish; do
              HOME=$TMPDIR $out/bin/golangci-lint completion $shell > golangci-lint.$shell
              installShellCompletion golangci-lint.$shell
            done
          '';
        };

        buildInputs = with pkgs; [
          bashInteractive
          go
          go-enum
          golangci-lint
        ];

        defaultShellHook = ''
          export SHELL="${pkgs.bashInteractive}/bin/bash"

          export FLAKE_ROOT="$(nix flake metadata | grep 'Resolved URL' | awk '{print $3}' | sed 's/^path://' | sed 's/^git+file:\/\///')"
          export HISTFILE="$FLAKE_ROOT/.nix_bash_history"

          export GOROOT="${go}/share/go"
          # Only if in docker:
          if [ -f /.dockerenv ]; then
            export GOCACHE="''${GOCACHE:-''${PWD}/.go/cache}"
            export GOPATH="''${GOPATH:-''${PWD}/.go/path}"
          fi
        '';
      in
      {
        # run: `nix develop`
        devShells = {
          default = pkgs.mkShell {
            inherit buildInputs;
            shellHook = defaultShellHook;
          };

          # run: `nix develop .#generate`
          generate = pkgs.mkShell {
            inherit buildInputs;

            shellHook = pkgs.lib.concatLines [
              defaultShellHook
              ''
                make generate
                exit 0
              ''
            ];
          };

          # run: `nix develop .#check`
          check = pkgs.mkShell {
            inherit buildInputs;

            shellHook = pkgs.lib.concatLines [
              defaultShellHook
              ''
                make check
                exit 0
              ''
            ];
          };

          # run: `nix develop .#check-local`
          check-local = pkgs.mkShell {
            inherit buildInputs;

            shellHook = pkgs.lib.concatLines [
              defaultShellHook
              ''
                make check-local
                exit 0
              ''
            ];
          };
        };
      }
    );
}
