
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func main() {
	args := []string{}
	for _, a := range os.Args[1:] {
		if !strings.HasPrefix(a, "--lang") {
			args = append(args, a)
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara2096 1.0.0")
	case "demo":
		_ = json.NewEncoder(os.Stdout).Encode(demoPayload())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				panic(err)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "explain":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara2096 explain exemplo/cenarios.json")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			panic(err)
		}
		var list []Scenario
		if err := json.Unmarshal(data, &list); err != nil {
			var one Scenario
			if err2 := json.Unmarshal(data, &one); err2 != nil {
				panic(err)
			}
			list = []Scenario{one}
		}
		items := []Result{}
		for _, s := range list {
			items = append(items, Explain(s))
		}
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"items": items})
	case "serve":
		fmt.Printf("ARA 2096 Programmable Matter Explainer at http://127.0.0.1:%d\n", Port)
		if err := http.ListenAndServe("127.0.0.1:20960", handler()); err != nil {
			panic(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command: "+cmd+" (demo|explain|grafico|serve|--version)")
		os.Exit(2)
	}
}
