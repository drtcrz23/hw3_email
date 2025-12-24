package main

import (
	"crypto/tls"
	"flag"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
)

func main() {
	var (
		listenAddr  = flag.String("listen", ":8443", "HTTPS listen address")
		targetAddr  = flag.String("target", "localhost:8000", "Target HTTP service address")
		certFile    = flag.String("cert", "/certs/server.crt", "Certificate file")
		keyFile     = flag.String("key", "/certs/server.key", "Key file")
		serviceName = flag.String("service", "unknown", "Service name for logging")
	)
	flag.Parse()

	targetURL, err := url.Parse("http://" + *targetAddr)
	if err != nil {
		log.Fatalf("invalid target address: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("X-Forwarded-For", req.RemoteAddr)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s %s -> %s%s", *serviceName, r.Method, r.URL.Path, *targetAddr, r.URL.Path)
		proxy.ServeHTTP(w, r)
	})

	certPath := *certFile
	keyPath := *keyFile

	if _, err := os.Stat(certPath); os.IsNotExist(err) {
		if abs, err := filepath.Abs("./certs/server.crt"); err == nil {
			if _, err := os.Stat(abs); err == nil {
				certPath = abs
				keyPath = filepath.Join(filepath.Dir(abs), "server.key")
			}
		}
	}

	if _, err := os.Stat(certPath); os.IsNotExist(err) {
		log.Fatalf("certificate file not found: %s", certPath)
	}
	if _, err := os.Stat(keyPath); os.IsNotExist(err) {
		log.Fatalf("key file not found: %s", keyPath)
	}

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	server := &http.Server{
		Addr:      *listenAddr,
		Handler:   http.DefaultServeMux,
		TLSConfig: tlsConfig,
	}

	log.Printf("[%s] Side-car proxy starting: HTTPS %s -> HTTP %s", *serviceName, *listenAddr, *targetAddr)
	log.Printf("[%s] Using certificates: %s, %s", *serviceName, certPath, keyPath)

	if err := server.ListenAndServeTLS(certPath, keyPath); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
