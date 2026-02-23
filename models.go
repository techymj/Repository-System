package main

type CreateTemplateRequest struct {
	TemplateName string      `json:"template_name"`
	Tables       interface{} `json:"tables"`
	Columns      interface{} `json:"columns"`
	Filters      interface{} `json:"filters"`
}

type CreateTemplateResponse struct {
	TemplateId int64  `json:"template_id"`
	Message    string `json:"message"`
}

type ReportTemplate struct {
	ID           int64
	TemplateName string
	Tables       string
	Columns      string
	Filters      string
}
