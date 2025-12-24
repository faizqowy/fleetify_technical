# Inventory Management System (Technical Test)

This is a Full Stack application built with Go (Fiber) and jQuery, implementing an Inventory Management System with purchasing capabilities.

## 🚀 Tech Stack

### Backend
- **Language:** Go (Golang)
- **Framework:** Go Fiber (v2)
10→- **ORM:** GORM
11→- **Database:** PostgreSQL (Primary) / SQLite (Supported for testing)
12→- **Auth:** JWT (JSON Web Token)

### Frontend
- **Library:** jQuery
- **Styling:** Bootstrap 5 (CDN)
- **Architecture:** Plain HTML/JS (No modern framework build steps)

## 📂 Project Structure

```
/backend
  /controllers  # Request handlers
  /database     # DB Connection & Migration
  /middleware   # JWT Authentication
  /models       # GORM Structs
  main.go       # Entry point
  .env          # Configuration
/frontend
  /js           # Logic files
  index.html    # Login
  dashboard.html # Inventory View
  purchase.html # Create Order
```

## 🛠️ Setup & Installation

### 1. Backend Setup

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Configure Environment:
   - Check `.env` file.
   - By default, `DB_DRIVER=sqlite` is set for easy testing without a running Postgres server.
   - To use PostgreSQL, update `.env`:
     ```
     DB_DRIVER=postgres
     DB_HOST=localhost
     DB_USER=your_user
     DB_PASSWORD=your_password
     DB_NAME=your_db
     DB_PORT=5432
     ```
4. Run the server:
   ```bash
   go run main.go
   # or build and run
   go build -o server.exe && ./server.exe
   ```
66→   The server runs on `http://localhost:8080`.

### 2. Frontend Setup

1. Open the `frontend` directory.
2. Serve the files using a simple HTTP server (recommended to avoid CORS issues with local files, although CORS is enabled on backend).
   - VS Code "Live Server" extension is perfect.
   - Or just open `index.html` in your browser (might work depending on browser security settings).

## ✅ Features Implemented

### Backend
- [x] **Auth:** Register & Login with JWT.
- [x] **Middleware:** Protected routes for transactions.
- [x] **Master Data:** CRUD for Items and Suppliers.
- [x] **Purchasing Logic:** 
  - Server-side calculation of SubTotal and GrandTotal.
  - Stock validation.
- [x] **Bonus: DB Transaction (ACID):** Atomic operations (Header + Detail + Stock Update) with Rollback.
- [x] **Bonus: Webhook:** Sends HTTP POST to `WEBHOOK_URL` after success.

### Frontend
- [x] **Auth:** Login page with JWT storage.
- [x] **Dashboard:** View Items and Suppliers.
- [x] **Create Purchase:** 
  - Add items to cart (Client-side temporary).
  - Submit order as single JSON payload.
- [x] **Bonus: Event Delegation:** Used for "Remove Item" buttons.
- [x] **Bonus: Reusable AJAX:** `ajaxRequest` wrapper in `app.js`.
- [x] **Bonus: Error Handling:** Bootstrap Toasts for success/error messages.

## 📝 API Endpoints

- `POST /api/register` - Create account
- `POST /api/login` - Get JWT Token
- `GET /api/suppliers` - List Suppliers
- `POST /api/suppliers` - Create Supplier
- `GET /api/items` - List Items
- `POST /api/items` - Create Item
- `POST /api/purchase` - Create Purchase Order (Protected)
- `GET /api/purchase` - List Purchase Orders (Protected)

## 🧪 Testing the App

1. Open `index.html`.
2. Register a user (e.g., `admin` / `admin`).
3. Login.
4. Go to Dashboard.
5. Add a Supplier (e.g., "PT Tech").
6. Add an Item (e.g., "Laptop", Stock: 10, Price: 5000000).
7. Go to "Create Purchase".
8. Select Supplier, Add Item (Qty: 2).
9. Submit Order.
119→10. Check Dashboard -> Stock should be reduced to 8.
 
## 🔔 Webhook Testing
 
- Set a webhook listener:
  - Visit `https://webhook.site/`, copy your unique URL.
- Configure `.env`:
  - In `backend/.env` set `WEBHOOK_URL=<your-unique-url>`, then restart the server.
- Create a purchase:
  - Login via `frontend/index.html`, create a Supplier and Item, then submit an order from `purchase.html`.
- Verify:
  - Server logs show `Webhook sent, status: ...`.
  - Webhook.site displays the POST with JSON of the order. The payload includes `supplier`, `user`, `details` (with `item`, `qty`, `sub_total`), and `grand_total` calculated server-side.
 
### Example (PowerShell)
 
```powershell
$loginBody = @{ username = "admin"; password = "admin123" } | ConvertTo-Json
$loginRes = Invoke-RestMethod -Uri "http://localhost:8080/api/login" -Method Post -Body $loginBody -ContentType "application/json"
$token = $loginRes.token
$headers = @{ Authorization = "Bearer $token"; "Content-Type" = "application/json" }
 
$supplierBody = @{ name = "PT Demo"; email = "demo@pt.co"; address = "Jakarta" } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/suppliers" -Method Post -Headers $headers -Body $supplierBody
 
$itemBody = @{ name = "Mouse"; stock = 100; price = 75000 } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/items" -Method Post -Headers $headers -Body $itemBody
 
$purchaseBody = @{ supplier_id = 1; items = @(@{ item_id = 1; qty = 2 }) } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/purchase" -Method Post -Headers $headers -Body $purchaseBody
```
 
## 🧾 Environment Template
 
- Use `backend/.env.example` as a starting point:
  - Copy to `backend/.env` and fill in values:
    - `DB_DRIVER`, `DB_HOST`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_PORT`
    - `JWT_SECRET`
    - `WEBHOOK_URL`
