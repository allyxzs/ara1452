package main

import (
	"fmt"
	"math"
	"time"
)

const (
	axialTiltDeg  = 26.73   // Saturn axial tilt = max ring opening
	orbitalYears  = 29.447  // Saturn orbital period
	edgeOnYear    = 2025.25 // most recent ring-plane crossing (approx.)
	ringRadiusKm  = 136775.0
	discRadiusKm  = 60268.0
	cassiniKm     = 120000.0 // centre of the Cassini division
	auKm          = 149597870.7
)

func yearFraction(t time.Time) float64 {
	start := time.Date(t.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(t.Year()+1, 1, 1, 0, 0, 0, 0, time.UTC)
	return float64(t.Year()) + float64(t.Sub(start))/float64(end.Sub(start))
}

// TiltDeg is the ring opening angle: 0 edge-on, ±26.73 at widest.
func TiltDeg(year float64) float64 {
	return axialTiltDeg * math.Sin(2*math.Pi*(year-edgeOnYear)/orbitalYears)
}

func angularDiameterArcsec(radiusKm, distanceAU float64) float64 {
	return 2 * math.Atan(radiusKm/(distanceAU*auKm)) * 180 / math.Pi * 3600
}

type RingsResult struct {
	Date                 string  `json:"date"`
	TiltDeg              float64 `json:"tilt_deg"`
	EllipseRatio         float64 `json:"ellipse_ratio"`
	RingDiameterArcsec   float64 `json:"ring_diameter_arcsec"`
	DiscDiameterArcsec   float64 `json:"disc_diameter_arcsec"`
	CassiniRatio         float64 `json:"cassini_ratio"`
	NextEdgeOn           string  `json:"next_edge_on"`
	NextWidest           string  `json:"next_widest"`
	Verdict              string  `json:"verdict"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func Rings(dateStr string, distanceAU float64) (RingsResult, error) {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return RingsResult{}, fmt.Errorf("date must be YYYY-MM-DD")
	}
	if distanceAU < 7.5 || distanceAU > 11.5 {
		return RingsResult{}, fmt.Errorf("distance_au must be between 7.5 and 11.5")
	}
	year := yearFraction(t)
	tilt := TiltDeg(year)
	// next edge-on: edgeOnYear + k*orbitalYears/2 ; next widest: + orbitalYears/4 offset
	nextEdge := edgeOnYear
	for nextEdge <= year {
		nextEdge += orbitalYears / 2
	}
	nextWide := edgeOnYear + orbitalYears/4
	for nextWide <= year {
		nextWide += orbitalYears / 2
	}
	verdict := "opening"
	if math.Abs(tilt) < 3 {
		verdict = "edgeon"
	} else if math.Abs(tilt) > 20 {
		verdict = "wide"
	}
	return RingsResult{
		Date:               dateStr,
		TiltDeg:            round2(tilt),
		EllipseRatio:       round2(math.Abs(math.Sin(tilt * math.Pi / 180))),
		RingDiameterArcsec: round2(angularDiameterArcsec(ringRadiusKm, distanceAU)),
		DiscDiameterArcsec: round2(angularDiameterArcsec(discRadiusKm, distanceAU)),
		CassiniRatio:       round2(cassiniKm / ringRadiusKm),
		NextEdgeOn:         fmt.Sprintf("%.1f", nextEdge),
		NextWidest:         fmt.Sprintf("%.1f", nextWide),
		Verdict:            verdict,
	}, nil
}

func Demo() RingsResult {
	r, _ := Rings("2026-12-18", 9.0)
	return r
}

func GraficoSVG() string {
	const W, H = 900, 360
	pts := ""
	for i := 0; i <= 120; i++ {
		year := 2024 + float64(i)*0.25
		x := 60 + float64(i)*(W-100)/120
		y := float64(H)/2 - TiltDeg(year)/30*(H/2-60)
		pts += fmt.Sprintf("%.1f,%.1f ", x, y)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d"><rect width="%d" height="%d" fill="#07090f"/>`+
		`<text x="60" y="36" fill="#e7c873" font-family="sans-serif" font-size="20" font-weight="bold">Saturn ring opening 2024-2054 (degrees)</text>`+
		`<line x1="60" y1="%d" x2="%d" y2="%d" stroke="#475569"/>`+
		`<polyline fill="none" stroke="#e7c873" stroke-width="3" points="%s"/>`+
		`<text x="60" y="%d" fill="#94a3b8" font-family="sans-serif" font-size="13">0 = edge-on · ±26.7 = widest · ARA 1452</text></svg>`+"\n",
		W, H, W, H, H/2, W-40, H/2, pts, H-18)
}
