{ pkgs }:

pkgs.buildGoModule rec {
  pname = "prowl";
  version = "0.17.3";

  src =
    pkgs.fetchFromGitHub {
      owner = "neur0map";
      repo = "prowl";
      rev = "173fc779b17008a1a0d495313eaf2ba31c185103";
      hash = "sha256-BGrO4W8CR/sTWWAWKDbHZQETy+34R1cTZTdZ1cngSVU=";
    };

  vendorHash = "sha256-EB+usU80HUIdhzg1MXAj/2uE/bOKqWVyX4A9Xk9NVUs=";

  # sqlite-vec includes <sqlite3.h> during CGO compilation.
  #
  # Prowl's go-sqlite3 dependency still builds its own bundled SQLite
  # amalgamation, so this is header availability only — we deliberately
  # do not link Prowl against Nixpkgs' libsqlite3.
  buildInputs = [
    pkgs.sqlite
  ];

  # Prowl uses SQLite FTS5 through CGO. buildGoModule enables
  # CGO by default on this platform; do not duplicate CGO_ENABLED
  # as a top-level derivation attribute.
  tags = [
    "sqlite_fts5"
  ];

  # Oni and the CLI run this binary as prowl.
  subPackages = [
    "cmd/prowl"
  ];

  # Immutable Nix builds must never self-update into the store.
  ldflags = [
    "-s"
    "-w"
    "-X main.version=v${version}"
    "-X main.commit=${src.rev}"
    "-X main.managedBy=nix"
  ];

  meta = {
    description =
      "Local code-intelligence engine that Ryoku Oni drives for project indexing";

    homepage =
      "https://github.com/neur0map/prowl";

    mainProgram =
      "prowl";

    platforms =
      pkgs.lib.platforms.linux;
  };
}
