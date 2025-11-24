# Go Gin Starter Kit — SPA & Mobile API Boilerplate

A production-ready Go Gin starter template that provides developers with a solid foundation for building modern applications using **Sanctum authentication**, **roles & permissions**, **email and phone verification**, and a clean, scalable folder structure.

This boilerplate removes repetitive setup work and helps you start building your product immediately with best practices already implemented. This boilerplate removes repetitive setup work and helps you start building your product immediately with best practices already implemented. Scalable user, role, and permission management is built-in, with Laravel cache used to prevent redundant permission queries.

---

## 🚀 Features

### 🔐 Authentication (Pre-configured)
- JWT authentication for **SPA**, **mobile**, and **API** usage  
- Login, logout, registration  
- Password reset (email OTP or signed URL)   
- API token authentication for mobile apps  

### 👤 User Module
- User profile endpoints  
- Email verification 
- Phone verification (OTP)  
- Account status helpers (active, suspended, pending, etc.)
- Complete customer and admin endpoints ready for consumption

### 🛡️ Roles & Permissions Management By Admin
- Preconfigured roles, permissions, middleware, and seeders  
- Scalable and reusable permission handling with cached queries to prevent redundant lookups
- Helper functions such as:
  - `userHasPermission()`
  - `isUserActive()`

### 📁 Clean Architecture
- Domain-oriented structure  
- Organized into:
  - Controllers  
  - Services  
  - Repositories  
  - Resources  
  - Rules  
  - Helpers 
- Written for scalability and maintenance

### 📡 API Structure
- Dedicated route groups:
  - `/web-api` (SPA backend)
  - `/mobile-api` (Mobile app backend)
  - `/panel-api` (Admin dashboard)
- Uniform JSON response format (status, message, data)

### 📨 Notifications
- Email verification notifications  
- Phone OTP messages  
- Extendable notification channels  

### 🛠 Developer Experience
- Clean folder structure  
- Seeders for demo data  
- Config-driven setup  
- Pre-built Insomnia/Postman collections (optional)

---

## 📦 Tech Stack

- Golang
- Gin
- Goose for Migration   
- MySQL
- Gorm
- Docker

---

## 📁 Install dependencies
- go mod download

## Copy environment file
- cp .env.example .env

## Configure your database and run migrations
- Install goose on your system
- goose -dir database/migrations mysql "root:root@tcp(localhost:3306)/go_project_boilerplate?parseTime=true" up

## Start server
- go run main.go --serve