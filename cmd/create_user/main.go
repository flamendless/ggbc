package main

import (
	"context"
	"flag"
	"log"

	"github.com/flamendless/ggbc/internal/app"
	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/database"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/internal/auth"
	"github.com/flamendless/ggbc/internal/adapter/clock"
	"github.com/flamendless/ggbc/internal/enums"
)

func main() {
	bootstrap := flag.Bool("bootstrap", false, "create first superuser when no users exist")
	email := flag.String("email", "", "user email")
	password := flag.String("password", "", "user password")
	userType := flag.String("usertype", "SUPERUSER", "user type: SUPERUSER, EDITOR, VIEWER")
	flag.Parse()

	setFlags := make(map[string]bool)
	flag.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	if *email == "" {
		*email = promptString("Email: ")
	}
	if *password == "" {
		*password = promptPasswordWithConfirm()
	}
	if !*bootstrap && !setFlags["usertype"] {
		*userType = promptUserType()
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Migrate(cfg.DBPath); err != nil {
		log.Fatal(err)
	}

	dbRW, err := database.New(cfg.DB(), database.DBModeRW)
	if err != nil {
		log.Fatal(err)
	}
	defer dbRW.Close()

	hasher := auth.NewArgon2idHasher(cfg.Argon2)
	audit := service.NewAuditLogger(dbRW)
	authSvc := service.NewAuthService(cfg, dbRW, dbRW, hasher, nil, audit, clock.NewSystem())

	if *bootstrap {
		if err := authSvc.BootstrapSuperuser(context.Background(), *email, *password); err != nil {
			log.Fatal(err)
		}
		log.Printf("bootstrap superuser created: %s", *email)
		return
	}

	ut := enums.ParseUserTypeToEnum(*userType)
	if _, err := authSvc.CreateUser(context.Background(), *email, *password, ut, "", ""); err != nil {
		log.Fatal(err)
	}
	log.Printf("user created: %s (%s)", *email, ut.String())
}
