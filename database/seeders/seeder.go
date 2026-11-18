package seeders

import (
    "fmt"
    "log"
    "time"

    "pweb2-cpmk3-paket4/app/models"
    "pweb2-cpmk3-paket4/config"
)

func RunSeed() {
    var count int64
    config.DB.Model(&models.Menu{}).Count(&count)
    if count > 0 {
        log.Println("Data menu sudah ada, seeder dilewati. Gunakan migrate:fresh jika ingin mengulang.")
        return
    }

    menus := []models.Menu{
        {Nama: "Nasi Goreng Kampus Spesial", Kategori: "makanan", Harga: 15000, Tersedia: true},
        {Nama: "Nasi Ayam Geprek Sambal Bawang", Kategori: "makanan", Harga: 14000, Tersedia: true},
        {Nama: "Mie Ayam Bakso Komplit", Kategori: "makanan", Harga: 13000, Tersedia: true},
        {Nama: "Soto Ayam Lamongan", Kategori: "makanan", Harga: 12000, Tersedia: true},
        {Nama: "Nasi Rames Telur Balado", Kategori: "makanan", Harga: 10000, Tersedia: true},
        {Nama: "Nasi Pecel Madiun + Rempeyek", Kategori: "makanan", Harga: 11000, Tersedia: true},
        {Nama: "Ayam Katsu Saus Teriyaki", Kategori: "makanan", Harga: 16000, Tersedia: true},
        {Nama: "Nasi Kuning Komplit Pagi", Kategori: "makanan", Harga: 10000, Tersedia: false},
        {Nama: "Mie Dok-Dok Pedas", Kategori: "makanan", Harga: 12000, Tersedia: true},
        {Nama: "Nasi Lele Penyet Lalapan", Kategori: "makanan", Harga: 13000, Tersedia: true},
        {Nama: "Es Teh Manis Jumbo", Kategori: "minuman", Harga: 4000, Tersedia: true},
        {Nama: "Es Jeruk Peras Murni", Kategori: "minuman", Harga: 6000, Tersedia: true},
        {Nama: "Kopi Susu Gula Aren", Kategori: "minuman", Harga: 10000, Tersedia: true},
        {Nama: "Es Milo Dinosaur", Kategori: "minuman", Harga: 9000, Tersedia: true},
        {Nama: "Jus Alpukat Cokelat", Kategori: "minuman", Harga: 12000, Tersedia: true},
        {Nama: "Air Mineral Botol 600ml", Kategori: "minuman", Harga: 4000, Tersedia: true},
        {Nama: "Teh Tarik Dingin", Kategori: "minuman", Harga: 7000, Tersedia: false},
        {Nama: "Lemon Tea Segar", Kategori: "minuman", Harga: 6000, Tersedia: true},
        {Nama: "Tempe Mendoan Hangat (Isi 3)", Kategori: "snack", Harga: 5000, Tersedia: true},
        {Nama: "Tahu Walik Crispy", Kategori: "snack", Harga: 7000, Tersedia: true},
        {Nama: "Kentang Goreng Saus Keju", Kategori: "snack", Harga: 10000, Tersedia: true},
        {Nama: "Pisang Goreng Cokelat Keju", Kategori: "snack", Harga: 8000, Tersedia: true},
        {Nama: "Cireng Bumbu Rujak", Kategori: "snack", Harga: 6000, Tersedia: true},
        {Nama: "Roti Bakar Cokelat Kacang", Kategori: "snack", Harga: 9000, Tersedia: true},
    }

    if err := config.DB.Create(&menus).Error; err != nil {
        log.Fatalf("Gagal seeding menus: %v", err)
    }

    today := time.Now().Format("20060102")
    statuses := []string{"selesai", "selesai", "diproses", "baru", "batal"}
    pelanggan := []string{
        "Budi Santoso", "Siti Aminah", "Rizky Pratama", "Nadia Putri",
        "Dimas Anggara", "Aulia Rahman", "Fajar Nugroho", "Intan Permata",
        "Gilang Ramadhan", "Maya Sari", "Eko Prasetyo", "Dewi Lestari",
    }

    for i := 0; i < 12; i++ {
        m1 := menus[i%10]
        m2 := menus[10+(i%6)]
        sub1 := m1.Harga * 1
        sub2 := m2.Harga * 2

        order := models.Order{
            Kode:          fmt.Sprintf("ORD-%s-%03d", today, i+1),
            NamaPelanggan: pelanggan[i],
            Meja:          fmt.Sprintf("M-%02d", (i%8)+1),
            Status:        statuses[i%len(statuses)],
            Total:         sub1 + sub2,
            OrderItems: []models.OrderItem{
                {MenuID: m1.ID, Qty: 1, HargaSatuan: m1.Harga, Subtotal: sub1},
                {MenuID: m2.ID, Qty: 2, HargaSatuan: m2.Harga, Subtotal: sub2},
            },
        }
        config.DB.Create(&order)
    }

    log.Println("Seeder berhasil: 24 menu dan 12 pesanan dummy ditambahkan!")
}
