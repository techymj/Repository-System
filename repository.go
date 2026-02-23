package main

import (
	"encoding/json"
)

func SaveTemplate(req CreateTemplateRequest) (int64, error) {
	tablesJson, err := json.Marshal(req.Tables)
	if err != nil {
		return 0, err
	}
	columnsJson, err := json.Marshal(req.Columns)
	if err != nil {
		return 0, err
	}
	filterJson, err := json.Marshal(req.Filters)
	if err != nil {
		return 0, err
	}
	query := `INSERT INTO report_templates(template_name, tables, columns, filters)
	VALUES($1, $2, $3, $4)
	RETURNING id
	`

	var templateID int64

	err = db.QueryRow(
		query,
		req.TemplateName,
		string(tablesJson),
		string(columnsJson),
		string(filterJson),
	).Scan(&templateID)

	if err != nil {
		return 0, err
	}

	return templateID, nil
}

func GetTemplateId(id string) (ReportTemplate, error) {
	var template ReportTemplate

	query := `
	SELECT id, template_name, tables, columns, filters
	FROM report_templates
	WHERE id= $1
	`

	err := db.QueryRow(query, id).Scan(
		&template.ID,
		&template.TemplateName,
		&template.Tables,
		&template.Columns,
		&template.Filters,
	)
	return template, err
}
