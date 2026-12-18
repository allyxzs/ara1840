package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1840 1.0.0")
	case "demo":
		fmt.Print(demoText())
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1840 plan <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		a, err := analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		for _, i := range a.Items {
			fmt.Printf("- %-22s %s\n", i.Name, i.Detail)
		}
		fmt.Println(a.Headline)
	case "grafico":
		svg := chartSVG(demoAnalysis())
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		mux := http.NewServeMux()
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, paginaHTML)
		})
		mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"ok":true,"agente":"ara1840","porta":18400}`)
		})
		mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(demoAnalysis())
		})
		mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, `{"error":"POST only"}`, 405)
				return
			}
			var in Input
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				w.WriteHeader(400)
				fmt.Fprintf(w, `{"error":%q}`, err.Error())
				return
			}
			a, err := analyze(in)
			if err != nil {
				w.WriteHeader(400)
				fmt.Fprintf(w, `{"error":%q}`, err.Error())
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(a)
		})
		fmt.Println("ARA 1840 at http://127.0.0.1:18400 (Ctrl+C to stop)")
		if err := http.ListenAndServe("127.0.0.1:18400", mux); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1840 [demo|plan <file.json>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
