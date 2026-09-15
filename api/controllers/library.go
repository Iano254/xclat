package controllers

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go/spribe/model"
	"log"
	"math"
	"net/http"
	"strconv"
)

func (a Controller) RollbackOld(c *gin.Context) {
	// Find the user
	var uid int64
	var name, bal string
	var bonus float64
	var requestPayload model.RollbackRequest
	if err := c.BindJSON(&requestPayload); err != nil {
		res := new(model.RollbackResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return

	}
	// Find the user
	uidInt, _ := strconv.Atoi(requestPayload.UserId)
	err := a.DB.QueryRow("select id,name,balance::json->'kes' as balance,bonus from users where id = $1", uidInt).Scan(&uid, &name, &bal, &bonus)
	if err != nil {
		log.Println("Error getting player profile")
		res := new(model.RollbackResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return

	}
	// Create Bet
	bonus = math.Floor(bonus*100) / 100
	balance := GiveMeCash(bal)

	var trx model.Transaction
	if err := a.GDB.Where("reference = ? and subtype like 'Spribe%'", requestPayload.ProviderTxId).First(&trx).Error; err != nil {
		log.Println("Error getting player transaction", err.Error())
		res := new(model.RollbackResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return

	}
	// Check for duplicate transaction
	isDuplicateTransaction, duplicateTransactionId, _ := CheckDuplicateTransaction(a, requestPayload.ProviderTxId, "Spribe ROLLBACK")
	if isDuplicateTransaction {
		res := model.ResultResponse{
			Balance:       balance,
			TransactionId: duplicateTransactionId,
		}
		c.IndentedJSON(http.StatusOK, res)
		return
	}
	betAmount := trx.Amount
	// Balance is sufficient create a transaction
	newUUID := uuid.New().String()
	transactionType := "CREDIT"
	if trx.Type == "CREDIT" {
		transactionType = "DEBIT"
	}
	transaction := model.Transaction{
		Amount:       betAmount,
		CreationDate: a.getCurrentTime(),
		LogId:        newUUID,
		Reference:    requestPayload.ProviderTxId,
		Remarks:      "Spribe Rollback Transaction",
		Subtype:      "Spribe ROLLBACK",
		Type:         transactionType,
		UpdateDate:   a.getCurrentTime(),
		Customer:     uidInt,
	}
	result := a.GDB.Create(&transaction)
	if result.Error != nil {
		log.Println("Error creating transaction", result.Error.Error())
		res := new(model.RollbackResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return

	}
	newBalance := balance
	// Update balance and save user
	if transactionType == "DEBIT" {
		newBalance = balance - betAmount
	} else {
		newBalance = balance + betAmount
	}

	balString := fmt.Sprintf("%.2f", newBalance)
	_, err = a.DB.Exec("update users set balance = $1, credit = credit + $3 where id = $2", fmt.Sprintf("{\"kes\":\"%s\"}", balString), uid, betAmount)
	if err != nil {
		log.Println("Error updating user balance ", err.Error())
		res := new(model.RollbackResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return
	}
	// Create Bet
	refund := model.SpribeRollback{
		SessionToken:         requestPayload.SessionToken,
		Amount:               requestPayload.Amount,
		Game:                 fmt.Sprintf("%d",requestPayload.Game),
		UserId:               requestPayload.UserId,
		Provider:             requestPayload.Provider,
		ProviderTxId:         requestPayload.ProviderTxId,
		RollbackProviderTxId: requestPayload.RollbackProviderTxId,
		ActionId:             requestPayload.ActionId,
		Action:               requestPayload.Action,
		CreatedAt:            a.getCurrentTime(),
		UpdatedAt:            a.getCurrentTime(),
	}
	result = a.GDB.Create(&refund)
	if result.Error != nil {
		log.Println("Error creating transaction")
		res := new(model.RollbackResponse)
		res.Code = 500
		res.Message = "Internal error"

		c.JSON(http.StatusBadRequest, res)
		return
	}
	roundedBalance := math.Round(newBalance*100) / 100
	res := model.ResultResponse{
		TransactionId: newUUID,
		Balance:       roundedBalance,
	}

	c.IndentedJSON(http.StatusOK, res)
	return
}

//func (a Controller) DepositOld(c *gin.Context) {
//
//	// Find the user
//	var uid int64
//	var name, bal string
//	var bonus float64
//	var requestPayload model.DepositRequest
//	if err := c.BindJSON(&requestPayload); err != nil {
//		res := new(model.DepositResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//
//		c.JSON(http.StatusBadRequest, res)
//		return
//
//	}
//	// Check if is close round and push to close round method
//	uidInt, _ := strconv.Atoi(requestPayload.UserId)
//	err := a.DB.QueryRow("select id,name,balance::json->'kes' as balance,bonus from users where id = $1", uidInt).Scan(&uid, &name, &bal, &bonus)
//	if err != nil {
//		log.Println("Error getting player profile")
//		res := new(model.DepositResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//
//		c.JSON(http.StatusBadRequest, res)
//		return
//
//	}
//	// Create Bet
//	bonus = math.Floor(bonus*100) / 100
//	balance := GiveMeCash(bal)
//	// Check for duplicate transaction
//	isDuplicateTransaction, duplicateTransactionId, _ := CheckDuplicateTransaction(a, requestPayload.ProviderTxId, "Spribe Deposit")
//	if isDuplicateTransaction {
//		res := model.ResultResponse{
//			TransactionId: duplicateTransactionId,
//			Balance:       balance,
//		}
//
//		c.IndentedJSON(http.StatusOK, res)
//		return
//	}
//	betAmount := requestPayload.Amount
//	// Balance is sufficient create a transaction
//	newUUID := uuid.New().String()
//	transaction := model.Transaction{
//		Amount:       betAmount,
//		CreationDate: a.getCurrentTime(),
//		LogId:        newUUID,
//		Reference:    requestPayload.ProviderTxId,
//		Remarks:      "Spribe Deposit Transaction",
//		Subtype:      "Spribe Deposit",
//		Type:         "CREDIT",
//		UpdateDate:   a.getCurrentTime(),
//		Customer:     uidInt,
//	}
//	result := a.GDB.Create(&transaction)
//	if result.Error != nil {
//		log.Println("Error creating transaction", result.Error.Error())
//		res := new(model.DepositResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//
//		c.JSON(http.StatusBadRequest, res)
//		return
//
//	}
//	// Update balance and save user
//	newBalance := balance + betAmount
//	balString := fmt.Sprintf("%.2f", newBalance)
//	_, err = a.DB.Exec("update users set balance = $1, credit = credit + $3 where id = $2", fmt.Sprintf("{\"kes\":\"%s\"}", balString), uid, betAmount)
//	if err != nil {
//		log.Println("Error updating user balance ", err.Error())
//		res := new(model.DepositResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//
//		c.JSON(http.StatusBadRequest, res)
//		return
//	}
//	// Create Bet
//	bet := model.SpribeDeposit{
//		SessionToken:         requestPayload.SessionToken,
//		Amount:               requestPayload.Amount,
//		Game:                 requestPayload.Game,
//		UserId:               requestPayload.UserId,
//		ActionId:             requestPayload.ActionId,
//		Action:               requestPayload.Action,
//		Provider:             requestPayload.Provider,
//		ProviderTxId:         requestPayload.ProviderTxId,
//		Currency:             requestPayload.Currency,
//		Platform:             requestPayload.Platform,
//		WithdrawProviderTxId: requestPayload.WithdrawProviderTxId,
//		CreatedAt:            a.getCurrentTime(),
//		UpdatedAt:            a.getCurrentTime(),
//	}
//
//	result = a.GDB.Create(&bet)
//	if result.Error != nil {
//		log.Println("Error creating bet ", result.Error.Error())
//		res := new(model.DepositResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//
//		c.JSON(http.StatusBadRequest, res)
//		return
//	}
//	roundedBalance := math.Round(newBalance*100) / 100
//	res := model.ResultResponse{
//		TransactionId: newUUID,
//		Balance:       roundedBalance,
//	}
//
//	c.IndentedJSON(http.StatusOK, res)
//	return
//}
//func (a Controller) WithdrawOld(c *gin.Context) {
//
//	// Find the user
//	var uid int64
//	var name, bal string
//	var bonus float64
//	// Get Request data
//	var requestPayload model.WithdrawRequest
//	if err := c.BindJSON(&requestPayload); err != nil {
//		res := new(model.WithdrawResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//		c.JSON(http.StatusBadRequest, res)
//		return
//	}
//	uidInt, _ := strconv.Atoi(requestPayload.UserId)
//	err := a.DB.QueryRow("select id,name,balance::json->'kes' as balance,bonus from users where id = $1", uidInt).Scan(&uid, &name, &bal, &bonus)
//	if err != nil {
//		log.Println("Error getting player profile")
//		res := new(model.WithdrawResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//
//		c.JSON(http.StatusBadRequest, res)
//		return
//	}
//	bonus = math.Floor(bonus*100) / 100
//	cashBalance := GiveMeCash(bal)
//	balance := bonus + cashBalance
//	// Check for duplicate bet transaction
//	isDuplicateTransaction, duplicateTransactionId, _ := CheckDuplicateTransaction(a, requestPayload.ProviderTxId, "Spribe Withdrawal")
//	if isDuplicateTransaction {
//
//		res := model.BetResponse{
//			Balance:       balance,
//			TransactionId: duplicateTransactionId,
//		}
//		c.IndentedJSON(http.StatusBadRequest, res)
//		return
//	}
//	// Create Bet
//	betAmount := requestPayload.Amount
//
//	// Check if balance is sufficient
//	if betAmount > balance {
//		c.Header("X-ErrorMessage", "Insufficient Funds") // Set custom error message in header
//		c.Header("X-ErrorCode", "2")                     // Set custom error message in header
//		c.AbortWithStatus(500)
//		return
//	}
//	// Balance is sufficient create a transaction
//	newUUID := uuid.New().String()
//	transaction := model.Transaction{
//		Amount:       betAmount,
//		CreationDate: a.getCurrentTime(),
//		LogId:        newUUID,
//		Reference:    requestPayload.ProviderTxId,
//		Remarks:      "Spribe Withdrawal Transaction",
//		Subtype:      "Spribe Withdrawal",
//		Type:         "DEBIT",
//		UpdateDate:   a.getCurrentTime(),
//		Customer:     uidInt,
//	}
//	result := a.GDB.Create(&transaction)
//	if result.Error != nil {
//		log.Println("Error creating transaction", result.Error.Error())
//		res := new(model.WithdrawResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//
//		c.JSON(http.StatusBadRequest, res)
//		return
//	}
//	// Deduct balance and save user
//	newBonus, newCashBalance, _, _ := DebitAmount(bonus, cashBalance, betAmount)
//	balString := fmt.Sprintf("%.2f", newCashBalance)
//	_, err = a.DB.Exec("update users set balance = $1, debit = debit + $3, bonus = $4 where id = $2", fmt.Sprintf("{\"kes\":\"%s\"}", balString), uid, betAmount, newBonus)
//	if err != nil {
//		log.Println("Error updating user balance ", err.Error())
//		res := new(model.WithdrawResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//
//		c.JSON(http.StatusBadRequest, res)
//		return
//	}
//	// Create Bet
//
//	bet := model.SpribeWithdraw{
//		UserId:       requestPayload.UserId,
//		SessionToken: requestPayload.SessionToken,
//		Currency:     requestPayload.Currency,
//		Amount:       requestPayload.Amount,
//		Game:         requestPayload.Game,
//		ActionId:     requestPayload.ActionId,
//		Action:       requestPayload.Action,
//		Provider:     requestPayload.Provider,
//		ProviderTxId: requestPayload.ProviderTxId,
//		Platform:     requestPayload.Platform,
//		CreatedAt:    a.getCurrentTime(),
//		UpdatedAt:    a.getCurrentTime(),
//	}
//	result = a.GDB.Create(&bet)
//	if result.Error != nil {
//		log.Println("Error creating bet ", result.Error.Error())
//		res := new(model.WithdrawResponse)
//		res.Code = 500
//		res.Message = "Internal error"
//
//		c.JSON(http.StatusBadRequest, res)
//		return
//	}
//	roundedBalance := math.Round(newCashBalance*100) / 100
//	res := model.BetResponse{
//		Balance:       roundedBalance,
//		TransactionId: newUUID,
//	}
//
//	c.IndentedJSON(http.StatusOK, res)
//	return
//}
