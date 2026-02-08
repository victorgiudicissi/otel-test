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
	"os/signal"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var (
	name      = "github.com/victorgiudicissi/otel-test"
	tracer    = otel.Tracer(name)
	meter     = otel.Meter(name)
	logger    = otelslog.NewLogger(name)
	googleCnt metric.Int64Counter
	fetchCnt  metric.Int64Counter
)

// Response é a estrutura de resposta da API
type Response struct {
	Status        string `json:"status"`
	Message       string `json:"message"`
	GoogleStatus  int    `json:"google_status,omitempty"`
	ContentLength int64  `json:"content_length,omitempty"`
	Error         string `json:"error,omitempty"`
}

// healthCheck retorna o status da API
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := Response{
		Status:  "ok",
		Message: "API está funcionando corretamente",
	}
	json.NewEncoder(w).Encode(response)
}

// fetchGoogle faz uma requisição para google.com
func fetchGoogle(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "fetchGoogle")
	defer span.End()

	googleCnt.Add(ctx, 1)

	w.Header().Set("Content-Type", "application/json")

	// Faz requisição GET para o Google
	client := &http.Client{}
	req, err := http.NewRequest("GET", "https://www.google.com", nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		response := Response{
			Status: "error",
			Error:  fmt.Sprintf("Erro ao criar requisição: %v", err),
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	// Adiciona user agent para evitar bloqueios
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	req = req.WithContext(ctx)

	resp, err := client.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		response := Response{
			Status: "error",
			Error:  fmt.Sprintf("Erro ao conectar ao Google: %v", err),
		}
		json.NewEncoder(w).Encode(response)
		return
	}
	defer resp.Body.Close()

	// Lê o corpo da resposta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		response := Response{
			Status: "error",
			Error:  fmt.Sprintf("Erro ao ler resposta: %v", err),
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	w.WriteHeader(http.StatusOK)
	response := Response{
		Status:        "success",
		Message:       "Requisição ao Google realizada com sucesso",
		GoogleStatus:  resp.StatusCode,
		ContentLength: int64(len(body)),
	}
	json.NewEncoder(w).Encode(response)
}

// fetchURL faz uma requisição para uma URL especificada
func fetchURL(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "fetchURL")
	defer span.End()

	w.Header().Set("Content-Type", "application/json")

	// Obtém a URL do query parameter
	url := r.URL.Query().Get("url")
	if url == "" {
		w.WriteHeader(http.StatusBadRequest)
		response := Response{
			Status: "error",
			Error:  "Parâmetro 'url' é obrigatório",
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	fetchCnt.Add(ctx, 1, metric.WithAttributes(attribute.String("url", url)))

	// Faz requisição GET para a URL especificada
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		response := Response{
			Status: "error",
			Error:  fmt.Sprintf("URL inválida: %v", err),
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	req = req.WithContext(ctx)

	resp, err := client.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		response := Response{
			Status: "error",
			Error:  fmt.Sprintf("Erro ao conectar: %v", err),
		}
		json.NewEncoder(w).Encode(response)
		return
	}
	defer resp.Body.Close()

	// Lê o corpo da resposta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		response := Response{
			Status: "error",
			Error:  fmt.Sprintf("Erro ao ler resposta: %v", err),
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	w.WriteHeader(http.StatusOK)
	response := Response{
		Status:        "success",
		Message:       fmt.Sprintf("Requisição para %s realizada com sucesso", url),
		GoogleStatus:  resp.StatusCode,
		ContentLength: int64(len(body)),
	}
	json.NewEncoder(w).Encode(response)
}

func main() {
	// Handle SIGINT (CTRL+C) gracefully.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Set up OpenTelemetry.
	otelShutdown, err := setupOTelSDK(ctx)
	if err != nil {
		log.Fatalln(err)
	}
	// Handle shutdown properly so nothing leaks.
	defer func() {
		err = errors.Join(err, otelShutdown(context.Background()))
	}()

	googleCnt, err = meter.Int64Counter("google.calls",
		metric.WithDescription("The number of google endpoint calls"),
		metric.WithUnit("{count}"))

	fetchCnt, err = meter.Int64Counter("fetch.requests",
		metric.WithDescription("The number of fetch endpoint calls"),
		metric.WithUnit("{count}"))

	// Define os endpoints
	http.HandleFunc("/", healthCheck)
	http.HandleFunc("/google", fetchGoogle)
	http.HandleFunc("/fetch", fetchURL)

	// Inicia o servidor
	port := ":8080"
	fmt.Printf("API iniciada na porta %s\n", port)
	fmt.Println("Endpoints disponíveis:")
	fmt.Println("  GET http://localhost:8080/ - Status da API")
	fmt.Println("  GET http://localhost:8080/google - Faz requisição para Google")
	fmt.Println("  GET http://localhost:8080/fetch?url=<URL> - Faz requisição para URL especificada")

	log.Fatal(http.ListenAndServe(port, nil))
}
