package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	args := []string{}
	for _, x := range os.Args[1:] {
		if !strings.HasPrefix(x, "--lang") {
			args = append(args, x)
		}
	}
	if len(args) == 0 {
		fmt.Println("usage: ara1468 demo|plan <session.json>|grafico [path]|serve|--version")
		return
	}
	switch args[0] {
	case "--version":
		fmt.Println("ara1468 1.0.0")
	case "demo":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(demo())
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "plan needs a JSON file")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var s Session
		if err := json.Unmarshal(data, &s); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := planSession(s)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		_ = os.MkdirAll(filepath.Dir(out), 0o755)
		if err := os.WriteFile(out, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command", args[0])
		os.Exit(2)
	}
}
