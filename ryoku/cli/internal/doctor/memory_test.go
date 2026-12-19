package doctor

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"ryoku-cli/internal/host"
)

func memoryFixture(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("testdata", "memory", name)
}

func TestParseMeminfoFixture(t *testing.T) {
	raw, err := os.ReadFile(memoryFixture(t, "meminfo"))
	if err != nil {
		t.Fatal(err)
	}
	values := parseMeminfo(string(raw))
	want := map[string]uint64{
		"MemTotal":     16384000,
		"MemAvailable": 6291456,
		"SwapTotal":    12582912,
		"SwapFree":     10485760,
	}
	for key, value := range want {
		if values[key] != value {
			t.Errorf("%s = %d, want %d", key, values[key], value)
		}
	}
}

func TestParseSwapDevicesFixture(t *testing.T) {
	raw, err := os.ReadFile(memoryFixture(t, "swaps"))
	if err != nil {
		t.Fatal(err)
	}
	devices := parseSwapDevices(string(raw))
	if len(devices) != 2 {
		t.Fatalf("got %d swap devices, want 2", len(devices))
	}
	if devices[0].name != "/dev/zram0" || devices[0].sizeKiB != 8388608 || devices[0].usedKiB != 1048576 {
		t.Errorf("zram device = %+v", devices[0])
	}
}

func TestParseMemoryEventsFixture(t *testing.T) {
	raw, err := os.ReadFile(memoryFixture(t, "memory.events"))
	if err != nil {
		t.Fatal(err)
	}
	values := parseMemoryEvents(string(raw))
	if values["oom"] != 2 || values["oom_kill"] != 1 || values["high"] != 12 {
		t.Errorf("memory events = %#v", values)
	}
}

func TestCgroupProcessesFixture(t *testing.T) {
	root := memoryFixture(t, "")
	processes := cgroupProcesses(filepath.Join(root, "cgroup"), filepath.Join(root, "proc"))
	want := []memoryProcess{
		{pid: 101, name: "qs", rssKiB: 921600},
		{pid: 505, ppid: 101, name: ".quickshell-wra", rssKiB: 890880,
			cmdline: "/nix/store/jskiy4kirrfzlj2qvy3ap97ng5jlx8ik-quickshell-0.3.0/bin/quickshell\x00-c\x00shell\x00"},
		{pid: 202, name: "electron", rssKiB: 524288},
		{pid: 303, name: "python3", rssKiB: 65536},
		{pid: 404, name: "ryoku-shell", rssKiB: 16384},
	}
	if !reflect.DeepEqual(processes, want) {
		t.Fatalf("processes = %#v, want %#v", processes, want)
	}
	apps := userAppsInShell(processes, 0)
	if len(apps) != 1 || apps[0].name != "electron" {
		t.Fatalf("user apps = %#v, want electron only", apps)
	}
	if got := memoryProcessList(processes, 2); got != "qs 900 MiB, quickshell 870 MiB" {
		t.Errorf("top RSS = %q", got)
	}
}

func TestLooksLikeUserApp(t *testing.T) {
	tests := []struct {
		name    string
		userApp bool
	}{
		{name: "qs"},
		{name: "quickshell"},
		{name: "ryoku-shell"},
		{name: "ryogami"},
		{name: "ryogami-live"},
		{name: "wl-clip-persist"},
		{name: "python3"},
		{name: "python3.13"},
		{name: "adb"},
		{name: "cliphist"},
		{name: "flock"},
		{name: "bash"},
		{name: "sh"},
		{name: "sleep"},
		{name: "dbus-monitor"},
		{name: "ryoku"},
		{name: "lspci"},
		{name: "grep"},
		{name: "cava", userApp: true},
		{name: "inotifywait", userApp: true},
		{name: "electron", userApp: true},
		{name: "firefox", userApp: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := looksLikeUserApp(test.name); got != test.userApp {
				t.Errorf("looksLikeUserApp(%q) = %t, want %t", test.name, got, test.userApp)
			}
		})
	}
}

