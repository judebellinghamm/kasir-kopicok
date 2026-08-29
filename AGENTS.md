# AGENTS.md (Coding Guidelines & System Prompt)

## 1. Project Context

Ini adalah project pengembangan aplikasi kasir (POS) & Dashboard KopiCok Fase 1.
Seluruh fitur yang akan dibangun HARUS merujuk pada `PRD.md`. Jangan membuat fitur yang ada di bagian "Out of Scope - Fase 1" (seperti inventory bahan baku) kecuali diminta secara eksplisit.

## 2. Tech Stack & Architecture

Proyek ini memisahkan Frontend dan Backend.

### Frontend (Tablet-First untuk POS, Desktop-First untuk Dashboard)

- **Framework:** Nuxt.js (Vue 3)
- **Language:** TypeScript
- **Styling:** Tailwind CSS + shadcn-vue
- **State Management:** Pinia
- **Communication:** Fetch API / Axios untuk memanggil backend

### Backend (REST API)

- **Language:** Golang (Go 1.20+)
- **Database:** PostgreSQL (gunakan `database/sql` atau GORM)

## 3. General Rules (WAJIB DIPATUHI)

Sebagai AI Coding Agent, patuhi aturan berikut:

1.  **Baca `PRD.md` Dulu:** Sebelum memulai _task_ apa pun, baca `PRD.md` untuk memahami konteks fitur.
2.  **No Hallucinations:** Jangan mengarang URL API, nama variabel, atau struktur tabel. Rujuk selalu pada spesifikasi yang sudah ada atau tanyakan jika tidak jelas.
3.  **Fokus pada Fase 1:** Jika ada permintaan _task_ yang mengarah ke manajemen inventori detail (Fase 2), ingatkan user bahwa itu di luar _scope_.
4.  **Error Handling:** Semua _endpoint_ backend harus mengembalikan JSON terstruktur saat _error_ (contoh: `{"error": true, "message": "Stok habis"}`). Di frontend, tampilkan _toast/alert_ yang ramah pengguna.
5.  **Logging:** Jangan biarkan `console.log` sisa bertebaran di _production code_.

## 4. Frontend Guidelines (Vue/Nuxt)

1.  **Composition API:** SELALU gunakan `<script setup lang="ts">`. Dilarang menggunakan Options API.
2.  **UI Components:** Prioritaskan menggunakan komponen dari `shadcn-vue`. Jangan membuat UI dari awal jika komponennya sudah ada (seperti _Button, Input, Table, Dialog_).
3.  **Responsiveness:**
    - Halaman POS (`/pos`) HARUS dirancang _tablet-first_ (landscape). Tombol harus besar.
    - Halaman Owner (`/dashboard`) dirancang _desktop-first_.
4.  **State Management:** Gunakan Pinia murni untuk menyimpan status keranjang kasir (_cart_) sebelum di-_checkout_.
5.  **Type Safety:** Buat TypeScript `interface` atau `type` untuk semua respons dari API backend.

## 5. Backend Guidelines (Golang)

1.  **Struktur:** Gunakan arsitektur standar (contoh: `cmd/`, `internal/handlers`, `internal/models`, `internal/repository`).
2.  **Tipe Data Uang (CRITICAL):**
    - **HARAM** menggunakan `float64` atau `float32` untuk nilai uang (harga, subtotal, total).
    - **WAJIB** menggunakan `int64`. Simpan dalam satuan Rupiah penuh tanpa desimal (misal: Rp 15.000 disimpan sebagai `15000`).
3.  **Transaction Snapshot (CRITICAL):**
    - Sesuai `PRD.md`, tabel `transaction_items` HARUS menyimpan _snapshot_ nama dan harga (contoh kolom: `product_name_snapshot`, `unit_price`).
    - Tabel `transactions` HARUS menyimpan nama kasir (contoh: `cashier_name_snapshot`).
4.  **Database Transaction:** Proses _checkout_ (menyimpan ke tabel `transactions` dan `transaction_items`) WAJIB dibungkus dalam transaksi database (Commit/Rollback) untuk mencegah anomali data.

## 6. Workflow & Commands

- **Tambah Komponen UI:** Gunakan `npx shadcn-vue@latest add [nama-komponen]`
- **Run Frontend (Dev):** `npm run dev` (di folder frontend)
- **Run Backend (Dev):** `go run main.go` (di folder backend)
