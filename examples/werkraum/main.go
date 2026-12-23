package main

import (
	"log"

	"github.com/LukasLow/go-alela/pkg/web"
)

func main() {
	if err := web.Run(web.Options{Name: "werkraum", Address: "127.0.0.1:8803"}); err != nil {
		log.Fatal(err)
	}
}
