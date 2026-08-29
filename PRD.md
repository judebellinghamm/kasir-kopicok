# Product Requirements Document (PRD)

## KopiCok — Web POS & Owner Dashboard

**Versi:** 1.0 — Fase 1
**Klien:** Coffee Shop KopiCok
**Produk:** Web-based Point of Sale (POS) + Owner Dashboard
**Target perangkat:** Tablet untuk kasir; HP/Laptop untuk owner
**Nilai proyek:** Rp4.500.000
**Status:** Scope Fase 1

---

## 1. Ringkasan Produk

KopiCok membutuhkan sistem kasir berbasis web yang sederhana, cepat, dan nyaman digunakan melalui tablet, sekaligus dashboard yang memungkinkan owner memonitor aktivitas bisnis tanpa harus berada di lokasi.

Sistem terdiri dari dua area utama:

1. **POS Kasir** — digunakan untuk mencatat pesanan, menerima pembayaran, menghitung kembalian, dan mencetak struk.
2. **Owner Dashboard** — digunakan untuk memonitor penjualan, melihat performa menu, mengelola menu, memeriksa transaksi, dan mengelola akun kasir.

Setiap transaksi harus tercatat bersama akun kasir yang memproses transaksi sehingga owner dapat melakukan pengecekan transaksi dan rekonsiliasi uang kas.

Fase 1 difokuskan pada kebutuhan operasional penjualan. Manajemen stok bahan baku, absensi, serta integrasi platform eksternal tidak termasuk dalam scope.

---

# 2. Tujuan Produk

### Tujuan Utama

Membuat proses transaksi KopiCok menjadi lebih cepat, tercatat, dan mudah dipantau oleh owner.

### Business Goals

Sistem diharapkan dapat:

- mempercepat proses input pesanan;
- mengurangi kesalahan perhitungan pembayaran tunai;
- memberikan catatan transaksi yang terstruktur;
- memberikan transparansi terhadap transaksi masing-masing kasir;
- mempermudah owner mengetahui omzet;
- mengetahui produk/menu terlaris;
- memungkinkan perubahan menu tanpa bantuan developer;
- menyediakan fondasi yang dapat dikembangkan pada Fase 2.

---

# 3. Target Pengguna

## 3.1 Owner

Owner merupakan administrator utama sistem.

Owner membutuhkan kemampuan untuk:

- melihat performa penjualan;
- melihat riwayat transaksi;
- mengetahui kasir yang memproses transaksi;
- mengetahui menu terlaris;
- mengelola menu dan harga;
- mengatur status Sold Out;
- membuat dan menghapus akun kasir.

## 3.2 Kasir

Kasir merupakan pengguna operasional POS.

Kasir membutuhkan sistem yang:

- mudah dipelajari;
- cepat digunakan;
- touch-friendly;
- tidak membutuhkan banyak langkah;
- otomatis menghitung total dan kembalian;
- dapat mencetak struk;
- mencatat transaksi menggunakan identitas kasir masing-masing.

---

# 4. Role & Permission

| Fitur                   | Owner | Kasir |
| ----------------------- | ----- | ----- |
| Login                   | ✓     | ✓     |
| POS / Transaksi         | ✓     | ✓     |
| Dashboard Penjualan     | ✓     | —     |
| Lihat Riwayat Transaksi | ✓     | —     |
| Lihat Best Seller       | ✓     | —     |
| Tambah Menu             | ✓     | —     |
| Edit Menu               | ✓     | —     |
| Edit Harga              | ✓     | —     |
| Set Sold Out            | ✓     | —     |
| Kelola Akun Kasir       | ✓     | —     |
| Hapus Akun Kasir        | ✓     | —     |

Kasir tidak diperbolehkan mengakses URL atau halaman owner secara langsung meskipun mengetahui alamat halaman tersebut. Validasi permission harus dilakukan pada sisi aplikasi/server, bukan hanya menyembunyikan menu pada UI.

---

