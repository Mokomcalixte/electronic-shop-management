# Workflow IA & Prompts – Electronic Shop Management System API

Ce document décrit **comment l’IA (ChatGPT)** a été utilisée pour concevoir et développer le projet *Electronic Shop Management System API*, ainsi que les principaux prompts, corrections, itérations et choix techniques.

---

## 1. Contexte & Objectif du projet

**Objectif du projet :**  
Construire une API REST sécurisée pour gérer plusieurs boutiques d’électronique (multi-tenant strict) avec :
- Gestion des shops
- Utilisateurs avec rôles (SuperAdmin, Admin, Staff)
- Gestion des produits
- Gestion des transactions (ventes, dépenses, retraits)
- Dashboard de profit (profit net, COGS, dépenses)
- Interface front HTML/CSS/JS simple pour démontrer toutes les fonctionnalités
- Documentation Swagger
- Catalogue public des produits avec bouton WhatsApp

**Rôle de l’IA :**
- Aider à la conception de l’architecture backend (Go + PostgreSQL)
- Générer du code (handlers, middleware, auth, migrations SQL, front HTML/JS)
- Aider à corriger les erreurs (SQL, scan error, JWT, Swagger, etc.)
- Proposer et améliorer le design du front
- Préparer des documents (README, présentation, workflow IA)

---

## 2. Prompts liés à l’architecture et au multi-tenant

### 2.1. Prompt de départ (Backend & Multi-tenant)

> **Prompt (résumé)**  
> “Je veux une API en Go pour gérer des shops d’électronique. Chaque boutique doit être complètement isolée (multi-tenant strict). Je veux des rôles SuperAdmin, Admin, Staff. Le SuperAdmin voit tout pour SA boutique, l’Admin gère produits et transactions, le Staff peut seulement voir les produits. Utilise PostgreSQL, JWT, Chi, et fais une architecture propre avec internal/handlers, internal/middleware, internal/db, etc.”

**Réponse de l’IA (résumé) :**
- Proposition d’architecture :
  - `cmd/api/main.go`
  - `internal/db` (connexion PG)
  - `internal/auth` (JWT)
  - `internal/middleware` (AuthRequired, RequireRole, injection de shopID / role dans le contexte)
  - `internal/handlers` (auth, produits, transactions, report, users)
- Décision d’utiliser `shop_id` dans toutes les tables dépendantes (users, products, transactions).
- Rappel important : **le frontend ne doit jamais envoyer `shopID`**, il est systématiquement récupéré depuis le JWT.

**Choix techniques justifiés :**
- **Go + Chi** pour un backend léger et rapide.
- **PostgreSQL** pour la gestion des données relationnelles.
- **JWT** pour l’auth stateless entre front et back.
- **Multi-tenant strict** basé sur `shop_id` filtré côté SQL (WHERE shop_id = ...).

---

## 3. Prompts pour la base de données & migrations

### 3.1. Création de la structure SQL

> **Prompt (résumé)**  
> “Génère-moi les migrations SQL pour PostgreSQL avec les tables shops, users, products, transactions. Ajoute les clés étrangères, shop_id partout, et les champs created_at.”

**Réponse (résumé) :**
- Création de tables :
  - `shops (id, name, active, created_at)`
  - `users (id, name, email, password, role, shop_id, created_at)`
  - `products (id, name, category, purchase_price, selling_price, stock, shop_id, created_at)`
  - `transactions (id, type, product_id, quantity, amount, shop_id, created_at)`
- Ajout de `FOREIGN KEY` vers `shops` et `products`.
- Ajout de `UNIQUE (email)` sur `users`.

**Corrections / Itérations :**
- Correction des types (ex : `NUMERIC` vs `DOUBLE PRECISION`).
- Ajout de `DEFAULT now()` pour `created_at`.
- Ajout des contraintes de cohérence sur `transactions.type`.

---

## 4. Prompts pour l’authentification & les rôles

### 4.1. JWT & AuthRequired

