# Ryoport's buildInputs with the libx11 family under its renamed attributes.
# Ryoport's flake lists xorg.libX11 and friends, which nixpkgs deprecated, so
# every evaluation of its derivation printed six warnings. These are the same
# packages; keep the list in step with Ryoport's flake.nix when bumping it.
pkgs: with pkgs; [
  wayland
  libxkbcommon
  libGL
  libglvnd
  vulkan-headers
  vulkan-loader
  libx11
  libxcursor
  libxfixes
  libxi
  libxrandr
  libxcb
]