func TestShellMemoryHelperMatchesShellWatchers(t *testing.T) {
	joined := func(argv ...string) string {
		return strings.Join(append(append([]string{}, argv...), ""), "\x00") + "\x00"
	}
	helpers := [][]string{
		{"python3", "-u", "-c", "# ryoku-python kb_locks watcher\nimport sys\n"},
		{"python3", "-u", "/home/u/.local/state/ryoku/store/unpacked/barstyles/iris/0f3a/qml/inir/scripts/daemon/keyboard_lock_state_daemon.py"},
		{"sh", "/home/u/.local/state/ryoku/store/unpacked/subshells/caelestia/9b1c/qml/scripts/poll.sh"},
		{"python3", "-u", "-c", "import glob\nlast_caps = read_sysfs(\"/sys/class/leds/*capslock*/brightness\")\n"},
		{"bash", "/home/u/.config/quickshell/shell/watchers/kb_locks.sh", "watch"},
		{"inotifywait", "-m", "-e", "modify", "/home/u/.cache/ryoku/python/recording"},
		{"cava", "-p", "/run/user/1000/ryoku-cava-101.conf"},
		{"/usr/bin/journalctl", "--quiet", "--no-pager", "--follow", "--lines=0", "--output=json", "MESSAGE_ID=fc2e22bc6ee647b6b90729ab34a250b1", "SYSLOG_IDENTIFIER=systemd-coredump", "COREDUMP_UID=1000"},
		{"pactl", "subscribe"},
		{"/usr/bin/pw-record", "--target", "68", "--rate", "48000", "--channels", "1", "--format", "s16", "--raw", "-"},
		{"pw-record", "--raw", "--rate", "16000", "--channels", "1", "--format", "s16", "-"},
		{"udevadm", "monitor", "--udev", "--subsystem-match=usb/usb_device", "--subsystem-match=block"},
	}
	for _, argv := range helpers {
		if !isShellMemoryHelper(joined(argv...)) {
			t.Errorf("doctor misses the shell helper %q", argv[0]+" "+argv[len(argv)-1])
		}
	}
	notHelpers := [][]string{
		{"python3", "-m", "http.server"},
		{"bash", "-c", "sleep 1"},
		{"inotifywait", "-m", "/home/u/projects"},
		{"cava"},
		{"journalctl", "-f", "-u", "nginx"},
		{"pactl", "list", "sinks"},
		{"pw-record", "take.wav"},
		{"pw-record", "--raw", "take.pcm"},
	}
	for _, argv := range notHelpers {
		if isShellMemoryHelper(joined(argv...)) {
			t.Errorf("doctor ignores an unrelated %q", argv[0])
		}
	}
}

func TestUserAppsInShellExcludesShellOwnedCavaAndInotify(t *testing.T) {
	processes := []memoryProcess{
		{pid: 100, name: "cava", cmdline: "cava\x00-p\x00/run/user/1000/ryoku-cava-100.conf\x00"},
		{pid: 200, name: "inotifywait", cmdline: "inotifywait\x00-m\x00/home/u/.cache/ryoku/python/recording\x00"},
		{pid: 300, name: "cava", cmdline: "cava\x00"},
		{pid: 400, name: "inotifywait", cmdline: "inotifywait\x00-m\x00/home/u/projects\x00"},
	}
	want := processes[2:]
	if got := userAppsInShell(processes, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("user apps = %#v, want %#v", got, want)
	}
}

