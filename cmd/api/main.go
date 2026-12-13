package main

import (
	"os"

	"project/internal/db"

	"github.com/subosito/gotenv"
)

func main() {
	gotenv.Load("DB_CONN")
	dbConn := os.Getenv("DB_CONN")
	app := application{
		cfg: config{
			addr:   ":1223",
			dbAddr: "",
			store:  *db.NewDB(dbConn),
		},
	}

	app.run(app.mount())
}
