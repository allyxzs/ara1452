package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestTiltCycle(t *testing.T) {
	if math.Abs(TiltDeg(2025.25)) > 0.01 { t.Fatal("edge-on should be ~0") }
	if math.Abs(TiltDeg(2025.25+29.447/4)-26.73) > 0.01 { t.Fatal("widest should be 26.73") }
	if TiltDeg(2026.9) <= 0 { t.Fatal("rings opening north after 2025") }
}
func TestRings(t *testing.T) {
	r, err := Rings("2026-12-18", 9.0)
	if err != nil { t.Fatal(err) }
	if r.RingDiameterArcsec < 35 || r.RingDiameterArcsec > 48 { t.Fatalf("ring size %v", r.RingDiameterArcsec) }
	if r.EllipseRatio <= 0 || r.EllipseRatio >= 1 { t.Fatal("ellipse ratio") }
	far, _ := Rings("2026-12-18", 11.0)
	if far.RingDiameterArcsec >= r.RingDiameterArcsec { t.Fatal("farther must look smaller") }
	if _, err := Rings("2026-12-18", 99); err == nil { t.Fatal("distance validation") }
}
func TestI18nParity(t *testing.T) {
	re := regexp.MustCompile(`(?s)const I18N = (\{.*?\});`)
	m := re.FindStringSubmatch(paginaHTML)
	if m == nil { t.Fatal("I18N not found") }
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil { t.Fatal(err) }
	for _, lang := range []string{"pt", "es"} {
		if len(d[lang]) != len(d["en"]) { t.Fatalf("%s keys %d vs en %d", lang, len(d[lang]), len(d["en"])) }
		for k := range d["en"] { if _, ok := d[lang][k]; !ok { t.Fatalf("%s missing %s", lang, k) } }
	}
	if !strings.Contains(paginaHTML, "localStorage") { t.Fatal("saved preference") }
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		if !strings.Contains(string(b), "assets/demo.gif") { t.Fatalf("%s demo.gif", f) }
	}
}
func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"agente":"ara1452"`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
}
