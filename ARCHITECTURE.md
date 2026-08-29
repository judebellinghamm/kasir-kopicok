# ARCHITECTURE.md

## 1. System High-Level Architecture

Aplikasi KopiCok dibangun dengan arsitektur decoupled (Client-Server):

- **Client (Frontend):** Nuxt.js (Vue 3) + TypeScript + Tailwind CSS + shadcn-vue. Berjalan sebagai SPA/SSR yang dioptimalkan untuk Tablet (Kasir) dan Desktop/Mobile (Owner).
- **Server (Backend):** Golang RESTful API dengan PostgreSQL sebagai database relasional utama.
- **Authentication:** JWT (JSON Web Token) / Bearer Token based auth dengan pengecekan role Admin dan Kasir pada setiap endpoint yang dilindungi. Role `owner` tetap diterima sebagai alias privileged legacy sesuai istilah PRD.

```text
[ Frontend: Nuxt 3 (Tablet/Desktop) ]
              │ (HTTP/JSON + JWT)
              ▼
[ Backend: Golang REST API ]
              │ (SQL / Transactions)
              ▼
[ Database: PostgreSQL ]
```

---

## 2. Directory Structure

```text
kopicok-pos/
├── AGENTS.md
├── PRD.md
├── PLANS.md
├── ARCHITECTURE.md
│
├── backend/                  # Golang API Service
│   ├── cmd/
│   │   └── api/
│   │       └── main.go       # Entry point server
│   ├── internal/
│   │   ├── config/           # Database & Env config
│   │   ├── handlers/         # HTTP Controller / Handlers
│   │   ├── middleware/       # Auth & Role validation middleware
│   │   ├── models/           # Struct domain database & DTO
│   │   ├── repository/       # Database query operations (GORM/SQL)
│   │   └── services/         # Business logic layer
│   ├── go.mod
│   └── go.sum
│
└── frontend/                 # Nuxt 3 Client
    ├── assets/               # CSS & static global files
    ├── components/
    │   ├── ui/               # shadcn-vue components (Button, Dialog, Table, dll)
    │   ├── pos/              # Komponen POS (Cart, ProductCard, SmartCash)
    │   └── dashboard/        # Komponen Owner (KPI Card, Charts, Table)
    ├── layouts/
    │   ├── default.vue       # Base Layout
    │   ├── pos.vue           # Tablet-first Layout (Tanpa sidebar berat)
    │   └── admin.vue         # Desktop Layout (Sidebar + Header)
    ├── middleware/
    │   └── auth.ts           # Route guard (Kasir vs Owner redirect)
    ├── pages/
    │   ├── index.vue         # Redirect ke /login
    │   ├── login.vue         # Halaman Login
    │   ├── pos/
    │   │   └── index.vue     # Main POS view
    │   └── dashboard/
    │       ├── index.vue     # Sales summary / KPI
    │       ├── menu.vue      # Menu & Category management
    │       ├── users/        # Cashier user management
    │       │   └── index.vue
    │       └── transactions/
    │           ├── index.vue # Transaction history with date filter
    │           └── [id].vue  # Detail single transaction
    ├── stores/
    │   ├── auth.ts           # Pinia: Auth & Session state
    │   └── cart.ts           # Pinia: POS Cart management
    ├── nuxt.config.ts
    ├── package.json
    └── tailwind.config.js
```

---

## 3. Database Schema (PostgreSQL)

> **CRITICAL FINANSIAL:** Seluruh kolom uang (`price`, `total`, `cash_received`, `change_amount`, `subtotal`, `unit_price`) menggunakan tipe `BIGINT` (Rupiah murni tanpa desimal).

### 3.1 Table: `users`

Menyimpan kredensial login Admin dan Kasir. Kolom `login_identifier` adalah penyimpanan username; nama kolom dipertahankan untuk kompatibilitas skema awal.

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    login_identifier VARCHAR(50) UNIQUE NOT NULL, -- username atau email
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'owner', 'cashier')),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### 3.2 Table: `categories`

Kategori menu produk (Coffee, Non-Coffee, Food, dll).

