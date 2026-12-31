package drivers

import "testing"

func TestRegisteredDriversAndPlaceholders(t *testing.T) {
	cases := []struct {
		name     string
		canon    string
		wantP1   string
		wantP2   string
	}{
		{"sqlite", "sqlite", "?", "?"},
		{"mysql", "mysql", "?", "?"},
		{"postgres", "postgres", "$1", "$2"},
		{"postgresql", "postgres", "$1", "$2"},
	}

	for _, tc := range cases {
		drv, ok := Get(tc.name)
		if !ok || drv == nil {
			t.Fatalf("driver %q not registered", tc.name)
		}
		if drv.Name() != tc.canon {
			t.Errorf("%s: Name() = %q, want %q", tc.name, drv.Name(), tc.canon)
		}
		if drv.Placeholder(1) != tc.wantP1 || drv.Placeholder(2) != tc.wantP2 {
			t.Errorf("%s: Placeholder(1,2) = (%q,%q), want (%q,%q)",
				tc.name, drv.Placeholder(1), drv.Placeholder(2), tc.wantP1, tc.wantP2)
		}
	}

	sqliteDrv, _ := Get("sqlite")
	conn, err := sqliteDrv.Open(":memory:")
	if err != nil {
		t.Fatalf("sqlite Open(:memory:) failed: %v", err)
	}
	_ = conn.Close()
}
