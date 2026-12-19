# The session starts the Ryotunes socket that RyoMarket's profile install
# ships, using the sockets.target want nix/modules/ryoku.nix declares.
{ pkgs }:

let
  # Stands in for the Ryotunes package RyoMarket installs into the user's Nix
  # profile: a socket-activated user daemon whose units ship in the package.
  fakeRyotunes = pkgs.runCommand "ryotunes-2.0.0" { } ''
    mkdir -p $out/bin $out/share/systemd/user
    cat > $out/bin/ryotunesd <<EOF
    #!${pkgs.runtimeShell}
    echo started > "\$XDG_RUNTIME_DIR/ryotunesd-ran"
    exec ${pkgs.coreutils}/bin/sleep infinity
    EOF
    cp $out/bin/ryotunesd $out/bin/ryotunes
    chmod +x $out/bin/*
    cat > $out/share/systemd/user/ryotunesd.socket <<EOF
    [Unit]
    Description=Ryotunes playback daemon socket

    [Socket]
    ListenStream=%t/ryotunes/ryotunesd.sock
    SocketMode=0600
    DirectoryMode=0700

    [Install]
    WantedBy=sockets.target
    EOF
    cat > $out/share/systemd/user/ryotunesd.service <<EOF
    [Unit]
    Description=Ryotunes playback daemon
    Requires=ryotunesd.socket

    [Service]
    ExecStart=$out/bin/ryotunesd
    EOF
  '';
in
pkgs.testers.runNixOSTest {
  name = "ryotunes-profile-socket";

  nodes.machine = { ... }: {
    # Same declaration as nix/modules/ryoku.nix (hyperionPackages.enable).
    systemd.user.targets.sockets.wants = [ "ryotunesd.socket" ];
    nix.settings.experimental-features = [ "nix-command" "flakes" ];
    users.users.alice = { isNormalUser = true; linger = true; };
    virtualisation.additionalPaths = [ fakeRyotunes ];
  };

  testScript = ''
    machine.wait_for_unit("user@1000.service")

    def user(cmd):
        return machine.succeed(
            f"su - alice -c 'XDG_RUNTIME_DIR=/run/user/1000 {cmd}'")

    # Without Ryotunes in the profile the want names a missing unit, which
    # leaves the session healthy.
    user("systemctl --user is-active sockets.target")
    state = user("systemctl --user is-system-running || true").strip()
    assert state == "running", state

    user("nix profile install ${fakeRyotunes}")
    machine.succeed("systemctl restart user@1000.service")
    machine.wait_for_unit("user@1000.service")

    # What doctor's NixOS ryotunes check asks systemd.
    wanted_by = user("systemctl --user show --property=WantedBy --value ryotunesd.socket").split()
    assert "sockets.target" in wanted_by, wanted_by
    user("systemctl --user is-active ryotunesd.socket")
    machine.succeed("test -S /run/user/1000/ryotunes/ryotunesd.sock")

    # A client connecting starts the daemon from the profile.
    user("${pkgs.socat}/bin/socat -u /dev/null UNIX-CONNECT:/run/user/1000/ryotunes/ryotunesd.sock")
    machine.wait_until_succeeds("test -e /run/user/1000/ryotunesd-ran")
    user("systemctl --user is-active ryotunesd.service")
  '';
}