# 5. User Flow Utama

## 5.1 Login

**Flow:**

`Login → Validasi Akun → Identifikasi Role → Redirect`

Jika akun adalah **Owner**:

`Login → Owner Dashboard`

Jika akun adalah **Kasir**:

`Login → POS`

### Requirement

- Setiap pengguna memiliki akun masing-masing.
- Sistem mengidentifikasi role pengguna setelah login.
- Kasir tidak dapat membuka halaman owner.
- Sistem menyimpan identitas kasir pada setiap transaksi.
- Pengguna dapat logout dari sistem.

---

# 6. Modul POS Kasir

## 6.1 POS Interface

POS dirancang dengan pendekatan **tablet-first**.

Layout utama direkomendasikan menjadi:

**Area kiri/tengah**

- kategori;
- daftar menu;
- tombol/card menu.

**Area kanan**

- keranjang/order;
- nama pelanggan;
- tipe pesanan;
- subtotal;
- total;
- tombol pembayaran.

### UX Requirements

- Tombol memiliki area sentuh yang besar.
- Informasi harga mudah dibaca.
- Menu mudah ditemukan.
- Jumlah tap untuk transaksi dibuat seminimal mungkin.
- Interface tetap usable dalam orientasi tablet landscape.
- Tidak bergantung pada hover interaction.

---

# 7. Kategori Menu

Menu dikelompokkan berdasarkan kategori.

Contoh:

- Coffee
- Non-Coffee
- Food
- Snack

Kategori yang dipilih akan memfilter menu yang ditampilkan.

Setiap card menu minimal menampilkan:

- nama menu;
- harga;
- status availability.

Menu dengan status **Sold Out** tetap dapat ditampilkan tetapi tidak dapat dimasukkan ke pesanan.

---

# 8. Input Pesanan

Kasir dapat menambahkan menu dengan menekan card produk.

Setiap order memiliki:

### Informasi Customer

**Nama pelanggan**

Nama digunakan untuk membantu identifikasi pesanan.

### Order Type

Kasir wajib memilih:

- Dine-in
- Takeaway

### Cart

Cart menampilkan:

- nama menu;
- harga satuan;
- quantity;
- subtotal item;
- tombol tambah quantity;
- tombol kurangi quantity;
- tombol hapus item.

### Kalkulasi

Sistem otomatis menghitung:

`Subtotal Item = Harga × Quantity`

Kemudian:

`Total Order = Σ Subtotal Item`

---

# 9. Checkout & Pembayaran

Kasir menekan tombol **Bayar** setelah pesanan selesai.

Sistem menampilkan pilihan metode pembayaran:

### Cash

Pembayaran menggunakan uang tunai.

### Non-Tunai

Fase 1 mendukung pencatatan pembayaran:

- QRIS
- Transfer

Pada Fase 1, QRIS/Transfer diperlakukan sebagai **metode pencatatan pembayaran**, bukan integrasi otomatis ke payment gateway atau bank.

---

# 10. Smart Cash

Smart Cash bertujuan mempercepat transaksi tunai sekaligus mengurangi kesalahan perhitungan kembalian.

Contoh:

Total:

**Rp37.000**

Kasir memasukkan:

**Rp50.000**

Sistem otomatis menghitung:

`Kembalian = Uang Diterima - Total`

Hasil:

**Rp13.000**

Kasir tidak dapat menyelesaikan pembayaran cash jika uang yang diterima lebih kecil dari total transaksi.

---

# 11. Quick Cash

Sistem menyediakan tombol nominal cepat.

Contoh:

`[Uang Pas] [Rp20.000] [Rp50.000] [Rp100.000]`

Nominal yang ditampilkan dapat disesuaikan dengan total transaksi sehingga opsi yang tidak relevan dapat dihindari.

Contoh:

Total transaksi:

**Rp37.000**

Quick Cash dapat menampilkan:

`[Uang Pas] [Rp40.000] [Rp50.000] [Rp100.000]`

