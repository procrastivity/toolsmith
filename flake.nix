{
  # Generated from contrib/binary-flake.nix.in on the default branch by
  # contrib/promote-stable (stable, bin-vX.Y.Z; once per release) and
  # contrib/publish-unstable (unstable; once per build). Do not edit.
  description = "toolsmith unstable v0.1.2-2-g2bd737e, prebuilt binaries";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/ac62194c3917d5f474c1a844b6fd6da2db95077d";

  outputs = { self, nixpkgs }:
    let
      version = "0.1.2-2-g2bd737e";

      # Each build publishes these binaries and no others, so other
      # systems get no package here. To build from source, use the flake
      # on the default branch or at a release tag instead of this branch.
      assets = {
        x86_64-linux = { name = "toolsmith-linux-amd64"; hash = "sha256-TiYkFsvU8kmQcf0sogbArxlc8TgFPwImEp1otyRH0Rc="; };
        aarch64-darwin = { name = "toolsmith-darwin-arm64"; hash = "sha256-vGARSrRc5fr0NKKNZsoOBCS12IJ7Z2hXf8FgY1Xcg0s="; };
      };

      forEachSystem = nixpkgs.lib.genAttrs (builtins.attrNames assets);
    in
    {
      packages = forEachSystem (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          asset = assets.${system};
        in
        {
          default = pkgs.stdenvNoCC.mkDerivation {
            pname = "toolsmith";
            inherit version;
            src = pkgs.fetchurl {
              url = "https://github.com/procrastivity/toolsmith/releases/download/unstable-202612301252-2bd737e/${asset.name}";
              inherit (asset) hash;
            };
            dontUnpack = true;
            # The binary embeds its assets, so the share/ tree that the
            # source flake installs is not needed here.
            installPhase = ''
              runHook preInstall
              install -Dm755 "$src" "$out/bin/toolsmith"
              runHook postInstall
            '';
            meta = {
              mainProgram = "toolsmith";
              platforms = [ system ];
              sourceProvenance = [ nixpkgs.lib.sourceTypes.binaryNativeCode ];
            };
          };
        });

      overlays.default = final: prev: {
        "toolsmith" = self.packages.${prev.stdenv.hostPlatform.system}.default;
      };

      # BEGIN home-module
      # The Home Manager module (C4.1). It adds the package and runs
      # `toolsmith install` on each activation, so the skills always match
      # the binary. A rollback runs the activation of the old generation,
      # so it also puts back the skills of that generation. The install
      # writes the skills; the module never links them from the store
      # (C4.3).
      #
      # flake.nix and contrib/binary-flake.nix.in carry this block between
      # the same markers, and scripts/home_module_test.go keeps the two
      # copies equal.
      homeModules.default = { config, lib, pkgs, ... }:
        let
          cfg = config.programs."toolsmith";
          system = pkgs.stdenv.hostPlatform.system;
          exe = lib.getExe cfg.package;
          # One install per harness. An empty list is one plain
          # `toolsmith install`, which installs into each harness that it
          # finds on the host.
          targets = if cfg.harnesses == [ ] then [ "" ] else map (h: " ${h}") cfg.harnesses;
          install = t:
            if cfg.failOnInstallError then ''
              run ${exe} install${t}
            '' else ''
              if ! run ${exe} install${t}; then
                warnEcho "toolsmith install${t} failed. Run 'toolsmith doctor' to see why."
              fi
            '';
        in
        {
          options.programs."toolsmith" = {
            enable = lib.mkEnableOption "toolsmith, and its skills in each agent harness";
            package = lib.mkOption {
              type = lib.types.package;
              default = self.packages.${system}.default
                or (throw "toolsmith: this flake has no package for ${system}; set programs.toolsmith.package");
              defaultText = lib.literalMD "the `toolsmith` package of this flake";
              description = "The toolsmith package to install.";
            };
            harnesses = lib.mkOption {
              type = lib.types.listOf (lib.types.strMatching "[a-z0-9][a-z0-9-]*");
              default = [ ];
              example = [ "claude-code" ];
              description = ''
                The harnesses that `toolsmith install` writes the skills
                into on each activation. An empty list installs into each
                harness that toolsmith finds on the host.
              '';
            };
            failOnInstallError = lib.mkOption {
              type = lib.types.bool;
              default = false;
              description = ''
                Whether a failed `toolsmith install` stops the activation.
                The install refuses to overwrite a skill that someone
                changed. When false, the activation shows a warning and
                continues.
              '';
            };
          };

          config = lib.mkIf cfg.enable {
            home.packages = [ cfg.package ];
            home.activation."toolsmith-install" = lib.hm.dag.entryAfter [ "writeBoundary" ]
              (lib.concatMapStrings install targets);
          };
        };
      # END home-module
    };
}
