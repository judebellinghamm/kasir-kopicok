# PLANS.md (Execution Tasks)

## Phase 1: Setup & Inisialisasi

- [x] Backend: Inisialisasi project Golang (`go mod init`) dan struktur folder.
- [x] Backend: Konfigurasi koneksi PostgreSQL.
- [x] Frontend: Inisialisasi project Nuxt 3 (Vue) + TypeScript.
- [x] Frontend: Install Tailwind CSS dan inisialisasi `shadcn-vue`.
- [x] Frontend: Install Pinia untuk _state management_.

## Phase 2: Database & Authentication

- [x] Backend: Buat skema DB untuk tabel `users` (Owner & Kasir)[cite: 2].
- [x] Backend: Buat struct model untuk `users`, `categories`, `products`, `transactions`, dan `transaction_items`.
- [x] Backend: Scaffold router dasar untuk seluruh endpoint API di `ARCHITECTURE.md` dengan respons error JSON terstruktur.
- [x] Backend: Buat API Endpoint Login & otentikasi (JWT/Session).
- [x] Backend: Buat middleware JWT untuk autentikasi dan pembatasan role Owner/Cashier.
- [x] Frontend: Buat halaman `/login`[cite: 2].
- [x] Frontend: Integrasi API Login dan proteksi rute (Owner diarahkan ke `/dashboard`, Kasir ke `/pos`)[cite: 2].
- [x] Frontend: Buat _guard_ agar Kasir sama sekali tidak bisa mengakses URL `/dashboard`[cite: 2].

## Phase 3: Manajemen Menu & Kasir (Back-Office)

- [x] Backend: Buat skema DB tabel `categories` dan `products`[cite: 2].
- [x] Backend: Buat API CRUD untuk Menu dan Kategori dengan proteksi role Owner/Cashier[cite: 2].
- [x] Backend: Buat API CRUD untuk Akun Kasir[cite: 2].
- [x] Frontend: Buat Layout Dashboard (Desktop-first)[cite: 2].
- [x] Frontend: Buat halaman Manajemen Menu (tabel/list responsif, tambah/edit/hapus, gambar produk, kategori inline, harga/stok, dan status Sold Out)[cite: 2].
- [x] Frontend: Buat halaman Manajemen Kasir (tabel responsif, pencarian, tambah/edit, dan soft-delete akses kasir)[cite: 2].

## Phase 4: Core POS & Keranjang (Front-Office)

- [x] Frontend: Buat Layout `/pos` (Tablet-first/Landscape, area menu di kiri, area cart di kanan)[cite: 2].
- [x] Frontend: Fetch data menu aktif dari API dan tampilkan berdasarkan kategori[cite: 2].
- [x] Frontend: Setup Pinia Store untuk `Cart` (tambah item, ubah qty, hapus item)[cite: 2].
- [x] Frontend: Tambahkan input untuk "Nama Pelanggan" dan "Tipe Pesanan" (Dine-in/Takeaway) di keranjang[cite: 2].
- [x] Frontend: Buat fungsi kalkulasi otomatis Subtotal item dan Total Order di state keranjang[cite: 2].
- [x] Backend/Frontend Change Request: Tambahkan varian Ice/Hot pada item transaksi, modal pemilihan varian, dan baris cart terpisah per varian.

## Phase 5: Checkout & Pembayaran

- [x] Backend: Buat skema DB tabel `transactions` dan `transaction_items` dengan kolom WAJIB `product_name_snapshot` dan `unit_price`[cite: 2].
- [x] Backend: Buat API Checkout. (WAJIB gunakan DB Transaction (Commit/Rollback) saat menyimpan data transaksi).
- [x] Backend Change Request: Integrasi Midtrans Snap, status pembayaran, dan webhook tervalidasi.
- [x] Backend/Frontend Change Request: WebSocket status pembayaran real-time per `order_id` dengan UI POS tanpa refresh.
- [x] Frontend: Buat Modal Checkout dengan pilihan Cash, QRIS, dan Transfer[cite: 2].
- [x] Frontend: Implementasi _Smart Cash_ (blokir penyelesaian bayar jika nominal uang kurang) dan hitung otomatis kembalian[cite: 2].
- [x] Frontend: Sediakan tombol _Quick Cash_ (misal: Uang Pas, Rp50.000, Rp100.000)[cite: 2].
- [x] Frontend: Integrasi tombol Bayar dengan API Checkout.

## Phase 6: Pasca-Transaksi & Cetak Struk

- [x] Frontend: Kosongkan keranjang (Pinia state) setiap kali transaksi sukses[cite: 2].
- [x] Frontend: Buat komponen UI Struk (Thermal Print format) yang berisi detail order dan nama kasir[cite: 2].
- [x] Frontend: Implementasi fitur cetak menggunakan metode web/browser standar (`window.print()`).

## Phase 7: Dashboard Laporan Penjualan

- [x] Backend: Buat API agregasi untuk Total Omzet (Hari/Minggu/Bulan) dan Jumlah Transaksi[cite: 2].
- [x] Backend: Buat API _Best Seller_ yang diurutkan berdasarkan kuantitas terjual terbanyak[cite: 2].
- [x] Backend: Buat API Riwayat Transaksi lengkap dengan detail item dan nama kasir[cite: 2].
- [x] Frontend: Buat Halaman Ringkasan Penjualan (_Card_ Omzet & Tabel Menu Terlaris)[cite: 2].
- [ ] Frontend: Buat Halaman Riwayat Transaksi dengan fitur filter tanggal[cite: 2].
