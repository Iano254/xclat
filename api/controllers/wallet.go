package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/xclat/model"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (a Controller) Authenticate(c *gin.Context) {
	// Get config values
	log.Println("Found authenticate request ")
	var requestPayload model.AuthenticateRequest
	if err := c.BindJSON(&requestPayload); err != nil {
		log.Println(err.Error())
		res := new(model.AuthenticateResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return
	}
	log.Println("Completed binding authenticate request ")
	currencyCode := a.configuredCurrency()
	token := requestPayload.UserToken
	if strings.EqualFold(token, "demo") && requestPayload.SessionToken != "" {
		res := model.AuthenticateResponse{
			Code:    200,
			Message: "ok",
			Data: struct {
				UserId   string  `json:"user_id"`
				Username string  `json:"username"`
				Balance  float64 `json:"balance"`
				Currency string  `json:"currency"`
			}{
				UserId:   "demo",
				Username: "Demo",
				Balance:  0,
				Currency: currencyCode,
			},
		}
		c.IndentedJSON(http.StatusOK, res)
		return
	}
	// Find the user
	var uid, keyUid int64
	var name, bal string
	var bonus float64

	err := a.DB.QueryRow("select uid from tokens where key = $1", token).Scan(&keyUid)
	if err != nil {
		log.Println("Error getting player uid", err.Error())
		res := new(model.AuthenticateResponse)
		res.Code = 401
		res.Message = "User token is invalid"

		c.JSON(http.StatusOK, res)
		return

	}
	log.Println("Completed getting player uid")
	err = a.DB.QueryRow("select id,name,balance::json->'kes' as balance,bonus from users where id = $1", keyUid).Scan(&uid, &name, &bal, &bonus)
	if err != nil {
		log.Println("Error getting player profile", err.Error())
		res := new(model.AuthenticateResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return
	}

	session := model.Session{
		UserToken:    requestPayload.UserToken,
		SessionToken: requestPayload.SessionToken,
		Platform:     requestPayload.Platform,
		Currency:     requestPayload.Currency,
		CreatedAt:    a.getCurrentTime(),
		UpdatedAt:    a.getCurrentTime(),
	}

	log.Println("Creating session ", session)
	result := a.GDB.Create(&session)
	if result.Error != nil {
		log.Println("Error inserting session ", result.Error.Error())
		res := new(model.AuthenticateResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return

	}
	bonus = math.Floor(bonus*100) / 100
	res := model.AuthenticateResponse{
		Code:    200,
		Message: "Ok",
		Data: struct {
			UserId   string  `json:"user_id"`
			Username string  `json:"username"`
			Balance  float64 `json:"balance"`
			Currency string  `json:"currency"`
		}{
			UserId:   strconv.Itoa(int(uid)),
			Username: name,
			Balance:  GiveMeCash(bal),
			Currency: currencyCode,
		},
	}

	jsonResponse, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		fmt.Println("Error marshaling to JSON:", err)
		return
	}
	log.Println("Response JSON: \n", string(jsonResponse))

	c.IndentedJSON(http.StatusOK, res)
	return
}
func (a Controller) PlayerInfo(c *gin.Context) {

	// Read the raw request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.WithdrawResponse{
			Code:    500,
			Message: "Failed to read request body",
		})
		return
	}

	// Log the raw body
	log.Println("Raw request payload:", string(body))

	// Restore the body for BindJSON to use
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	// Get header fields
	var requestPayload model.PlayerInfoRequest
	if err := c.BindJSON(&requestPayload); err != nil {
		log.Println(err.Error())
		res := new(model.PlayerInfoResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return
	}
	// Find the user
	uidInt, _ := strconv.Atoi(requestPayload.UserId)
	if requestPayload.UserId == "demo" {
		res := new(model.PlayerInfoResponse)
		res.Code = 200
		res.Message = "ok"
		res.Data.UserId = "demo"
		res.Data.Balance = 0
		res.Data.Currency = a.configuredCurrency()
		res.Data.Username = "Demo"
		c.IndentedJSON(http.StatusOK, res)
		return
	}
	var uid int64
	var name, bal string
	var bonus float64

	err = a.DB.QueryRow("select id,name,balance::json->'kes' as balance,bonus from users where id = $1", uidInt).Scan(&uid, &name, &bal, &bonus)
	if err != nil {
		log.Println("Error getting player profile")
		res := new(model.PlayerInfoResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return

	}
	bonus = math.Floor(bonus*100) / 100
	res := new(model.PlayerInfoResponse)
	res.Code = 200
	res.Message = "ok"
	res.Data.UserId = fmt.Sprintf("%d", uidInt)
	res.Data.Balance = GiveMeCash(bal)
	res.Data.Currency = a.configuredCurrency()
	res.Data.Username = name

	c.IndentedJSON(http.StatusOK, res)
	return
}

func (a Controller) configuredCurrency() string {
	currency := strings.ToUpper(a.Config.Section("xclat").Key("currency_code").String())
	if currency == "" {
		return "KES"
	}
	return currency
}

func isFreeBetPromo(promo *model.Promo) bool {
	if promo == nil {
		return false
	}
	return promo.Active || strings.EqualFold(promo.Type, "FREE_BET")
}

func transferResponse(code int, message string, userID, operatorTxID, provider, providerTxID string, oldBalance, newBalance float64, currency string) model.TransferData {
	return model.TransferData{
		UserId:       userID,
		OperatorTxId: operatorTxID,
		Provider:     provider,
		ProviderTxId: providerTxID,
		OldBalance:   model.Money(math.Round(oldBalance*100) / 100),
		NewBalance:   model.Money(math.Round(newBalance*100) / 100),
		Currency:     currency,
	}
}

func FindDuplicateTransaction(a Controller, reference string, subtype string) (*model.Transaction, error) {
	var duplicateTransaction model.Transaction
	err := a.GDB.Where("subtype = ? and reference = ?", subtype, reference).First(&duplicateTransaction).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &duplicateTransaction, nil
}
func CheckDuplicateTransaction(a Controller, reference string, subtype string) (result bool, transactionId string, e error) {
	var duplicateTransaction model.Transaction
	err := a.GDB.Where("subtype = ? and reference = ?", subtype, reference).First(&duplicateTransaction).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Record does not exist
		log.Println("No duplicate transaction found.")
		return false, "", nil
	} else if err != nil {
		// Some other error occurred
		log.Printf("Error: %v\n", err)
		return false, "", err
	} else {
		// Record exists
		log.Println("Duplicate transaction found:", duplicateTransaction)
		return true, duplicateTransaction.LogId, nil
	}
}
func DebitAmount(bonus, cashBalance, amount float64) (float64, float64, float64, error) {
	if amount <= 0 {
		return bonus, cashBalance, 0, fmt.Errorf("amount to debit must be greater than zero")
	}
	remaining := 0.0
	if amount <= cashBalance {
		// Debit entirely from cash balance
		cashBalance -= amount
	} else {
		// Not enough funds in both balances
		return bonus, cashBalance, remaining, fmt.Errorf("insufficient funds")
	}

	return bonus, cashBalance, remaining, nil
}

