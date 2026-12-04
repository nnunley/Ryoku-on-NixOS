package doctor

import (
	"ryoku-cli/internal/sys"
	i18n "ryoku-i18n"
	"testing"
)

func TestNixPlatformReconcilersPreserveGenerationAndSkipArchMutations(t *testing.T) {
	t.Setenv("RYOKU_UPDATE_BACKEND", "nix")
	present := map[string]bool{}
	for _, r := range platformReconcilers() {
		present[r.name] = true
	}
	if !present[i18n.T("NixOS generation integrity")] {
		t.Fatal("missing generation integrity check")
	}
	for _, name := range []string{
		i18n.T("limine boot entry"), i18n.T("pacman database lock"),
		i18n.T("NVIDIA update guard hook"), pendingConfigCheckName(),
		i18n.T("orphaned packages"),
		i18n.T("NVIDIA sleep units"), i18n.T("stale dev residue"),
		i18n.T("Hyakki and Rashin leftovers"), i18n.T("snapshot read access"),
	} {
		if present[name] {
			t.Fatalf("NixOS must skip %q", name)
		}
	}
	if !sys.NixBackend() {
		t.Fatal("backend unexpectedly disabled")
	}
}

// The NixOS module materializes the Ryoku user units into /etc/systemd/user, so
// there is no activation manifest to reconcile against and upstream's check has
// nothing to do here. The suppression has to be scoped to the Nix backend: on
// any other host the check is the one that reports a real incomplete install.
func TestNixPlatformReconcilersSkipServiceActivationOnlyOnNix(t *testing.T) {
	name := i18n.T("user service activation")

	present := func() bool {
		for _, r := range platformReconcilers() {
			if r.name == name {
				return true
			}
		}
		return false
	}

	t.Run("nix backend hides it", func(t *testing.T) {
		t.Setenv("RYOKU_UPDATE_BACKEND", "nix")
		if !sys.NixBackend() {
			t.Fatal("backend unexpectedly disabled")
		}
		if present() {
			t.Fatalf("NixOS must skip %q", name)
		}
	})

	t.Run("other backends keep it", func(t *testing.T) {
		t.Setenv("RYOKU_UPDATE_BACKEND", "")
		if sys.NixBackend() {
			t.Skip("host detects as a Nix backend regardless of the override")
		}
		if !present() {
			t.Fatalf("%q must still run where a manifest is installed", name)
		}
	})
}
