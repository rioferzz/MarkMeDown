

## README.md

# MarkMeDown

Full‑stack **Notes Management System** with live Markdown rendering.  
Backend: **Go + Gin** (Clean Architecture) · Frontend: **TypeScript + React + Tailwind** · Database: **MariaDB**.


## Quick Start

1. **Install Docker** and Docker Compose.
2. **Clone** this repository.
   ```bash
   git clone https://github.com/rioferzz/MarkMeDown.git .
   ```
3. **Start all services** (database, backend, frontend):
   ```bash
   docker-compose up -d
   ```
4. **Access**:

    | Parts | Docker | Deployed |
    |----------|--------|------|
    | Frontend | http://localhost:13006 | http://md.yoyalabs.com |
    | API Base | http://localhost:18086/api/v1 | http://mdbe.yoyalabs.com/api/v1 |
    | Swagger  | http://localhost:18086/swagger/index.html | http://mdbe.yoyalabs.com/swagger/index.html |

---

<td align="center" width="33%">
  <img src="Untitled.jpg" width="100%" style="border-radius:8px" alt="CNC Machining" /><br/>
  <b>Image Title</b><br/>
  <sub>Image sub title</sub>
</td>

## Features

- **JWT Authentication** – Register, Login, Logout
- **Notes CRUD** – Create, Read, Update, Soft‑Delete
- **Categories & Tags** – Organise notes; assign multiple tags
- **Favorites** – Toggle favourite notes
- **Search & Filter** – By title, by status (`active` / `archived`)
- **Activity Log** – Tracks all note operations
- **Markdown Editor** – Real‑time preview in the frontend
- **API Documentation** – Swagger UI and Postman collection included

---

## Project Structure

```
.
├── backend/                # Go / Gin REST API
│   ├── config/             # Environment & config
│   ├── database/           # DB connection & migrations
│   ├── models/             # GORM models
│   ├── repositories/       # Data access layer
│   ├── services/           # Business logic
│   ├── handlers/           # HTTP handlers (controllers)
│   ├── middleware/         # JWT authentication
│   ├── routes/             # API route definitions
│   └── docs/               # Swagger specification
├── frontend/               # React + TypeScript + Tailwind
│   ├── public/
│   ├── src/
│   │   ├── api/            # Axios instance
│   │   ├── components/     # Shared components (Layout, PrivateRoute)
│   │   ├── context/        # Auth context provider
│   │   ├── pages/          # Login, Dashboard, NoteEditor, NoteDetail
│   │   └── styles/         # Tailwind & custom CSS
├── schema.sql              # Database schema (auto‑loaded)
├── docker-compose.yml      # Service definitions & resource limits
├── postman/                # Postman collection (JSON)
└── README.md
```

---

## API Documentation

- **Swagger UI** : `http://localhost:18086/swagger/index.html`
- **Postman Collection** : Import `postman/MarkMeDown.postman_collection.json`
- Set the Postman variable `base_url` to your API URL (default `http://localhost:18086`).

---

## Resource Limits (Docker)

| Service  | Memory | CPU  |
|----------|--------|------|
| Database | 256 MB | 0.2  |
| Backend  | 64 MB | 0.2  |
| Frontend |  32 MB | 0.1  |



