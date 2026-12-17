package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func printAssessments(rows []Assessment) {
	for _, a := range rows {
		fmt.Printf("%-20s %6.0f ha  fire %5.1f  drought %5.1f  pests %5.1f  deforestation %5.1f  overall %5.1f  [%s]\n",
			a.Name, a.AreaHa, a.Risks.Fire, a.Risks.Drought, a.Risks.Pests, a.Risks.Deforestation, a.Overall, a.Level)
		for _, code := range a.Plan {
			fmt.Printf("    - %s\n", PlanTextEN[code])
		}
	}
}

func main() {
	args := os.Args[1:]
	lang := "en"
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	args = filtered
	_ = lang // CLI text is English (primary); the web UI and READMEs cover EN/PT/ES.
	if len(args) == 0 {
		args = []string{"demo"}
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1008 " + version)
	case "demo":
		fmt.Println("ARA 1008 — Forest Guardian · demo (fictional readings, 2026-12-17)")
		printAssessments(AssessAll(DemoFragments()))
	case "assess", "avaliar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1008 assess <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in struct {
			Fragments []Fragment `json:"fragments"`
		}
		if err := json.Unmarshal(data, &in); err != nil || len(in.Fragments) == 0 {
			fmt.Fprintln(os.Stderr, `expected {"fragments":[...]}`)
			os.Exit(1)
		}
		printAssessments(AssessAll(in.Fragments))
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote " + out)
	case "serve":
		if err := Serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | assess <file.json> | grafico [out.svg] | serve | --version")
		os.Exit(2)
	}
}
