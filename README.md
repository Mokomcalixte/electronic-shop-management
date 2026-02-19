Electronic Shop Management System API
📌 Description

API REST sécurisée en Go permettant de gérer un système multi-boutiques d’électronique.

Chaque boutique est totalement indépendante (multi-tenant strict).

Il n’existe PAS d’administrateur global.

🚀 Features

JWT Authentication

Multi-tenant strict isolation

Role-based access control (SuperAdmin, Admin, Staff)

Product CRUD

Transaction management (Sale, Expense, Withdrawal)

Automatic stock management

Profit calculation dashboard

Low stock detection

User management per shop

🏗 Tech Stack

Go

Chi Router

PostgreSQL

pgx

JWT

bcrypt

🔐 Roles & Permissions
👑 SuperAdmin

Full access to shop

View purchase price

View profit reports

Manage users

🧑‍💼 Admin

CRUD products

CRUD transactions

Cannot see purchase price

Cannot access reports

👨‍💻 Staff

View products only

Cannot modify data

🏢 Multi-Tenant Security

ShopID is NEVER sent by frontend.

It is always extracted from JWT token.

All queries use:

WHERE shop_id = token.shopID

This prevents cross-shop data access.

⚙ Installation
1️⃣ Requirements

Go installed

PostgreSQL installed

2️⃣ Create Database
CREATE DATABASE shopdb;

3️⃣ Configure environment

Create .env:

PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=shopdb
DB_SSLMODE=disable
JWT_SECRET=super_secret_key

4️⃣ Run server
go run ./cmd/api

📦 API Endpoints
Auth

POST /register

POST /login

Users (SuperAdmin only)

POST /users

GET /users

Products

GET /products

POST /products

PUT /products/{id}

DELETE /products/{id}

Transactions

POST /transactions

GET /transactions

Reports

GET /reports/dashboard (SuperAdmin only)

📊 Profit Formula
Profit = Total Sales - Total Expenses - Cost of Goods Sold

📁 Migrations

SQL scripts available in /migrations.

🎥 Demo Steps

Register Shop A

Create product

Create Admin user

Login Admin

Make Sale

Show dashboard profit

Register Shop B

Show isolation
