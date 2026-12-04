package store

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"strings"
	"testing"
)

func TestWallpaperProfile(t *testing.T) {
	var b bytes.Buffer
	if e := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 320, 180)), nil); e != nil {
		t.Fatal(e)
	}
	data := wallpaperPrefix + base64.StdEncoding.EncodeToString(b.Bytes())
	s, e := Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.DB.Close()
	p, e := s.Prefs()
	if e != nil {
		t.Fatal(e)
	}
	p["backgroundImage"] = data
	p["backgroundMode"] = "image"
	p, e = s.SavePrefs(p)
	if e != nil {
		t.Fatal(e)
	}
	actual, e := s.Prefs()
	if e != nil || Text(actual, "backgroundImage") != data {
		t.Fatal("not persisted", e)
	}
	for _, bad := range []string{"https://example.org/a.jpg", "data:image/svg+xml;base64,AAAA", wallpaperPrefix + "AAAA", wallpaperPrefix + strings.Repeat("A", 200000), data + "AAAA"} {
		p["backgroundImage"] = bad
		if _, e = s.SavePrefs(p); e == nil {
			t.Fatal("accepted invalid wallpaper")
		}
	}
	p["backgroundImage"] = ""
	if _, e = s.SavePrefs(p); e == nil {
		t.Fatal("empty image mode accepted")
	}
	p["backgroundMode"] = "default"
	if _, e = s.SavePrefs(p); e != nil {
		t.Fatal(e)
	}
}
