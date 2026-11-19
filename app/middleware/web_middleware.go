package middleware

import (
    "strings"

    "github.com/gofiber/fiber/v3"
    "github.com/gofiber/fiber/v3/middleware/csrf"
)

func MethodOverride() fiber.Handler {
    return func(c fiber.Ctx) error {
        if c.Method() == fiber.MethodPost {
            override := strings.ToUpper(strings.TrimSpace(c.FormValue("_method")))
            if override == fiber.MethodPut || override == fiber.MethodPatch || override == fiber.MethodDelete {
                c.Method(override)
            }
        }
        return c.Next()
    }
}

func InjectViewGlobals() fiber.Handler {
    return func(c fiber.Ctx) error {
        token := csrf.TokenFromContext(c)

        var flashSuccess, flashError string
        for _, msg := range c.Redirect().Messages() {
            switch msg.Key {
            case "success":
                flashSuccess = msg.Value
            case "error":
                flashError = msg.Value
            }
        }

        c.ViewBind(fiber.Map{
            "CSRFToken":    token,
            "FlashSuccess": flashSuccess,
            "FlashError":   flashError,
        })

        return c.Next()
    }
}
