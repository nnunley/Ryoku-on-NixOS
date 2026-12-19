package doctor

import "testing"

// NixOS wants ryotunesd.socket from sockets.target by name, because the unit
// ships in the user's profile. systemctl is-enabled reports that as disabled,
// so the check reads the socket's WantedBy instead.
func TestSocketWantedBySockets(t *testing.T) {
	for _, tc := range []struct {
		out  string
		want bool
	}{
		{"sockets.target\n", true},
		{"default.target sockets.target\n", true},
		{"", false},
		{"\n", false},
		{"sockets.target.wants\n", false},
		{"graphical-session.target\n", false},
	} {
		if got := socketWantedBySockets(tc.out); got != tc.want {
			t.Errorf("socketWantedBySockets(%q) = %v, want %v", tc.out, got, tc.want)
		}
	}
}
