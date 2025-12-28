package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	initConfig := initConfig()
	defer initConfig.app.DAL.Pool.Close()
	log.Println("Server started on port", initConfig.environment.Port)
	err := http.ListenAndServe(":"+initConfig.environment.Port, initConfig.routes)
	initConfig.app.Logger.Error(err.Error())
	os.Exit(1)
}
