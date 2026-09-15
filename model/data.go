package model

import "time"

type GetCasioGamesResponse struct {
	Error       string           `json:"error"`
	Description string           `json:"description"`
	GameList    []CasinoGamesRes `json:"gameList"`
}
type CasinoGamesRes struct {
	ID                   uint     `gorm:"primaryKey"`
	GameID               string   `gorm:"column:game_id;not null" json:"gameID"`
	GameName             string   `gorm:"column:game_name;not null" json:"gameName"`
	GameTypeID           string   `gorm:"column:game_type_id;not null" json:"gameTypeID"`
	TypeDescription      string   `gorm:"column:type_description" json:"typeDescription"`
	Technology           string   `gorm:"column:technology" json:"technology"`
	Platform             string   `gorm:"column:platform" json:"platform"`
	DemoGameAvailable    bool     `gorm:"column:demo_game_available" json:"demoGameAvailable"`
	AspectRatio          string   `gorm:"column:aspect_ratio" json:"aspectRatio"`
	TechnologyID         string   `gorm:"column:technology_id" json:"technologyID"`
	GameIdNumeric        int      `gorm:"column:game_id_numeric" json:"gameIdNumeric"`
	Jurisdictions        []string ` json:"jurisdictions"`
	FrbAvailable         bool     `gorm:"column:frb_available" json:"frbAvailable"`
	VariableFrbAvailable bool     `gorm:"column:variable_frb_available" json:"variableFrbAvailable"`
	Lines                int      `gorm:"column:lines" json:"lines"`
	DataType             string   `gorm:"column:data_type" json:"dataType"`
	Features             []string ` json:"features"`
}
type GameUrlResponse struct {
	Error       string `json:"error"`
	Description string `json:"description"`
	GameURL     string `json:"gameURL"`
}
type GameUrlLocalPayload struct {
	Symbol           string `json:"symbol"`
	Token            string `json:"token"`
	ExternalPlayerId string `json:"external_player_id"`
	PlayMode         string `json:"play_mode"`
}
type JackpotWinnersRequest struct {
	StartTimePoint string `json:"start_time_point"`
	EndTimePoint   string `json:"end_time_point"`
}

type AuthenticateRequest struct {
	UserToken    string `json:"user_token"`
	SessionToken string `json:"session_token"`
	Platform     string `json:"platform"`
	Currency     string `json:"currency"`
}

type AuthenticateResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		UserId   string  `json:"user_id"`
		Username string  `json:"username"`
		Balance  float64 `json:"balance"`
		Currency string  `json:"currency"`
	} `json:"data"`
}

type PlayerInfoRequest struct {
	UserId       string `json:"user_id"`
	SessionToken string `json:"session_token"`
	Currency     string `json:"currency"`
}
type PlayerInfoResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		UserId   string  `json:"user_id"`
		Username string  `json:"username"`
		Balance  float64 `json:"balance"`
		Currency string  `json:"currency"`
	} `json:"data"`
}
type WithdrawRequest struct {
	UserId       string  `json:"user_id"`
	SessionToken string  `json:"session_token"`
	Currency     string  `json:"currency"`
	Amount       float64 `json:"amount"`
	Game         any     `json:"game"`
	ActionId     int64   `json:"action_id"`
	Action       string  `json:"action"`
	Provider     string  `json:"provider"`
	ProviderTxId int64   `json:"provider_tx_id"`
	Platform     string  `json:"platform"`
}
type WithdrawResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		OperatorTxId string `json:"operator_tx_id"`
		NewBalance   int    `json:"new_balance"`
		OldBalance   int    `json:"old_balance"`
		UserId       string `json:"user_id"`
		Currency     string `json:"currency"`
		Provider     string `json:"provider"`
		ProviderTxId string `json:"provider_tx_id"`
	} `json:"data"`
}

