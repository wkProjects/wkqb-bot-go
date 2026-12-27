package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	cfg, err := loadConfig(os.Getenv("WKQB_CONFIG_FILE"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", cfg)
}
