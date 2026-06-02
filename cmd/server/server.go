package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	port := ":8080"
	mux := http.NewServeMux()
	err := os.MkdirAll("./data", os.ModePerm)
	if err != nil {
		panic(fmt.Sprintf("Failed to create data directory: %v", err))
	}
	const connectionString = "file:./data/cotacoes.db?cache=shared&mode=rwc"
	connection, err := sql.Open("sqlite3", connectionString)
	if err != nil {
		panic(err)
	}
	_, err = connection.Exec(`CREATE TABLE IF NOT EXISTS quotations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT, codein TEXT, name TEXT, high TEXT, low TEXT, 
    var_bid TEXT, pct_change TEXT, bid TEXT, ask TEXT, create_date TEXT
);`)
	if err != nil {
		panic(err)
	}
	defer connection.Close()
	handler := &Handler{db: connection}
	mux.HandleFunc("/cotacao", handler.QuotationHandler)
	fmt.Printf("Server running on port %s\n", port)
	http.ListenAndServe(port, mux)
}

type Quotations struct {
	USDBRL Quotation `json:"USDBRL"`
}

type Quotation struct {
	Code       string `json:"code"`
	Codein     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	CreateDate string `json:"create_date"`
}

type Handler struct {
	db *sql.DB
}

func (h *Handler) QuotationHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("Error fetching quotation: %v\n", err)
		http.Error(w, "Failed to fetch quotation", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "Failed to fetch quotation", http.StatusInternalServerError)
		return
	}
	var body Quotations
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		http.Error(w, "Failed to decode response", http.StatusInternalServerError)
		return
	}
	stmt, err := h.db.Prepare("INSERT INTO quotations (code, codein, name, high, low, var_bid, pct_change, bid, ask, create_date) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		fmt.Printf("Error preparing statement: %v\n", err)
		http.Error(w, "Failed to prepare statement", http.StatusInternalServerError)
		return
	}
	defer stmt.Close()
	dbContext, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err = stmt.ExecContext(dbContext, body.USDBRL.Code, body.USDBRL.Codein, body.USDBRL.Name, body.USDBRL.High, body.USDBRL.Low, body.USDBRL.VarBid, body.USDBRL.PctChange, body.USDBRL.Bid, body.USDBRL.Ask, body.USDBRL.CreateDate)
	if err != nil {
		fmt.Printf("Error executing statement: %v\n", err)
		http.Error(w, "Failed to execute statement", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"bid": body.USDBRL.Bid})
}