Jika memilih **Uang Pas**, sistem otomatis menetapkan:

`Uang diterima = Total transaksi`

dan:

`Kembalian = Rp0`

Kasir juga tetap dapat memasukkan nominal secara manual.

---

# 12. Penyelesaian Transaksi

Setelah pembayaran berhasil dicatat:

1. Sistem membuat ID transaksi unik.
2. Transaksi disimpan.
3. Nama kasir yang sedang login disimpan.
4. Metode pembayaran disimpan.
5. Sistem menampilkan status transaksi berhasil.
6. Struk dapat dicetak.
7. Cart dikosongkan.
8. POS siap menerima order berikutnya.

---

# 13. Data Transaksi

Minimal setiap transaksi menyimpan:

| Data                 | Requirement |
| -------------------- | ----------- |
| Transaction ID       | Wajib       |
| Tanggal              | Wajib       |
| Jam                  | Wajib       |
| Kasir                | Wajib       |
| Nama pelanggan       | Wajib       |
| Order type           | Wajib       |
| Item                 | Wajib       |
| Quantity             | Wajib       |
| Harga saat transaksi | Wajib       |
| Total                | Wajib       |
| Payment method       | Wajib       |
| Uang diterima        | Untuk Cash  |
| Kembalian            | Untuk Cash  |

Harga menu saat transaksi harus disimpan sebagai **snapshot**.

Artinya, jika owner mengubah harga menu di kemudian hari, transaksi lama tetap menampilkan harga yang berlaku ketika transaksi dilakukan.

---

# 14. Cetak Struk

Setelah transaksi selesai, kasir dapat mencetak struk menggunakan printer thermal yang digunakan KopiCok.

Struk minimal berisi:

**KopiCok**

- Nomor transaksi
- Tanggal & jam
- Nama kasir
- Nama pelanggan
- Dine-in / Takeaway

Kemudian detail:

`Menu × Qty — Subtotal`

Dilanjutkan:

- Total
- Metode pembayaran
- Uang diterima (Cash)
- Kembalian (Cash)

dan footer sederhana, misalnya:

**Terima kasih!**

### Catatan Teknis

Kompatibilitas printer thermal Bluetooth melalui web bergantung pada model printer, browser, OS tablet, serta protokol printer.

Karena itu, **model printer dan tablet harus dikonfirmasi serta diuji sebelum fitur auto-print dinyatakan selesai/accepted**. Bila browser tidak mendukung komunikasi Bluetooth langsung dengan printer yang dipilih, implementasi dapat membutuhkan print bridge/helper application atau metode integrasi lain.

---

# 15. Owner Dashboard

Dashboard merupakan halaman pertama setelah owner login.

Dashboard memberikan gambaran kondisi penjualan KopiCok secara cepat.

---

# 16. Sales Summary

Owner dapat melihat:

### Hari Ini

Total pendapatan dari transaksi hari berjalan.

### Minggu Ini

Total pendapatan dalam periode minggu berjalan.

### Bulan Ini

Total pendapatan dalam bulan berjalan.

Contoh KPI cards:

| KPI                |       Contoh |
| ------------------ | -----------: |
| Penjualan Hari Ini |  Rp1.250.000 |
| Minggu Ini         |  Rp7.850.000 |
| Bulan Ini          | Rp31.400.000 |
| Transaksi Hari Ini |           87 |

Dashboard harus menggunakan data transaksi yang tersimpan pada sistem.

---

# 17. Best Seller

Owner dapat melihat menu dengan penjualan tertinggi.

Data minimal:

| Ranking | Menu       | Qty Terjual |     Revenue |
| ------- | ---------- | ----------: | ----------: |
| 1       | Es KopiCok |         154 | Rp2.310.000 |
| 2       | Cafe Latte |         102 | Rp1.836.000 |
| 3       | Matcha     |          87 | Rp1.566.000 |

Ranking utama ditentukan berdasarkan **jumlah item terjual (quantity)**.

