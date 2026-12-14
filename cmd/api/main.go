package main

import (
	"log"
	"os"

	"project/internal/db"

	"github.com/subosito/gotenv"
)

func main() {
	gotenv.Load("DB_CONN")
	dbConn := os.Getenv("DB_CONN")
	dataBase, err := db.New(dbConn)
	if err != nil {
		log.Fatal(err)
		return
	}
	app := application{
		cfg: config{
			addr:   ":1223",
			dbAddr: "",
			store:  *db.NewDB(dataBase),
		},
	}

	app.run(app.mount())
}
