package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type BidResponse struct {
	Bid string `json:"bid"`
}

func main() {
	serverHost := os.Getenv("SERVER_HOST")
	if serverHost == "" {
		serverHost = "localhost"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	url := fmt.Sprintf("http://%s:8080/cotacao", serverHost)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Fatal(err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Timeout ao buscar cotacao do server")
		} else {
			log.Println("Erro ao buscar cotacao do server:", err)
		}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Server retornou status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	var bid BidResponse
	err = json.Unmarshal(body, &bid)
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile("cotacao.txt", []byte(fmt.Sprintf("Dolar: %s", bid.Bid)), 0644)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Cotacao salva: Dolar: %s\n", bid.Bid)
}
