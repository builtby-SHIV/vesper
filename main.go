package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
)

type AddRequest struct{
	authToken string // for now user will send the auth token
	model string
	message string
	stream bool
}

const targetURL = "https://api.groq.com/openai/v1/chat/completions"

func outboundRequest(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}
    req, err := http.NewRequestWithContext(r.Context(), "POST", targetURL, r.Body)
    if err != nil {
	   	fmt.Printf("Could not init http.Flusher %v\n", err)
	    return
    }
    req.Header.Set("Authorization", "Bearer ")
    req.Header.Set("Content-Type", "application/json")

    client := http.Client{}
    res, err := client.Do(req)
    if err != nil {
	   	fmt.Printf("Request Failed %v\n", err)
	    return
    }
    defer res.Body.Close()	

	for k, values := range res.Header {
		for _, v := range values {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(res.StatusCode)
	scanner := bufio.NewScanner(res.Body)
	for scanner.Scan() {
		line := scanner.Text()
	    w.Write([]byte(line))
	    flusher.Flush()
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Read Failed %v\n", err)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(500)
		w.Write([]byte("Read has failed"))
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/chat/completions", outboundRequest)
	httpServer := &http.Server{Addr: ":3000", Handler: mux}

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}