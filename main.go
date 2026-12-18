package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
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

	ctx, cancel := context.WithCancelCause(r.Context())
	defer cancel(nil)
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}
    req, err := http.NewRequestWithContext(ctx, "POST", targetURL, r.Body)
    if err != nil {
	   	fmt.Printf("Could not init http.Flusher %v\n", err)
	    return
    }
    req.Header.Set("Authorization", r.Header.Get("Authorization"))
    req.Header.Set("Content-Type", "application/json")

    client := http.Client{}
    res, err := client.Do(req)
    if err != nil {
    	if r.Context().Err() != nil { // client left
     		return
     	}
      var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			http.Error(w, "upstream timeout", http.StatusGatewayTimeout)
		} else {
			fmt.Printf("upstream call failed: %v\n", err)
			http.Error(w, "upstream unavailable", http.StatusBadGateway)
		}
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
		if err != nil {
			if err == io.EOF && strings.Contains(line, "data: [DONE]"){
				break
			} else if r.Context().Err() != nil {
				return
			} else {
				fmt.Printf("Broken stream %v\n", err)
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.Write([]byte("Incomplete stream"))
				break
			}
		}	
		if len(line) > 0 {
			if captureTTF {
				elapsed = time.Since(start)
				fmt.Printf("%v\n", elapsed)
				captureTTF = false
			}
   			if _, err := w.Write([]byte(line)); err != nil {
				return // client gone
			}
		    flusher.Flush()
			size += len(line)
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