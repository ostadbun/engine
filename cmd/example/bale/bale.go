package main

import (
	"log"
	notify "ostadbun/pkg/bale/notif"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	err := notify.Notify("hello world")
	if err != nil {
		log.Fatal(err)
	}

}