> **Prompt (résumé)**  
> “Écris le middleware AuthRequired en Go. Il doit lire l’en-tête Authorization: Bearer <token>, vérifier le JWT, et mettre userID, role, shopID dans le contexte. S’il n’y a pas de token, il renvoie ‘missing token’ en 401.”

**Réponse (résumé) :**
- Middleware `AuthRequired` qui :
  - Vérifie la présence de l’en-tête Authorization.
  - Valide le JWT via `auth.ParseJWT` / `auth.GenerateJWT`.
  - Ajoute dans le contexte : `CtxUserID`, `CtxRole`, `CtxShopID`.
  - Gère les erreurs : `missing token`, `invalid token`, etc.

### 4.2. Middleware RequireRole

> **Prompt (résumé)**  
> “Crée un middleware RequireRole(roles...) qui vérifie si le rôle de l’utilisateur est autorisé pour une route (SuperAdmin, Admin, Staff).”

**Réponse (résumé) :**
- Middleware prenant une liste de rôles autorisés.
- Si le rôle dans le contexte n’est pas dans la liste → 403 forbidden.

**Choix techniques justifiés :**
- Séparation nette entre :
  - `AuthRequired` (authentifie l’utilisateur)
  - `RequireRole` (autorise sur base du rôle)
- Facilite la lecture dans `main.go` avec `r.With(middleware.RequireRole("SuperAdmin"))` etc.

---

## 5. Prompts pour les handlers (Register, Login, Users, Products, Transactions, Dashboard)

### 5.1. Register & Login

> **Prompt (résumé)**  
> “Écris les handlers Register et Login. Register doit créer un shop + un user associé. Login doit vérifier l’email + mot de passe (bcrypt) et renvoyer un JWT contenant userID, role, shopID.”

**Réponse (résumé) :**
- Handler `Register` :
  - Lit `shopName`, `name`, `email`, `password`, `role`.
  - Crée un nouveau `shop`.
  - Crée un `user` avec `shop_id` du shop.
  - Renvoie un JWT + userID + shopID + role.
- Handler `Login` :
  - Récupère l’utilisateur par `email`.
  - Compare le mot de passe avec `bcrypt`.
  - Renvoie un JWT avec charges utiles.

**Erreurs rencontrées & corrections :**
- Erreur : `invalid credentials` → due à un mot de passe non hashé lors de l’insertion.
- Correction : vérifier que `bcrypt.GenerateFromPassword` est bien utilisé à chaque création de user.

### 5.2. Products (CRUD) & masquage du purchasePrice

> **Prompt (résumé)**  
> “Pour les produits, fais que le SuperAdmin voie tout (purchasePrice compris), mais que Admin et Staff ne voient pas le champ purchasePrice. Il faut aussi filtrer par shop_id dans toutes les requêtes.”

**Réponse (résumé) :**
- Struct `Product` et `ProductPublic`.
- `GetProducts` :
  - Si `role == SuperAdmin` → renvoie `[]Product` (avec `purchasePrice`).
  - Sinon → renvoie `[]ProductPublic` (sans `purchasePrice`).
- `CreateProduct`, `UpdateProduct`, `DeleteProduct` :
  - Toujours avec `WHERE shop_id = $7` etc. pour l’isolation.

**Erreurs rencontrées :**
- Au début, la requête ne filtrait pas par `shop_id` → risque d’accès cross-shop.
- Correction suggérée par l’IA : ajouter systématiquement `AND shop_id=$X` sur UPDATE / DELETE / SELECT.

### 5.3. Transactions & gestion du stock

> **Prompt (résumé)**  
> “Écris CreateTransaction et GetTransactions. Pour type=Sale, vérifie le stock, refuse si insuffisant, décrémente le stock. Toutes les transactions sont liées à un shop via shop_id. Je veux aussi les champs productID, quantity, amount.”

