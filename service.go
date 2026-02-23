package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
)

func GenerateReport(templateID string) ([]map[string]interface{}, error) {

	template, err := GetTemplateId(templateID)
	if err != nil {
		return nil, err
	}
	var tables []string
	var columns []string
	err = json.Unmarshal([]byte(template.Tables), &tables)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal([]byte(template.Columns), &columns)
	if err != nil {
		return nil, err
	}
	if len(tables) == 0 {
		return nil, errors.New("No tables in template")
	}
	if len(columns) == 0 {
		return nil, errors.New("No columns in template")
	}
	tableName := tables[0]
	log.Println("Generating report using template:", tableName)

	query := fmt.Sprintf(
		"SELECT %s FROM %s",
		strings.Join(columns, ","),
		tableName,
	)
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columnNames, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columnNames))
		valuePointers := make([]interface{}, len(columnNames))
		for i := range values {
			valuePointers[i] = &values[i]
		}
		err := rows.Scan(valuePointers...)
		if err != nil {
			return nil, err
		}
		row := make(map[string]interface{})
		for i, v := range columnNames {
			val := values[i]
			if a, ok := val.([]byte); ok {
				row[v] = string(a)
			} else {
				row[v] = values[i]
			}
		}
		results = append(results, row)
	}
	return results, nil
}
