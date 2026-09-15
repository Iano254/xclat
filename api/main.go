package main

import (
	"database/sql"
	"flag"
	"fmt"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/streadway/amqp"
	"gopkg.in/ini.v1"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"os"
)
import "go/spribe/api/controllers"

func main() {
	var a controllers.Controller
	os.Setenv("TZ", "Africa/Nairobi")
	//f, err := os.OpenFile("./spribe.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	f, err := os.OpenFile("/app/spribe-betchapaa/spribe.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("error opening file: %v", err)
	}
	defer f.Close()
	//configFile := flag.String("config", "./spribe.ini", "Location to config file")
	configFile := flag.String("config", "/app/spribe-betchapaa/spribe.ini", "Location to config file")
	flag.Parse()
	config, err := ini.Load(*configFile)
	if err != nil {
		log.Panic(err.Error())
	}
	log.SetOutput(f)
	log.Println("This is a test log entry")

	const (
		host     = ""
		port     = 5576
		user     = ""
		password = ""
		dbname   = ""
	)

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s "+
		"password=%s dbname=%s sslmode=disable",
		config.Section("database").Key("host").String(), config.Section("database").Key("port").String(), config.Section("database").Key("username").String(), config.Section("database").Key("password").String(), config.Section("database").Key("dbname").String())
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	db2, err := gorm.Open(postgres.Open(psqlInfo), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}

	//Define Rabbit MQ Properties from INI
	rabbitUser := config.Section("rabbit").Key("username").String()
	rabbitPassword := config.Section("rabbit").Key("password").String()
	rabbitURL := config.Section("rabbit").Key("url").String()
	rabbitHost := config.Section("rabbit").Key("vhost").String()
	conn, err := amqp.Dial(fmt.Sprintf("amqp://%s:%s@%s:5672/%s", rabbitUser, rabbitPassword, rabbitURL, rabbitHost))
	//conn, err := amqp.Dial("amqp://Zimobi:Zimobi1630@m14603.contaboserver.net:5672/Zimobi_Virtual_host")

	//conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()
	a.RabbitMQConnection = conn
	i := 0
	for i < 1 {
		i++
	}

	a.DB = db
	a.GDB = db2
	a.Config = config

	//err = db2.AutoMigrate(&model.CasinoGames{}, &model.Jurisdictions{}, &model.Features{}, &model.PpBets{}, &model.PpBonusWin{}, &model.PpJackpotWin{}, &model.PpResults{}, &model.PpPromoWin{}, &model.PpRefund{})
	//if err != nil {
	//	log.Fatal("failed to migrate database: ", err)
	//}
	router := gin.Default()
	// Lets define routes here
	//router.GET("/games/list", a.ListGames)
	//router.POST("/games/url", a.GetGameURL)
	// Wallet Listener API
	router.POST("/auth", a.Authenticate)
	router.POST("/info", a.PlayerInfo)
	router.POST("/withdraw", a.Withdraw)
	router.POST("/deposit", a.Deposit)
	router.POST("/rollback", a.Rollback)

	router.Run("localhost:9042")
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %s", msg, err)
	}
}
