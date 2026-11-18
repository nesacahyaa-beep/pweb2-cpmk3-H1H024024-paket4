package main

import (
    "fmt"
    "log"
    "os"

    "pweb2-cpmk3-paket4/bootstrap"
    "pweb2-cpmk3-paket4/config"
    "pweb2-cpmk3-paket4/database/migrations"
    "pweb2-cpmk3-paket4/database/seeders"
)

func main() {
    config.LoadEnv()
    config.ConnectDB()

    if len(os.Args) > 1 {
        switch os.Args[1] {
        case "migrate":
            migrations.RunMigrate()
            return
        case "migrate:fresh":
            migrations.RunMigrateFresh()
            return
        case "seed":
            seeders.RunSeed()
            return
        default:
            fmt.Println("Perintah tidak dikenal. Gunakan: migrate | migrate:fresh | seed")
            os.Exit(1)
        }
    }

    app := bootstrap.NewApp()
    port := config.GetEnv("APP_PORT", "3000")
    log.Printf("Server berjalan di http://localhost:%s", port)
    log.Fatal(app.Listen(":" + port))
}
