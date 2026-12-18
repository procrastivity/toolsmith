{
  # Generated from contrib/binary-flake.nix.in on the default branch by
  # contrib/promote-stable (stable, bin-vX.Y.Z; once per release) and
  # contrib/publish-unstable (unstable; once per build). Do not edit.
  description = "toolsmith unstable v0.0.14-10-g321fdc9, prebuilt binaries";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/ac62194c3917d5f474c1a844b6fd6da2db95077d";

  outputs = { self, nixpkgs }:
    let
      version = "0.0.14-10-g321fdc9";

      # Each build publishes these binaries and no others, so other
      # systems get no package here. To build from source, use the flake
      # on the default branch or at a release tag instead of this branch.
      assets = {
        x86_64-linux = { name = "toolsmith-linux-amd64"; hash = "sha256-3wp+ikVlsoeHNCO4/bSeqQ72qgECkjA6dIXV1Kb8p0c="; };
        aarch64-darwin = { name = "toolsmith-darwin-arm64"; hash = "sha256-SMHSWeqQCCwj5RTeRffWjJm75hqHbpgrb4nNJtgRN1k="; };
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
              url = "https://github.com/procrastivity/toolsmith/releases/download/unstable-202612181122-321fdc9/${asset.name}";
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
        "toolsmith" = self.packages.${prev.system}.default;
      };
    };
}
