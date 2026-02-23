# Reporting System

## Overview:

This project is a simple template-driven reporting system built using Golang and PostgreSQL.

Reports are generated dynamically using template metadata stored in the database instead of fixed queries.

This allows fetching data from different tables without modifying the application code.

## What the System Does

• Create report templates  
• Generate reports dynamically  
• Fetch data from multiple tables  
• Run scheduled background jobs  

## Features

- Template Storage API  
- Report Generation API  
- PostgreSQL Integration  
- Background Worker (Ticker-Based)  
- Flexible Table & Column Selection    

## APIs:

### Create Template

**Endpoint**

POST `/report/templates`

**Sample Payload**

```json
{
  "template_name": "Quote Report",
  "tables": ["quote"],
  "columns": ["quote_number", "amount"],
  "filters": {}
}
```

**Sample Response**

```json
{
  "template_id": 1,
  "message": "Template created successfully"
}
```
### Generate Report

**Endpoint**

GET  '/report/generate?template_id=1'

**Sample Response**
```json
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
```
## Worker

a background worker simulates scheduled report execution using Go routines and time ticker.

## Tech Stack

- Golang  
- PostgreSQL  
- REST APIs  
- Goroutines  

##  Database Schema

### Main Template Table

**Table:** `report_templates`

```sql
CREATE TABLE report_templates (
    id SERIAL PRIMARY KEY,
    template_name TEXT,
    tables JSONB,
    columns JSONB,
    filters JSONB
);
```
### Sample Reporting Tables:

For testing, system uses three sample tables

**Table:** `Quote`
```sql
CREATE TABLE quote (
    quote_number TEXT,
    amount NUMERIC
);
```
**Table:** `Proposal`
```sql
CREATE TABLE proposal (
    proposal_number TEXT,
    customer_name TEXT
);
```
**Table:** `Policy`
```sql
CREATE TABLE policy (
    policy_number TEXT,
    premium NUMERIC
);
```

The reporting system can dynamically fetch data from:

- Quote data
- Proposal data
- Policy data

based on template configuration.

## Running the project:
### Start server:
```bash
go run .
```

## Summary:
The system supports dynamic reporting across multiple tables (quote, proposal, policy)
using template metadata.
