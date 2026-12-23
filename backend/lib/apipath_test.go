package lib

import "testing"

func TestIsAPIPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{"корень API", "/api", true},
		{"префикс API со слешем", "/api/", true},
		{"вложенный путь API", "/api/x", true},
		{"двойной слеш после API", "/api//x", true},
		{"корневой путь", "/", false},
		{"похожий префикс apix", "/apix", false},
		{"похожий префикс api2", "/api2", false},
		{"другой регистр", "/API/x", false},
		{"пустая строка", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsAPIPath(tc.path); got != tc.want {
				t.Fatalf("IsAPIPath(%q) = %v, ожидается %v", tc.path, got, tc.want)
			}
		})
	}
}
