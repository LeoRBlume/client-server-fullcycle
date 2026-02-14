package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/LeoRBlume/client-server-fullcycle/model"
	"github.com/gin-gonic/gin"

	_ "modernc.org/sqlite"
)

const (
	apiTimeout  = 200 * time.Millisecond
	dbTimeout   = 10 * time.Millisecond
	exchangeAPI = "https://economia.awesomeapi.com.br/json/last/USD-BRL"
	dbPath      = "cotacao.db"
)

type exchangeAPIResponse struct {
	USDBRL struct {
		Bid string `json:"bid"`
	} `json:"USDBRL"`
}

func main() {
	db, err := initDB()
	if err != nil {
		log.Fatalf("[SERVER] failed to init database: %v", err)
	}
	defer db.Close()
	log.Println("[SERVER] database initialized")

	r := gin.Default()

	r.GET("/cotacao", func(c *gin.Context) {
		ctx := c.Request.Context()

		// 1) Call exchange API with 200ms timeout
		apiCtx, apiCancel := context.WithTimeout(ctx, apiTimeout)
		defer apiCancel()

		quote, err := fetchExchangeRate(apiCtx)
		if err != nil {
			if apiCtx.Err() == context.DeadlineExceeded {
				log.Printf("[SERVER] [ERROR] timeout calling exchange API (limit: %v): %v", apiTimeout, err)
			} else {
				log.Printf("[SERVER] [ERROR] failed to fetch quote: %v", err)
			}
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "failed to fetch quote"})
			return
		}
		log.Printf("[SERVER] quote fetched: bid=%s", quote)

		// 2) Persist to SQLite with 10ms timeout
		dbCtx, dbCancel := context.WithTimeout(ctx, dbTimeout)
		defer dbCancel()

		if err := saveQuotation(dbCtx, db, quote); err != nil {
			if dbCtx.Err() == context.DeadlineExceeded {
				log.Printf("[SERVER] [ERROR] timeout persisting to database (limit: %v): %v", dbTimeout, err)
			} else {
				log.Printf("[SERVER] [ERROR] failed to save quote to database: %v", err)
			}
			// Still return the quote to the client
		} else {
			log.Printf("[SERVER] quote saved to database")
		}

		c.JSON(http.StatusOK, model.QuoteResponse{Bid: quote})
	})

	log.Println("[SERVER] listening on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("[SERVER] run failed: %v", err)
	}
}

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS quotes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			bid TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func fetchExchangeRate(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, exchangeAPI, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var data exchangeAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	return data.USDBRL.Bid, nil
}

func saveQuotation(ctx context.Context, db *sql.DB, bid string) error {
	_, err := db.ExecContext(ctx, "INSERT INTO quotes (bid) VALUES (?)", bid)
	return err
}
