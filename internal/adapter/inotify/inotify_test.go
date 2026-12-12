package inotify

import "testing"

func TestPreviewHash(t *testing.T) {
	const h = "139a8405199d8825751caf7a8deaa217eaf553ccafcccca81b9b5b7555b85838"
	tests := []struct {
		name string
		want bool
	}{
		{h + "@2731x1536-crop.png", true},
		{h + "@319x179-crop.png", false},
		{h + "@114x114-crop.png", false},
		{h + "@2731x1536-crop.png.tmp", false},
		{"short@2731x1536-crop.png", false},
	}
	for _, tt := range tests {
		got, ok := previewHash(tt.name, 1000)
		if ok != tt.want || (ok && got != h) {
			t.Errorf("previewHash(%q) = %q, %v; want ok=%v", tt.name, got, ok, tt.want)
		}
	}
}
