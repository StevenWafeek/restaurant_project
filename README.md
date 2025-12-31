# Restaurant Backend API (Go + Gin + SQLite)

A RESTful backend API for a restaurant system built with **Go**, **Gin**, and **SQLite**.  
The project supports authentication using **JWT**, role-based authorization, and full CRUD operations for menus.

---

## 🚀 Features

- User authentication (Register & Login)
- JWT-based authorization
- Role-based access control (admin / staff)
- Menu management (CRUD)
- SQLite database
- Clean and simple project structure

---

## 🛠 Tech Stack

- **Language:** Go
- **Framework:** Gin
- **Database:** SQLite
- **Authentication:** JWT
- **Password Hashing:** bcrypt

---

## 📂 Project Structure

project/
│── controllers/
│ ├── auth.go
│ └── menus.go
│
│── db/
│ └── db.go
│
│── middleware/
│ └── auth.go
│
│── models/
│ ├── user.go
│ └── menu.go
│
│── utils/
│ ├── jwt.go
│ └── password.go
│
│── main.go
│── go.mod
│── .gitignore
│── README.md

---

## ⚙️ Setup & Run

### 1️⃣ Clone the repository

```bash
git clone https://github.com/your-username/restaurant-backend.git
cd restaurant-backend

2️⃣ Install dependencies
go mod tidy

3️⃣ Run the server
go run main.go


Server will start on:

http://localhost:3000

🔐 Authentication
Register
POST /auth/register


Body

{
  "email": "admin@test.com",
  "password": "123456"
}

Login
POST /auth/login


Body

{
  "email": "admin@test.com",
  "password": "123456"
}


Response

{
  "token": "JWT_TOKEN_HERE"
}


Use the token in requests:

Authorization: Bearer JWT_TOKEN_HERE

🍽 Menu Endpoints (Protected)
Method	Endpoint	Description
GET	/menus	Get all menus
POST	/menus	Create menu
PUT	/menus/:id	Update menu
DELETE	/menus/:id	Delete menu
🗄 Database Schema
users
Field	Type
id	INTEGER
email	TEXT
password	TEXT
role	TEXT
menus
Field	Type
id	INTEGER
name	TEXT
price	REAL
category	TEXT
availability	BOOLEAN
```

Notes

Menu ownership is not user-based

Authorization is role-based

SQLite database file is ignored via .gitignore

JWT secret should be moved to environment variables in production

🔮 Future Improvements

Admin-only menu management

Refresh tokens

Pagination & filtering

Unit and integration tests

Docker support

👤 Author

Steven
Full-Stack Developer (Go, Node.js, next.js, Unity)

---

## ✅ Pro Tips (Important)

- Keep README **simple** (this is perfect for GitHub & recruiters)
- Update **Future Improvements** as you progress
- If you deploy later → add a **Live URL** section

If you want, next I can:

- ✨ Customize README for **portfolio / Microverse style**
- 🧱 Add **API examples with screenshots**
- 🐳 Add **Docker instructions**

Just tell me what you want next.