**Réponse (résumé) :**
- `CreateTransaction` :
  - Vérifie `type` ∈ {Sale, Expense, Withdrawal}.
  - Pour `Sale` :
    - Vérifie que `productID` et `quantity` sont fournis.
    - Vérifie le stock réel du produit dans le shop.
    - Décrémente `stock` si suffisant.
  - Insère une ligne dans `transactions` (dans un `tx` transactionnel).
- `GetTransactions` :
  - Renvoie toutes les transactions du shop, `ORDER BY id DESC`.

**Erreurs rencontrées :**
- `scan error` → dû au type de `created_at` (TIMESTAMP) vs `string` en Go.
- Correction : struct `Transaction.CreatedAt` en `string` ou `time.Time` avec gestion adaptée.

### 5.4. Dashboard Report

> **Prompt (résumé)**  
> “Crée un handler DashboardReport qui calcule : totalSales, totalExpenses, cogs, netProfit, et liste lowStockItems (stock < 5). Filtre toujours par shop_id.”

**Réponse (résumé) :**
- Calculs SQL :
  - `totalSales` = SUM(amount) WHERE type='Sale'
  - `totalExpenses` = SUM(amount) WHERE type IN ('Expense','Withdrawal')
  - `cogs` = SUM(t.quantity * p.purchase_price) sur les ventes
  - `netProfit = totalSales - totalExpenses - cogs`
- `lowStockItems` :
  - SELECT id, name, stock FROM products WHERE stock < 5 AND shop_id=...

**Choix techniques :**
- Calculs côté BD pour profiter de la performance SQL.
- Réponse JSON structurée pour le dashboard frontend.

---

## 6. Prompts pour Swagger / OpenAPI

### 6.1. Intégration de Swagger

> **Prompt (résumé)**  
> “Ajoute Swagger à mon projet Go avec swaggo/swag. Mets les annotations @Summary, @Tags, @Security, etc. sur les handlers. Configure /swagger/index.html dans main.go.”

**Réponse (résumé) :**
- Ajout des commentaires :
  - `// @title`, `// @version`, `// @description`, `// @host`, `// @BasePath`
  - `// @securityDefinitions.apikey BearerAuth` avec `@in header` et `@name Authorization`
- Exemple pour `GetProducts` :
  - `// @Summary List products`
  - `// @Tags Products`
  - `// @Produce json`
  - `// @Security BearerAuth`
  - `// @Success 200 {array} handlers.Product`
  - `// @Router /products [get]`
- Route `r.Get("/swagger/*", httpSwagger.WrapHandler)` dans `main.go`.

**Erreurs rencontrées :**
- `missing token` dans Swagger → besoin d’ajouter `Bearer <token>` dans l’Authorization.
- Erreur `No operations defined in spec!` → oubli d’annotation ou mauvais `-g` dans `swag init`.
- Correction : lancer `swag init -g cmd/api/main.go -o docs` avec le bon point d’entrée.

---

## 7. Prompts pour le frontend HTML/CSS/JS

### 7.1. Première version simple

> **Prompt (résumé)**  
> “Crée un fichier web/index.html simple qui permet : login, register, lister les produits, créer un produit, créer une transaction, afficher le dashboard. Utilise seulement HTML/CSS/JS vanilla, et appelle mon API http://localhost:8080.”

**Réponse (résumé) :**
- Page avec formulaire Login / Register.
- Boutons pour charger produits / transactions / dashboard.
- Affichage en tables.

**Limites :**
- Style un peu basique, sombre.
- Produits affichés en tableau uniquement.

### 7.2. Amélioration design clair + cards + catalogue public + WhatsApp

> **Prompt (résumé)**  
> “Je veux un style clair, moderne, pas sombre. Les produits doivent être affichés dans des cartes avec un espace image, prix, catégorie, stock, bouton WhatsApp. Ajoute un catalogue public (GET /public/products) et un bouton qui ouvre WhatsApp +33767881872 avec un message pré-rempli.”

