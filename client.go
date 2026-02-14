package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/LeoRBlume/client-server-fullcycle/model"
)

const (
	clientTimeout = 300 * time.Millisecond
	serverURL     = "http://localhost:8080/cotacao"
	outputFile    = "cotacao.txt"
)

func main() {
	log.Println("[CLIENT] requesting quote from server")

	ctx, cancel := context.WithTimeout(context.Background(), clientTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, serverURL, nil)
	if err != nil {
		log.Fatalf("[CLIENT] [ERROR] create request: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Printf("[CLIENT] [ERROR] timeout receiving server response (limit: %v): %v", clientTimeout, err)
		} else {
			log.Printf("[CLIENT] [ERROR] request failed: %v", err)
		}
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("[CLIENT] [ERROR] server returned status %d: %s", resp.StatusCode, string(body))
		os.Exit(1)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[CLIENT] [ERROR] read response body: %v", err)
		os.Exit(1)
	}

	if ctx.Err() == context.DeadlineExceeded {
		log.Printf("[CLIENT] [ERROR] timeout receiving server response (limit: %v)", clientTimeout)
		os.Exit(1)
	}

	var data model.QuoteResponse
	if err := json.Unmarshal(body, &data); err != nil {
		log.Printf("[CLIENT] [ERROR] decode JSON: %v", err)
		os.Exit(1)
	}

	content := "Dólar: " + data.Bid + "\n"
	if err := os.WriteFile(outputFile, []byte(content), 0644); err != nil {
		log.Printf("[CLIENT] [ERROR] write file %s: %v", outputFile, err)
		os.Exit(1)
	}

	log.Printf("[CLIENT] quote saved to %s: Dólar: %s", outputFile, data.Bid)
}
