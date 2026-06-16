# OJ Platform

This is a backend of online judge (OJ) platform developed by Gin (Golang), which can help users to practice Golang coding with questions and test cases created by themselves.

## Highlights
* multi-thread code runner based on goroutine, which can run test cases simultaneously
* categorise questions in different classes

## Prerequisites

- Go 1.16 or higher
- MySQL 5.7 or higher
- GitHub OAuth App credentials (for GitHub login)

## Setup

### 1. Create Database and Tables

```bash
# Connect to MySQL and create database if it doesn't exist
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS db_oj;"

# Apply the schema
mysql -u root -p db_oj < sql/create_oj_table.sql
```

### 2. Configure Mysql connection

Go to `init.go`, add your password in the Mysql connection string

```go
dsn := "root:{ur_password}@tcp(127.0.0.1:3306)/db_oj?charset=utf8mb4&parseTime=True&loc=Local"
```

### 3. Run the project

```bash
go run main.go
```

The server will start on `http://localhost:8080` (or the port configured in your main.go).

API Documentation is available at `http://localhost:8080/swagger/index.html`
