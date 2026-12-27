package server

import (
	"fmt"
	"image"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// A logo that fails was fetched again on every request. Receivers ask for each
// one twice (HEAD, then GET) and again on every visit to the menu, and a host
// that does not answer costs the full 15-second timeout each time.
func TestFailedLogoIsNotFetchedOnEveryRequest(t *testing.T) {
	var hits atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Error(w, "gone", http.StatusNotFound)
	}))
	defer up.Close()
	s := newTestServer(t)
	s.store.Own = filepath.Join(t.TempDir(), "stations.ini")
	if err := os.WriteFile(s.store.Own, []byte("[R]\nA=http://x/a|"+up.URL+"/logo.png\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.store.Reload()
	id := s.store.Snapshot()[0].Stations[0].ID
	get := func(method string) {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest(method, "/viritin/icon?id="+id, nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" {
			t.Fatalf("%s: want the placeholder, got %d", method, w.Code)
		}
	}
	get("HEAD")
	get("GET")
	get("GET")
	if n := hits.Load(); n != 1 {
		t.Fatalf("a dead logo was fetched %d times, want 1", n)
	}
	// It must be tried again later: a station's web server can come back.
	s.logoMu.Lock()
	for u := range s.logoFailed {
		s.logoFailed[u] = time.Now().Add(-time.Second)
	}
	s.logoMu.Unlock()
	get("GET")
	if n := hits.Load(); n != 2 {
		t.Fatalf("after the retry time: %d fetches, want 2", n)
	}
}

// Logo URLs come from whoever submitted the station, so remembering them must
// not be a way to fill memory.
func TestFailedLogoMemoryIsBounded(t *testing.T) {
	s := newTestServer(t)
	for i := range maxFailedLogos * 2 {
		s.noteLogoFailed(fmt.Sprintf("http://x/%d", i))
	}
	if n := len(s.logoFailed); n > maxFailedLogos {
		t.Fatalf("%d failed logos remembered, limit is %d", n, maxFailedLogos)
	}
}

// The fast pixel path must not change a single pixel of what is served.
type plainImage struct{ image.Image } // hides RGBA64At, so At is used

func TestScaleFastPathMatchesSlowPath(t *testing.T) {
	r := image.Rect(3, 5, 104, 82)
	nrgba, ycc := image.NewNRGBA(r), image.NewYCbCr(r, image.YCbCrSubsampleRatio420)
	pal := image.NewPaletted(r, color.Palette{color.Transparent, color.White, color.NRGBA{200, 30, 90, 120}})
	for i := range nrgba.Pix {
		nrgba.Pix[i] = uint8(i * 31)
	}
	for i := range ycc.Y {
		ycc.Y[i] = uint8(i * 17)
	}
	for i := range ycc.Cb {
		ycc.Cb[i], ycc.Cr[i] = uint8(i*13), uint8(i*29)
	}
	for i := range pal.Pix {
		pal.Pix[i] = uint8(i % 3)
	}
	for _, src := range []image.Image{nrgba, ycc, pal} {
		fast := scale(src, 40, 30).(*image.RGBA)
		slow := scale(plainImage{src}, 40, 30).(*image.RGBA)
		if string(fast.Pix) != string(slow.Pix) {
			t.Errorf("%T: pixels differ", src)
		}
	}
}

func TestScaleDoesNotAllocatePerPixel(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 400, 400))
	if n := testing.AllocsPerRun(3, func() { scale(src, 200, 200) }); n > 20 {
		t.Fatalf("%.0f allocations to scale one logo", n)
	}
}
