package app

import (
	"log"
	"net"
	"net/http"
	"os"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	"github.com/vusimn/banking/domain"
	"github.com/vusimn/banking/service"
)

func Start() {

	//mux := http.NewServeMux()
	router := mux.NewRouter()
	//Defining our routes
	//first param is url/pattern second parameter is handler function
	//handler func has two param first is response writer it will help us in sending response back to client
	//request is the one coming to the server: url, parameters attached to url and request body

	dbClient := getDbClient()
	customerRepositoryDb := domain.NewCustomerRepositoryDb(dbClient)
	accountRepositoryDb := domain.NewAccountRepositoryDb(dbClient)
	//wiring things up customer service is dependent on the repository
	//ch := CustomerHandlers{service.NewCustomerService(domain.NewCustomerRepositoryStub())}
	ch := CustomerHandlers{service.NewCustomerService(customerRepositoryDb)}
	ah := AccountHandler{service.NewAccountService(accountRepositoryDb)}
	th := TransactionHandler{service.NewTransactionService(accountRepositoryDb)}
	router.HandleFunc("/customers", ch.getAllCustomers).Methods(http.MethodGet).Name("GetAllCustomers")
	router.HandleFunc("/customer/{customer_id:[0-9]+}", ch.getCustomer).Methods(http.MethodGet).Name("GetCustomer")
	router.HandleFunc("/customers/{customer_id:[0-9]+}/account", ah.NewAccount).Methods(http.MethodPost).Name("NewAccount")
	router.HandleFunc("/customers/{customer_id:[0-9]+}/accounts/{account_id:[0-9]+}/transactions", th.NewTransaction).Methods(http.MethodPost).Name("NewTransaction")

	am := AuthMiddleware{domain.NewAuthRepository()}
	//function takes in an http handler
	router.Use(am.authorizationHandler()) // since auth middleware is added this means without the token we wont be able to access our routers
	// starting the server
	// need to register where you want to start your server on which IP and what port of my machine
	// nil because we relying on default multiplexer
	log.Fatal(http.ListenAndServe("localhost:8000", router))
}

func getDbClient() *sqlx.DB {
	requiredEnv := []string{"DB_USER", "DB_PASSWD", "DB_ADDR", "DB_PORT", "DB_NAME"}
	for _, name := range requiredEnv {
		if _, ok := os.LookupEnv(name); !ok {
			panic("missing required database environment variable: " + name)
		}
	}

	dbConfig := mysqlDriver.Config{
		User:   os.Getenv("DB_USER"),
		Passwd: os.Getenv("DB_PASSWD"),
		Net:    "tcp",
		Addr:   net.JoinHostPort(os.Getenv("DB_ADDR"), os.Getenv("DB_PORT")),
		DBName: os.Getenv("DB_NAME"),
	}
	client, err := sqlx.Open(
		"mysql",
		dbConfig.FormatDSN(),
	)
	if err != nil {
		panic(err)
	}
	// See "Important settings" section.
	client.SetConnMaxLifetime(time.Minute * 3)
	client.SetMaxOpenConns(10)
	client.SetMaxIdleConns(10)

	return client
}
