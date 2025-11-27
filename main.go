package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

var serverPool ServerPool

// lb load balances the incoming requests
func lb(w http.ResponseWriter, r *http.Request) {
	attempts := GetAttemptsFromContext(r)
	if attempts > 3 {
		log.Printf("%s(%s) Max attempts reached, terminating\n", r.RemoteAddr, r.URL.Path)
		http.Error(w, "Service not available", http.StatusServiceUnavailable)
		return
	}

	peer := serverPool.GetNextPeer()
	if peer != nil {
		log.Printf("Redirect to -> %s", peer.URL)

		peer.ReverseProxy.ServeHTTP(w, r)
		return
	}
	http.Error(w, "Service not available", http.StatusServiceUnavailable)
}

func makeProxyErrorHandler(proxy *httputil.ReverseProxy, backend *Backend) func(http.ResponseWriter, *http.Request, error) {
	return func (w http.ResponseWriter, req *http.Request, e error) {
			log.Printf("[%s] %s\n", backend.URL.Host, e.Error())
			retries := GetRetryFromContext(req)
			if retries < 3 {
				time.Sleep(10 * time.Millisecond)
				ctx := context.WithValue(req.Context(), Retry, retries + 1)
				proxy.ServeHTTP(w, req.WithContext(ctx))
				return
			}

			// after 3 retries, mark this backend as down
			backend.SetAlive(false)

			// if the same request routing for few attempts with different backends, increase the count
			attempts := GetAttemptsFromContext(req)
			log.Printf("%s(%s) Attempting retry %d\n", req.RemoteAddr, req.URL.Path, attempts)
			ctx := context.WithValue(req.Context(), Attempts, attempts+1)
			lb(w, req.WithContext(ctx))
		}
}

func main() { 
	var serverList string
	var port int

	flag.StringVar(&serverList, "backends", "", "Load balanced backends, use commas to separate")
	flag.IntVar(&port, "port", 3030, "Port to serve")
	flag.Parse()

	if len(serverList) == 0 {
		log.Fatal("Please provide one or more backends to load balance")
	}

	// parse servers
	for tok := range strings.SplitSeq(serverList, ",") {
		// save from whitespace
		tok = strings.TrimSpace(tok)

		// skip empty token (when ",," provided)
		if len(tok) == 0 {
			continue
		}

		serverUrl, err := url.Parse(tok)
		if err != nil {
			log.Fatal(err)
		}

		proxy := httputil.NewSingleHostReverseProxy(serverUrl)

		backend := &Backend{
			URL: serverUrl,
			Alive: true,
			ReverseProxy: proxy,
		}

		proxy.Transport = &http.Transport{
			// controls the maximum number of keep-alive connections across all hosts
			MaxIdleConns: 1000,
			// multiple connections to one host
			MaxIdleConnsPerHost: 100,

			// maximum amount of time a keep-alive connection will remain idle before closing itself
			IdleConnTimeout:     90 * time.Second,
			// prevents the load balancer from hanging if the backend accepts the connection but never sends a response.
			ResponseHeaderTimeout: 10 * time.Second,
		}

		proxy.ErrorHandler = makeProxyErrorHandler(proxy, backend)

		serverPool.AddBackend(backend)
		log.Printf("Configured server: %s\n", serverUrl)
	}

	log.Println("Performing initial health check...")
    serverPool.HealthCheck()

	server := http.Server {
		Addr: fmt.Sprintf(":%d", port),
		Handler: http.HandlerFunc(lb),
	}

	go startHealthCheck(&serverPool)

	log.Printf("Load Balancer started at :%d\n", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
