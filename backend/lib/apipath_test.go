package lib

import "testing"

func TestIsAPIPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "корень api", path: "/api", want: true},
		{name: "корень api со слэшем", path: "/api/", want: true},
		{name: "вложенный путь api", path: "/api/x", want: true},
		{name: "похожий префикс без слэша", path: "/apiary", want: false},
		{name: "пустой путь", path: "", want: false},
		{name: "корневой слэш", path: "/", want: false},
		{name: "похожий префикс", path: "/apix", want: false},
		{name: "верхний регистр", path: "/API", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsAPIPath(tc.path); got != tc.want {
				t.Fatalf("IsAPIPath(%q) = %v, ожидается %v", tc.path, got, tc.want)
			}
		})
	}
}
