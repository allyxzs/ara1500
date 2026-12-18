package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	lang := "en"
	rest := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			rest = append(rest, args[i])
		}
	}
	if lang != "pt" && lang != "es" {
		lang = "en"
	}
	cmd := "demo"
	if len(rest) > 0 {
		cmd = rest[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1500 1.0.0")
	case "demo":
		fmt.Print(DemoText(lang))
	case "explain":
		if len(rest) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1500 explain exemplo/caso.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(rest[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out, err := AnalyzeText(raw, lang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(out)
	case "grafico":
		out := "assets/grafico.svg"
		if len(rest) > 1 {
			out = rest[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | explain <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
