package controllers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/streadway/amqp"
	"gopkg.in/ini.v1"
	"gorm.io/gorm"
	"io/ioutil"
	"log"
	"math"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	stdLongMonth      = "January"
	stdMonth          = "Jan"
	stdNumMonth       = "1"
	stdZeroMonth      = "01"
	stdLongWeekDay    = "Monday"
	stdWeekDay        = "Mon"
	stdDay            = "2"
	stdUnderDay       = "_2"
	stdZeroDay        = "02"
	stdHour           = "15"
	stdHour12         = "3"
	stdZeroHour12     = "03"
	stdMinute         = "4"
	stdZeroMinute     = "04"
	stdSecond         = "5"
	stdZeroSecond     = "05"
	stdLongYear       = "2006"
	stdYear           = "06"
	stdPM             = "PM"
	stdpm             = "pm"
	stdTZ             = "MST"
	stdISO8601TZ      = "Z0700"  // prints Z for UTC
	stdISO8601ColonTZ = "Z07:00" // prints Z for UTC
	stdNumTZ          = "-0700"  // always numeric
	stdNumShortTZ     = "-07"    // always numeric
	stdNumColonTZ     = "-07:00" // always numeric
)

type Controller struct {
	//Conn rabbitMQ connection
	DB                 *sql.DB
	Config             *ini.File
	RabbitMQConnection *amqp.Connection
	GDB                *gorm.DB
}

func (a *Controller) failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %s", msg, err)
	}
}

func (a *Controller) formatMobile(phone string) (string, error) {
	var cleanMsisdn string
	prefixOld := "254"
	prefixNew := "254"

	matchPrefix1, _ := regexp.MatchString("^(?:\\+?(?:[1-9]{3})|0)?7([0-9]{8})$", phone)
	matchPrefix2, _ := regexp.MatchString("^(?:\\+?(?:[1-9]{3})|0)?1([0-9]{8})$", phone)
	if matchPrefix1 {
		last9 := phone[len(phone)-9:]
		cleanMsisdn = prefixOld + last9
	} else if matchPrefix2 {
		last9 := phone[len(phone)-9:]
		cleanMsisdn = prefixNew + last9
	} else {
		return "", errors.New("Invalid Phone Number")
		//log.Fatal("Invalid Phone Number")
	}
	return cleanMsisdn, nil
}
func (a *Controller) SendHttpRequest(urls string, jsonStr []byte) (int, []byte) {

	// make HTTP request
	req, err := http.NewRequest("POST", urls, bytes.NewBuffer(jsonStr))
	if err != nil {
		log.Println("Error creating request: ", err)
		return 0, nil
	}
	// setup your headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	// init HTTP
	client := newNetClient()
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error doing req: ", err)
		return 0, nil
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	status := resp.StatusCode
	log.Println("Response for sending request Status, BODY : ", status, string(body))

	return status, body
}
func (a *Controller) SendHttpGetRequest(urls string, jsonStr []byte) (int, []byte) {

	// make HTTP request
	req, err := http.NewRequest("GET", urls, nil)
	if err != nil {
		log.Println("Error creating request: ", err)
		return 0, nil
	}
	// setup your headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	// init HTTP
	client := newNetClient()
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error doing req: ", err)
		return 0, nil
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	status := resp.StatusCode
	log.Println("Response for sending request Status, BODY : ", status, string(body))

	return status, body
}
func (a *Controller) SendHttpEncodedRequest(urls string, jsonStr string) (int, []byte) {
	payload := strings.NewReader(jsonStr)
	log.Println("Found payload:: ", jsonStr)
	// make HTTP request
	req, err := http.NewRequest("POST", urls, payload)
	if err != nil {
		log.Println("Error creating request: ", err)
		return 0, nil
	}
	// setup your headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	// init HTTP
	client := newNetClient()
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error doing req: ", err)
		return 0, nil
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	status := resp.StatusCode
	log.Println("Response for sending request Status, BODY : ", status, string(body))

	return status, body
}
func (a *Controller) SendHttpGetEncodedRequest(urls string, jsonStr string) (int, []byte) {
	payload := strings.NewReader(jsonStr)
	log.Println("Found payload:: ", jsonStr)
	// make HTTP request
	req, err := http.NewRequest("GET", urls, payload)
	if err != nil {
		log.Println("Error creating request: ", err)
		return 0, nil
	}
	// setup your headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	// init HTTP
	client := newNetClient()
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error doing req: ", err)
		return 0, nil
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	status := resp.StatusCode
	log.Println("Response for sending request Status, BODY : ", status, string(body))

	return status, body
}
func (a *Controller) SendHttpRequestWithBasicAuth(url string, jsonStr []byte, auth string) (int, []byte) {

	// make HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonStr))
	if err != nil {
		log.Println("Error creating request: ", err)
		return 0, nil
	}
	// setup your headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", auth))
	// init HTTP
	client := newNetClient()
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error doing req: ", err)
		return 0, nil
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	status := resp.StatusCode
	log.Println("Response for sending request Status, BODY : ", status, string(body))

	return status, body
}
func (a *Controller) SendHttpRequestWithBearerAuth(url string, jsonStr []byte, auth string) (int, []byte) {

	// make HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonStr))
	if err != nil {
		log.Println("Error creating request: ", err)
		return 0, nil
	}
	// setup your headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", auth))
	// init HTTP
	client := newNetClient()
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error doing req: ", err)
		return 0, nil
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	status := resp.StatusCode
	log.Println("Response for sending request Status, BODY : ", status, string(body))

	return status, body
}
func (a *Controller) SendHttpGetRequestWithBasicAuth(url string, auth string) (int, []byte) {

	// make HTTP request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Println("Error creating request: ", err)
		return 0, nil
	}
	// setup your headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", auth))
	// init HTTP
	client := newNetClient()
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error doing req: ", err)
		return 0, nil
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	status := resp.StatusCode
	log.Println("Response for sending request Status, BODY : ", status, string(body))

	return status, body
}
func (a *Controller) SendPrnHttpRequest(url string, jsonStr []byte, token string) (int, []byte) {

	// make HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonStr))
	if err != nil {
		log.Println("Error creating request: ", err)
		return 0, nil
	}
	// setup your headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Close = true
	// init HTTP
	client := newNetClient()
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error doing req: ", err)
		return 0, nil
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	status := resp.StatusCode
	log.Println("Response for sending request Status, BODY : ", status, string(body))

	return status, body
}
func newNetClient() *http.Client {
	var (
		once      sync.Once
		netClient *http.Client
	)

	keepAliveTimeout := 120 * time.Second
	timeout := 120 * time.Second
	once.Do(func() {
		var netTransport = &http.Transport{
			Dial: (&net.Dialer{
				Timeout:   timeout,
				KeepAlive: keepAliveTimeout,
			}).Dial,
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
			TLSHandshakeTimeout: timeout,
		}
		netClient = &http.Client{
			Timeout:   timeout,
			Transport: netTransport,
		}
	})

	return netClient
}
func (a *Controller) getCurrentTime() string {
	currentTime := time.Now()
	formattedTime := currentTime.Format("2006-01-02T15:04:05")
	return formattedTime
}
func (a *Controller) getCurrentTimePlusSeconds(seconds int) string {
	currentTime := time.Now()
	newTime := currentTime.Add(time.Duration(seconds) * time.Second)
	formattedTime := newTime.Format("2006-01-02T15:04:05")
	return formattedTime
}
func (a *Controller) getSetting(name string) int64 {
	var current_value int64
	err := a.DB.QueryRow("select current_value from settings where name = $1 ", name).Scan(&current_value)
	if err != nil {
		log.Println(fmt.Sprintf("Error getting setting value for %s err: %s ", name, err.Error()))
	}
	return current_value
}

