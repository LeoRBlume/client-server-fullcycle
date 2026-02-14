package model

// QuoteResponse is the JSON returned by the server at GET /cotacao (field "bid" only).
type QuoteResponse struct {
	Bid string `json:"bid"`
}
