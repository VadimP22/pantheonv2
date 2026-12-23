package lib

import "testing"

func TestIsAPIPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "корень API", path: "/api", want: true},
		{name: "префикс API со слешем", path: "/api/", want: true},
		{name: "вложенный путь API", path: "/api/x", want: true},
		{name: "двойной слеш после API", path: "/api//x", want: true},
		{name: "похожий префикс без слеша", path: "/apiary", want: false},
		{name: "корневой путь", path: "/", want: false},
		{name: "похожий префикс apix", path: "/apix", want: false},
		{name: "похожий префикс api2", path: "/api2", want: false},
		{name: "другой регистр", path: "/API/x", want: false},
		{name: "верхний регистр корня", path: "/API", want: false},
		{name: "пустая строка", path: "", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsAPIPath(tc.path); got != tc.want {
				t.Fatalf("IsAPIPath(%q) = %v, ожидается %v", tc.path, got, tc.want)
			}
		})
	}
}
