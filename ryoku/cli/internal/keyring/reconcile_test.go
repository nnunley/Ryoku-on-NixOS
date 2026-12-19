package keyring

import (
	"strings"
	"testing"
)

// On NixOS the module owns the PAM stack and keeps pam_gnome_keyring in it for
// every mode, so a mode that wants no PAM unlock is not drift there. Elsewhere
// the same stack is drift doctor hands to apply-pam.
func TestReconcilePAMDriftIsNotReportedOnNixOS(t *testing.T) {
	const stack = "auth optional pam_gnome_keyring.so\nsession optional pam_gnome_keyring.so auto_start\n"
	pamWarning := func(d Drift) bool {
		for _, w := range d.Warnings {
			if strings.Contains(w, "pam_gnome_keyring") {
				return true
			}
		}
		return false
	}

	for _, tc := range []struct {
		backend string
		want    bool
	}{
		{"nix", false},
		{"pacman", true},
	} {
		t.Run(tc.backend, func(t *testing.T) {
			sandbox(t, stack)
			useFake(t)
			t.Setenv("RYOKU_UPDATE_BACKEND", tc.backend)
			if err := writeConfig(ModeAsk); err != nil {
				t.Fatal(err)
			}

			d := Reconcile(true)
			if got := pamWarning(d); got != tc.want {
				t.Fatalf("PAM drift warning = %v, want %v (warnings %q, remedy %q)", got, tc.want, d.Warnings, d.Remedy)
			}
			if !tc.want && strings.Contains(d.Remedy, "apply-pam") {
				t.Fatalf("NixOS PAM is declarative; remedy should not call apply-pam: %q", d.Remedy)
			}
		})
	}
}
