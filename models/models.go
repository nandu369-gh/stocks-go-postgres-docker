package models

// Stock represents a stock record.
type Stock struct {
	StockID int64  `json:"stockid"` // Unique stock ID
	Name    string `json:"name"`    // Stock name
	Price   int64  `json:"price"`   // Stock price
	Company string `json:"company"` // Company name
}
