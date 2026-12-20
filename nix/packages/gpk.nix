{ lib, buildGoModule, fetchFromGitHub, installShellFiles }:

# gpk (glazepkg), the package viewer Settings reads on every distribution:
# Installed apps lists `gpk apps --json`, which needs 0.7.0 or newer. Follows
# upstream's own nix/package.nix at the tagged release.
buildGoModule (finalAttrs: {
  pname = "gpk";
  version = "0.7.1";

  src = fetchFromGitHub {
    owner = "neur0map";
    repo = "glazepkg";
    rev = "v${finalAttrs.version}";
    hash = "sha256-c89zdHe1SDxk6wxzPgMEEn8bVzFObV302ZIVjSRpKSU=";
  };

  vendorHash = "sha256-QFR5A1EvjMQZrNbiHRXo6DjRL5nyCUWRqk2AZcacfxo=";

  subPackages = [ "cmd/gpk" ];

  ldflags = [ "-s" "-w" "-X" "main.version=${finalAttrs.version}" ];

  # Nix owns the binary, so `gpk update` refuses instead of replacing it.
  tags = [ "noselfupdate" ];

  nativeBuildInputs = [ installShellFiles ];

  postInstall = ''
    installShellCompletion --cmd gpk \
      --bash <($out/bin/gpk completion bash) \
      --zsh <($out/bin/gpk completion zsh) \
      --fish <($out/bin/gpk completion fish)
  '';

  # The suite runs real package managers and reads the user's data dir.
  doCheck = false;

  meta = {
    description = "One package viewer for every package manager";
    homepage = "https://github.com/neur0map/glazepkg";
    license = lib.licenses.gpl3Only;
    mainProgram = "gpk";
    platforms = lib.platforms.linux;
  };
})