---

# 18. Manajemen Menu

Owner memiliki halaman khusus untuk mengelola menu.

Data menu minimal:

- nama menu;
- kategori;
- harga;
- status availability.

### Create Menu

Owner dapat membuat menu baru.

### Edit Menu

Owner dapat mengubah:

- nama;
- kategori;
- harga.

### Sold Out

Owner dapat mengubah status:

`Available ↔ Sold Out`

Perubahan harus langsung tercermin pada POS setelah data POS diperbarui/reload.

Menu Sold Out:

- tetap dapat terlihat;
- memiliki indikator **Sold Out**;
- tidak dapat dimasukkan ke cart.

---

# 19. Manajemen Kasir

Owner dapat membuat akun kasir.

Data minimal:

- nama;
- username/email sesuai mekanisme login yang dipilih;
- password;
- status akun.

Owner dapat:

- membuat akun;
- melihat daftar kasir;
- menonaktifkan/menghapus akses kasir.

Penghapusan akun kasir **tidak boleh menghapus histori transaksi kasir tersebut**.

Transaksi lama tetap menyimpan identitas kasir untuk keperluan audit.

---

# 20. Riwayat Transaksi

Owner dapat melihat seluruh transaksi.

Tabel minimal menampilkan:

| ID  | Waktu | Customer | Kasir | Type | Payment | Total |
| --- | ----- | -------- | ----- | ---- | ------- | ----: |

Owner dapat melakukan filter berdasarkan:

- tanggal mulai;
- tanggal selesai.

Owner dapat membuka detail transaksi untuk melihat:

- item;
- quantity;
- harga;
- subtotal;
- total;
- metode pembayaran;
- kasir;
- nama pelanggan;
- order type;
- uang diterima;
- kembalian.

---

# 21. Auditability

Salah satu kebutuhan utama sistem adalah membantu owner melakukan pengecekan transaksi kasir.

Karena itu, setiap transaksi harus mempunyai hubungan dengan kasir yang memproses transaksi.

Contoh:

`TRX-20260825-001 → Kasir: Andi`

Riwayat transaksi tidak boleh berubah hanya karena akun kasir kemudian dihapus atau dinonaktifkan.

---

# 22. Responsive Design

## POS

Prioritas:

**Tablet Landscape → Tablet Portrait**

POS harus memiliki:

- touch target yang nyaman;
- tombol besar;
- navigasi sederhana;
- font mudah dibaca;
- proses checkout sesingkat mungkin.

## Owner Dashboard

Prioritas:

**Laptop/Desktop → Mobile**

Dashboard harus tetap dapat digunakan melalui smartphone untuk kebutuhan monitoring.

---

# 23. Functional Requirements

### Authentication

**FR-01** Sistem menyediakan login.
**FR-02** Sistem membedakan role Owner dan Kasir.
**FR-03** Sistem membatasi halaman berdasarkan role.
**FR-04** Sistem menyediakan logout.

### POS

**FR-05** Kasir dapat melihat menu berdasarkan kategori.
**FR-06** Kasir dapat menambahkan menu ke cart.
**FR-07** Kasir dapat mengubah quantity.
**FR-08** Kasir dapat menghapus item.
**FR-09** Kasir dapat memasukkan nama pelanggan.
**FR-10** Kasir dapat memilih Dine-in/Takeaway.
**FR-11** Sistem menghitung total otomatis.

### Payment

**FR-12** Sistem mendukung Cash.
**FR-13** Sistem mendukung pencatatan QRIS.
**FR-14** Sistem mendukung pencatatan Transfer.
**FR-15** Sistem menghitung kembalian otomatis.
**FR-16** Sistem menyediakan Quick Cash.
**FR-17** Sistem mencegah penyelesaian cash payment jika nominal pembayaran kurang.

### Receipt

