package controllers

//
//import (
//	"crypto/md5"
//	"encoding/hex"
//	"encoding/json"
//	"fmt"
//	"github.com/gin-gonic/gin"
//	"go/spribe/model"
//	"log"
//	"net/http"
//	"time"
//)
//
//func CalculateHash(concatString string) string {
//	hash := md5.Sum([]byte(concatString))
//	fmt.Println(hash)
//	return hex.EncodeToString(hash[:])
//}
//func ValidateHash(hash string) {
//
//}
//func (a Controller) ListGames(c *gin.Context) {
//	host := a.Config.Section("spribe").Key("service_domain").String()
//	secureLogin := a.Config.Section("spribe").Key("secure_login").String()
//	secret := a.Config.Section("spribe").Key("secret_key").String()
//	uri := "/IntegrationService/v3/http/CasinoGameAPI/getCasinoGames/"
//	options := "GetFeatures"
//	payloadString := fmt.Sprintf("options=%s&secureLogin=%s", options, secureLogin)
//	payloadStringWithSecret := fmt.Sprintf("%s%s", payloadString, secret)
//	log.Println("found string before hash:: ", payloadStringWithSecret)
//	fmt.Println("found string before hash:: ", payloadStringWithSecret)
//	hash := CalculateHash(payloadStringWithSecret)
//	fmt.Println(hash)
//	payloadStringWithHash := fmt.Sprintf("%s&hash=%s", payloadString, hash)
//
//	//formData := url.Values{
//	//	"secureLogin": {secureLogin},
//	//	"hash":        {hash},
//	//	"options":     {options},
//	//}
//
//	//bodys := bytes.NewBufferString(formData.Encode())
//	status, body := a.SendHttpEncodedRequest(fmt.Sprintf("%s%s", host, uri), payloadStringWithHash)
//	var response model.GetCasioGamesResponse
//	if status == 200 {
//		err := json.Unmarshal(body, &response)
//		if err != nil {
//			log.Println("Error unmarshalling response ", err.Error())
//
//			c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//				"status":  "500",
//				"message": err.Error(),
//			})
//			return
//		}
//		// First we populate the games
//		a.GDB.Exec("TRUNCATE TABLE pp_casinogames RESTART IDENTITY CASCADE")
//		games := response.GameList
//		for _, value := range games {
//			game := model.CasinoGames{
//				GameID:               value.GameID,
//				GameName:             value.GameName,
//				GameTypeID:           value.GameTypeID,
//				TypeDescription:      value.TypeDescription,
//				Technology:           value.Technology,
//				Platform:             value.Platform,
//				DemoGameAvailable:    value.DemoGameAvailable,
//				AspectRatio:          value.AspectRatio,
//				TechnologyID:         value.TechnologyID,
//				GameIdNumeric:        value.GameIdNumeric,
//				FrbAvailable:         value.FrbAvailable,
//				VariableFrbAvailable: value.VariableFrbAvailable,
//				Lines:                value.Lines,
//				DataType:             value.DataType,
//			}
//			result := a.GDB.Create(&game)
//			if result.Error != nil {
//				log.Println("Error inserting casino games ", result.Error.Error())
//				c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//					"status":  "500",
//					"message": result.Error.Error(),
//				})
//				return
//			}
//			casinoGameId := game.ID
//			for _, feature := range value.Features {
//				featureItem := model.Features{
//					CasinoGameID: casinoGameId,
//					Name:         feature,
//				}
//				result = a.GDB.Create(&featureItem)
//				if result.Error != nil {
//					log.Println("Error inserting casino games ", result.Error.Error())
//					c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//						"status":  "500",
//						"message": result.Error.Error(),
//					})
//					return
//				}
//			}
//			for _, jurisdiction := range value.Jurisdictions {
//				jurItem := model.Jurisdictions{
//					CasinoGameID: casinoGameId,
//					Name:         jurisdiction,
//				}
//				result = a.GDB.Create(&jurItem)
//				if result.Error != nil {
//					log.Println("Error inserting casino games ", result.Error.Error())
//					c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//						"status":  "500",
//						"message": result.Error.Error(),
//					})
//					return
//				}
//			}
//
//		}
//		c.IndentedJSON(http.StatusOK, response)
//		return
//	}
//}
//
//func (a Controller) GetGameURL(c *gin.Context) {
//	var input model.GameUrlLocalPayload
//	if err := c.BindJSON(&input); err != nil {
//		log.Println("Found error binding json ", err.Error())
//		return
//	}
//	host := a.Config.Section("spribe").Key("service_domain").String()
//	secureLogin := a.Config.Section("spribe").Key("secure_login").String()
//	secret := a.Config.Section("spribe").Key("secret_key").String()
//	lobbyUrl := a.Config.Section("spribe").Key("lobby_url").String()
//	cashierUrl := a.Config.Section("spribe").Key("cashier_url").String()
//	promoConfig := a.Config.Section("spribe").Key("promo").String()
//	jurisdiction := a.Config.Section("spribe").Key("jurisdiction").String()
//	operatorGameHistory := a.Config.Section("spribe").Key("game_history_url").String()
//	uri := "/IntegrationService/v3/http/CasinoGameAPI/game/url/"
//	Url := fmt.Sprintf("%s%s", host, uri)
//	language := "EN"
//	currencyCode := a.Config.Section("spribe").Key("currency_code").String()
//	hash := ""
//	payloadString := ""
//	// Create payload string
//	if input.PlayMode == "DEMO" {
//		payloadString = fmt.Sprintf(
//			"cashierUrl=%s&currency=%s&externalPlayerId=%s&jurisdiction=%s&language=%s&lobbyUrl=%s&operatorGameHistoryUrl=%s&playMode=%s&promo=%s&secureLogin=%s&symbol=%s",
//			cashierUrl, currencyCode, input.ExternalPlayerId, jurisdiction, language, lobbyUrl, operatorGameHistory, input.PlayMode, promoConfig, secureLogin, input.Symbol,
//		)
//	} else {
//		payloadString = fmt.Sprintf(
//			"cashierUrl=%s&currency=%s&externalPlayerId=%s&jurisdiction=%s&language=%s&lobbyUrl=%s&operatorGameHistoryUrl=%s&playMode=%s&promo=%s&secureLogin=%s&symbol=%s&token=%s",
//			cashierUrl, currencyCode, input.ExternalPlayerId, jurisdiction, language, lobbyUrl, operatorGameHistory, input.PlayMode, promoConfig, secureLogin, input.Symbol, input.Token,
//		)
//	}
//	payloadStringWithSecret := fmt.Sprintf("%s%s", payloadString, secret)
//	hash = CalculateHash(payloadStringWithSecret)
//	payloadStringWithHash := fmt.Sprintf("%s&hash=%s", payloadString, hash)
//	status, body := a.SendHttpEncodedRequest(Url, payloadStringWithHash)
//	var response model.GameUrlResponse
//	if status == 200 {
//		err := json.Unmarshal(body, &response)
//		if err != nil {
//			log.Println("Error unmarshalling response ", err.Error())
//
//			c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//				"status":  "500",
//				"message": err.Error(),
//			})
//			return
//		}
//		c.IndentedJSON(http.StatusOK, response)
//		return
//	} else {
//		c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//			"status":  "500",
//			"message": string(body),
//		})
//		return
//	}
//
//}
//func (a Controller) GetJackpotWinnersByDate(c *gin.Context) {
//	var input model.JackpotWinnersRequest
//	if err := c.BindJSON(&input); err != nil {
//		log.Println("Found error binding json ", err.Error())
//		return
//	}
//	host := a.Config.Section("spribe").Key("service_domain").String()
//	secureLogin := a.Config.Section("spribe").Key("secure_login").String()
//	secret := a.Config.Section("spribe").Key("secret_key").String()
//	uri := "/IntegrationService/v3/JackpotFeeds/extended/winners/?"
//	Url := fmt.Sprintf("%s%s", host, uri)
//	hash := ""
//	payloadString := ""
//	layout := "2006-01-02 15:04:05"
//	startTimeString := input.StartTimePoint
//	endTimeString := input.EndTimePoint
//	// Parse the string into a time.Time object
//	parsedStartTime, err := time.Parse(layout, startTimeString)
//	if err != nil {
//		log.Println("Error parsing start time: ", err.Error())
//		return
//	}
//	parsedEndTime, err := time.Parse(layout, endTimeString)
//	if err != nil {
//		log.Println("Error parsing end time: ", err.Error())
//		return
//	}
//	// Convert to Unix epoch time in milliseconds
//	unixStartTimeMillis := parsedStartTime.UnixMilli()
//	unixEndTimeMillis := parsedEndTime.UnixMilli()
//	// Create payload string
//	payloadString = fmt.Sprintf(
//		"endTimepoint=%d&login=%s&startTimepoint=%d",
//		int(unixEndTimeMillis), secureLogin, int(unixStartTimeMillis),
//	)
//	payloadStringWithSecret := fmt.Sprintf("%s%s", payloadString, secret)
//	hash = CalculateHash(payloadStringWithSecret)
//	payloadStringWithHash := fmt.Sprintf("%s&hash=%s", payloadString, hash)
//	Url = fmt.Sprintf("%s%s", Url, payloadStringWithHash)
//	status, body := a.SendHttpGetRequest(Url, nil)
//	var response interface{}
//	if status == 200 {
//		err := json.Unmarshal(body, &response)
//		if err != nil {
//			log.Println("Error unmarshalling response ", err.Error())
//
//			c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//				"status":  "500",
//				"message": err.Error(),
//			})
//			return
//		}
//		c.IndentedJSON(http.StatusOK, response)
//		return
//	} else {
//		c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//			"status":  "500",
//			"message": string(body),
//		})
//		return
//	}
//
//}
//func (a Controller) GetJackpots(c *gin.Context) {
//
//	host := a.Config.Section("spribe").Key("service_domain").String()
//	secureLogin := a.Config.Section("spribe").Key("secure_login").String()
//	secret := a.Config.Section("spribe").Key("secret_key").String()
//	uri := "/IntegrationService/v3/JackpotFeeds/extended/jackpots/?"
//	Url := fmt.Sprintf("%s%s", host, uri)
//	hash := ""
//	payloadString := ""
//	// Create payload string
//	payloadString = fmt.Sprintf(
//		"login=%s",
//		secureLogin,
//	)
//	payloadStringWithSecret := fmt.Sprintf("%s%s", payloadString, secret)
//	hash = CalculateHash(payloadStringWithSecret)
//	payloadStringWithHash := fmt.Sprintf("%s&hash=%s", payloadString, hash)
//	Url = fmt.Sprintf("%s%s", Url, payloadStringWithHash)
//	status, body := a.SendHttpGetRequest(Url, nil)
//	var response interface{}
//	if status == 200 {
//		err := json.Unmarshal(body, &response)
//		if err != nil {
//			log.Println("Error unmarshalling response ", err.Error())
//
//			c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//				"status":  "500",
//				"message": err.Error(),
//			})
//			return
//		}
//		c.IndentedJSON(http.StatusOK, response)
//		return
//	} else {
//		c.IndentedJSON(http.StatusInternalServerError, map[string]interface{}{
//			"status":  status,
//			"message": string(body),
//		})
//		return
//	}
//
//}
