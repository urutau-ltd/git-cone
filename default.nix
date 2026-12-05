# git-cone
#
# SPDX-License-Identifier: MIT
# Copyright © 2026 Urutau-Ltd

{ lib
, buildGoModule
, commit ? "unknown"
, date ? "unknown"
, versionOverride ? null
}:

let
  # Keep the package version in lockstep with the newest changelog heading.
  # Release procedure: add the new "## vX.Y.Z" section, then bump vendorHash
  # only when go.mod/go.sum changed.
  lines = lib.splitString "\n" (builtins.readFile ./CHANGELOG.md);
  heading = lib.findFirst (line: lib.hasPrefix "## v" line) null lines;
  changelogVersion =
    if heading == null
    then "unstable"
    else
      let
        match = builtins.match "## v([0-9]+\\.[0-9]+\\.[0-9]+).*" heading;
      in
      if match == null then "unstable" else builtins.head match;
in
buildGoModule rec {
  pname = "git-cone";
  version = if versionOverride == null then changelogVersion else versionOverride;

  src = lib.cleanSourceWith {
    src = lib.cleanSource ./.;
    filter = path: _type:
      let
        base = baseNameOf path;
      in
      !(lib.elem base [
        ".gocache"
        ".repos"
        ".ssh"
        "data"
        "dist"
        "result"
      ]);
  };

  vendorHash = "sha256-6h4X+lWplN8o+Qe3NlGfETKdvpoxT4scx8+brLgwEfQ=";

  subPackages = [
    "cmd/cone"
    "cmd/soft"
  ];

  ldflags = [
    "-s"
    "-w"
    "-X main.Version=${version}"
    "-X main.CommitSHA=${commit}"
    "-X main.CommitDate=${date}"
  ];

  # The full suite binds local ports and exercises SQLite state.  Run it from
  # the dev shell with `make test` / `make test-all`; package builds stay
  # hermetic and fast.
  doCheck = false;

  meta = with lib; {
    description = "Security-hardened hard fork of soft-serve";
    longDescription = ''
      git-cone keeps the soft-serve SSH-native TUI, smart HTTP and LFS support,
      and adds strict mode, audit and repository-integrity commands, hardened
      SSH defaults, and optional Gotify notifications.
    '';
    homepage = "https://github.com/urutau-ltd/git-cone";
    license = licenses.mit;
    mainProgram = "cone";
    platforms = platforms.linux ++ platforms.darwin;
  };
}
