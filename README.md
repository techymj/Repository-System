#Reporting System

Overview:

This project implements a 'template-driven reporting system' using 'Golang' and 'PostgreSQL'.
---------------------------------------------------------------
The system allows users to:
-Create report templates
-Generate reports dynamically
-Fetch data from multiple tables
-Run scheduled background jobs

The reporting logic is fully driven by template metadata stored in the database.
----------------------------------------------------------------
Features:
-Template Storage API
-Report Generation API
-PostgreSQL Integration
-Background Worker for Schedules Reports
-Flexible Table and Column Selection
-----------------------------------------------------------------
APIs:

1) Create Template:
Endpoint:
POST: /report/templates
Payload:
{
  "template_name": "Quote Report",
  "tables": ["quote"],
  "columns": ["quote_number", "amount"],
  "filters": {}
}
Response:
{
  "template_id": 1,
  "message": "Template created successfully"
}

2) Generate Report
Endpoint:
GET: /report/generate?template_id=1
Response:
[
  {
    "quote_number": "Q123",
    "amount": "1000"
  },
  {
    "quote_number": "Q456",
    "amount": "1800"
  }
]
------------------------------------------------------------------------
Worker:
a background worker simulates scheduled report execution using Go routines and time ticker.
------------------------------------------------------------------------
Teck Stack
-Golang
-PostgreSQL
-REST APIs
-Goroutines
------------------------------------------------------------------------
Database Schema:
Main template table: 'report_templates'

CREATE TABLE report_templates (
    id SERIAL PRIMARY KEY,
    template_name TEXT,
    tables JSONB,
    columns JSONB,
    filters JSONB
);

Sample Reporting Tables:

For testing, system uses three sample tables:
Quote Table:
CREATE TABLE quote (
    quote_number TEXT,
    amount NUMERIC
);

Proposal Table:
CREATE TABLE proposal (
    proposal_number TEXT,
    customer_name TEXT
);

Policy Table:
CREATE TABLE policy (
    policy_number TEXT,
    premium NUMERIC
);

The reporting system can dynamically fetch data from:

-Quote data
-Proposal data
-Policy data

based on template configuration.
------------------------------------------------------------------------
Running the project:
Start server:
go run .
------------------------------------------------------------------------
Summary:
The system supports dynamic reporting across multiple tables (quote, proposal, policy)
using template metadata.