**Réponse (résumé) :**
- Nouveau design :
  - Navbar (home, catalogue public, login/register, dashboard).
  - Section hero qui explique le projet et les rôles.
  - Section `Catalogue public` avec cartes produits :
    - Zone image (placeholder)
    - Nom, boutique, catégorie, prix, stock
    - Bouton `WhatsApp` qui ouvre `https://wa.me/33767881872?text=...`
  - Section Auth (login/register) modernisée.
  - Section Dashboard / Produits / Transactions / Users organisées avec cartes.

- Gestion des rôles côté front :
  - SuperAdmin : tout (users, produits, transactions, dashboard).
  - Admin : produits, transactions, dashboard (mais pas users).
  - Staff : lecture seule des produits, pas de dashboard ni édition.

**Erreurs JS rencontrées :**
- `TypeError: Failed to fetch` → API non démarrée ou mauvaise URL.
- Correction : utiliser `const baseUrl = window.location.origin;` et lancer `go run ./cmd/api`.

---

## 8. Prompts pour les documents Word / PDF (README, présentation, workflow IA)

### 8.1. README & Présentation

> **Prompt (résumé)**  
> “Écris un README complet pour mon projet Electronic Shop Management System API, avec description, features, rôles, installation, endpoints, profit formula, etc.”

> **Prompt (résumé)**  
> “Prépare un document Word de présentation pour la soutenance (5 minutes) qui explique le contexte, la sécurité, le multi-tenant, la logique métier et la conclusion.”

**Réponse (résumé) :**
- Génération d’un README structuré avec :
  - Description du projet
  - Features
  - Tech stack
  - Rôles & permissions
  - Installation / lancement
  - Documentation Swagger
- Génération d’un document de présentation (structure type pitch).

### 8.2. Document Workflow IA (celui-ci)

> **Prompt (résumé)**  
> “Génère-moi un fichier avec les prompts qui ont permis de créer le projet et tout le reste. Il faut un document exploitable pour montrer l’utilisation de l’IA (prompts, corrections, optimisations, choix techniques).”

**Réponse :**
- Création de ce fichier **Workflow IA & Prompts** récapitulant :
  - Les grandes étapes du projet
  - Les principaux prompts utilisés (sous forme résumée)
  - Les erreurs rencontrées (auth, SQL, Swagger, front) et leurs corrections
  - Les choix techniques et leur justification.

---

## 9. Synthèse de l’utilisation de l’IA

1. **Conception initiale :**  
   L’IA a proposé une architecture claire (Go + Chi + PostgreSQL + JWT + dossiers internal/…) et un modèle multi-tenant propre basé sur `shop_id` et les rôles.

2. **Développement guidé :**  
   - Génération progressive de code : handlers, middleware, auth, migrations.
   - Adaptation aux retours d’erreurs (scan error, invalid token, etc.).  
   - Intégration de Swagger pour la documentation.

3. **Débogage & corrections :**  
   À chaque erreur (SQL, Go, Swagger, JS), un prompt a été utilisé pour :
   - Expliquer l’erreur (message d’erreur collé dans le prompt).
   - Proposer une correction.
   - Améliorer la robustesse (filtrage par `shop_id`, vérifs d’entrée, etc.).

4. **Design & UX :**  
   L’IA a proposé plusieurs versions du front. Sur demande :
   - Passage d’un thème sombre à un thème clair.
   - Passage des tables de produits à des **cartes produits** plus visuelles.
   - Ajout du **catalogue public + bouton WhatsApp** pour coller au besoin métier.

5. **Documentation & soutenance :**  
   L’IA a généré le discours de soutenance, le README, le diagramme ERD en Mermaid, et ce document de workflow, répondant aux exigences du bootcamp concernant l’explication de l’usage de l’IA.

---

## 10. Conclusion

Ce projet montre une utilisation **assistée** de l’IA :  
l’IA propose du code, une architecture et des corrections, mais l’étudiant :
- choisit les solutions,
- teste les endpoints (curl, Swagger),
- corrige et adapte le code,
- décide des designs et des fonctionnalités.

Ce document peut être joint au rendu final pour prouver l’utilisation encadrée et réfléchie de l’IA dans le projet.