func TestUserAppsInShellExcludesDoctorProcessTree(t *testing.T) {
	processes := []memoryProcess{
		{pid: 100, ppid: 10, name: "ryoku"},
		{pid: 200, ppid: 100, name: "electron"},
		{pid: 300, ppid: 200, name: "kitty"},
		{pid: 400, ppid: 10, name: "firefox"},
	}
	tests := []struct {
		name      string
		doctorPID int
		want      []memoryProcess
	}{
		{
			name:      "doctor outside cgroup",
			doctorPID: 999,
			want:      processes[1:],
		},
		{
			name:      "doctor inside cgroup",
			doctorPID: 100,
			want:      processes[3:],
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := userAppsInShell(processes, test.doctorPID); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("user apps = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestMemoryReportLines(t *testing.T) {
	diagnostic := memoryDiagnostics{
		systemd:         true,
		ramTotalKiB:     16384000,
		ramAvailableKiB: 6291456,
		swapTotalKiB:    12582912,
		swapFreeKiB:     10485760,
		zramTotalKiB:    8388608,
		zramUsedKiB:     1048576,
		zramDevices:     1,
		swappiness:      "150",
		oomd:            "active",
		cgroupFound:     true,
		cgroupCurrent:   1600000000,
		cgroupPeak:      12000000000,
		cgroupOOMKills:  1,
		processes:       []memoryProcess{{name: "qs", rssKiB: 921600}},
		kernelOOMKills:  2,
		kernelOOMKnown:  true,
	}
	got := strings.Join(memoryReportLines(diagnostic), "\n")
	for _, want := range []string{
		"RAM: 16000 MiB total, 6144 MiB available",
		"swap: 12288 MiB total, 2048 MiB used",
		"zram: 8192 MiB total, 1024 MiB used (1 device(s))",
		"vm.swappiness: 150",
		"systemd-oomd: active",
		"ryoku-shell.service: 1526 MiB current, 11444 MiB peak, 1 OOM kill(s)",
		"top RSS in ryoku-shell.service: qs 900 MiB",
		"kernel OOM kills this boot: 2",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("memory report missing %q:\n%s", want, got)
		}
	}
}

func TestVoidMemoryDiagnosticsSkipsSystemd(t *testing.T) {
	paths := memoryPaths{
		meminfo:    memoryFixture(t, "meminfo"),
		swaps:      memoryFixture(t, "swaps"),
		swappiness: filepath.Join(t.TempDir(), "missing"),
		cgroupRoot: filepath.Join(t.TempDir(), "cgroup"),
		procRoot:   filepath.Join(t.TempDir(), "proc"),
	}
	diagnostic := gatherMemoryDiagnostics(host.Runit, paths)
	lines := strings.Join(memoryReportLines(diagnostic), "\n")
	if strings.Contains(lines, "systemd-oomd") || strings.Contains(lines, "ryoku-shell.service") {
		t.Fatalf("Void memory report contains systemd details:\n%s", lines)
	}
}

// NixOS installs Quickshell as a wrapped binary and launches the shell service
// through a store-path script, so /proc/<pid>/comm carries a 15-char truncation
// (".quickshell-wra", "5qwyrz3zxkmzbg5") rather than a usable program name.
// Observed on NixOS 26.05 with Ryoku 1.0.7. The shell's own surfaces must not be
// reported as stray user apps; a real user app in the cgroup still must be.
func TestUserAppsInShellResolvesWrappedAndStorePathNames(t *testing.T) {
	processes := []memoryProcess{
		{pid: 11338, name: "5qwyrz3zxkmzbg5", rssKiB: 4096,
			cmdline: "/nix/store/8favl12dxjfxwzgqq5jh53k2kjn19nn9-bash-5.3p9/bin/bash\x00/nix/store/5qwyrz3zxkmzbg5lb0vaz4xjwsmsd6n4-ryoku-shell-session-launcher\x00"},
		{pid: 11511, name: ".quickshell-wra", rssKiB: 890880,
			cmdline: "/nix/store/jskiy4kirrfzlj2qvy3ap97ng5jlx8ik-quickshell-0.3.0/bin/quickshell\x00-c\x00shell\x00"},
		{pid: 26293, name: ".quickshell-wra", rssKiB: 578560,
			cmdline: "/nix/store/jskiy4kirrfzlj2qvy3ap97ng5jlx8ik-quickshell-0.3.0/bin/quickshell\x00-c\x00hub\x00"},
		{pid: 40001, name: "electron", rssKiB: 524288,
			cmdline: "/nix/store/zzzz-electron-38.0.0/bin/electron\x00"},
	}

	apps := userAppsInShell(processes, 0)

	if len(apps) != 1 {
		var got []string
		for _, a := range apps {
			got = append(got, a.name)
		}
		t.Fatalf("expected only the real user app to be reported, got %d: %v", len(apps), got)
	}
	if apps[0].pid != 40001 {
		t.Errorf("expected pid 40001 (electron), got pid %d (%s)", apps[0].pid, apps[0].name)
	}
}

// cgroupProcesses must read /proc/<pid>/cmdline, not only status. Without it the
// wrapped-binary resolution in memoryProcessName has nothing to work from, so the
// shell's own Quickshell surfaces are reported as stray user apps on NixOS.
func TestCgroupProcessesReadsCmdline(t *testing.T) {
	root := memoryFixture(t, "")
	processes := cgroupProcesses(filepath.Join(root, "cgroup"), filepath.Join(root, "proc"))

	var wrapped *memoryProcess
	for i := range processes {
		if processes[i].pid == 505 {
			wrapped = &processes[i]
			break
		}
	}
	if wrapped == nil {
		t.Fatal("fixture pid 505 was not gathered")
	}
	if wrapped.cmdline == "" {
		t.Fatalf("pid 505 cmdline is empty; memoryProcessName cannot resolve %q", wrapped.name)
	}
	if got := memoryProcessName(*wrapped); got != "quickshell" {
		t.Errorf("memoryProcessName = %q, want %q", got, "quickshell")
	}
}

// A cmdline whose argv[0] has no usable basename must fall back to comm rather
// than reporting the path fragment as a program name. filepath.Base never
// returns "" for a non-empty input, but it does return ".", ".." and "/", and a
// process is free to set argv[0] to any of them.
func TestMemoryProcessNameFallsBackWhenArgv0HasNoBasename(t *testing.T) {
	tests := []struct {
		name    string
		cmdline string
		want    string
	}{
		{name: "empty cmdline", cmdline: "", want: "truncated-comm"},
		{name: "only separators", cmdline: "\x00\x00", want: "truncated-comm"},
		{name: "dot", cmdline: ".\x00", want: "truncated-comm"},
		{name: "dot dot", cmdline: "..\x00", want: "truncated-comm"},
		{name: "trailing dot dot", cmdline: "/nix/store/..\x00", want: "truncated-comm"},
		{name: "root", cmdline: "/\x00", want: "truncated-comm"},
		{name: "real path", cmdline: "/nix/store/abc-quickshell/bin/quickshell\x00", want: "quickshell"},
		{name: "bare name", cmdline: "sleep\x0030\x00", want: "sleep"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			process := memoryProcess{name: "truncated-comm", cmdline: test.cmdline}
			if got := memoryProcessName(process); got != test.want {
				t.Errorf("memoryProcessName(%q) = %q, want %q", test.cmdline, got, test.want)
			}
		})
	}
}

// The shell spawns cava for its audio visualiser, parented to the Quickshell
// process and pointed at a generated ryoku-cava config. Upstream fixed this in
// 610dcd086; the vendored copy never carried the fix.
func TestUserAppsInShellSkipsTheShellsOwnCava(t *testing.T) {
	processes := []memoryProcess{
		{pid: 1416082, ppid: 1412333, name: "cava", rssKiB: 15360,
			cmdline: "/nix/store/26k4iqm7nbl4az820l0gv63ifhx95l3x-cava-0.10.7/bin/cava\x00-p\x00/run/user/1000/ryoku-cava-1412333-731d861a9c00.conf\x00"},
	}

	if apps := userAppsInShell(processes, 0); len(apps) != 0 {
		t.Errorf("expected the shell's own cava to be ignored, got %#v", apps)
	}
}

// Poll loops in the shell's helper scripts leave short-lived sleeps in the
// cgroup. argv[0] is bare "sleep" when the script relies on PATH and a store
// path when it does not; both are shell plumbing, like the allow-listed bash.
func TestUserAppsInShellSkipsPollLoopSleeps(t *testing.T) {
	processes := []memoryProcess{
		{pid: 1504049, ppid: 1416485, name: "sleep", rssKiB: 4096, cmdline: "sleep\x001\x00"},
		{pid: 1504078, ppid: 1412198, name: "/nix/store/p7ip", rssKiB: 4096,
			cmdline: "/nix/store/p7ip75rls2g87d1yy4568djpa244c7ww-coreutils-9.11/bin/sleep\x000.1\x00"},
	}

	if apps := userAppsInShell(processes, 0); len(apps) != 0 {
		t.Errorf("expected poll-loop sleeps to be ignored, got %#v", apps)
	}
}

// The diagnostic report is what users paste into bug reports, so its top-RSS
// line should name programs the same way the check does. Raw comm leaks the
// 15-char truncation (".quickshell-wra") into output a human has to read.
func TestMemoryProcessListUsesResolvedNames(t *testing.T) {
	processes := []memoryProcess{
		{pid: 11511, name: ".quickshell-wra", rssKiB: 792576,
			cmdline: "/nix/store/jskiy4kirrfzlj2qvy3ap97ng5jlx8ik-quickshell-0.3.0/bin/quickshell\x00-c\x00shell\x00"},
	}

	if got := memoryProcessList(processes, 2); got != "quickshell 774 MiB" {
		t.Errorf("top RSS = %q, want %q", got, "quickshell 774 MiB")
	}
}
