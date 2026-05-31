# Frontend Integration Guide (RBAC API)

Dokumen ini jadi panduan implementasi frontend (FE) agar terhubung ke backend `go-rbac-api` dengan pola autentikasi JWT, data master RBAC, dan menu yang bersifat dinamis.

## 1. Base Info

- Base URL default: `http://localhost:8081`
- Prefix API: `/api/v1`
- Format response standar:

```json
{
  "success": true,
  "message": "...",
  "data": {}
}
```

- Jika gagal validasi/akses, backend mengembalikan:

```json
{
  "success": false,
  "message": "...",
  "data": null
}
```

## 2. Authentication Contract

### 2.1 Login

- Method: `POST /api/v1/auth/login`
- Body:

```json
{
  "email": "admin@example.com",
  "password": "admin123"
}
```

- Response `200`:

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "<JWT>",
    "user": {
      "id": "uuid",
      "name": "Super Admin",
      "email": "admin@example.com",
      "is_active": true,
      "role": {
        "id": "uuid",
        "name": "admin",
        "description": "Full system access"
      }
    }
  }
}
```

### 2.2 Get Profile (validate session)

- Method: `GET /api/v1/auth/me`
- Header wajib:

```http
Authorization: Bearer <JWT>
```

Pakai endpoint ini saat app start untuk restore session dari token yang tersimpan.

## 3. Endpoint Matrix untuk FE

Semua endpoint di bawah butuh header `Authorization: Bearer <JWT>`.

### 3.1 Users

- `GET /api/v1/users`
- `POST /api/v1/users`
- `GET /api/v1/users/:id`
- `PUT /api/v1/users/:id`
- `PATCH /api/v1/users/:id`
- `DELETE /api/v1/users/:id`

Body create user:

```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "secret123",
  "role_id": "<role_uuid>"
}
```

Body update user:

```json
{
  "name": "John Updated",
  "is_active": true
}
```

### 3.2 Roles

- `GET /api/v1/roles`
- `POST /api/v1/roles`
- `GET /api/v1/roles/:id`
- `PUT /api/v1/roles/:id`
- `PATCH /api/v1/roles/:id`
- `DELETE /api/v1/roles/:id`
- `POST /api/v1/roles/:id/permissions`
- `POST /api/v1/roles/:id/menus`

Body create/update role:

```json
{
  "name": "manager",
  "description": "Manager role",
  "permission_ids": ["<permission_uuid>"],
  "menu_ids": ["<menu_uuid>"]
}
```

Body assign permission ke role:

```json
{
  "permission_ids": ["<permission_uuid>", "<permission_uuid>"]
}
```

Body assign menu ke role:

```json
{
  "menu_ids": ["<menu_uuid>", "<menu_uuid>"]
}
```

### 3.3 Menus

- `GET /api/v1/menus`
- `POST /api/v1/menus`
- `GET /api/v1/menus/:id`
- `PUT /api/v1/menus/:id`
- `PATCH /api/v1/menus/:id`
- `DELETE /api/v1/menus/:id`

Body create/update menu:

```json
{
  "name": "Role Management",
  "path": "/roles",
  "icon": "shield",
  "order": 3,
  "parent_id": null
}
```

### 3.4 Permissions

- `GET /api/v1/permissions`
- `POST /api/v1/permissions`
- `GET /api/v1/permissions/:id`
- `PUT /api/v1/permissions/:id`
- `PATCH /api/v1/permissions/:id`
- `DELETE /api/v1/permissions/:id`

Body create/update permission:

```json
{
  "name": "user:create",
  "description": "Create new users"
}
```

## 4. Arsitektur FE yang Disarankan

### 4.1 Layer

- `apiClient`: wrapper HTTP (Axios/fetch), auto inject token.
- `authStore`: simpan token + profile user.
- `masterDataStore`: users, roles, permissions, menus.
- `accessControl`: helper untuk cek role/permission.
- `navigationBuilder`: bentuk menu sidebar dari data API.

### 4.2 Contoh apiClient (Axios)

```ts
import axios from "axios";

export const api = axios.create({
  baseURL: "http://localhost:8081/api/v1",
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem("token");
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});
```

### 4.3 Bootstrap app

Urutan saat aplikasi pertama kali load:

1. Ambil token dari storage.
2. Jika token ada, panggil `GET /auth/me`.
3. Jika valid, simpan `user` ke state.
4. Panggil data awal untuk dashboard (misal `GET /menus`, `GET /roles` bila perlu).
5. Jika token invalid (`401`), hapus token dan redirect ke login.

## 5. Dynamic Menu di Frontend

### 5.1 Kondisi API saat ini

`GET /api/v1/menus` mengembalikan semua menu aktif (`is_active = true`) secara global.

Artinya, untuk saat ini FE bisa render menu secara dinamis berdasarkan data backend, tetapi belum otomatis terfilter per role dari endpoint khusus user.

### 5.2 Pola render menu dinamis

Contoh data menu:

```json
[
  { "id": "...", "name": "Dashboard", "path": "/dashboard", "icon": "home", "order": 1 },
  { "id": "...", "name": "User Management", "path": "/users", "icon": "users", "order": 2 }
]
```

Contoh mapping ke sidebar:

```ts
type Menu = {
  id: string;
  name: string;
  path: string;
  icon: string;
  order: number;
  parent_id?: string | null;
};

export function buildSidebarMenus(menus: Menu[]) {
  return [...menus].sort((a, b) => a.order - b.order).map((m) => ({
    key: m.id,
    label: m.name,
    to: m.path,
    icon: m.icon,
  }));
}
```

### 5.3 Rekomendasi agar benar-benar RBAC menu per-user

Agar menu FE betul-betul dinamis per user/role, direkomendasikan backend menambah endpoint khusus, misalnya:

- `GET /api/v1/me/menus` (menu dari role user login)

Dengan endpoint itu, FE cukup render apa yang dikirim backend tanpa hardcode role check di sisi UI.

## 6. Mapping Halaman FE (Saran)

- `/login`: form login.
- `/dashboard`: halaman utama.
- `/users`: list user + create/edit/delete.
- `/roles`: list role + create/edit/delete.
- `/roles/:id/access`: assign permission/menu ke role.
- `/menus`: list menu + create/edit/delete.
- `/permissions`: list permission + create/edit/delete.

## 7. Error Handling FE

Mapping error berdasarkan status:

- `400`: validasi form gagal, tampilkan `message` dari API.
- `401`: token invalid/expired, logout paksa.
- `403`: tampilkan akses ditolak.
- `404`: data tidak ditemukan atau route salah.
- `500`: tampilkan toast "Terjadi kesalahan server".

Contoh helper:

```ts
export function getApiErrorMessage(err: any): string {
  return err?.response?.data?.message || "Unknown error";
}
```

## 8. Checklist Implementasi FE

- Login, simpan JWT, logout.
- Auto restore session via `/auth/me`.
- Global interceptor `Authorization: Bearer <token>`.
- Sidebar menu di-render dari API `GET /menus`.
- Seluruh page CRUD (`users`, `roles`, `menus`, `permissions`) terhubung API.
- Centralized error handling untuk status `400/401/403/404/500`.

## 9. Catatan Penting Integrasi

- Semua endpoint `/api/v1/*` (kecuali `/api/v1/auth/login` dan `/api/v1/auth/register`) wajib token.
- Gunakan UUID valid untuk parameter `:id` dan field `*_id`.
- Untuk testing lokal default, admin seed:
  - Email: `admin@example.com`
  - Password: `admin123`
