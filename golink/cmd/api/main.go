package main

import (
	"encoding/json"
	_ "encoding/json"
	"log/slog"
	_ "log/slog"
	"net/http"
	_ "net/http"
	"os"
	_ "os"
	"time"
	_ "time"
)

func main(){
    // slog.New() creates a logger instance.
    // slog.NewJSONHandler() tells it to write logs as JSON to os.Stdout.
    //
    // Why JSON? So tools like Kubernetes, Grafana Loki, and Datadog
    // can parse and query your logs. Plain text logs are unqueryable at scale.
    //
    // Why os.Stdout? 12-factor app principle: never write log files yourself.
    // Write to stdout, let the infrastructure (Docker/K8s) collect them.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	
	// SetDefault makes this the global logger.
    // Any slog.Info() / slog.Error() call anywhere in the codebase uses this.
	slog.SetDefault(logger)

	
	
	// http.NewServeMux() creates a request multiplexer (router).
    // It receives every incoming HTTP request and routes it
    // to the right handler based on method + path.
	mux := http.NewServeMux()


	// HandleFunc registers a handler function for a specific route.
    // "GET /health" — Go 1.22+ syntax: method + path in one string.
    // Before 1.22 you couldn't specify the HTTP method here at all.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request){
		// Every handler gets two arguments — always, no exceptions:
        // w — you write your response into this (headers + body)
        // r — the incoming request (URL, headers, body, method, etc.)

        // Set the Content-Type header BEFORE writing the body.
        // Once you start writing the body, headers are locked.
		w.Header().Set("Content-Type", "application/json")


        // Stream JSON directly into the response writer.
        // map[string]string{} is a simple key-value structure that
        // encodes to {"status":"ok"}
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})


	// POST /shorten — accepts a JSON body with a URL to shorten.
	mux.HandleFunc("POST /shorten", func(w http.ResponseWriter, r *http.Request){

		// Anonymous struct — no need to declare a named type
        // when it's only used in one place.
        // The json tag `json:"url"` maps the JSON key "url" to the Go field URL.
		var body struct {
			URL string `json:"url"`
		}

		// Decode the request body into our struct.
        // If it fails (malformed JSON, wrong type), return 400 immediately.
        //
        // Go has no exceptions — errors are return values.
        // You check them explicitly every time. This is idiomatic Go.
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)

			// return is critical here — without it execution continues
            // and you'd try to write a second response, which panics.
			return
		}

		w.Header().Set("Content-Type", "application/json")

		// Placeholder response for now.
        // Real DB + Redis logic comes in Module 7.
		json.NewEncoder(w).Encode(map[string]string{
			"short-url": "http://localhost:8080/abc123",
			"original": body.URL,
		})
	})

	
	// http.Server lets us configure the server explicitly.
    // Never use http.ListenAndServe() directly in production —
    // it creates a server with NO timeouts, which is dangerous.
	server := &http.Server{
		Addr: 	":8080",	// listen on all interfaces, port 8080
		Handler: mux,		// our router handles all incoming requests

		// ReadTimeout — max time to read the entire request (headers + body).
        // Protects against slow-loris attacks where a client sends data
        // very slowly to hold a connection open indefinitely.
		ReadTimeout: 5 * time.Second,

		// WriteTimeout — max time to write the entire response.
        // Protects against slow clients that never read the response,
        // holding a goroutine open and leaking memory over time.
		WriteTimeout: 10 * time.Second,


        // IdleTimeout — how long a keep-alive connection can sit idle.
        // Reclaims connections from clients that connected but went quiet.
		IdleTimeout: 120 * time.Second,
	}

	//test comment
	// Log that we're starting — structured key-value pair.
    // Produces: {"level":"INFO","msg":"starting server","addr":":8080"}
	slog.Info("Starting Server", "addr", server.Addr)

	// ListenAndServe binds to the port and blocks forever, handling requests.
    // It only returns if something goes wrong — so anything after it
    // only runs on failure.
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server failed", "err", err)


        // Exit with code 1 — non-zero means failure.
        // Kubernetes uses this to know the process crashed
        // and needs to be restarted.
		os.Exit(1)
	}


	

}