**FR-18** Sistem menghasilkan informasi struk setelah transaksi.
**FR-19** Sistem menyediakan fungsi print struk.
**FR-20** Implementasi printing harus divalidasi terhadap hardware yang digunakan KopiCok.

### Dashboard

**FR-21** Owner dapat melihat penjualan harian.
**FR-22** Owner dapat melihat penjualan mingguan.
**FR-23** Owner dapat melihat penjualan bulanan.
**FR-24** Owner dapat melihat jumlah transaksi.
**FR-25** Owner dapat melihat best seller.

### Menu

**FR-26** Owner dapat menambah menu.
**FR-27** Owner dapat mengedit menu.
**FR-28** Owner dapat mengubah harga.
**FR-29** Owner dapat mengatur Sold Out.

### Transaction

**FR-30** Sistem menyimpan transaksi.
**FR-31** Sistem menyimpan identitas kasir.
**FR-32** Owner dapat melihat riwayat transaksi.
**FR-33** Owner dapat memfilter transaksi berdasarkan tanggal.
**FR-34** Owner dapat melihat detail transaksi.

### User Management

**FR-35** Owner dapat membuat akun kasir.
**FR-36** Owner dapat menonaktifkan/menghapus akses kasir.
**FR-37** Histori transaksi tetap tersimpan setelah akses kasir dihapus.

---

# 24. Non-Functional Requirements

## Performance

- POS harus terasa responsif ketika digunakan.
- Interaksi utama seperti menambah produk ke cart tidak boleh membutuhkan reload halaman penuh.
- Proses checkout harus memberikan feedback loading jika sedang menyimpan transaksi.

## Security

- Password tidak boleh disimpan dalam plain text.
- Endpoint owner harus dilindungi berdasarkan role.
- Validasi data dilakukan pada backend.
- Session/authentication harus memiliki mekanisme expiry yang wajar.
- Input pengguna harus divalidasi untuk mencegah input berbahaya.

## Reliability

Transaksi tidak boleh tercatat ganda akibat tombol pembayaran ditekan berulang kali.

Tombol penyelesaian transaksi harus dinonaktifkan sementara ketika transaksi sedang diproses.

## Data Integrity

Perubahan:

- nama menu;
- harga;
- akun kasir;

tidak boleh merusak data transaksi historis.

## Responsiveness

POS dioptimalkan untuk tablet, sedangkan dashboard harus nyaman digunakan melalui HP maupun laptop.

---

# 25. Error Handling

Sistem harus menyediakan pesan yang mudah dipahami untuk kondisi seperti:

- login gagal;
- koneksi bermasalah;
- transaksi gagal disimpan;
- printer tidak tersedia;
- nominal pembayaran kurang;
- data wajib belum diisi.

Contoh:

**Transaksi gagal disimpan. Periksa koneksi dan coba lagi.**

Untuk mencegah transaksi ganda, kegagalan atau retry pembayaran harus ditangani menggunakan identifier transaksi yang unik/idempotency mechanism.

---

# 26. Scope Fase 1

### Included

- Authentication
- Role Owner
- Role Kasir
- POS tablet
- Cart
- Nama pelanggan
- Dine-in / Takeaway
- Cash
- QRIS sebagai pencatatan metode pembayaran
- Transfer sebagai pencatatan metode pembayaran
- Smart Cash
- Quick Cash
- Receipt
- Thermal printing sesuai kompatibilitas hardware
- Dashboard
- Daily/weekly/monthly sales
- Best seller
- Menu management
- Sold Out
- Transaction history
- Date filter
- Cashier tracking
- Cashier account management
- Responsive interface

---

# 27. Out of Scope — Fase 1

Fitur berikut **tidak termasuk dalam harga dan implementasi Fase 1**:

- manajemen stok bahan baku;
- pengurangan stok otomatis;
- resep/BOM;
- supplier;
- purchase order;
- absensi karyawan;
- payroll;
- shift management;
- integrasi GoFood;
- integrasi GrabFood;
- integrasi ShopeeFood;
- payment gateway otomatis;
- sinkronisasi QRIS dengan bank/payment provider;
- loyalty/member system;
- promo/voucher kompleks;
- multi-outlet management;
- accounting system.

