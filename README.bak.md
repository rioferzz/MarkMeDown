# Technical Test: Backend Notes Management System
## Tujuan
Membangun aplikasi Notes Management System berbasis REST API yang menerapkan praktik pengembangan backend modern, meliputi authentication, authorization, database design, API architecture, dan deployment.

## Teknologi
### Backend
* Gin **[Nilai Tambah]**, Laravel atau Express
* REST API
* JSON Response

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
* Get Detail Note
* Update Note
* Delete Note

### Note Attributes
Setiap catatan memiliki:
* Title
* Content
* Status
  * Active
  * Archived
* Created At
* Updated At

### Search & Filter
* Search note berdasarkan title
* Filter berdasarkan status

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

### Validation
Minimal validasi:
* Email unik
* Password minimal 8 karakter
* Title wajib diisi
* Content wajib diisi

### Security
* Password wajib di-hash
* Endpoint Notes harus menggunakan JWT Middleware

### Database
Menyediakan file schema .sql berisikan CREATE TABLE untuk tabel yang dibuat

## 2. Nilai Tambah
### Arsitektur
* Layered Architecture / Clean Architecture
* Repository Pattern
* Service Layer

### Dokumentasi
* README.md
* Swagger/OpenAPI
* Postman Collection

### Testing
* Create Note
* Read Note 
* Update Note
* Delete Note

### Deployment
Aplikasi di-deploy dan dapat diakses secara publik.
Contoh:
* Railway
* Render
* VPS
* Docker Container

### DevOps
* Dockerfile
* docker-compose

### Extra Feature
1. Soft Delete Notes
2. Note Categories
3. Note Tags
4. Favorite Notes
5. Activity Log

## 3. Pengumpulan
1. Upload source code ke GitHub (Public).
2. Sertakan README yang berisi:
   * Cara menjalankan aplikasi
   * Struktur project
   * API Documentation
   * URL Deployment
3. Kirim link repository ke [developer@ebyb.com](mailto:developer@ebyb.com) dan WhatsApp HRD

## 4. Deadline
Maksimal 1 Minggu setelah diberikan Test.

## 5. Penilaian
Penilaian akan mempertimbangkan:
* Kecepatan pengerjaan
* Kualitas kode
* Struktur project
* Database design
* API design
* Security
* Dokumentasi
* Deployment
* Commit history
