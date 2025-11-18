package main

import (
	"context"
	"fmt"
	"log"

	"github.com/alvinmatias69/gotemplate/internal/config"
	"github.com/alvinmatias69/gotemplate/internal/controller"
	"github.com/alvinmatias69/gotemplate/internal/handler"
	"github.com/alvinmatias69/gotemplate/internal/repository"
	"github.com/alvinmatias69/gotemplate/internal/server"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	baseCfg := config.GetBaseCfg()
	dbCfg := config.GetDBCfg()

	pgpool, err := pgxpool.New(context.Background(),
		fmt.Sprintf("postgres://%s:%s@127.0.0.1:5432/%s", dbCfg.Username, dbCfg.Password, dbCfg.DbName))
	if err != nil {
		log.Fatalf("Error initiating db connection: %v\n", err)
	}

	userRepository := repository.NewUserRepository(pgpool)
	userController := controller.NewUserController(userRepository)
	handler := handler.New(*baseCfg, userController)
	server := server.New(handler)

	server.Start(baseCfg.Port)
}