func (a Controller) Withdraw(c *gin.Context) {
	// Read the raw request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.WithdrawResponse{
			Code:    500,
			Message: "Failed to read request body",
		})
		return
	}

	// Log the raw body
	log.Println("Raw request payload:", string(body))

	// Restore the body for BindJSON to use
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

	// Get request data
	var requestPayload model.WithdrawRequest
	if err := c.BindJSON(&requestPayload); err != nil {
		log.Println("Error binding json: ", err.Error())
		c.JSON(http.StatusBadRequest, model.WithdrawResponse{
			Code:    400,
			Message: "Invalid request",
		})
		return
	}
	if requestPayload.Amount <= 0 {
		c.JSON(http.StatusOK, model.WithdrawResponse{
			Code:    400,
			Message: "amount must be greater than zero",
		})
		return
	}
	if !strings.EqualFold(requestPayload.Provider, "xclat") || !strings.EqualFold(fmt.Sprintf("%v", requestPayload.Game), "aviator") {
		c.JSON(http.StatusOK, model.WithdrawResponse{
			Code:    400,
			Message: "Invalid provider or game",
		})
		return
	}

	uidInt, err := strconv.Atoi(requestPayload.UserId)
	if err != nil {
		c.JSON(http.StatusOK, model.WithdrawResponse{
			Code:    401,
			Message: "Invalid userId",
		})
		return
	}

	// Begin transaction
	tx, err := a.DB.Begin()
	if err != nil {
		log.Println("Error starting transaction:", err)
		c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	// Lock the user row FOR UPDATE
	var uid int64
	var name, bal string
	var bonus float64
	err = tx.QueryRow(`
		SELECT id, name, balance::json->'kes' AS balance, bonus
		FROM users 
		WHERE id = $1 
		FOR UPDATE`, uidInt).Scan(&uid, &name, &bal, &bonus)
	if err != nil {
		tx.Rollback()
		log.Println("Error getting player profile:", err)
		c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	bonus = math.Floor(bonus*100) / 100
	cashBalance := GiveMeCash(bal)
	balance := bonus + cashBalance

	// Check duplicate transaction
	duplicate, err := FindDuplicateTransaction(a, requestPayload.ProviderTxId, "Xclat Withdrawal")
	if err != nil {
		tx.Rollback()
		log.Println("Error checking duplicate transaction:", err)
		c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}
	if duplicate != nil {
		log.Println("Duplicate transaction found:", duplicate.LogId)
		err := tx.Rollback()
		if err != nil {
			log.Println("Error rolling back:", err.Error())
			c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
				Code:    500,
				Message: "Internal error",
			})
			return
		}
		oldBalance := duplicate.Balance + duplicate.Amount
		c.JSON(http.StatusOK, model.WithdrawResponse{
			Code:    409,
			Message: "Duplicate transaction",
			Data: transferResponse(
				409,
				"Duplicate transaction",
				requestPayload.UserId,
				duplicate.LogId,
				requestPayload.Provider,
				requestPayload.ProviderTxId,
				oldBalance,
				duplicate.Balance,
				a.configuredCurrency(),
			),
		})
		return
	}

	betAmount := requestPayload.Amount
	freeBet := isFreeBetPromo(requestPayload.Promo)
	if !freeBet && betAmount > balance {
		err = tx.Rollback()
		if err != nil {
			log.Println("Error rolling back:", err.Error())
			c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
				Code:    500,
				Message: "Internal error",
			})
			return
		}
		c.JSON(http.StatusOK, model.WithdrawResponse{
			Code:    402,
			Message: "Insufficient fund",
		})
		return
	}
	// Deduct balance
	newBonus, newCashBalance := bonus, cashBalance
	appliedAmount := betAmount
	if freeBet {
		appliedAmount = 0
	} else {
		newBonus, newCashBalance, _, _ = DebitAmount(bonus, cashBalance, betAmount)
	}
	balString := fmt.Sprintf("%.2f", newCashBalance)
	// Create transaction record
	newUUID := uuid.New().String()
	transaction := model.Transaction{
		Amount:       appliedAmount,
		CreationDate: a.getCurrentTime(),
		LogId:        newUUID,
		Reference:    requestPayload.ProviderTxId,
		Remarks:      fmt.Sprintf("Xclat Withdrawal Transaction Balance: %.2f", newCashBalance),
		Subtype:      "Xclat Withdrawal",
		Type:         "DEBIT",
		UpdateDate:   a.getCurrentTime(),
		Customer:     uidInt,
		Balance:      newCashBalance,
	}
	if err := a.GDB.WithContext(c).Create(&transaction).Error; err != nil {
		err = tx.Rollback()
		if err != nil {
			log.Println("Error rolling back:", err.Error())
			c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
				Code:    500,
				Message: "Internal error",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	_, err = tx.Exec(`
		UPDATE users 
		SET balance = $1, 
		    debit = debit + $3, 
		    bonus = $4 
		WHERE id = $2`,
		fmt.Sprintf("{\"kes\":\"%s\"}", balString), uid, appliedAmount, newBonus,
	)
	if err != nil {
		tx.Rollback()
		log.Println("Error updating user balance:", err)
		c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	// Insert Xclat withdrawal record
	bet := model.XclatWithdraw{
		UserId:       requestPayload.UserId,
		SessionToken: requestPayload.SessionToken,
		Currency:     requestPayload.Currency,
		Amount:       requestPayload.Amount,
		Game:         fmt.Sprintf("%v", requestPayload.Game),
		ActionId:     requestPayload.ActionId,
		Action:       requestPayload.Action,
		Provider:     requestPayload.Provider,
		ProviderTxId: requestPayload.ProviderTxId,
		Platform:     requestPayload.Platform,
		CreatedAt:    a.getCurrentTime(),
		UpdatedAt:    a.getCurrentTime(),
	}
	if err := a.GDB.WithContext(c).Create(&bet).Error; err != nil {
		tx.Rollback()
		log.Println("Error creating bet:", err.Error())
		c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Println("Error committing transaction:", err.Error())
		c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	// Respond
	roundedBalance := math.Round(newCashBalance*100) / 100
	roundedOldBalance := math.Round(cashBalance*100) / 100
	res := new(model.WithdrawResponse)
	res.Code = 200
	res.Message = "ok"
	res.Data = transferResponse(
		200,
		"ok",
		fmt.Sprintf("%d", uidInt),
		newUUID,
		requestPayload.Provider,
		requestPayload.ProviderTxId,
		roundedOldBalance,
		roundedBalance,
		a.configuredCurrency(),
	)

	if logData, err := json.MarshalIndent(res, "", "  "); err == nil {
		log.Println("WithdrawalResponse:", string(logData))
	} else {
		log.Println("Failed to marshal response:", err.Error())
	}
	c.IndentedJSON(http.StatusOK, res)
}

func (a Controller) Deposit(c *gin.Context) {
	// Read the raw request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.WithdrawResponse{
			Code:    500,
			Message: "Failed to read request body",
		})
		return
	}

	// Log the raw body
	log.Println("Raw request payload:", string(body))

	// Restore the body for BindJSON to use
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

	// Get request data
	var requestPayload model.DepositRequest
	if err := c.BindJSON(&requestPayload); err != nil {
		c.JSON(http.StatusBadRequest, model.DepositResponse{
			Code:    400,
			Message: "Invalid request",
		})
		return
	}
	if requestPayload.Amount < 0 {
		c.JSON(http.StatusOK, model.DepositResponse{
			Code:    400,
			Message: "amount must be greater than or equal to zero",
		})
		return
	}
	if !strings.EqualFold(requestPayload.Provider, "xclat") || !strings.EqualFold(fmt.Sprintf("%v", requestPayload.Game), "aviator") {
		c.JSON(http.StatusOK, model.DepositResponse{
			Code:    400,
			Message: "Invalid provider or game",
		})
		return
	}

	uidInt, err := strconv.Atoi(requestPayload.UserId)
	if err != nil {
		c.JSON(http.StatusOK, model.DepositResponse{
			Code:    401,
			Message: "Invalid userId",
		})
		return
	}

	// Begin transaction
	tx, err := a.DB.Begin()
	if err != nil {
		log.Println("Error starting transaction:", err)
		c.JSON(http.StatusInternalServerError, model.DepositResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	// Lock the user row FOR UPDATE
	var uid int64
	var name, bal string
	var bonus float64
	err = tx.QueryRow(`
		SELECT id, name, balance::json->'kes' AS balance, bonus
		FROM users 
		WHERE id = $1 
		FOR UPDATE`, uidInt).Scan(&uid, &name, &bal, &bonus)
	if err != nil {
		tx.Rollback()
		log.Println("Error getting player profile:", err)
		c.JSON(http.StatusInternalServerError, model.DepositResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	bonus = math.Floor(bonus*100) / 100
	currentBalance := GiveMeCash(bal)

	// Check duplicate transaction
	duplicate, err := FindDuplicateTransaction(a, requestPayload.ProviderTxId, "Xclat Deposit")
	if err != nil {
		tx.Rollback()
		log.Println("Error checking duplicate transaction:", err)
		c.JSON(http.StatusInternalServerError, model.DepositResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}
	if duplicate != nil {
		log.Println("Duplicate transaction found:", duplicate.LogId)
		err := tx.Rollback()
		if err != nil {
			log.Println("Error rolling back:", err.Error())
			c.JSON(http.StatusInternalServerError, model.WithdrawResponse{
				Code:    500,
				Message: "Internal error",
			})
			return
		}
		oldBalance := duplicate.Balance - duplicate.Amount
		c.JSON(http.StatusOK, model.DepositResponse{
			Code:    409,
			Message: "Duplicate transaction",
			Data: transferResponse(
				409,
				"Duplicate transaction",
				requestPayload.UserId,
				duplicate.LogId,
				requestPayload.Provider,
				requestPayload.ProviderTxId,
				oldBalance,
				duplicate.Balance,
				a.configuredCurrency(),
			),
		})
		return
	}

	// Prepare new transaction
	betAmount := requestPayload.Amount
	newUUID := uuid.New().String()
	// Update balance
	newBalance := currentBalance + betAmount
	balString := fmt.Sprintf("%.2f", newBalance)
	transaction := model.Transaction{
		Amount:       betAmount,
		CreationDate: a.getCurrentTime(),
		LogId:        newUUID,
		Reference:    requestPayload.ProviderTxId,
		Remarks:      fmt.Sprintf("Xclat Deposit Transaction Balance: %.2f", newBalance),
		Subtype:      "Xclat Deposit",
		Type:         "CREDIT",
		UpdateDate:   a.getCurrentTime(),
		Customer:     uidInt,
		Balance:      newBalance,
	}
	if err := a.GDB.WithContext(c).Create(&transaction).Error; err != nil {
		tx.Rollback()
		log.Println("Error creating transaction:", err)
		c.JSON(http.StatusInternalServerError, model.DepositResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	_, err = tx.Exec(`
		UPDATE users 
		SET balance = $1, 
		    credit = credit + $3 
		WHERE id = $2`,
		fmt.Sprintf("{\"kes\":\"%s\"}", balString), uid, betAmount,
	)
	if err != nil {
		tx.Rollback()
		log.Println("Error updating user balance:", err)
		c.JSON(http.StatusInternalServerError, model.DepositResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	// Insert Xclat deposit record
	bet := model.XclatDeposit{
		SessionToken:         requestPayload.SessionToken,
		Amount:               requestPayload.Amount,
		Game:                 fmt.Sprintf("%v", requestPayload.Game),
		UserId:               requestPayload.UserId,
		ActionId:             requestPayload.ActionId,
		Action:               requestPayload.Action,
		Provider:             requestPayload.Provider,
		ProviderTxId:         requestPayload.ProviderTxId,
		Currency:             requestPayload.Currency,
		Platform:             requestPayload.Platform,
		WithdrawProviderTxId: requestPayload.WithdrawProviderTxId,
		CreatedAt:            a.getCurrentTime(),
		UpdatedAt:            a.getCurrentTime(),
	}
	if err := a.GDB.WithContext(c).Create(&bet).Error; err != nil {
		tx.Rollback()
		log.Println("Error creating bet:", err)
		c.JSON(http.StatusInternalServerError, model.DepositResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Println("Error committing transaction:", err)
		c.JSON(http.StatusInternalServerError, model.DepositResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	// Respond
	roundedBalance := math.Round(newBalance*100) / 100
	res := new(model.DepositResponse)
	res.Code = 200
	res.Message = "ok"
	res.Data = transferResponse(
		200,
		"ok",
		fmt.Sprintf("%d", uidInt),
		newUUID,
		requestPayload.Provider,
		requestPayload.ProviderTxId,
		currentBalance,
		roundedBalance,
		a.configuredCurrency(),
	)
	if logData, err := json.MarshalIndent(res, "", "  "); err == nil {
		log.Println("DepositResponse:", string(logData))
	} else {
		log.Println("Failed to marshal response:", err.Error())
	}
	c.IndentedJSON(http.StatusOK, res)
}

func (a Controller) Rollback(c *gin.Context) {
	// Parse request
	var requestPayload model.RollbackRequest
	if err := c.BindJSON(&requestPayload); err != nil {
		c.JSON(http.StatusBadRequest, model.RollbackResponse{
			Code:    400,
			Message: "Invalid request",
		})
		return
	}
	if requestPayload.Amount <= 0 {
		c.JSON(http.StatusOK, model.RollbackResponse{
			Code:    400,
			Message: "amount must be greater than zero",
		})
		return
	}
	if !strings.EqualFold(requestPayload.Provider, "xclat") || !strings.EqualFold(fmt.Sprintf("%v", requestPayload.Game), "aviator") {
		c.JSON(http.StatusOK, model.RollbackResponse{
			Code:    400,
			Message: "Invalid provider or game",
		})
		return
	}

	uidInt, err := strconv.Atoi(requestPayload.UserId)
	if err != nil {
		c.JSON(http.StatusOK, model.RollbackResponse{
			Code:    401,
			Message: "Invalid userId",
		})
		return
	}

	// Begin transaction
	tx, err := a.DB.Begin()
	if err != nil {
		log.Println("Error starting transaction:", err)
		c.JSON(http.StatusInternalServerError, model.RollbackResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	// Lock user row
	var uid int64
	var name, bal string
	var bonus float64
	err = tx.QueryRow(`
		SELECT id, name, balance::json->'kes' AS balance, bonus
		FROM users
		WHERE id = $1
		FOR UPDATE`, uidInt).Scan(&uid, &name, &bal, &bonus)
	if err != nil {
		tx.Rollback()
		log.Println("Error getting player profile:", err)
		c.JSON(http.StatusInternalServerError, model.RollbackResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	bonus = math.Floor(bonus*100) / 100
	currentBalance := GiveMeCash(bal)

	// Check for duplicate rollback before looking up the original transfer.
	duplicate, err := FindDuplicateTransaction(a, requestPayload.ProviderTxId, "Xclat ROLLBACK")
	if err != nil {
		tx.Rollback()
		log.Println("Error checking duplicate rollback:", err)
		c.JSON(http.StatusInternalServerError, model.RollbackResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}
	if duplicate != nil {
		tx.Rollback()
		oldBalance := duplicate.Balance - duplicate.Amount
		c.JSON(http.StatusOK, model.RollbackResponse{
			Code:    409,
			Message: "Duplicate transaction",
			Data: transferResponse(
				409,
				"Duplicate transaction",
				requestPayload.UserId,
				duplicate.LogId,
				requestPayload.Provider,
				requestPayload.ProviderTxId,
				oldBalance,
				duplicate.Balance,
				a.configuredCurrency(),
			),
		})
		return
	}

	// Get original transaction
	var trx model.Transaction
	if err := a.GDB.Where("reference = ? AND subtype = ?", requestPayload.RollbackProviderTxId, "Xclat Withdrawal").First(&trx).Error; err != nil {
		tx.Rollback()
		log.Println("Error getting player transaction:", err)
		c.JSON(http.StatusOK, model.RollbackResponse{
			Code:    404,
			Message: "Original transaction not found",
		})
		return
	}

	// Prepare rollback transaction
	betAmount := trx.Amount
	newUUID := uuid.New().String()
	transactionType := "CREDIT"
	newBalance := currentBalance + betAmount
	transaction := model.Transaction{
		Amount:       betAmount,
		CreationDate: a.getCurrentTime(),
		LogId:        newUUID,
		Reference:    requestPayload.ProviderTxId,
		Remarks:      "Xclat Rollback Transaction",
		Subtype:      "Xclat ROLLBACK",
		Type:         transactionType,
		UpdateDate:   a.getCurrentTime(),
		Customer:     uidInt,
		Balance:      newBalance,
	}
	if err := a.GDB.WithContext(c).Create(&transaction).Error; err != nil {
		tx.Rollback()
		log.Println("Error creating transaction:", err)
		c.JSON(http.StatusInternalServerError, model.RollbackResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	balString := fmt.Sprintf("%.2f", newBalance)
	_, err = tx.Exec(`
		UPDATE users 
		SET balance = $1, 
		    credit = credit + $3
		WHERE id = $2`,
		fmt.Sprintf("{\"kes\":\"%s\"}", balString), uid, betAmount,
	)
	if err != nil {
		tx.Rollback()
		log.Println("Error updating user balance:", err)
		c.JSON(http.StatusInternalServerError, model.RollbackResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	// Create rollback record
	refund := model.XclatRollback{
		SessionToken:         requestPayload.SessionToken,
		Amount:               requestPayload.Amount,
		Game:                 fmt.Sprintf("%v", requestPayload.Game),
		UserId:               requestPayload.UserId,
		Provider:             requestPayload.Provider,
		ProviderTxId:         requestPayload.ProviderTxId,
		RollbackProviderTxId: requestPayload.RollbackProviderTxId,
		ActionId:             requestPayload.ActionId,
		Action:               requestPayload.Action,
		Currency:             requestPayload.Currency,
		Platform:             requestPayload.Platform,
		CreatedAt:            a.getCurrentTime(),
		UpdatedAt:            a.getCurrentTime(),
	}
	if err := a.GDB.WithContext(c).Create(&refund).Error; err != nil {
		tx.Rollback()
		log.Println("Error creating rollback record:", err)
		c.JSON(http.StatusInternalServerError, model.RollbackResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	// Commit
	if err := tx.Commit(); err != nil {
		log.Println("Error committing transaction:", err)
		c.JSON(http.StatusInternalServerError, model.RollbackResponse{
			Code:    500,
			Message: "Internal error",
		})
		return
	}

	// Respond
	c.JSON(http.StatusOK, model.RollbackResponse{
		Code:    200,
		Message: "ok",
		Data: transferResponse(
			200,
			"ok",
			requestPayload.UserId,
			newUUID,
			requestPayload.Provider,
			requestPayload.ProviderTxId,
			currentBalance,
			newBalance,
			a.configuredCurrency(),
		),
	})
}
