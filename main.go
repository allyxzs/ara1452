package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func show(r RingsResult, lang string) {
	title := "Saturn Rings Lab"
	if lang == "pt" { title = "Laboratório dos Anéis de Saturno" }
	if lang == "es" { title = "Laboratorio de los Anillos de Saturno" }
	fmt.Printf("ARA 1452 · %s — %s\n", title, r.Date)
	fmt.Printf("  tilt %.2f° · ellipse %.2f · rings %.2f arcsec · disc %.2f arcsec\n",
		r.TiltDeg, r.EllipseRatio, r.RingDiameterArcsec, r.DiscDiameterArcsec)
	fmt.Printf("  next edge-on %s · next widest %s · %s\n", r.NextEdgeOn, r.NextWidest, r.Verdict)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	clean := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) { lang = args[i+1]; i++ } else { clean = append(clean, args[i]) }
	}
	cmd := "demo"
	if len(clean) > 0 { cmd = clean[0] }
	switch cmd {
	case "--version":
		fmt.Println("1.0.0")
	case "demo":
		show(Demo(), lang)
	case "rings":
		data, err := os.ReadFile(clean[1])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in struct {
			Date       string  `json:"date"`
			DistanceAU float64 `json:"distance_au"`
		}
		if err := json.Unmarshal(data, &in); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		r, err := Rings(in.Date, in.DistanceAU)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		show(r, lang)
	case "grafico":
		path := "assets/grafico.svg"
		if len(clean) > 1 { path = clean[1] }
		if err := os.WriteFile(path, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err); os.Exit(1)
		}
		fmt.Println(path)
	case "serve":
		serve()
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1452 [demo|rings FILE|grafico [PATH]|serve|--version] [--lang en|pt|es]")
		os.Exit(2)
	}
}
