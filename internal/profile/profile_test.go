package profile

import "testing"

func TestIsAllowed(t *testing.T) {
	tests := []struct {
		path    string
		allowed bool
	}{
		{"Preferences", true},
		{"Bookmarks", true},
		{"Extensions/abc/def.ldb", true},
		{"Local Storage/leveldb/000001.ldb", true},
		{"Cache/data_0", false},
		{"Cache/index.ldb", false}, // Should still be false because Cache is in ExcludedNames
		{"Something/Else.ldb", false},
		{"Extensions/manifest.json", true},
		{"..", false},
	}

	for _, tt := range tests {
		got := IsAllowed(tt.path)
		if got != tt.allowed {
			t.Errorf("IsAllowed(%q) = %v; want %v", tt.path, got, tt.allowed)
		}
	}
}