```sql
CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### 3.3 Table: `products`

Master data produk.

```sql
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    category_id INT NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    name VARCHAR(100) NOT NULL,
    price BIGINT NOT NULL, -- Satuan rupiah (e.g. 20000)
    stock INT NOT NULL DEFAULT 0 CHECK (stock >= 0), -- Stok produk sederhana, tanpa inventory bahan baku
    image_url VARCHAR(255), -- Path publik gambar lokal, contoh /uploads/<random>.webp
    availability_status VARCHAR(20) NOT NULL DEFAULT 'available' CHECK (availability_status IN ('available', 'sold_out')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### 3.4 Table: `transactions`

Header riwayat transaksi penjualan.

```sql
CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    idempotency_key VARCHAR(100) UNIQUE NOT NULL,
    transaction_number VARCHAR(50) UNIQUE NOT NULL, -- e.g. TRX-20260825-001
    cashier_id INT REFERENCES users(id) ON DELETE SET NULL,
    cashier_name_snapshot VARCHAR(100) NOT NULL, -- Snapshot nama kasir saat transaksi
    customer_name VARCHAR(100) NOT NULL,
    order_type VARCHAR(20) NOT NULL CHECK (order_type IN ('dine_in', 'takeaway')),
    payment_method VARCHAR(20) NOT NULL CHECK (payment_method IN ('cash', 'qris', 'transfer')),
    payment_status VARCHAR(20) NOT NULL DEFAULT 'paid'
        CHECK (payment_status IN ('pending', 'paid', 'failed', 'expired', 'cancelled', 'refunded')),
    midtrans_order_id VARCHAR(50) UNIQUE,
    snap_token_url TEXT, -- Snap redirect_url; NULL untuk cash
    total BIGINT NOT NULL,
    cash_received BIGINT DEFAULT 0, -- Khusus cash
    change_amount BIGINT DEFAULT 0, -- Khusus cash
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### 3.5 Table: `transaction_items`

Detail produk yang dibeli per transaksi.

```sql
CREATE TABLE transaction_items (
    id SERIAL PRIMARY KEY,
    transaction_id INT NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    product_id INT REFERENCES products(id) ON DELETE SET NULL,
    product_name_snapshot VARCHAR(100) NOT NULL, -- Snapshot nama produk
    variant VARCHAR(16) NOT NULL CHECK (variant IN ('ice', 'hot', 'unspecified')), -- unspecified hanya untuk histori sebelum migrasi 000007
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price BIGINT NOT NULL,                  -- Snapshot harga per item saat transaksi
    subtotal BIGINT NOT NULL                     -- quantity * unit_price
);
```

---

## 4. API Endpoints Specification

### 4.1 Authentication

- `POST /api/v1/auth/login` - Login akun.
  - _Payload utama:_ `{ username, password }`. Field `{ login_identifier, password }` tetap diterima sementara untuk kompatibilitas frontend lama.
  - _Response:_ `{ token, token_type, expires_at, user: { id, name, username, login_identifier, role, status } }`
- `GET /api/v1/auth/me` - Ambil data profil Admin/Kasir yang sedang aktif.

Endpoint berprefix `/api/v1/admin/*` serta operasi tulis pada resource Produk menerima role `admin`; role `owner` lama tetap memiliki permission yang sama selama masa migrasi. Role `cashier` akan menerima HTTP `403 Forbidden` pada endpoint tersebut.

### 4.2 Products & Categories

- `GET /api/v1/categories` _(Admin/Owner/Cashier)_ - Ambil semua kategori.
- `GET /api/v1/categories/:id` _(Admin/Owner/Cashier)_ - Ambil satu kategori.
- `POST /api/v1/admin/categories` _(Admin/Owner)_ - Buat kategori.
- `PUT /api/v1/admin/categories/:id` _(Admin/Owner)_ - Ubah kategori.
- `DELETE /api/v1/admin/categories/:id` _(Admin/Owner)_ - Hapus kategori jika tidak sedang digunakan produk.
- `GET /api/v1/products` _(Admin/Owner/Cashier)_ - Ambil semua produk untuk katalog POS, termasuk status `available` atau `sold_out`.
- `GET /api/v1/products/:id` _(Admin/Owner/Cashier)_ - Ambil satu produk untuk katalog POS.
- `GET /api/v1/admin/products` _(Admin/Owner)_ - Ambil semua produk untuk halaman manajemen.
- `GET /api/v1/admin/products/:id` _(Admin/Owner)_ - Ambil satu produk untuk halaman manajemen.
- `POST /api/v1/admin/products` _(Admin/Owner)_ - Buat produk baru.
  - _Payload utama:_ `multipart/form-data` dengan field `category_id`, `name`, `price`, `stock`, `availability_status`, dan file opsional `image`.
  - JPEG, PNG, dan WebP diterima hingga 5 MB. Backend menentukan ekstensi dari isi file, membuat nama acak, menyimpan file di `public/uploads`, dan mengembalikan `image_url` berbentuk `/uploads/<nama-file>`.
  - `application/json` tanpa gambar tetap diterima untuk kompatibilitas klien lama.
- `PUT /api/v1/admin/products/:id` _(Admin/Owner)_ - Update kategori, nama, harga, stok, status, dan opsional gambar produk. Jika file baru tidak dikirim, gambar lama dipertahankan; jika dikirim, file lama dibersihkan setelah update database berhasil.
- `DELETE /api/v1/admin/products/:id` _(Admin/Owner)_ - Hapus produk tanpa menghapus snapshot transaksi historis.
- `PATCH /api/v1/admin/products/:id/status` _(Admin/Owner, legacy)_ - Ubah status Sold Out / Available.

Route tulis lama `POST /api/v1/products`, `PUT /api/v1/products/:id`, dan `DELETE /api/v1/products/:id` tetap tersedia untuk kompatibilitas. Frontend back-office memakai route kanonis `/api/v1/admin/products`, sedangkan katalog POS membaca `/api/v1/products`.

File gambar dilayani publik melalui `GET /uploads/{filename}`. Directory listing dinonaktifkan, nama file tidak berasal dari input pengguna, dan upload divalidasi ulang berdasarkan signature konten. Lokasi penyimpanan dapat diatur dengan `UPLOAD_DIR` (default `public/uploads` saat backend dijalankan dari folder `backend`).

Kolom `stock` pada Fase 1 hanya mencatat jumlah produk sederhana. Sesuai perubahan eksplisit, checkout menguranginya secara atomik dan mengubah status ke `sold_out` saat stok nol. Bahan baku, resep/BOM, supplier, dan fitur inventory lanjutan tetap di luar scope.

### 4.3 Transactions & POS

- `POST /api/v1/pos/checkout` _(Kasir/Owner)_ - Submit order & proses pembayaran.
  - _Header wajib:_ `Idempotency-Key: <nilai unik 8-100 karakter>`
  - _Payload:_ `{ customer_name, order_type, payment_method, cash_received, items: [{ product_id, variant, quantity }] }`, dengan `variant` wajib bernilai `ice` atau `hot`.
  - _Response:_ transaksi dengan `total_amount`, `change_amount`, `payment_status`, `snap_token_url`, dan item snapshot. Retry identik mengembalikan transaksi yang sama dengan header `Idempotent-Replayed: true`.
  - _Mekanisme:_ Harga dan subtotal hanya dihitung server dari produk yang dikunci (`FOR UPDATE`). Satu DB Transaction atomik melakukan insert `transactions`, insert `transaction_items` dengan snapshot nama/harga/varian, dan pengurangan stok; setiap kegagalan memicu rollback. Produk yang sama dapat muncul sebagai dua baris jika variannya berbeda, sedangkan validasi stok tetap menjumlahkan kuantitas seluruh varian produk tersebut.
  - Klien dilarang mengirim harga, subtotal, total, atau identitas kasir. Identitas kasir berasal dari JWT yang diverifikasi ke database.
  - Cash langsung berstatus `paid` tanpa Midtrans. QRIS/transfer berstatus `pending`, menggunakan `transaction_number` sebagai `midtrans_order_id`, lalu menghasilkan Snap redirect URL. Jika Midtrans gagal sementara, retry memakai `Idempotency-Key` yang sama agar stok/transaksi tidak terduplikasi.

- `POST /api/v1/payments/midtrans/webhook` _(Public Provider Callback)_ - Menerima notifikasi Midtrans.
  - Payload callback hanya digunakan untuk membaca `order_id`; nilai status dari payload tidak dipercaya.
  - Backend memanggil API Get Status Midtrans memakai Server Key, lalu memverifikasi `order_id` dan `gross_amount` terhadap transaksi lokal.
  - `capture` yang diterima atau `settlement` menjadi `paid`; `pending` tetap menunggu; `cancel`, `expire`, `failure`, dan refund dipetakan ke status lokal yang sesuai. Notifikasi `deny` tidak menutup transaksi karena Snap dapat mengirim beberapa percobaan gagal sebelum pembayaran berhasil.

- `GET /api/v1/ws/payments/{order_id}` _(Kasir pemilik transaksi/Owner, WebSocket Upgrade)_ - Memantau status pembayaran secara real-time.
  - Browser mengirim JWT melalui subprotocol `kopicok-auth, <JWT>` agar credential tidak diletakkan pada query string.
  - Server mengirim snapshot awal, lalu event `{ type, order_id, transaction_status, payment_status }` setiap webhook terverifikasi memperbarui transaksi.
  - Koneksi memakai heartbeat, reconnect di sisi klien, dan ditutup setelah status terminal (`paid`, `failed`, `expired`, `cancelled`, atau `refunded`).

Konfigurasi backend: `MIDTRANS_SERVER_KEY` wajib diisi dan `MIDTRANS_ENVIRONMENT` dapat bernilai `sandbox` atau `production`. Transaksi Snap saat ini mengirim `X-Override-Notification` ke endpoint ngrok sehingga URL dashboard diabaikan untuk transaksi baru. Frontend menggunakan `NUXT_PUBLIC_WEBSOCKET_BASE_URL` sebagai origin koneksi WebSocket.

### 4.4 Admin/Owner Analytics & Management

- `GET /api/v1/admin/analytics` - Mengembalikan omzet dan jumlah transaksi lunas secara keseluruhan, ringkasan Hari ini/Minggu ini/Bulan ini, `revenue_last_7_days` untuk enam hari sebelumnya sampai hari ini, serta maksimal 5 menu terlaris berdasarkan `SUM(transaction_items.quantity)`. Tren harian selalu berisi tepat tujuh elemen berurutan dengan format tanggal `YYYY-MM-DD`; hari tanpa penjualan tetap dikirim dengan revenue `0`. Semua agregasi hanya memakai `transactions.payment_status = 'paid'`; batas periode dihitung dalam zona waktu `Asia/Jakarta`. Endpoint memerlukan JWT role `admin` atau `owner`.
- `GET /api/v1/admin/transactions` - List seluruh transaksi terbaru dengan pagination `?limit=20&offset=0` (limit maksimum 100). Filter tanggal opsional menggunakan `start_date=YYYY-MM-DD` dan `end_date=YYYY-MM-DD`; batas bersifat inklusif berdasarkan zona waktu `Asia/Jakarta`, dan salah satu batas dapat digunakan sendiri. Response memuat `order_id`, waktu, pelanggan, `order_type`, `payment_method`, total Rupiah, status pembayaran, snapshot nama kasir, serta metadata `total`/`has_more`. Endpoint memerlukan JWT role `admin` atau `owner`.
- `GET /api/v1/admin/transactions/:id` - Detail transaksi beserta snapshot item, pembayaran, pelanggan, tipe pesanan, dan kasir; hanya untuk JWT role `admin` atau `owner`.
- `GET /api/v1/admin/users` - List akun kasir, termasuk akun nonaktif untuk kebutuhan audit.
- `GET /api/v1/admin/users/:id` - Detail akun kasir.
- `POST /api/v1/admin/users` - Tambah akun kasir baru; role selalu dipaksa `cashier` dan password disimpan sebagai hash bcrypt.
- `PUT /api/v1/admin/users/:id` - Ubah profil/status serta opsional password akun kasir; password nonkosong selalu di-hash ulang dengan bcrypt.
- `DELETE /api/v1/admin/users/:id` - Nonaktifkan kasir melalui soft-delete menjadi `inactive`; baris user dan snapshot transaksi tetap dipertahankan.

Seluruh endpoint manajemen user memerlukan JWT role `admin` atau `owner` dan repository hanya memilih row `role = 'cashier'`, sehingga endpoint ini tidak dapat mengubah Admin/Owner. Route lama `/api/v1/admin/cashiers` dan `/:id` tetap tersedia sebagai alias kompatibilitas dengan perilaku identik.

---

## 5. Frontend State & Data Flow (Pinia)

### Cart Store (`stores/cart.ts`)

- **State:**
  - `customerName`: string
  - `orderType`: `'dine_in' | 'takeaway'`
  - `items`: Array of `{ productId, name, variant: 'ice' | 'hot', unitPrice, stock, quantity }`
- **Getters:**
  - `totalItems`: Total kuantitas barang dalam keranjang.
  - `totalAmount`: `Σ (item.product.price * item.quantity)`
- **Actions:**
  - `add(product, variant)`: Menambah kuantitas kombinasi produk+varian jika sudah ada, atau push item baru.
  - `setQuantity(productId, variant, qty)`: Memperbarui kuantitas kombinasi produk+varian (jika 0 -> hapus) tanpa melampaui stok gabungan produk.
  - `remove(productId, variant)`: Menghapus satu kombinasi produk+varian dari keranjang.
  - `clearCart()`: Reset keranjang kembali kosong.
