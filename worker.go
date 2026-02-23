package main

import (
	"log"
	"time"
)

func StartWorker() {
	log.Println("Worker started...")

	ticker := time.NewTicker(5 * time.Minute)

	go func() {
		for range ticker.C {
			log.Println("Running scheduled report job...")
			_, err := GenerateReport("1")
			if err != nil {
				log.Println("Worker error:", err)
				continue
			}
			log.Println("Scheduled report completed")
		}
	}()
}
