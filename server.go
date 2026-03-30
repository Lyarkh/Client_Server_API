package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

type CotacaoResponse struct {
	USDBRL struct {
		Bid        string `json:"bid"`
		CreateDate string `json:"create_date"`
	} `json:"USDBRL"`
}

type BidResponse struct {
	Bid string `json:"bid"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite", "./cotacoes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS cotacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		bid TEXT NOT NULL,
		create_date TEXT NOT NULL
	)`)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/cotacao", handleCotacao)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	log.Println("Server rodando na porta 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleCotacao(w http.ResponseWriter, r *http.Request) {
	cotacao, err := fetchCotacao()
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Timeout ao buscar cotacao da API externa")
		} else {
			log.Println("Erro ao buscar cotacao:", err)
		}
		http.Error(w, "Erro ao buscar cotacao", http.StatusInternalServerError)
		return
	}

	err = saveCotacao(cotacao.USDBRL.Bid, cotacao.USDBRL.CreateDate)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Timeout ao salvar cotacao no banco")
		} else {
			log.Println("Erro ao salvar cotacao no banco:", err)
		}
		http.Error(w, "Erro ao salvar cotacao", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(BidResponse{Bid: cotacao.USDBRL.Bid}); err != nil {
		log.Println("Erro ao encodar resposta:", err)
	}
}

func fetchCotacao() (*CotacaoResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var cotacao CotacaoResponse
	err = json.Unmarshal(body, &cotacao)
	if err != nil {
		return nil, err
	}

	return &cotacao, nil
}

func saveCotacao(bid, createDate string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := db.ExecContext(ctx, "INSERT INTO cotacoes (bid, create_date) VALUES (?, ?)", bid, createDate)
	return err
}
