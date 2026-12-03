{ pkgs ? (
    let
      inherit (builtins) fetchTree fromJSON readFile;
      inherit ((fromJSON (readFile ./flake.lock)).nodes) nixpkgs gomod2nix;
    in
    import (fetchTree nixpkgs.locked) {
      overlays = [
        (import "${fetchTree gomod2nix.locked}/overlay.nix")
      ];
    }
  )
, buildGoApplication ? pkgs.buildGoApplication
}:

buildGoApplication {
  pname = "solar_exporter";
  version = "1.0.2";
  pwd = ./.;
  src = ./.;
  modules = ./gomod2nix.toml;

  # Go checks package paths in vendor/modules.txt. Regenerate the manifest with go mod vendor.
  postConfigure = ''
    chmod u+w vendor
    rm -f vendor/modules.txt
    cp ${./nix/vendor-modules.txt} vendor/modules.txt
  '';
}