Fitur tersebut dapat dipertimbangkan sebagai **Fase 2 atau Change Request**.

---

# 28. Acceptance Criteria Utama

Produk Fase 1 dapat dianggap memenuhi scope apabila:

### Kasir

- Kasir berhasil login menggunakan akun masing-masing.
- Kasir hanya dapat mengakses fitur yang diizinkan.
- Kasir dapat membuat order melalui tablet.
- Menu dapat dipilih berdasarkan kategori.
- Kasir dapat mengubah quantity.
- Total dihitung otomatis.
- Dine-in/Takeaway tercatat.
- Nama pelanggan tercatat.
- Cash/QRIS/Transfer dapat dipilih.
- Cash menghasilkan perhitungan kembalian yang benar.
- Quick Cash berfungsi.
- Transaksi tersimpan hanya satu kali.
- Nama kasir tercatat.
- Struk dapat dihasilkan.
- Printing berhasil pada kombinasi perangkat yang telah disepakati dan diuji.

### Owner

- Owner dapat login ke dashboard.
- Owner dapat melihat omzet harian, mingguan, dan bulanan.
- Owner dapat melihat best seller.
- Owner dapat membuat menu.
- Owner dapat mengedit menu dan harga.
- Owner dapat mengubah status Sold Out.
- Owner dapat melihat histori transaksi.
- Owner dapat memfilter berdasarkan tanggal.
- Owner dapat melihat kasir pada setiap transaksi.
- Owner dapat membuat dan menghapus/menonaktifkan akses kasir.

---

# 29. Definition of Done

Sebuah fitur dianggap selesai apabila:

1. Fungsi sesuai requirement.
2. UI dapat digunakan pada target device.
3. Validasi input tersedia.
4. Error utama sudah ditangani.
5. Role permission bekerja.
6. Data tersimpan dengan benar.
7. Tidak terdapat bug blocker/critical yang diketahui.
8. Acceptance criteria terkait telah diuji.

---

# 30. Suggested Information Architecture

### Public

`/login`

### Kasir

`/pos`

### Owner

`/dashboard`
`/dashboard/transactions`
`/dashboard/transactions/:id`
`/dashboard/menu`
`/dashboard/cashiers`

Route merupakan rekomendasi dan dapat disesuaikan dengan framework yang digunakan.

---

# 31. Suggested Data Model

## Users

- id
- name
- login_identifier
- password_hash
- role
- status
- created_at
- updated_at

## Categories

- id
- name
- created_at
- updated_at

## Products

- id
- category_id
- name
- price
- availability_status
- created_at
- updated_at

## Transactions

- id
- transaction_number
- cashier_id
- cashier_name_snapshot
- customer_name
- order_type
- payment_method
- total
- cash_received
- change_amount
- created_at

## Transaction Items

- id
- transaction_id
- product_id
- product_name_snapshot
- quantity
- unit_price
- subtotal

Penggunaan snapshot pada nama/harga produk dan nama kasir direkomendasikan untuk menjaga integritas laporan historis.

---

# 32. Prioritas Implementasi

### P0 — Critical

- Authentication
- Role authorization
- Menu
- Cart
- Checkout
- Cash
- QRIS/Transfer recording
- Smart Cash
- Transaction persistence
- Cashier tracking
- Receipt
- Owner transaction history

### P1 — Important

- Quick Cash
- Dashboard KPI
- Best Seller
- Menu management
- Sold Out
- Cashier management
- Date filtering

### P2 — Enhancement

- Optimasi visual dashboard
- UX polish
- Advanced filtering
- Additional reporting visualization

---

# 33. Risiko & Dependencies

## Bluetooth Thermal Printer

Ini merupakan dependency teknis terbesar.

