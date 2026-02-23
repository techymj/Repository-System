package main

import (
	"encoding/json"
	"net/http"
)

func CreateTemplateHandler(w http.ResponseWriter, r *http.Request) {

	var req CreateTemplateRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	if req.TemplateName == "" {
		http.Error(w, "Template name required", http.StatusBadRequest)
		return
	}
	templateID, err := SaveTemplate(req)
	if err != nil {
		http.Error(w, "Template save failed", http.StatusInternalServerError)
		return
	}
	response := CreateTemplateResponse{
		TemplateId: templateID,
		Message:    "Template created successfully",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func GenerateReportHandler(w http.ResponseWriter, r *http.Request) {
	templateID := r.URL.Query().Get("template_id")

	if templateID == "" {
		http.Error(w, "template_id missing", http.StatusBadRequest)
		return
	}
	report, err := GenerateReport(templateID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(report)
}