type DepositRequest struct {
	SessionToken         string  `json:"session_token"`
	Amount               float64 `json:"amount"`
	Game                 any     `json:"game"`
	UserId               string  `json:"user_id"`
	ActionId             int64   `json:"action_id"`
	Action               string  `json:"action"`
	Provider             string  `json:"provider"`
	ProviderTxId         int64   `json:"provider_tx_id"`
	Currency             string  `json:"currency"`
	Platform             string  `json:"platform"`
	WithdrawProviderTxId int64   `json:"withdraw_provider_tx_id"`
}
type DepositResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		OperatorTxId string `json:"operator_tx_id"`
		NewBalance   int    `json:"new_balance"`
		OldBalance   int    `json:"old_balance"`
		UserId       string `json:"user_id"`
		Currency     string `json:"currency"`
		Provider     string `json:"provider"`
		ProviderTxId string `json:"provider_tx_id"`
	} `json:"data"`
}
type RollbackRequest struct {
	SessionToken         string  `json:"session_token"`
	Amount               float64 `json:"amount"`
	Game                 any     `json:"game"`
	UserId               string  `json:"user_id"`
	Provider             string  `json:"provider"`
	ProviderTxId         string  `json:"provider_tx_id"`
	RollbackProviderTxId string  `json:"rollback_provider_tx_id"`
	ActionId             string  `json:"action_id"`
	Action               string  `json:"action"`
}
type RollbackResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		UserId       string `json:"user_id"`
		OperatorTxId string `json:"operator_tx_id"`
		Provider     string `json:"provider"`
		ProviderTxId string `json:"provider_tx_id"`
		OldBalance   int    `json:"old_balance"`
		NewBalance   int    `json:"new_balance"`
		Currency     string `json:"currency"`
	} `json:"data"`
}

type WalletResponse struct {
	Message string      `json:"message"`
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"`
}

type BalanceResponse struct {
	CurrencyCode string  `json:"CurrencyCode"`
	Amount       float64 `json:"amount"`
}
type RefundResponse struct {
	TransactionId int64  `json:"transactionId"`
	Error         int    `json:"error"`
	Description   string `json:"description"`
}
type BetRequest struct {
	TransactionId   string  `json:"TransactionId"`
	TransactionType string  `json:"TransactionType"`
	Amount          float64 `json:"Amount"`
	CurrencyCode    string  `json:"CurrencyCode"`
	TransactionInfo struct {
		Source               string `json:"Source"`
		GameName             string `json:"GameName"`
		RoundId              string `json:"RoundId"`
		GameNumber           string `json:"GameNumber"`
		CashierTransacitonId int    `json:"CashierTransacitonId"`
	} `json:"TransactionInfo"`
}

type ResultRequest struct {
	TransactionId   string  `json:"TransactionId"`
	TransactionType string  `json:"TransactionType"`
	Amount          float64 `json:"Amount"`
	CurrencyCode    string  `json:"CurrencyCode"`
	TransactionInfo struct {
		Source               string `json:"Source"`
		BetTransactionId     string `json:"BetTransactionId"`
		GameName             string `json:"GameName"`
		RoundId              string `json:"RoundId"`
		GameNumber           string `json:"GameNumber"`
		CashierTransacitonId int    `json:"CashierTransacitonId"`
	} `json:"TransactionInfo"`
}
type CloseRoundRequest struct {
	TransactionType string  `json:"TransactionType"`
	TransactionId   string  `json:"TransactionId"`
	IsRetry         bool    `json:"IsRetry"`
	CurrencyCode    string  `json:"CurrencyCode"`
	Amount          float64 `json:"Amount"`
	TransactionInfo struct {
		BetTransactionIds    []string  `json:"BetTransactionIds"`
		TotalWon             float64   `json:"TotalWon"`
		GameName             string    `json:"GameName"`
		RoundId              string    `json:"RoundId"`
		GameNumber           string    `json:"GameNumber"`
		Source               string    `json:"Source"`
		CashierTransacitonId int       `json:"CashierTransacitonId"`
		RoundLong            int64     `json:"RoundLong"`
		TransactionDate      time.Time `json:"TransactionDate"`
		RoundDate            time.Time `json:"RoundDate"`
		OriginalSessionId    string    `json:"OriginalSessionId"`
	} `json:"TransactionInfo"`
}
type TransactionRequest struct {
	TransactionId   string  `json:"TransactionId"`
	TransactionType string  `json:"TransactionType"`
	Amount          float64 `json:"Amount"`
	CurrencyCode    string  `json:"CurrencyCode"`
	TransactionInfo struct {
		Source                  string    `json:"Source"`
		BetTransactionId        *string   `json:"BetTransactionId,omitempty"` // Optional
		GameName                string    `json:"GameName"`
		RoundId                 string    `json:"RoundId"`
		GameNumber              string    `json:"GameNumber"`
		JetXCoefficient         *float64  `json:"JetXCoefficient,omitempty"`         // Optional
		JetXCashoutCoefficients []float64 `json:"JetXCashoutCoefficients,omitempty"` // Optional
		JetXBets                []float64 `json:"JetXBets,omitempty"`                // Optional
		CashierTransacitonId    int       `json:"CashierTransacitonId"`
	} `json:"TransactionInfo"`
}

type BetResponse struct {
	TransactionId string  `json:"TransactionId"`
	Balance       float64 `json:"Balance"`
}
type ResultResponse struct {
	TransactionId string  `json:"TransactionId"`
	Balance       float64 `json:"Balance"`
}
