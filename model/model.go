package model

type Test struct {
	ID       uint   `gorm:"primaryKey"`
	Email    string `gorm:"not null" json:"email"`
	Password string `gorm:"not null" json:"password"`
}

type Transaction struct {
	ID           int     `gorm:"primaryKey;autoIncrement" json:"id"`
	Amount       float64 `gorm:"column:amount" json:"amount"`
	Balance      float64 `gorm:"column:balance" json:"balance"`
	CreationDate string  `gorm:"column:creation_date" json:"creation_date"`
	LogId        string  `gorm:"column:log_id" json:"log_id"`
	Reference    string  `gorm:"column:reference" json:"reference"`
	Remarks      string  `gorm:"column:remarks" json:"remarks"`
	Subtype      string  `gorm:"column:subtype" json:"subtype"`
	Type         string  `gorm:"column:type" json:"type"`
	UpdateDate   string  `gorm:"column:update_date" json:"update_date"`
	Customer     int     `gorm:"column:customer" json:"customer"`
}

func (Transaction) TableName() string {
	return "transactions"
}

type Session struct {
	UserToken    string `gorm:"not null" json:"user_token"`
	SessionToken string `gorm:"not null" json:"session_token"`
	Platform     string `gorm:"not null" json:"platform"`
	Currency     string `gorm:"not null" json:"currency"`
	CreatedAt    string `gorm:"not null" json:"created_at"`
	UpdatedAt    string `gorm:"not null" json:"updated_at"`
}

func (Session) TableName() string {
	return "spribe_sessions"
}

type SpribeWithdraw struct {
	UserId       string  `json:"user_id"`
	SessionToken string  `json:"session_token"`
	Currency     string  `json:"currency"`
	Amount       float64 `json:"amount"`
	Game         string  `json:"game"`
	ActionId     string  `json:"action_id"`
	Action       string  `json:"action"`
	Provider     string  `json:"provider"`
	ProviderTxId string  `json:"provider_tx_id"`
	Platform     string  `json:"platform"`
	CreatedAt    string  `gorm:"not null" json:"created_at"`
	UpdatedAt    string  `gorm:"not null" json:"updated_at"`
}

func (SpribeWithdraw) TableName() string {
	return "spribe_withdraws"
}

type SpribeDeposit struct {
	SessionToken         string  `json:"session_token"`
	Amount               float64 `json:"amount"`
	Game                 string  `json:"game"`
	UserId               string  `json:"user_id"`
	ActionId             string  `json:"action_id"`
	Action               string  `json:"action"`
	Provider             string  `json:"provider"`
	ProviderTxId         string  `json:"provider_tx_id"`
	Currency             string  `json:"currency"`
	Platform             string  `json:"platform"`
	WithdrawProviderTxId string  `json:"withdraw_provider_tx_id"`
	CreatedAt            string  `gorm:"not null" json:"created_at"`
	UpdatedAt            string  `gorm:"not null" json:"updated_at"`
}

func (SpribeDeposit) TableName() string {
	return "spribe_deposits"
}

type SpribeRollback struct {
	SessionToken         string  `json:"session_token"`
	Amount               float64 `json:"amount"`
	Game                 string  `json:"game"`
	UserId               string  `json:"user_id"`
	Provider             string  `json:"provider"`
	ProviderTxId         string  `json:"provider_tx_id"`
	RollbackProviderTxId string  `json:"rollback_provider_tx_id"`
	ActionId             string  `json:"action_id"`
	Action               string  `json:"action"`
	CreatedAt            string  `gorm:"not null" json:"created_at"`
	UpdatedAt            string  `gorm:"not null" json:"updated_at"`
}

func (SpribeRollback) TableName() string {
	return "spribe_rollback"
}
