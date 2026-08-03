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
