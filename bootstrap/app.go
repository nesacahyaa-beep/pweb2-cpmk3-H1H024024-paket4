package bootstrap

import (
    "errors"
    "fmt"
    "strings"

    "pweb2-cpmk3-paket4/app/middleware"
    "pweb2-cpmk3-paket4/routes"

    "github.com/gofiber/fiber/v3"
    "github.com/gofiber/fiber/v3/extractors"
    "github.com/gofiber/fiber/v3/middleware/csrf"
    "github.com/gofiber/fiber/v3/middleware/logger"
    "github.com/gofiber/fiber/v3/middleware/recover"
    "github.com/gofiber/fiber/v3/middleware/static"
    "github.com/gofiber/template/html/v2"
)

func NewApp() *fiber.App {
    engine := html.New("./resources/views", ".html")
    engine.AddFunc("add", func(a, b int) int { return a + b })
    engine.AddFunc("sub", func(a, b int) int { return a - b })
    engine.AddFunc("mul", func(a int64, b int) int64 { return a * int64(b) })
    engine.AddFunc("deref", func(s *string) string {
        if s == nil {
            return ""
        }
        return *s
    })
    engine.AddFunc("rupiah", func(amount int64) string {
        neg := amount < 0
        if neg {
            amount = -amount
        }
        str := fmt.Sprintf("%d", amount)
        var out []string
        for len(str) > 3 {
            out = append([]string{str[len(str)-3:]}, out...)
            str = str[:len(str)-3]
        }
        out = append([]string{str}, out...)
        res := "Rp " + strings.Join(out, ".")
        if neg {
            return "-" + res
        }
        return res
    })

    app := fiber.New(fiber.Config{
        Views:       engine,
        ViewsLayout: "layouts/app",
        ErrorHandler: func(c fiber.Ctx, err error) error {
            code := fiber.StatusInternalServerError
            var e *fiber.Error
            if errors.As(err, &e) {
                code = e.Code
            }
            if code == fiber.StatusNotFound {
                return c.Status(fiber.StatusNotFound).Render("errors/404", fiber.Map{
                    "Title": "404 - Halaman Tidak Ditemukan",
                })
            }
            return c.Status(code).SendString(fmt.Sprintf("Terjadi kesalahan (%d): %v", code, err))
        },
    })

    app.Use(recover.New())
    app.Use(logger.New())
    app.Use("/public", static.New("./public"))

    app.Use(middleware.MethodOverride())
    app.Use(csrf.New(csrf.Config{
        Extractor: extractors.FromForm("_csrf"),
    }))
    app.Use(middleware.InjectViewGlobals())

    routes.RegisterWebRoutes(app)
    return app
}
