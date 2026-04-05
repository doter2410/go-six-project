package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logI :=  log.New(os.Stdout, "Server", log.LstdFlags)
	srv := server.Router(logI)
	logI.Println("Start server")
	err := srv.HttpServer.ListenAndServe()
	if err != nil{
		logI.Fatal(err)
	}
}
