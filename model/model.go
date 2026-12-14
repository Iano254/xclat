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
	LogId        string  `gorm:"column:log_id;type:varchar(191);index" json:"log_id"`
	Reference    string  `gorm:"column:reference;type:varchar(191);uniqueIndex:idx_transactions_subtype_reference" json:"reference"`
	Remarks      string  `gorm:"column:remarks" json:"remarks"`
	Subtype      string  `gorm:"column:subtype;type:varchar(64);uniqueIndex:idx_transactions_subtype_reference" json:"subtype"`
	Type         string  `gorm:"column:type;type:varchar(32)" json:"type"`
	UpdateDate   string  `gorm:"column:update_date" json:"update_date"`
	Customer     int     `gorm:"column:customer" json:"customer"`
}

func (Transaction) TableName() string {
	return "transactions"
}

type Session struct {
	UserToken    string `gorm:"column:user_token;not null;index" json:"user_token"`
	SessionToken string `gorm:"column:session_token;not null;uniqueIndex" json:"session_token"`
	Platform     string `gorm:"column:platform;not null" json:"platform"`
	Currency     string `gorm:"column:currency;not null" json:"currency"`
	CreatedAt    string `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt    string `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (Session) TableName() string {
	return "xclat_sessions"
}

type XclatWithdraw struct {
	UserId       string  `gorm:"column:user_id;not null;index" json:"user_id"`
	SessionToken string  `gorm:"column:session_token;not null;index" json:"session_token"`
	Currency     string  `gorm:"column:currency;not null" json:"currency"`
	Amount       float64 `gorm:"column:amount;not null" json:"amount"`
	Game         string  `gorm:"column:game;not null" json:"game"`
	ActionId     string  `gorm:"column:action_id;not null;index" json:"action_id"`
	Action       string  `gorm:"column:action;not null" json:"action"`
	Provider     string  `gorm:"column:provider;not null" json:"provider"`
	ProviderTxId string  `gorm:"column:provider_tx_id;not null;uniqueIndex" json:"provider_tx_id"`
	Platform     string  `gorm:"column:platform" json:"platform"`
	CreatedAt    string  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt    string  `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (XclatWithdraw) TableName() string {
	return "xclat_withdraws"
}

type XclatDeposit struct {
	SessionToken         string  `gorm:"column:session_token;not null;index" json:"session_token"`
	Amount               float64 `gorm:"column:amount;not null" json:"amount"`
	Game                 string  `gorm:"column:game;not null" json:"game"`
	UserId               string  `gorm:"column:user_id;not null;index" json:"user_id"`
	ActionId             string  `gorm:"column:action_id;not null;index" json:"action_id"`
	Action               string  `gorm:"column:action;not null" json:"action"`
	Provider             string  `gorm:"column:provider;not null" json:"provider"`
	ProviderTxId         string  `gorm:"column:provider_tx_id;not null;uniqueIndex" json:"provider_tx_id"`
	Currency             string  `gorm:"column:currency;not null" json:"currency"`
	Platform             string  `gorm:"column:platform" json:"platform"`
	WithdrawProviderTxId string  `gorm:"column:withdraw_provider_tx_id;index" json:"withdraw_provider_tx_id"`
	CreatedAt            string  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt            string  `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (XclatDeposit) TableName() string {
	return "xclat_deposits"
}

type XclatRollback struct {
	SessionToken         string  `gorm:"column:session_token;not null;index" json:"session_token"`
	Amount               float64 `gorm:"column:amount;not null" json:"amount"`
	Game                 string  `gorm:"column:game;not null" json:"game"`
	UserId               string  `gorm:"column:user_id;not null;index" json:"user_id"`
	Provider             string  `gorm:"column:provider;not null" json:"provider"`
	ProviderTxId         string  `gorm:"column:provider_tx_id;not null;uniqueIndex" json:"provider_tx_id"`
	RollbackProviderTxId string  `gorm:"column:rollback_provider_tx_id;not null;index" json:"rollback_provider_tx_id"`
	ActionId             string  `gorm:"column:action_id;not null;index" json:"action_id"`
	Action               string  `gorm:"column:action;not null" json:"action"`
	Currency             string  `gorm:"column:currency" json:"currency"`
	Platform             string  `gorm:"column:platform" json:"platform"`
	CreatedAt            string  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt            string  `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (XclatRollback) TableName() string {
	return "xclat_rollback"
}
