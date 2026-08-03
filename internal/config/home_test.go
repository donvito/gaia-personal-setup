package config

import "testing"

func TestDefaultBasePortsForGOOS(t *testing.T) {
	dash, api := defaultBasePortsForGOOS("darwin")
	if dash != 9121 || api != 8643 {
		t.Fatalf("darwin ports = %d/%d, want 9121/8643", dash, api)
	}

	dash, api = defaultBasePortsForGOOS("linux")
	if dash != 9121 || api != 8643 {
		t.Fatalf("linux ports = %d/%d, want 9121/8643", dash, api)
	}

	dash, api = defaultBasePortsForGOOS("windows")
	if dash != 19121 || api != 18643 {
		t.Fatalf("windows ports = %d/%d, want 19121/18643", dash, api)
	}
}

func TestNextPortsUsesConfiguredBaseAndSkipsUsed(t *testing.T) {
	t.Setenv("GAIA_BASE_DASHBOARD_PORT", "19121")
	t.Setenv("GAIA_BASE_API_PORT", "18643")

	m := &Manifest{Instances: []Instance{
		{ID: "one", DashboardPort: 19121, APIPort: 18643},
		{ID: "two", DashboardPort: 19122, APIPort: 18644},
	}}
	dash, api := m.NextPorts()
	if dash != 19123 || api != 18645 {
		t.Fatalf("NextPorts = %d/%d, want 19123/18645", dash, api)
	}
}

func TestParseWindowsExcludedPorts(t *testing.T) {
	blocked := portBlocker{}
	parseWindowsExcludedPorts(`
Protocol tcp Port Exclusion Ranges

Start Port    End Port
----------    --------
      5357        5426
      8585        8684
     50000       50059     *
`, blocked, "test")
	for _, p := range []int{5357, 5426, 8585, 8675, 8684, 50000, 50059} {
		if _, ok := blocked[p]; !ok {
			t.Fatalf("expected port %d to be blocked", p)
		}
	}
	for _, p := range []int{5427, 8584, 8685, 49999, 50060} {
		if _, ok := blocked[p]; ok {
			t.Fatalf("expected port %d to be free", p)
		}
	}
}

func TestChoosePortSkipsBlockedAndUsed(t *testing.T) {
	used := map[int]bool{19121: true}
	blocked := portBlocker{19122: "excluded"}
	got := choosePort(19121, used, blocked)
	if got != 19123 {
		t.Fatalf("choosePort = %d, want 19123", got)
	}
}
