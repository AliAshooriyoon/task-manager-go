package main

func main() {
	app := application{
		cfg: config{
			addr:   ":1223",
			dbAddr: "",
		},
	}
	app.run(app.mount())
}