Browser dan tablet tertentu memiliki keterbatasan untuk berkomunikasi langsung dengan Bluetooth thermal printer.

**Mitigasi:**

Sebelum development printing difinalisasi, tentukan:

- model tablet;
- OS tablet;
- browser yang digunakan;
- merek/model printer;
- ukuran kertas (misalnya 58 mm / 80 mm);
- protokol/SDK printer.

Lakukan proof-of-concept printing pada perangkat sebenarnya.

## Internet Connection

Karena sistem berbasis web, koneksi internet dapat memengaruhi transaksi.

**Asumsi Fase 1:** sistem beroperasi secara online.

Offline POS/synchronization tidak termasuk kecuali disepakati melalui change request.

## Data Backup

Database production direkomendasikan memiliki backup berkala untuk mengurangi risiko kehilangan histori transaksi.

---

# 34. Business Agreement

### Total Project

**Rp4.500.000**

### Pembayaran

**DP 50%**

Rp2.250.000 sebelum/pada awal pengerjaan.

**Pelunasan 50%**

Rp2.250.000 setelah pekerjaan sesuai scope Fase 1 selesai dan siap diserahterimakan.

---

# 35. Garansi & Change Request

Garansi mencakup perbaikan **bug/error** pada fitur yang termasuk dalam scope Fase 1.

Bug berarti fitur yang telah disepakati dalam PRD tidak bekerja sebagaimana acceptance criteria.

Contoh:

> Requirement menyatakan Smart Cash harus menghitung kembalian, tetapi hasil perhitungannya salah.

Hal tersebut termasuk bug.

Sebaliknya, permintaan kemampuan yang sebelumnya tidak tercantum dalam scope dianggap sebagai **fitur baru / Change Request**.

Contoh:

> Setelah sistem selesai, diminta fitur pencatatan stok susu dan biji kopi.

Hal tersebut bukan bug karena inventory berada di luar scope Fase 1.

Change Request dapat memiliki:

- estimasi biaya tambahan;
- estimasi waktu tambahan;
- scope tambahan;

yang harus disepakati sebelum pengerjaan.

---

# 36. Future Scope — Fase 2

Arsitektur Fase 1 sebaiknya memungkinkan pengembangan selanjutnya seperti:

### Inventory

- stok bahan baku;
- resep;
- pengurangan stok otomatis;
- stock adjustment;
- low-stock warning.

### Employee

- absensi;
- shift;
- rekap aktivitas karyawan.

### Integration

- payment gateway;
- QRIS terintegrasi;
- delivery platform;
- accounting/export.

Fitur tersebut tidak menjadi acceptance criteria Fase 1.

---

# 37. Success Metrics

Setelah implementasi, keberhasilan sistem dapat dievaluasi berdasarkan:

- transaksi kasir dapat dilakukan tanpa pencatatan manual tambahan;
- seluruh transaksi memiliki identitas kasir;
- owner dapat melihat omzet tanpa menghitung transaksi manual;
- perubahan menu dapat dilakukan owner sendiri;
- kesalahan perhitungan kembalian berkurang;
- owner dapat melakukan pengecekan transaksi berdasarkan tanggal dan kasir;
- POS nyaman digunakan pada tablet operasional KopiCok.

---

# 38. Final Deliverable Fase 1

Deliverable akhir terdiri dari aplikasi web KopiCok yang mencakup:

**KopiCok POS**

- Login
- Menu & kategori
- Cart
- Customer/order information
- Checkout
- Cash/QRIS/Transfer
- Smart Cash
- Quick Cash
- Receipt & printing

**KopiCok Owner Dashboard**

- Sales overview
- Best seller
- Menu management
- Sold Out management
- Transaction history
- Transaction detail
- Cashier tracking
- Cashier account management

Dokumen ini menjadi **baseline scope Fase 1**. Perubahan atau penambahan requirement setelah scope disetujui harus dievaluasi sebagai Change Request agar batas antara bug, revisi, dan fitur baru tetap jelas.
