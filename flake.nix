{
  description = "Ludoplex - Warframe Overlay for Wayland";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-unstable";

    ags = {
      url = "github:aylur/ags";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    {
      self,
      nixpkgs,
      ags,
    }:
    let
      system = "x86_64-linux";
      pkgs = nixpkgs.legacyPackages.${system};

      # AGS packages for frontend
      astalPackages = with ags.packages.${system}; [
        io
        astal4
        tray
      ];

      extraPackages = astalPackages ++ [
        pkgs.libadwaita
        pkgs.libsoup_3
      ];

      # Version from git or fallback
      version = self.shortRev or self.dirtyShortRev or "dev";
    in
    {
      packages.${system} = {
        # Backend daemon and tools
        ludoplexd = pkgs.buildGoModule {
          pname = "ludoplexd";
          inherit version;
          src = ./backend;

          vendorHash = null;

          nativeBuildInputs = with pkgs; [
            pkg-config
          ];

          buildInputs = with pkgs; [
            tesseract
            leptonica
          ];

          buildPhase = ''
            runHook preBuild

            export HOME=$TMPDIR
            go build -ldflags="-s -w -X github.com/antoniosarro/ludoplex/internal/ipc.Version=${version}" -o ludoplexd ./cmd/ludoplexd
            go build -ldflags="-s -w" -o ludoplex-scan ./cmd/ludoplex-scan
            go build -ldflags="-s -w" -o ludoplex-calibrate ./cmd/ludoplex-calibrate
            go build -ldflags="-s -w" -o ludoplex-client ./cmd/ludoplex-client

            runHook postBuild
          '';

          installPhase = ''
            runHook preInstall

            mkdir -p $out/bin
            cp ludoplexd $out/bin/
            cp ludoplex-scan $out/bin/
            cp ludoplex-calibrate $out/bin/
            cp ludoplex-client $out/bin/

            runHook postInstall
          '';

          meta = with pkgs.lib; {
            description = "Ludoplex backend daemon for Warframe overlay";
            license = licenses.mit;
            platforms = platforms.linux;
            mainProgram = "ludoplexd";
          };
        };

        # Frontend UI
        ludoplex-ui = pkgs.stdenvNoCC.mkDerivation {
          pname = "ludoplex-ui";
          inherit version;
          src = ./ui;

          nativeBuildInputs = with pkgs; [
            wrapGAppsHook4
            gobject-introspection
            ags.packages.${system}.default
          ];

          buildInputs = extraPackages ++ [ pkgs.gjs ];

          buildPhase = ''
            runHook preBuild

            ags bundle app.ts ludoplex-ui

            runHook postBuild
          '';

          installPhase = ''
            runHook preInstall

            mkdir -p $out/bin
            mkdir -p $out/share/ludoplex

            cp ludoplex-ui $out/bin/
            cp -r . $out/share/ludoplex/

            runHook postInstall
          '';

          meta = with pkgs.lib; {
            description = "Ludoplex UI overlay for Warframe";
            license = licenses.mit;
            platforms = platforms.linux;
            mainProgram = "ludoplex-ui";
          };
        };

        # Combined package with launcher script
        default = pkgs.stdenvNoCC.mkDerivation {
          pname = "ludoplex";
          inherit version;

          dontUnpack = true;

          nativeBuildInputs = [ pkgs.makeWrapper ];

          buildInputs = [
            self.packages.${system}.ludoplexd
            self.packages.${system}.ludoplex-ui
            pkgs.grim
          ];

          installPhase = ''
                      mkdir -p $out/bin
                      mkdir -p $out/share/applications
                      mkdir -p $out/share/icons/hicolor/scalable/apps
                      
                      # Copy binaries from sub-packages
                      for bin in ludoplexd ludoplex-scan ludoplex-calibrate ludoplex-client; do
                        ln -s ${self.packages.${system}.ludoplexd}/bin/$bin $out/bin/$bin
                      done
                      ln -s ${self.packages.${system}.ludoplex-ui}/bin/ludoplex-ui $out/bin/ludoplex-ui
                      
                      # Create the main launcher script
                      cat > $out/bin/ludoplex << 'LAUNCHER'
            #!/usr/bin/env bash
            set -euo pipefail

            SOCKET_PATH="''${XDG_RUNTIME_DIR:-/tmp}/ludoplex.sock"
            PID_FILE="''${XDG_RUNTIME_DIR:-/tmp}/ludoplex.pid"

            cleanup() {
                if [ -f "$PID_FILE" ]; then
                    PID=$(cat "$PID_FILE")
                    kill "$PID" 2>/dev/null || true
                    rm -f "$PID_FILE"
                fi
                rm -f "$SOCKET_PATH"
            }

            trap cleanup EXIT

            # Remove stale socket if exists
            if [ -S "$SOCKET_PATH" ]; then
                rm -f "$SOCKET_PATH"
            fi

            # Start daemon in background
            ludoplexd --preload-cache &
            DAEMON_PID=$!
            echo "$DAEMON_PID" > "$PID_FILE"

            # Wait for socket to be ready
            for i in {1..50}; do
                if [ -S "$SOCKET_PATH" ]; then
                    break
                fi
                sleep 0.1
            done

            if [ ! -S "$SOCKET_PATH" ]; then
                echo "Failed to start daemon"
                exit 1
            fi

            # Start UI (this blocks until UI exits)
            ludoplex-ui

            # Cleanup happens via trap
            LAUNCHER
                      chmod +x $out/bin/ludoplex
                      
                      # Create scan trigger script (for keybind)
                      cat > $out/bin/ludoplex-trigger << 'TRIGGER'
            #!/usr/bin/env bash
            # Trigger a scan via AGS request
            exec ags request scan
            TRIGGER
                      chmod +x $out/bin/ludoplex-trigger
                      
                      # Create desktop entry
                      cat > $out/share/applications/ludoplex.desktop << DESKTOP
            [Desktop Entry]
            Name=Ludoplex
            Comment=Warframe Fissure Reward Overlay
            Exec=$out/bin/ludoplex
            Icon=ludoplex
            Type=Application
            Categories=Game;Utility;
            Keywords=warframe;overlay;fissure;
            DESKTOP

                      # Create a simple SVG icon
                      cat > $out/share/icons/hicolor/scalable/apps/ludoplex.svg << 'ICON'
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
              <circle cx="24" cy="24" r="20" fill="#7c5cff" opacity="0.9"/>
              <path d="M24 8 L32 20 L40 32 L24 28 L8 32 L16 20 Z" fill="white" opacity="0.9"/>
              <circle cx="24" cy="24" r="6" fill="#7c5cff"/>
            </svg>
            ICON
          '';

          meta = with pkgs.lib; {
            description = "Ludoplex - Warframe Fissure Reward Overlay for Wayland";
            license = licenses.mit;
            platforms = platforms.linux;
            mainProgram = "ludoplex";
          };
        };
      };

      # Home Manager module
      homeManagerModules.default =
        {
          config,
          lib,
          pkgs,
          ...
        }:
        let
          cfg = config.programs.ludoplex;
        in
        {
          options.programs.ludoplex = {
            enable = lib.mkEnableOption "Ludoplex Warframe overlay";

            package = lib.mkOption {
              type = lib.types.package;
              default = self.packages.${pkgs.system}.default;
              description = "The ludoplex package to use";
            };

            autoStart = lib.mkOption {
              type = lib.types.bool;
              default = false;
              description = "Whether to start ludoplex automatically on login";
            };

            triggerKeybind = lib.mkOption {
              type = lib.types.nullOr lib.types.str;
              default = null;
              example = "SUPER + Print";
              description = "Keybind hint for triggering scan (configure in your WM)";
            };
          };

          config = lib.mkIf cfg.enable {
            home.packages = [ cfg.package ];

            # Systemd user service for the daemon
            systemd.user.services.ludoplex = {
              Unit = {
                Description = "Ludoplex Warframe Overlay";
                PartOf = [ "graphical-session.target" ];
                After = [ "graphical-session.target" ];
              };

              Service = {
                Type = "simple";
                ExecStart = "${cfg.package}/bin/ludoplex";
                Restart = "on-failure";
                RestartSec = 5;
              };

              Install = {
                WantedBy = lib.mkIf cfg.autoStart [ "graphical-session.target" ];
              };
            };
          };
        };

      # NixOS module (for system-wide installation)
      nixosModules.default =
        {
          config,
          lib,
          pkgs,
          ...
        }:
        let
          cfg = config.programs.ludoplex;
        in
        {
          options.programs.ludoplex = {
            enable = lib.mkEnableOption "Ludoplex Warframe overlay";

            package = lib.mkOption {
              type = lib.types.package;
              default = self.packages.${pkgs.system}.default;
              description = "The ludoplex package to use";
            };
          };

          config = lib.mkIf cfg.enable {
            environment.systemPackages = [ cfg.package ];
          };
        };

      devShells.${system} = {
        default = pkgs.mkShell {
          buildInputs = [
            # AGS frontend
            (ags.packages.${system}.default.override {
              inherit extraPackages;
            })
            # Go backend
            pkgs.go
            pkgs.gopls
            pkgs.gotools
            pkgs.go-tools
            pkgs.golangci-lint

            # OCR dependencies
            pkgs.tesseract
            pkgs.leptonica

            # Build tools
            pkgs.pkg-config
            pkgs.gcc

            # Screen capture
            pkgs.grim
            pkgs.slurp
            pkgs.wlr-randr
            pkgs.wl-clipboard

            # Utilities
            pkgs.jq
            pkgs.netcat-gnu
            pkgs.entr
          ];

          shellHook = ''
            export GOPATH="$PWD/.go"
            export GOBIN="$GOPATH/bin"
            export PATH="$GOBIN:$PATH"
            export CGO_ENABLED=1
            export TESSDATA_PREFIX="${pkgs.tesseract}/share/tessdata"

            echo "Ludoplex Development Environment"
            echo "================================="
            echo ""
            echo "Commands:"
            echo "  make build          - Build everything"
            echo "  make run            - Run daemon + UI"
            echo "  make test           - Run tests"
            echo ""
          '';
        };
      };

      # Overlay for use in other flakes
      overlays.default = final: prev: {
        ludoplex = self.packages.${system}.default;
        ludoplexd = self.packages.${system}.ludoplexd;
        ludoplex-ui = self.packages.${system}.ludoplex-ui;
      };
    };
}

