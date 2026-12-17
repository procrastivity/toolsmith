{
  # Generated from contrib/binary-flake.nix.in on main by
  # contrib/promote-stable (stable, bin-vX.Y.Z; once per release) and
  # contrib/publish-unstable (unstable; once per build). Do not edit.
  description = "toolsmith unstable v0.0.13-10-gced829b, prebuilt binaries";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/ac62194c3917d5f474c1a844b6fd6da2db95077d";

  outputs = { self, nixpkgs }:
    let
      version = "0.0.13-10-gced829b";

      # Each build publishes these binaries and no others, so other
      # systems get no package here. To build from source, use the flake
      # on main or at a release tag instead of this branch.
      assets = {
        x86_64-linux = { name = "toolsmith-linux-amd64"; hash = "sha256-vT6w3Y6MiXggjHYR1trjgVOyTOLh6UK+Xzqp7OE8EUY="; };
        aarch64-darwin = { name = "toolsmith-darwin-arm64"; hash = "sha256-B1wMTz5YNp3halPcZFJQVmOxgoCiiw4e1sbMT+57yNU="; };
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
              url = "https://github.com/procrastivity/toolsmith/releases/download/unstable-202612171143-ced829b/${asset.name}";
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
