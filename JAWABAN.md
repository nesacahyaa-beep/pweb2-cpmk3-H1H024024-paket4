# JAWABAN EVALUASI CPMK 3 — PEMROGRAMAN WEB II (PAKET 4)

* **Nama**: Nesa Cahya
* **NIM**: H1H024024
* **Kelas**: A
* **Studi Kasus**: Sistem Pemesanan Kantin Kampus (Paket 4)
* **Repository GitHub**: https://github.com/nesacahyaa-beep/pweb2-cpmk3-H1H024024-paket4
* **Video Demo YouTube**: https://youtu.be/honoBOaj7wI

---

## Pertanyaan 1
**Mengapa `harga_satuan` disalin ke `order_items` padahal sudah ada di tabel `menus`? Apa yang terjadi pada laporan lama bila harga menu berubah?**

`harga_satuan` disalin ke tabel `order_items` sebagai ***price snapshot*** (catatan harga historis pada saat transaksi berlangsung). Harga makanan maupun minuman di kantin bersifat dinamis dan dapat naik atau turun sewaktu-waktu.

Apabila tabel `order_items` hanya mengandalkan relasi ke kolom `menus.harga` tanpa menyimpan salinan `harga_satuan`, maka ketika admin memperbarui harga menu di kemudian hari, seluruh riwayat transaksi, struk pesanan lama, dan total laporan pemasukan masa lalu akan ikut berubah mengikuti harga baru sehingga integritas data keuangan menjadi tidak akurat.

**Rujukan Kode:**
* Model `OrderItem` (`app/models/order_item.go`) mendefinisikan kolom `HargaSatuan` dan `Subtotal`.
* Controller `OrderController` (`app/controllers/order_controller.go`) menyalin nilai `menu.Harga` ke `HargaSatuan` saat item pesanan diproses.

---

## Pertanyaan 2
**Jelaskan `db.Transaction(func(tx *gorm.DB) error {...})` dan kapan transaksi di-rollback. Tunjukkan di bagian mana kodemu memerlukannya.**

`db.Transaction` adalah mekanisme pada GORM untuk membungkus beberapa operasi basis data ke dalam satu unit transaksi atomik (***all-or-nothing***).
* **Commit**: Apabila seluruh perintah SQL di dalam *closure* dijalankan menggunakan objek `tx` dan fungsi mengembalikan `nil`, GORM akan mengeksekusi `COMMIT` sehingga semua perubahan tersimpan permanen.
* **Rollback**: Transaksi akan otomatis di-`ROLLBACK` (seluruh perubahan dibatalkan ke kondisi semula) apabila fungsi di dalamnya mengembalikan nilai `error` non-nil atau terjadi `panic` di tengah eksekusi.

**Penerapan dalam Kode (`app/controllers/order_controller.go`):**
Mekanisme ini diterapkan pada method **`Store`** dan **`Update`** di `OrderController`, karena aplikasi harus menyimpan data header pesanan ke tabel `orders` sekaligus menyimpan banyak baris rincian menu ke tabel `order_items`. Dengan `db.Transaction`, jika salah satu *query* gagal (misalnya saat menyimpan item kedua), data header di `orders` ikut dibatalkan sehingga tidak terjadi data yatim (*orphan data*) atau pesanan tanpa rincian item.

```go
err := config.DB.Transaction(func(tx *gorm.DB) error {
	if err := tx.Create(&order).Error; err != nil {
		return err // memicu rollback otomatis
	}
	for i := range items {
		items[i].OrderID = order.ID
		if err := tx.Create(&items[i]).Error; err != nil {
			return err // memicu rollback otomatis
		}
	}
	return nil // memicu commit
})
```

---

## Pertanyaan 3
**Bagaimana form HTML mengirim banyak item sekaligus (array input seperti `menu_id[]` / `qty[]`)? Jelaskan cara kamu membacanya di Fiber.**

Pada form HTML, setiap baris item dinamis menggunakan elemen `<select>` dan `<input>` dengan atribut `name` yang diberi akhiran kurung siku, yaitu `name="menu_id[]"` dan `name="qty[]"`. Ketika form dikirimkan dengan `enctype="application/x-www-form-urlencoded"`, browser menyusun seluruh pasangan kunci-nilai tersebut secara berurutan di dalam *request body* (contoh: `menu_id[]=1&qty[]=2&menu_id[]=5&qty[]=1`).

Di **Fiber v3**, pemanggilan `c.FormValue("menu_id[]")` hanya mengambil elemen pertama saja. Untuk membaca seluruh elemen array secara lengkap dan berurutan, digunakan method `PeekMulti` pada `PostArgs()` yang mengembalikan *slice* `[][]byte`, lalu diiterasi berdasarkan indeksnya untuk dikonversi ke tipe numerik serta divalidasi di sisi server.

**Rujukan Kode (`resources/views/orders/_form.html` & `app/controllers/order_controller.go`):**
```go
menuIDs := c.Request().PostArgs().PeekMulti("menu_id[]")
qtys := c.Request().PostArgs().PeekMulti("qty[]")

for i := 0; i < len(menuIDs); i++ {
	menuIDStr := string(menuIDs[i])
	qtyStr := ""
	if i < len(qtys) {
		qtyStr = string(qtys[i])
	}
	// Konversi ke integer dan validasi menu_id serta qty > 0
}
```