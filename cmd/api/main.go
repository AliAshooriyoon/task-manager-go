package main

import (
	"log"
	"os"

	"project/internal/db"

	"github.com/subosito/gotenv"
)

func main() {
	if err := gotenv.Load(".env"); err != nil {
		log.Print(err)
	}
	dbConn := os.Getenv("DB_CONN")
	dataBase, err := db.New(dbConn)
	if err != nil {
		log.Print(err)
		return
	}
	app := application{
		cfg: config{
			addr:  ":1223",
			store: *db.NewDB(dataBase),
		},
	}

	app.run(app.mount())
}
