

## README.md

# MarkMeDown

Full‑stack **Notes Management System** with live Markdown rendering.  
Backend: **Go + Gin** · Frontend: **TypeScript + React + Tailwind** · Database: **MariaDB**.


## Quick Start

1. **Install Docker** and Docker Compose.
2. **Clone** this repository.

   ```bash
   git clone https://github.com/rioferzz/MarkMeDown.git .
   ```

3. **Start all services** (database, backend, frontend):

Adjust with what containerization you use. 
If you use Docker
   ```bash
   docker-compose up -d
   ```
If you use Podman
  ```bash
   podman compose up -d
   ```

4. **Access**:

    | Parts | Docker | Deployed |
    |----------|--------|------|
    | Frontend | http://localhost:13006 | http://md.yoyalabs.com |
    | API Base | http://localhost:18086/api/v1 | http://mdbe.yoyalabs.com/api/v1 |
    | Swagger  | http://localhost:18086/swagger/index.html | http://mdbe.yoyalabs.com/swagger/index.html |
  <tr>
    <td align="center" width="40%">
      <img src="images\pro_quickstart.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>BE & FE Running using docker</b><br/>
      <sub>docker-compose up -d</sub>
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



<table width="100%">
  <tr>
    <td align="center" width="40%">
      <img src="images/pro_resource_docker.jpeg" width="100%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>Applied setting in VPS</b><br/>
      <sub>Limit resource usage</sub>
    </td>
    <td align="center" width="40%">
      <img src="images/pro_resource_docker.jpeg" width="100%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>Applied setting in VPS</b><br/>
      <sub>Limit resource usage</sub>
    </td>
    <td width="20%"></td> <!-- empty cell for spacing -->
  </tr>
</table>


##Screenshots & Proof
### Database
* MySQL / MariaDB

## 1. Fitur Wajib
### Authentication
* Register
  <tr>
    <td align="center" width="40%">
      <img src="images\1_register.png" width="40%" style="border-radius:8px" alt="Register" /><br/>
    </td>
* Login
  <tr>
    <td align="center" width="40%">
      <img src="images\2_login.png" width="40%" style="border-radius:8px" alt="Register" /><br/>
    </td>
* Logout
  <tr>
    <td align="center" width="40%">
      <img src="images\4_Logout.png" width="40%" style="border-radius:8px" alt="Register" /><br/>
    </td>
* JWT Authentication
  <tr>
    <td align="center" width="40%">
      <img src="images\3.1_JWT_correct.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>Wrong auth</b><br/>
      <sub>Unauthorized</sub>
    </td>

    </td>
    <td width="20%"></td> <!-- empty cell for spacing -->
  </tr>

  <tr>
    <td align="center" width="40%">
      <img src="images\3.1_JWT_correct.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>Correct auth</b><br/>
      <sub>Authorized</sub>
    </td>


### User Management
* User hanya dapat mengakses data miliknya sendiri
  <tr>
    <td align="center" width="40%">
      <img src="images\5_inside_login.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>1. Make 2 different account for testing.</b><br/>
    </td>
  <tr>
    <td align="center" width="40%">
      <img src="images\5.1_inside_login_token.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>2. Both login and save the tokens.</b><br/>
    </td>
      <td align="center" width="40%">
      <img src="images\5.2_inside_a_note_b_fail_read.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>3. User A create notes. User B try acces it notes, and will failed.</b><br/>
    </td>
      <td align="center" width="40%">
      <img src="images\5.3_inside_test_read_cross.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>4. Bob's create notes and see his list. While Alice read her owns.</b><br/>
    </td>
    
### Notes Management
* Create Note
* Get All Notes (Pagination)
    </td>
      <td align="center" width="40%">
      <img src="images\6._Pagination proof.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>1. This image showing creating new Account and make notes, Then get all notes for showing the Pagination.</b><br/>
    </td>
* Get Detail Note
* Update Note
* Delete Note
    </td>
      <td align="center" width="40%">
      <img src="images\7_CRUD.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>This image showing Update, Soft delete, and Get note after deletion (404).</b><br/>
    </td>


