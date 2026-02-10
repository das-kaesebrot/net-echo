package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"kaesebrot.eu/projects/net-echo/internal/cfg"
	"kaesebrot.eu/projects/net-echo/internal/trustedproxies"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	logger := log.Default()

	var err error
	config, err := cfg.Init()
	if err != nil {
		logger.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		remoteAddr := r.RemoteAddr
		forwardFor := r.Header.Get("X-Forwarded-For")
		logger.Printf("%s %s GET /", remoteAddr, forwardFor)

		if !trustedproxies.IsTrustedProxy(remoteAddr, &config.TrustedProxies) {
			logger.Printf("%s %s 400 /", remoteAddr, forwardFor)
			http.Error(w, fmt.Sprintf("Not a trusted proxy: %s", remoteAddr), http.StatusBadRequest)
			return
		}

		// TODO return templated page here
	})

	logger.Printf("Running as %d:%d", os.Getuid(), os.Getgid())
	logger.Printf("Listening at %s:%d", config.Host, config.Port)
	http.ListenAndServe(fmt.Sprintf("%s:%d", config.Host, config.Port), mux)
}
