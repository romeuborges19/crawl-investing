package main

import (
	"crawler/crawlers"
	"log"
)

func main() {
	db, err := OpenConn()
	if err != nil {
		log.Fatal(err)
	}
	// i := crawlers.NewInvesting()
	// i.Run(db)

	b := crawlers.NewBloomberg()
	b.Run(db)
}
