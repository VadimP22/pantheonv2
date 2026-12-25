package lib

import "testing"

var benchAPIPathResultSink bool

func BenchmarkAPIPathIsAPIPath(b *testing.B) {
	cases := []struct {
		name string
		path string
		want bool
	}{
		{name: "корень API", path: "/api", want: true},
		{name: "вложенный путь API", path: "/api/tasks/1", want: true},
		{name: "похожий путь без API", path: "/apiary", want: false},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got := IsAPIPath(tc.path)
				if got != tc.want {
					b.Fatalf("IsAPIPath(%q) = %v, ожидается %v", tc.path, got, tc.want)
				}
				benchAPIPathResultSink = got
			}
		})
	}
}
