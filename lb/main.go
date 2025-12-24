package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sync/atomic"
	"time"
)

type Upstream struct {
	Addr  string
	Alive int32 // 1 = up
}

var ups = []*Upstream{
	{Addr: "notes1:8000", Alive: 1},
	{Addr: "notes2:8000", Alive: 1},
	{Addr: "notes3:8000", Alive: 1},
}

var rr uint32

func pick() *Upstream {
	l := uint32(len(ups))
	for i := 0; i < len(ups); i++ {
		n := atomic.AddUint32(&rr, 1)
		u := ups[int(n%l)]
		if atomic.LoadInt32(&u.Alive) == 1 {
			return u
		}
	}
	return nil
}

func healthcheckLoop() {
	client := http.Client{Timeout: 700 * time.Millisecond}
	for {
		for _, u := range ups {
			ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+u.Addr+"/health", nil)
			_, err := client.Do(req)
			if err != nil {
				atomic.StoreInt32(&u.Alive, 0)
			} else {
				atomic.StoreInt32(&u.Alive, 1)
			}
			cancel()
		}
		time.Sleep(2 * time.Second)
	}
}

func restProxy(w http.ResponseWriter, r *http.Request) {
	u := pick()
	if u == nil {
		http.Error(w, "no upstream", http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, r.Method, "http://"+u.Addr+r.RequestURI, r.Body)
	if err != nil {
		http.Error(w, "bad gateway", http.StatusBadGateway)
		return
	}
	req.Header = r.Header

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		atomic.StoreInt32(&u.Alive, 0)
		http.Error(w, "upstream error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	for k, vs := range resp.Header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func grpcTunnel(listener net.Listener) {
	for {
		clientConn, err := listener.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		go func(c net.Conn) {
			u := pick()
			if u == nil {
				c.Close()
				return
			}
			host, _, err := net.SplitHostPort(u.Addr)
			if err != nil {
				host = u.Addr
			}
			backend, err := net.DialTimeout("tcp", net.JoinHostPort(host, "9000"), 2*time.Second)
			if err != nil {
				atomic.StoreInt32(&u.Alive, 0)
				c.Close()
				return
			}
			go func() { _, _ = io.Copy(backend, c); backend.Close() }()
			_, _ = io.Copy(c, backend)
			c.Close()
			backend.Close()
		}(clientConn)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	total := len(ups)
	up := 0
	for _, u := range ups {
		if atomic.LoadInt32(&u.Alive) == 1 {
			up++
		}
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "UPSTREAMS: %d/%d alive\n", up, total)
}

func main() {
	go healthcheckLoop()

	// REST proxy
	http.HandleFunc("/", restProxy)

	// health endpoint
	http.HandleFunc("/health", healthHandler)

	go func() {
		log.Println("LB REST listening :8080")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatalf("lb rest: %v", err)
		}
	}()

	l, err := net.Listen("tcp", ":8081")
	if err != nil {
		log.Fatalf("listen grpc proxy: %v", err)
	}
	log.Println("LB gRPC (tcp tunnel) listening :8081")
	grpcTunnel(l)
}
