package routes

import (
    "pweb2-cpmk3-paket4/app/controllers"

    "github.com/gofiber/fiber/v3"
)

func RegisterWebRoutes(app *fiber.App) {
    menuCtl := controllers.NewMenuController()
    orderCtl := controllers.NewOrderController()

    app.Get("/", func(c fiber.Ctx) error {
        return c.Redirect().To("/orders")
    })

    // Routes Menu
    menus := app.Group("/menus")
    menus.Get("/", menuCtl.Index)
    menus.Get("/create", menuCtl.Create)
    menus.Post("/", menuCtl.Store)
    menus.Get("/:id/edit", menuCtl.Edit)
    menus.Put("/:id", menuCtl.Update)
    menus.Delete("/:id", menuCtl.Destroy)

    // Routes Pesanan
    orders := app.Group("/orders")
    orders.Get("/", orderCtl.Index)
    orders.Get("/create", orderCtl.Create)
    orders.Post("/", orderCtl.Store)
    orders.Get("/:id", orderCtl.Show)
    orders.Get("/:id/edit", orderCtl.Edit)
    orders.Put("/:id", orderCtl.Update)
    orders.Patch("/:id/status", orderCtl.UpdateStatus)
    orders.Delete("/:id", orderCtl.Destroy)
}
