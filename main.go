package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
)

type AddRequest struct{
	authToken string // for now user will send the auth token
	model string
	message string
	stream bool
}

const targetURL = "https://api.groq.com/openai/v1/chat/completions"

func outboundRequest(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	captureTTF := true
	var (
		elapsed time.Duration
		size	int
	)
	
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
    req.Header.Set("Authorization", r.Header.Get("Authorization"))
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

	scanner := bufio.NewReader(res.Body)
	for {
		line, err := scanner.ReadString('\n')
		if len(line) > 0 {
			if captureTTF {
				elapsed = time.Since(start)
				fmt.Printf("%v\n", elapsed)
				captureTTF = false
			}
		    w.Write([]byte(line))
		    flusher.Flush()
			size += len(line)
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Printf("Parsing for client failed %v\n", err)
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Write([]byte("Read has failed"))
			break
		}	
	}
	w.Header().Set(http.TrailerPrefix+"X-Total-Bytes", strconv.Itoa(size))
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/chat/completions", outboundRequest)
	httpServer := &http.Server{Addr: ":3000", Handler: mux}

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}