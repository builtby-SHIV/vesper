package main

import (
	"fmt"
	"io"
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

func nonStreaming(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
			return
	}
    req, err := http.NewRequest("POST", targetURL, r.Body)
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
    
	// _, err = io.ReadAll(res.Body)
	// if err != nil {
	// 	fmt.Printf("Error reading response: %v\n", err)
	// 	return
	// }

	
	// NOTE: fix the response payload and set the content header and size before sending back to the client
    
	w.WriteHeader(res.StatusCode)
	io.Copy(w, res.Body)
	flusher.Flush()
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/chat/completions", nonStreaming)
	httpServer := &http.Server{Addr: ":3000", Handler: mux}

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}