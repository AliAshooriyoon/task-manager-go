package main

import (
	"os"
	"time"

	"project/internal/auth"
	"project/internal/db"
	"project/internal/mailer"

	"github.com/subosito/gotenv"
	"go.uber.org/zap"
)

const version = "0.0.1"

//	@title			Tasks Manager
//	@version		1.0
//	@description	This is a task manager
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath					/v1
//
// @securityDefinitions.apikey	ApiKeyAuth
// @in							header
// @name						Authorization
// @description
func main() {
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()
	gotenv.Load(".env")
	dbConn := os.Getenv("DB_CONN")
	apiURL := os.Getenv("APIURL")
	apiKey := os.Getenv("API_EMAIL")
	fromEmail := os.Getenv("FROM_EMAIL")
	frontEndURL := os.Getenv("FRONTEND_URL")
	basicUser := os.Getenv("BASIC_AUTH_USER")
	basicPass := os.Getenv("BASIC_AUTH_PASS")
	tokenSecret := os.Getenv("TOKEN_SECRET")
	tokenIssu := "TASK MANAGER GO"
	tokenAud := ""
	tokenExp := time.Hour * 24 * 3
	dataBase, err := db.New(dbConn)
	if err != nil {
		logger.Fatal(err)
		return
	}

	app := application{
		cfg: config{
			addr:        ":1223",
			env:         "production",
			frontEndURL: frontEndURL,
			webAddr:     "http://localhost:1223",
			store:       *db.NewDB(dataBase),
			apiURL:      apiURL,
			logger:      logger,
			mail: mailConfig{
				exp: time.Hour * 24,
				sendGrid: sendGridCfg{
					apiKey:    apiKey,
					fromEmail: fromEmail,
				},
			},
			auth: authCfg{
				basic: basicCfg{
					username: basicUser,
					password: basicPass,
				},
				token: tokenCfg{
					secret: tokenSecret,
					iss:    tokenIssu,
					aud:    tokenAud,
					exp:    tokenExp,
				},
			},
		},
	}
	mailer := mailer.NewSendGrid(app.cfg.mail.sendGrid.apiKey, app.cfg.mail.sendGrid.fromEmail)
	JwtAuthenticator := auth.NewJWTAuthenticator(app.cfg.auth.token.secret, app.cfg.auth.token.aud, app.cfg.auth.token.iss)
	app.authenticator = JwtAuthenticator
	app.cfg.mailer = mailer
	app.run(app.mount())
}
