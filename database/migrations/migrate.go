package migrations

import (
    "log"

    "pweb2-cpmk3-paket4/app/models"
    "pweb2-cpmk3-paket4/config"
)

func RunMigrate() {
    err := config.DB.AutoMigrate(
        &models.Menu{},
        &models.Order{},
        &models.OrderItem{},
    )
    if err != nil {
        log.Fatalf("Gagal menjalankan migrasi: %v", err)
    }
    log.Println("Migrasi tabel berhasil dijalankan!")
}

func RunMigrateFresh() {
    err := config.DB.Migrator().DropTable(
        &models.OrderItem{},
        &models.Order{},
        &models.Menu{},
    )
    if err != nil {
        log.Fatalf("Gagal menghapus tabel lama: %v", err)
    }
    log.Println("Tabel lama berhasil dihapus.")
    RunMigrate()
}
