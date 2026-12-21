package main

import (
	"log"
	"net/http"
	"os"

	"github.com/glebarez/sqlite"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var MyEnv map[string]string

const Session_time string = "SESSION_LIFE"
const Url string = "BASE_URL"
const Port string = "PORT"
const Db = "DBNAME"

func openDB() *gorm.DB {
	db, err := gorm.Open(
		sqlite.Open(Db+".db?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"),
		&gorm.Config{
			NamingStrategy: schema.NamingStrategy{SingularTable: true}, // table "user", not "users"
		},
	)
	if err != nil {
		panic(err)
	}

	err = db.AutoMigrate(
		&User{}, &Auth{}, &Device{}, &Session{},
		&Prefix{}, &Short{}, &UserShort{},
	)
	if err != nil {
		panic(err)
	}
	return db
}

func init() {
	var err error
	MyEnv, err = godotenv.Read()
	if err != nil {
		log.Println(".env file missing Search OS")
		MyEnv[Session_time] = os.Getenv(Session_time)
		MyEnv[Url] = os.Getenv(Url)
		MyEnv[Port] = os.Getenv(Port)
		MyEnv[Db] = os.Getenv(Db)
	}

}
func run() {
	// start db
	db := openDB()
	log.Println("init")
	// start sever
	mux := http.NewServeMux()
	StartSeverMux(mux, db)
}
func main() {
	log.Println("init")
	run()
}
