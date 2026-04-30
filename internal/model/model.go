package model

// SourceType represents where the transaction originated.
type SourceType string

const (
	SourceGame    SourceType = "game"
	SourceServer  SourceType = "server"
	SourcePayment SourceType = "payment"
)

func (s SourceType) Valid() bool {
	switch s {
	case SourceGame, SourceServer, SourcePayment:
		return true
	}
	return false
}

// TransactionState is either win or lose.
type TransactionState string

const (
	StateWin  TransactionState = "win"
	StateLose TransactionState = "lose"
)

func (s TransactionState) Valid() bool {
	return s == StateWin || s == StateLose
}

// TransactionRequest is the incoming POST body.
type TransactionRequest struct {
	State         TransactionState `json:"state"`
	Amount        string           `json:"amount"`
	TransactionID string           `json:"transactionId"`
}

// TransactionResponse is returned on success.
type TransactionResponse struct {
	UserID  uint64 `json:"userId"`
	Balance string `json:"balance"`
	Message string `json:"message"`
}

// BalanceResponse is returned by GET /user/{userId}/balance.
type BalanceResponse struct {
	UserID  uint64 `json:"userId"`
	Balance string `json:"balance"`
}

// ErrorResponse is a generic error body.
type ErrorResponse struct {
	Error string `json:"error"`
}
