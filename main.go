package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var cliText = map[string]map[string]string{
	"en": {"title": "ARA 1112 — Daily Movement Diary (demo, 2026-12-17)", "energy": "energy", "note": "note",
		"total": "total", "average": "average", "perday": "min/day", "trend": "trend",
		"up": "up", "down": "down", "steady": "steady", "symptomdays": "days with symptom notes",
		"avgenergy": "avg energy", "limits": "Record and summary only — no diagnosis or prescription. Persistent symptoms: see a health professional."},
	"pt": {"title": "ARA 1112 — Diário de Movimento Diário (demo, 2026-12-17)", "energy": "energia", "note": "anotação",
		"total": "total", "average": "média", "perday": "min/dia", "trend": "tendência",
		"up": "subindo", "down": "descendo", "steady": "estável", "symptomdays": "dias com sintomas anotados",
		"avgenergy": "energia média", "limits": "Apenas registro e resumo — sem diagnóstico nem prescrição. Sintomas persistentes: procure um profissional de saúde."},
	"es": {"title": "ARA 1112 — Diario de Movimiento Diario (demo, 2026-12-17)", "energy": "energía", "note": "nota",
		"total": "total", "average": "promedio", "perday": "min/día", "trend": "tendencia",
		"up": "subiendo", "down": "bajando", "steady": "estable", "symptomdays": "días con síntomas anotados",
		"avgenergy": "energía media", "limits": "Solo registro y resumen — sin diagnóstico ni prescripción. Síntomas persistentes: consulta a un profesional de salud."},
}

func printSummary(s Summary, lang string) {
	t := cliText[lang]
	fmt.Println(t["title"])
	for _, e := range s.Entries {
		line := fmt.Sprintf("- %s %4d min  %s %d/10", e.Date, e.Minutes, t["energy"], e.Energy)
		if e.HasSymptoms {
			line += fmt.Sprintf("  %s: %s", t["note"], e.Symptoms)
		}
		fmt.Println(line)
	}
	fmt.Printf("%s %d min · %s %.1f %s · %s %s (%+0.1f %s, %+0.1f%%) · %d %s · %s %.1f/10\n",
		t["total"], s.TotalMinutes, t["average"], s.AvgMinutes, t["perday"],
		t["trend"], t[s.Trend], s.TrendDeltaMin, t["perday"], s.TrendDeltaPct,
		s.SymptomDays, t["symptomdays"], t["avgenergy"], s.AvgEnergy)
	fmt.Println(t["limits"])
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1112 1.0.0")
	case "demo":
		s, err := Summarize(DemoEntries())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "summarize", "resumir", "resumen":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1112 summarize exemplo/diario.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req summarizeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Summarize(req.Entries)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoEntries())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | summarize <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
