package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"text/template"
)

type ServiceConfig struct {
	Name      string `json:"name"`
	Target    string `json:"target"`
	HTTPSPort string `json:"https_port"`
	HTTPPort  string `json:"http_port"`
}

type SidecarConfig struct {
	ServiceName string
	ListenAddr  string
	TargetAddr  string
	CertFile    string
	KeyFile     string
}

var sidecarTemplate = `#!/bin/sh
exec /sidecar \
  -listen {{.ListenAddr}} \
  -target {{.TargetAddr}} \
  -cert {{.CertFile}} \
  -key {{.KeyFile}} \
  -service {{.ServiceName}}
`

func main() {
	var (
		port      = flag.String("port", ":9090", "Orchestrator listen port")
		certDir   = flag.String("cert-dir", "/certs", "Directory with certificates")
		outputDir = flag.String("output", "/sidecar-configs", "Output directory for configs")
	)
	flag.Parse()

	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		log.Fatalf("failed to create output dir: %v", err)
	}

	http.HandleFunc("/api/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var cfg ServiceConfig
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		sidecarCfg := SidecarConfig{
			ServiceName: cfg.Name,
			ListenAddr:  ":" + cfg.HTTPSPort,
			TargetAddr:  cfg.Target + ":" + cfg.HTTPPort,
			CertFile:    filepath.Join(*certDir, "server.crt"),
			KeyFile:     filepath.Join(*certDir, "server.key"),
		}

		tmpl, err := template.New("sidecar").Parse(sidecarTemplate)
		if err != nil {
			http.Error(w, "template error", http.StatusInternalServerError)
			return
		}

		configPath := filepath.Join(*outputDir, cfg.Name+".sh")
		f, err := os.Create(configPath)
		if err != nil {
			http.Error(w, "failed to create config", http.StatusInternalServerError)
			return
		}
		defer f.Close()

		if err := tmpl.Execute(f, sidecarCfg); err != nil {
			http.Error(w, "failed to write config", http.StatusInternalServerError)
			return
		}

		if err := os.Chmod(configPath, 0755); err != nil {
			log.Printf("warning: failed to chmod: %v", err)
		}

		log.Printf("Generated sidecar config for service: %s", cfg.Name)

		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"config": configPath,
		})
	})

	http.HandleFunc("/api/config/", func(w http.ResponseWriter, r *http.Request) {
		serviceName := r.URL.Path[len("/api/config/"):]
		configPath := filepath.Join(*outputDir, serviceName+".sh")

		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			http.Error(w, "config not found", http.StatusNotFound)
			return
		}

		content, err := os.ReadFile(configPath)
		if err != nil {
			http.Error(w, "failed to read config", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.Write(content)
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("ok"))
	})

	log.Printf("Sidecar orchestrator listening on %s", *port)
	log.Fatal(http.ListenAndServe(*port, nil))
}
