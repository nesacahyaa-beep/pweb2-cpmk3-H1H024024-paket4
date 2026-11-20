# Sistem Pemesanan Kantin Kampus (Paket 4)

Aplikasi web manajemen katalog menu dan pencatatan transaksi pemesanan kantin kampus berbasis pola arsitektur MVC menggunakan **Go**, **Fiber v3**, **GORM**, dan **MySQL**.

## Identitas Mahasiswa
* **Nama**: Nesa Cahya
* **NIM**: H1H024024
* **Kelas**: A
* **Mata Kuliah**: Pemrograman Web II (CPMK 3)
* **Paket Soal**: Paket 4 — Sistem Pemesanan Kantin Kampus
* **Repository GitHub**: https://github.com/nesacahyaa-beep/pweb2-cpmk3-H1H024024-paket4
* **Video Demo Aplikasi**: https://youtu.be/honoBOaj7wI

---

## Teknologi yang Digunakan
* **Backend**: Go (Golang), Fiber v3, `html/template`
* **ORM & Database**: GORM, MySQL (`db_kantin_paket4`)
* **Frontend**: Bootstrap 5, Bootstrap Icons, Google Fonts (*Plus Jakarta Sans*), dan kustomisasi tema warna pastel (*Sage & Peach Cream*)

---

## Fitur Utama & Dokumentasi Tangkapan Layar

1. **Manajemen Data Menu (`/menus`) & Tantangan T1 (Upload Foto)**
   * Operasi CRUD lengkap disertai pencarian nama menu dan filter kategori (`Makanan`, `Minuman`, `Snack`).
   * **T1**: Unggah foto menu berformat `.jpg`/`.jpeg`/`.png` maksimal **1 MB**, pratinjau gambar (*live preview*) di sisi klien sebelum simpan, penamaan file unik berbasis *timestamp*, serta penghapusan otomatis berkas foto lama saat diperbarui atau dihapus.

   **Tampilan Daftar Menu (`screenshots/01-menus.png`):**
   ![Halaman Daftar Menu](screenshots/01-menus.png)

   **Tampilan Formulir & Preview Foto (`screenshots/02-menu-form.png`):**
   ![Formulir Menu dan Preview Foto](screenshots/02-menu-form.png)

2. **Transaksi Pemesanan Multi-Item (`/orders`) & Tantangan T2**
   * **T2**: Penambahan dan penghapusan baris item menu secara dinamis pada formulir pemesanan dengan kalkulasi estimasi subtotal dan total pembayaran otomatis.
   * Dropdown menu hanya menampilkan item berstatus tersedia (`tersedia = true`).
   * Penyimpanan harga historis (*price snapshot*) pada kolom `order_items.harga_satuan` dan eksekusi penyimpanan header serta detail pesanan secara atomik menggunakan `db.Transaction`.

   **Tampilan Daftar Pesanan (`screenshots/03-orders.png`):**
   ![Halaman Daftar Pesanan](screenshots/03-orders.png)

3. **Alur Status & Struk Cetak (`/orders/:id`) & Tantangan T3**
   * **T3**: Pembuatan kode pesanan otomatis harian dengan format `ORD-YYYYMMDD-XXX`.
   * Transisi status pesanan tervalidasi secara berurutan (`baru` -> `diproses` -> `selesai` / `batal`) melalui endpoint `PATCH /orders/:id/status`.
   * Halaman detail sekaligus struk pesanan siap cetak menggunakan tombol **Cetak Struk** (`window.print()`) dan aturan CSS `@media print`.

   **Tampilan Detail & Struk Pesanan Siap Cetak (`screenshots/04-receipt.png`):**
   ![Struk Pesanan Siap Cetak](screenshots/04-receipt.png)

4. **Keamanan & Pengalaman Pengguna (UX)**
   * Proteksi **CSRF Token** pada seluruh formulir dan aksi penghapusan data.
   * Middleware **Method Override** (`PUT`, `PATCH`, `DELETE`), validasi input sisi server berbahasa Indonesia beserta *old input*, *flash message*, *pagination* 10 data per halaman, serta halaman error `404` kustom.

---

## Cara Instalasi dan Menjalankan Aplikasi

1. **Clone repository dan masuk ke direktori proyek**
   ```bash
   git clone [https://github.com/nesacahyaa-beep/pweb2-cpmk3-H1H024024-paket4.git](https://github.com/nesacahyaa-beep/pweb2-cpmk3-H1H024024-paket4.git)
   cd pweb2-cpmk3-H1H024024-paket4
   ```

2. **Konfigurasi Environment**
   Salin berkas `.env.example` menjadi `.env`, lalu sesuaikan kredensial MySQL:
   ```bash
   cp .env.example .env
   ```
   Contoh konfigurasi `.env`:
   ```env
   APP_PORT=3000
   DB_HOST=127.0.0.1
   DB_PORT=3306
   DB_USER=root
   DB_PASS=
   DB_NAME=db_kantin_paket4
   ```

3. **Unduh Dependensi Go**
   ```bash
   go mod tidy
   ```

4. **Migrasi Skema Tabel dan Seeding Data Awal**
   ```bash
   go run . migrate:fresh
   go run . seed
   ```

5. **Jalankan Server Aplikasi**
   ```bash
   go run .
   ```
   Buka browser dan akses `http://localhost:3000`.