### Note Attributes
Setiap catatan memiliki:
* Title
* Content
* Status
  * Active
  * Archived
* Created At
* Updated At
    </td>
      <td align="center" width="40%">
      <img src="images\8_Note_Attributes.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>1. Active Notes.</b><br/>
    </td>

        </td>
      <td align="center" width="40%">
      <img src="images\9_Note_archived.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>2. Archived notes.</b><br/>
    </td>

### Search & Filter
* Search note berdasarkan title
* Filter berdasarkan status
        </td>
      <td align="center" width="40%">
      <img src="images\10_searchn_filter.png" width="40%" style="border-radius:8px" alt="Applied setting in VPS" /><br/>
      <b>1. Search and filter using active or archived notes.</b><br/>
    </td>

### API Standards
Menggunakan format response yang konsisten.
Contoh:
```json
{
  "success": true,
  "message": "Note created successfully",
  "data": {}
}
```
### Example API usage
   ```bash
   PS E:\Project\ebyb_Notes> $body = @{ email="notes@demo.com"; password="secret123" } | ConvertTo-Json
>> $token = (Invoke-RestMethod -Uri "http://localhost:18086/api/v1/auth/login" -Method Post -Body $body -ContentType "application/json").data.token
>> $headers = @{ Authorization = "Bearer $token" }
PS E:\Project\ebyb_Notes> $response = Invoke-RestMethod -Uri "http://localhost:18086/api/v1/notes" `
>>                               -Method Get -Headers $headers -ContentType "application/json"
>> # Convert back to JSON with depth to see full structure
>> $response | ConvertTo-Json -Depth 4
{
  "data": [
    {
      "ID": 5,
      "CreatedAt": "2026-06-15T07:29:12Z",
      "UpdatedAt": "2026-06-15T07:30:13Z",
      "Title": "Attributes Demo",
      "Content": "Updated content",
      "Status": "archived",
      "IsFavorite": false,
      "DeletedAt": null,
      "UserID": 4,
      "User": {
        "ID": 0,
        "CreatedAt": "0001-01-01T00:00:00Z",
        "UpdatedAt": "0001-01-01T00:00:00Z",
        "DeletedAt": null,
        "Email": "",
        "Password": "",
        "Notes": null,
        "Categories": null,
        "Tags": null
      },
      "CategoryID": null,
      "Category": null,
      "Tags": []
    },
    {
      "ID": 4,
      "CreatedAt": "2026-06-15T07:23:07Z",
      "UpdatedAt": "2026-06-15T07:23:07Z",
      "Title": "Second Note",
      "Content": "Another note",
      "Status": "active",
      "IsFavorite": false,
      "DeletedAt": null,
      "UserID": 4,
      "User": {
        "ID": 0,
        "CreatedAt": "0001-01-01T00:00:00Z",
        "UpdatedAt": "0001-01-01T00:00:00Z",
        "DeletedAt": null,
        "Email": "",
        "Password": "",
        "Notes": null,
        "Categories": null,
        "Tags": null
      },
      "CategoryID": null,
      "Category": null,
      "Tags": []
    }
  ],
  "message": "Notes retrieved",
  "pagination": {
    "limit": 10,
    "page": 1,
    "total": 2
  },
  "success": true
}
   ```

### Validation
Minimal validasi:
* Email unik
   ```text
   $statusCode = 0
  >> $dupBody = @{ email="notes@demo.com"; password="secret123" } | ConvertTo-Json
  >> $response = Invoke-RestMethod -Uri "http://localhost:18086/api/v1/auth/register" `
  >>                                -Method Post `
  >>                                -Body $dupBody `
  >>                                -ContentType "application/json" `
  >>                                -SkipHttpErrorCheck `
  >>                                -StatusCodeVariable 'statusCode'
  >> Write-Host "HTTP Status: $statusCode"
  >> $response | ConvertTo-Json -Depth 2
  HTTP Status: 400
  {
    "message": "email already registered",
    "success": false
  }
   ```
