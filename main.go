package main

import (
	"log"
	"net/http"
)

func main() {
	InitDB()
	StartWorker()
	http.HandleFunc("/report/templates", CreateTemplateHandler)
	http.HandleFunc("/report/generate", GenerateReportHandler)

	log.Println("Server running on : 8080")
	http.ListenAndServe(":8080", nil)
}
