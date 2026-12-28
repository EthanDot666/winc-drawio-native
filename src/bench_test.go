package main

import (
	"fmt"
	"image"
	"testing"
)

// Compare the same native renderer with and without the server's frame buffer.
func BenchmarkNativeFrame(b *testing.B) {
	for _, n := range []int{20, 200, 1000} {
		for _, reuse := range []bool{false, true} {
			b.Run(fmt.Sprintf("shapes%d/reuse%v", n, reuse), func(b *testing.B) {
				s := newSession(1, "bench.drawio", nil)
				_ = s.load(nil)
				for i := 0; i < n; i++ {
					s.page().addVertex("rect", "", Rect{float64(30 + (i%10)*100), float64(30 + (i/10)*70), 90, 60})
				}
				var frame *image.NRGBA
				frame = renderFrameInto(s, 1280, 800, 1, nil)
				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if reuse {
						frame = renderFrameInto(s, 1280, 800, 1, frame)
					} else {
						frame = renderFrameInto(s, 1280, 800, 1, nil)
					}
				}
				_ = frame
			})
		}
	}
}