* Password minimal 8 karakter
   ```text
  $shortPwd = @{ email="short@test.com"; password="123" } | ConvertTo-Json
  $response = Invoke-RestMethod -Uri "http://localhost:18086/api/v1/auth/register" `
                                  -Method Post `
                                  -Body $shortPwd `
                                -ContentType "application/json" `
                                -SkipHttpErrorCheck
  $response | ConvertTo-Json -Depth 2
  {
    "message": "Key: 'authInput.Password' Error:Field validation for 'Password' failed on the 'min' tag",
    "success": false
   ```
* Title wajib diisi
   ```text
   #Title required
    $headers = @{ Authorization = "Bearer $token" }  # use your existing token
  >> $noTitle = @{ content="Some content" } | ConvertTo-Json
  >> $response = Invoke-RestMethod -Uri "http://localhost:18086/api/v1/notes" `
  >>                                -Method Post `
  >>                                -Body $noTitle `
  >>                                -Headers $headers `
  >>                                -ContentType "application/json" `
  >>                                -SkipHttpErrorCheck
  >> $response | ConvertTo-Json -Depth 2
  {
  "message": "Key: 'createNoteInput.Title' Error:Field validation for 'Title' failed on the 'required' tag",
  "success": false
   ```
* Content wajib diisi
   ```text
   #content required
   PS E:\Project\ebyb_Notes> $noContent = @{ title="No Content" } | ConvertTo-Json
  >> $response = Invoke-RestMethod -Uri "http://localhost:18086/api/v1/notes" `
  >>                                -Method Post `
  >>                                -Body $noContent `
  >>                                -Headers $headers `
  >>                                -ContentType "application/json" `
  >>                                -SkipHttpErrorCheck
  >> $response | ConvertTo-Json -Depth 2
  {
    "message": "Key: 'createNoteInput.Content' Error:Field validation for 'Content' failed on the 'required' tag",
    "success": false
  }
   ```

### Example failed validation
   ```bash
   PS E:\Project\ebyb_Notes> # Incorrect login
>> $badBody = @{ email="wrong@mail.com"; password="badpass" } | ConvertTo-Json
>> $response = Invoke-RestMethod -Uri "http://localhost:18086/api/v1/auth/login" `
>>                                -Method Post `
>>                                -Body $badBody `
>>                                -ContentType "application/json" `
>>                                -SkipHttpErrorCheck
>> $response | ConvertTo-Json -Depth 2
{
  "message": "Key: 'authInput.Password' Error:Field validation for 'Password' failed on the 'min' tag",
  "success": false
}
   ```

### Security
* Password wajib di-hash
  ```text
  podman exec markmedown-db mysql -umarkmedown -psecret markmedown -e "SELECT id, email, password FROM users;"
  id      email   password
  1       demo@markmedown.io      $2a$10$4vSPadihI24GsPCZ9JVgT.zngpoZs7pg7CF9XJuNrT67EVXKiMVoO
  2       alice@test.com  $2a$10$nigG/GAcLugFuS7iRTkUROE7GqBt0st7MH0N5MaqL48jmZIQq3n0e
  3       bob@test.com    $2a$10$wMl4oZObC5plMLZQWkWogehEhHpGYVtH0b2VEMJpeDk7iIVs3uZ9C
  4       notes@demo.com  $2a$10$cQFTy7vFm7lz/PAyMOWqQewHMOTWd5cRP7iD4JkwSliUxKTxgKzgK
  ```

* Endpoint Notes harus menggunakan JWT Middleware
    ```text
    $response = Invoke-RestMethod -Uri "http://localhost:18086/api/v1/notes" `
  >>                                -Method Get `
  >>                                -ContentType "application/json" `
  >>                                -SkipHttpErrorCheck
  >> $response | ConvertTo-Json -Depth 2
  {
    "message": "missing token",
    "success": false
  ```
### Database
Menyediakan file schema .sql berisikan CREATE TABLE untuk tabel yang dibuat

## 2. Nilai Tambah
### Arsitektur
* Layered Architecture / Clean Architecture
  ```text
  >> Get-ChildItem -Path backend -Directory | Where-Object {
  >>     $_.Name -in @('handlers','services','repositories','models','middleware','routes','config','database')
  >> } | Select-Object Name, FullName | Format-Table -AutoSize

  Name         FullName
  ----         --------
  config       E:\Project\ebyb_Notes\backend\config
  database     E:\Project\ebyb_Notes\backend\database
  handlers     E:\Project\ebyb_Notes\backend\handlers
  middleware   E:\Project\ebyb_Notes\backend\middleware
  models       E:\Project\ebyb_Notes\backend\models
  repositories E:\Project\ebyb_Notes\backend\repositories
  routes       E:\Project\ebyb_Notes\backend\routes
  services     E:\Project\ebyb_Notes\backend\services
  ```

* Repository Pattern
  ```text
  
  >> # Service imports repository layer only (not database directly)
  >> Select-String -Path backend\services\note_service.go -Pattern '"markmedown/repositories"' | ForEach-Object { $_.Line }
          
  "markmedown/repositories"
  ```
* Service Layer
```text
# Handler imports service layer only (not repositories)
  >> Select-String -Path backend\handlers\note_handler.go -Pattern '"markmedown/services"' | ForEach-Object { $_.Line }
"markmedown/services"
```
### Dokumentasi
* README.md : ./README.md
* Swagger/OpenAPI
```text
$swagger = Invoke-RestMethod -Uri "http://localhost:18086/swagger-spec.json"
>> # Show the info block
>> Write-Host "API Title: $($swagger.info.title) v$($swagger.info.version)"
>> Write-Host "Base Path: $($swagger.basePath)"
>> Write-Host "Schemes: $($swagger.schemes -join ', ')"
>> Write-Host "Host: $($swagger.host)"
API Title: MarkMeDown API v1.0
Base Path: /api/v1
Schemes: http
Host: localhost:8080
$swagger.paths | Get-Member -MemberType NoteProperty | Select-Object -ExpandProperty Name
/auth/login
/auth/register
```


* Postman Collection
  ```text
  >> Test-Path "postman/MarkMeDown.postman_collection.json"
  >> # Show the first 20 lines
  >> Get-Content "postman/MarkMeDown.postman_collection.json" -Head 20
  True
  {
    "info": {
      "name": "MarkMeDown",
      "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
    },
    "item": [
      {
        "name": "Auth",
        "item": [
          {
            "name": "Register",
            "request": {
              "method": "POST",
              "header": [{"key":"Content-Type","value":"application/json"}],
              "body": {"mode":"raw","raw":"{\"email\":\"test@test.com\",\"password\":\"secret123\"}"},
              "url": {"raw":"{{base_url}}/api/v1/auth/register","host":["{{base_url}}"],"path":["api","v1","auth","register"]}
            }
          },
          {
            "name": "Login",

         $collection = Get-Content "postman/MarkMeDown.postman_collection.json" -Raw | ConvertFrom-Json
        >> Write-Host "Collection Name: $($collection.info.name)"
        >> Write-Host "Number of request groups: $($collection.item.Count)"
        >> $collection.item | ForEach-Object { Write-Host " - $($_.name)" }
        Collection Name: MarkMeDown
        Number of request groups: 2
        - Auth
        - Notes
  ```
### Testing
* Create Note
* Read Note 
* Update Note
* Delete Note

```text
cd backend
>> gotestsum --format testdox ./... 2>&1 | Select-String -Pattern "NoteRepo|NoteService"

 ✓ NoteRepo CRUD (0.02s)
 ✓ NoteRepo find all pagination (0.01s)
 ✓ NoteService create note (0.00s)
 ✓ NoteService soft delete (0.00s)
 ✓ NoteService toggle favorite (0.00s)
```

### Deployment
Aplikasi di-deploy dan dapat diakses secara publik.
Contoh:
* Railway
* Render
* VPS: md.yoyalabs.com
* Docker Container

### DevOps
* Dockerfile
* docker-compose

### Extra Feature
1. Soft Delete Notes ✓
2. Note Categories ✓
3. Note Tags ✓
4. Favorite Notes ✓
5. Activity Log ✓