package main

import (
	"log"

	"github.com/LukasLow/go-alela/pkg/web"
)

func main() {
	if err := web.Run(web.Options{Name: "cosmos", Address: "127.0.0.1:8804"}); err != nil {
		log.Fatal(err)
	}
}
