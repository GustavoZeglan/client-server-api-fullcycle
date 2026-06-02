package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"text/template"
	"time"
)

func main() {
	RequestQuotation()
}

type Quotation struct {
	Bid string `json:"bid"`
}

func RequestQuotation() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:8080/cotacao", nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("Error fetching quotation: %v\n", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Failed to fetch quotation, status code: %d\n", resp.StatusCode)
		return
	}
	var body Quotation
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		fmt.Printf("Failed to decode response: %v\n", err)
		return
	}
	fmt.Printf("Current USD to BRL quotation: %s\n", body.Bid)
	WriteQuotationToFile(body)
}

func WriteQuotationToFile(quotation Quotation) {
	tmpl, err := template.New("quotation").Parse("Dólar:{{.Bid}}")
	if err != nil {
		fmt.Printf("Failed to create template: %v\n", err)
		return
	}
	file, err := os.Create("cotacao.txt")
	if err != nil {
		fmt.Printf("Failed to create file: %v\n", err)
		return
	}
	defer file.Close()
	err = tmpl.Execute(file, quotation)
	if err != nil {
		fmt.Printf("Failed to execute template: %v\n", err)
		return
	}
}
