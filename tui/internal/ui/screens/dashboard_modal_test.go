package screens

import "testing"

func TestDashboardSelectorWidthIsCapped(t *testing.T) {
	for _, test := range []struct{ terminal, want int }{
		{120, 72},
		{80, 72},
		{60, 52},
		{30, 40},
	} {
		if got := dashboardSelectorWidth(test.terminal); got != test.want {
			t.Errorf("dashboardSelectorWidth(%d) = %d, want %d", test.terminal, got, test.want)
		}
	}
}
