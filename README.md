Guide d’installation et d’exécution du projet

Electronic Shop Management System

🛠 1. Prérequis

Avant de commencer, installer :

Go (version 1.22 ou supérieure)

PostgreSQL (version 15 ou supérieure recommandée)

Git

(Optionnel) pgAdmin pour gérer la base de données

🚀 2. Cloner le dépôt

Dans un terminal :

git clone https://github.com/Mokomcalixte/electronic-shop-management.git
cd electronic-shop-api

📦 3. Installer les dépendances Go

Toujours dans le dossier du projet :

go mod tidy


Cela télécharge toutes les librairies nécessaires (chi, pgx, swagger, etc.).

🗄 4. Créer la base de données PostgreSQL
Étape 4.1 – Créer la base

Dans psql :

CREATE DATABASE shopdb;

Étape 4.2 – Se connecter à la base
\c shopdb

Étape 4.3 – Créer les tables

Exécuter le script SQL situé dans :

migrations/001_init.sql


Ce script crée les tables :

shops

users

products

transactions

⚙ 5. Configurer le fichier .env

À la racine du projet, créer un fichier nommé :

.env


Puis ajouter :

PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=shopdb
DB_SSLMODE=disable
JWT_SECRET=super_secret_key


(Adapter DB_USER et DB_PASSWORD selon votre configuration.)

▶ 6. Lancer l’API

Dans le terminal :

go run ./cmd/api


Si tout fonctionne correctement, vous verrez :

Database connected successfully
API listening on :8080

🧪 7. Tester le projet
7.1 Tester via Swagger

Ouvrir dans un navigateur :

http://localhost:8080/swagger/index.html


Puis :

Appeler /register pour créer une boutique et un SuperAdmin

Appeler /login pour récupérer un token JWT

Cliquer sur “Authorize” et coller :

Bearer <votre_token>


Tester les routes protégées (products, transactions, reports…)

7.2 Tester via l’interface Frontend

Ouvrir :

http://localhost:8080/app/index.html


Depuis cette interface, l’utilisateur peut :

Consulter le catalogue public des produits

Créer une boutique

Se connecter

Accéder au dashboard (selon son rôle)

Gérer les produits et transactions (Admin / SuperAdmin)

Gérer les utilisateurs (SuperAdmin uniquement)

Contacter la boutique via WhatsApp

🏗 8. Architecture du projet

Structure principale :

cmd/api        → Point d’entrée de l’application
internal/      → Logique métier (handlers, services, repositories)
migrations/    → Scripts SQL
docs/          → Documentation Swagger
web/           → Interface frontend statique


Base de données :

shops

users

products

transactions

🔐 9. Sécurité

Le projet intègre :

Authentification via JWT

Protection des routes sensibles

Gestion des rôles (SuperAdmin, Admin, Staff)

Contraintes SQL (ENUM, clés étrangères)

🤖 10. Utilisation de l’Intelligence Artificielle

L’IA a été utilisée pour :

Génération de la structure initiale du backend

Création des migrations SQL

Résolution d’erreurs techniques (CORS, contraintes SQL, JWT)

Optimisation de certaines parties du frontend

Aide à la rédaction de la documentation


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
