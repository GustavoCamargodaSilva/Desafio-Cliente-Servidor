package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type CotacaoResponse struct {
	Bid string `json:"bid"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	cotacao, err := fetchCotacao(ctx)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Fatal("Erro: timeout ao receber cotação do servidor")
		}
		log.Fatalf("Erro ao buscar cotação: %v\n", err)
	}

	err = saveCotacaoToFile(cotacao.Bid)
	if err != nil {
		log.Fatalf("Erro ao salvar cotação no arquivo: %v\n", err)
	}

	fmt.Printf("Cotação salva com sucesso: Dólar: %s\n", cotacao.Bid)
}

func fetchCotacao(ctx context.Context) (*CotacaoResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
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

func saveCotacaoToFile(bid string) error {
	content := fmt.Sprintf("Dólar: %s", bid)
	err := os.WriteFile("cotacao.txt", []byte(content), 0644)
	if err != nil {
		return err
	}
	return nil
}
