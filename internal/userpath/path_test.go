package userpath

import "testing"

func TestInstallerUserWindowsCompare(t *testing.T) {
	tests := []struct {
		old, dir, want string
		changed        bool
	}{
		{`C:\Tools;D:\Other`, `c:/tools/`, `C:\Tools;D:\Other`, false},
		{`C:\Tools`, `D:\Apps`, `C:\Tools;D:\Apps`, true},
		{`C:\Tools;`, `D:\Apps`, `C:\Tools;D:\Apps`, true},
		{``, `C:\Apps`, `C:\Apps`, true},
	}
	for _, tc := range tests {
		value, changed := installerWindowsPathValue(tc.old, tc.dir)
		if value != tc.want || changed != tc.changed {
			t.Errorf("got %q %v", value, changed)
		}
	}
}
