package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"task-management/config"
	"task-management/constants"
	"task-management/db"
	"task-management/server"
	"task-management/services"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func main() {
	config.LoadConfig("config.env")
	db.Init()
	services.Init()
	router := server.NewRouter()

	serverCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	router.InitializeRouter(serverCtx)

	srv := &http.Server{
		Handler: router,
		Addr:    fmt.Sprintf("%v:%s", viper.GetString(config.ServerHost), viper.GetString(config.ServerPort)),
		// Good practice: enforce timeouts for servers you create!
		WriteTimeout: constants.DatabaseTimeout,
		ReadTimeout:  constants.DatabaseTimeout,
	}

	go func() {
		<-serverCtx.Done()
		log.Info("Shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), constants.ServerShutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Errorf("Server forced to shutdown: %v", err)
		}
	}()

	log.Fatal(srv.ListenAndServe())
}