func (a *Controller) getCurrentTimeStamp() string {
	currentTime := time.Now()
	formattedTime := currentTime.Format("20060102150405")
	return formattedTime
}
func (a *Controller) getPreviousDateSQL() string {
	currentTime := time.Now()
	formattedTime := currentTime.Format("2006-01-02")
	return formattedTime
}
func Publish(conn *amqp.Connection, name string, payload interface{}, priority uint8) error {

	queue := fmt.Sprintf("%s_QUEUE", name)
	exchange := fmt.Sprintf("%s_EXCHANGE", name)
	key := fmt.Sprintf("%s_ROUTE", name)
	exchangeType := "direct"
	ch, err := conn.Channel()
	if err != nil {

		log.Println(" got error opening rabbitMQ channel ", err.Error())
		return err
	}
	err = ch.ExchangeDeclare(
		queue,        // name
		exchangeType, // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {

		log.Println(fmt.Sprintf(" got error Failed to declare a queue %s error %s ", name, err.Error()))
		ch.Close()
		return err
	}
	message, err := json.Marshal(payload)

	if err != nil {

		log.Println(fmt.Sprintf(" got error decoding payload to string %s ", err.Error()))
		ch.Close()
		return err
	}

	err = ch.Publish(
		exchange, // exchange
		key,      // routing key
		false,    // mandatory
		false,    // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        message,
			Priority:    priority,
		})

	if err != nil {

		log.Println(fmt.Sprintf(" got error publishing message %s error %s ", message, err.Error()))
		ch.Close()
		return err
	}

	ch.Close()
	return nil
}

func GiveMeCash(raw string) float64 {
	bal := strings.ReplaceAll(raw, "\"", "")
	balance, err := strconv.ParseFloat(bal, 64)
	if err != nil {
		log.Println("Error getting profile balance cash :: ", err.Error())
		return 0.00
	}
	balance = math.Floor(balance*100) / 100
	return balance
}
func GiveMeFloat(raw string) float64 {
	balance, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		log.Println("Error getting profile balance cash :: ", err.Error())
		return 0.00
	}
	balance = math.Floor(balance*100) / 100
	return balance
}
