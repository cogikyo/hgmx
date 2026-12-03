package webapp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"testing"
)

func TestInstallable(t *testing.T) {
	icon := testIcon(t)
	h, err := New(App{Name: "test", Theme: "#222536", Background: "#222536", Icon: icon})
	if err != nil {
		t.Fatal(err)
	}

	link := manifestLink(t, h)
	res := serve(h, link)
	if res.Code != http.StatusOK {
		t.Fatalf("manifest %s: %d", link, res.Code)
	}
	if bytes.Contains(res.Body.Bytes(), []byte("share_target")) {
		t.Fatalf("unset ShareTarget emitted share_target: %s", res.Body)
	}
	var m struct {
		Name     string `json:"name"`
		StartURL string `json:"start_url"`
		Display  string `json:"display"`
		Icons    []struct{ Src, Sizes, Purpose string }
	}
	if err := json.Unmarshal(res.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m.Name == "" || m.StartURL == "" || m.Display != "standalone" {
		t.Fatalf("manifest misses an install field: %s", res.Body)
	}

	sizes := map[string]bool{}
	for _, ic := range m.Icons {
		url := path.Join(path.Dir(link), ic.Src)
		res := serve(h, url)
		img, err := png.Decode(res.Body)
		if err != nil {
			t.Fatalf("icon %s: %d %v", url, res.Code, err)
		}
		if got := fmt.Sprintf("%dx%d", img.Bounds().Dx(), img.Bounds().Dy()); got != ic.Sizes {
			t.Fatalf("icon %s is %s, manifest says %s", url, got, ic.Sizes)
		}
		sizes[ic.Sizes] = true
	}
	if !sizes["192x192"] || !sizes["512x512"] {
		t.Fatalf("manifest icons cover %v, install needs 192x192 and 512x512", sizes)
	}
}

func TestShareTarget(t *testing.T) {
	icon := testIcon(t)
	h, err := New(App{
		Name:        "cogikyo lab",
		ShortName:   "lab",
		Theme:       "#222536",
		Background:  "#222536",
		Icon:        icon,
		ShareTarget: &ShareTarget{Action: "/waiting/share/images", Accept: []string{"image/png", "image/jpeg", "image/webp"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	res := serve(h, manifestLink(t, h))
	if res.Code != http.StatusOK {
		t.Fatalf("manifest: %d", res.Code)
	}
	var got struct {
		ShareTarget json.RawMessage `json:"share_target"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := `{"action":"/waiting/share/images","method":"POST","enctype":"multipart/form-data","params":{"files":[{"name":"files","accept":["image/png","image/jpeg","image/webp"]}]}}`
	if string(got.ShareTarget) != want {
		t.Fatalf("share_target = %s, want %s", got.ShareTarget, want)
	}

	for _, bad := range []*ShareTarget{
		{},
		{Action: "/share"},
		{Accept: []string{"image/png"}},
		{Action: "share", Accept: []string{"image/png"}},
		{Action: "//evil.example/share", Accept: []string{"image/png"}},
		{Action: "/share", Accept: []string{"image/png", ""}},
	} {
		if _, err := New(App{Name: "test", Theme: "#222536", Background: "#222536", Icon: icon, ShareTarget: bad}); err == nil {
			t.Errorf("New accepted invalid ShareTarget %+v", bad)
		}
	}
}

func testIcon(t *testing.T) []byte {
	t.Helper()
	src := image.NewRGBA(image.Rect(0, 0, 512, 512))
	for i := range src.Pix {
		src.Pix[i] = 0xff
	}
	src.Set(256, 256, color.RGBA{R: 0xff, A: 0xff})
	var icon bytes.Buffer
	if err := png.Encode(&icon, src); err != nil {
		t.Fatal(err)
	}
	return icon.Bytes()
}

func manifestLink(t *testing.T, h *Handler) string {
	t.Helper()
	link := regexp.MustCompile(`rel="manifest" href="([^"]+)"`).FindStringSubmatch(string(h.Head()))
	if link == nil {
		t.Fatalf("Head has no manifest link: %s", h.Head())
	}
	return link[1]
}

func serve(h http.Handler, url string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
	return w
}
