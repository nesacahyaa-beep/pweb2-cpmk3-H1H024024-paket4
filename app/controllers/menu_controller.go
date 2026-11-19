package controllers

import (
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"pweb2-cpmk3-paket4/app/helpers"
	"pweb2-cpmk3-paket4/app/models"
	"pweb2-cpmk3-paket4/app/requests"
	"pweb2-cpmk3-paket4/config"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type MenuController struct{}

func NewMenuController() *MenuController {
	return &MenuController{}
}

func (ctl *MenuController) Index(c fiber.Ctx) error {
	search := strings.TrimSpace(c.Query("q"))
	kategori := strings.TrimSpace(c.Query("kategori"))

	query := config.DB.Model(&models.Menu{})
	if search != "" {
		query = query.Where("nama LIKE ?", "%"+search+"%")
	}
	if kategori != "" {
		query = query.Where("kategori = ?", kategori)
	}

	var menus []models.Menu
	if err := query.Order("id DESC").Find(&menus).Error; err != nil {
		return err
	}

	return c.Render("menus/index", fiber.Map{
		"Title":    "Daftar Menu Kantin",
		"Active":   "menus",
		"Menus":    menus,
		"Search":   search,
		"Kategori": kategori,
	})
}

func (ctl *MenuController) Create(c fiber.Ctx) error {
	return c.Render("menus/create", fiber.Map{
		"Title":  "Tambah Menu Baru",
		"Active": "menus",
		"Old":    requests.MenuRequest{Tersedia: "1"},
		"Errors": map[string]string{},
	})
}

func (ctl *MenuController) Store(c fiber.Ctx) error {
	var req requests.MenuRequest
	if err := c.Bind().Form(&req); err != nil {
		return c.Redirect().With("error", "Format input tidak valid.").To("/menus/create")
	}

	errs := helpers.ValidateStruct(req)

	var savedFileName *string
	fileHeader, err := c.FormFile("foto")
	if err == nil && fileHeader != nil && fileHeader.Size > 0 {
		fileName, fileErr := validateAndSavePhoto(c, fileHeader)
		if fileErr != "" {
			errs["foto"] = fileErr
		} else {
			savedFileName = &fileName
		}
	}

	if len(errs) > 0 {
		if savedFileName != nil {
			deletePhotoFile(*savedFileName)
		}
		return c.Status(fiber.StatusUnprocessableEntity).Render("menus/create", fiber.Map{
			"Title":  "Tambah Menu Baru",
			"Active": "menus",
			"Old":    req,
			"Errors": errs,
		})
	}

	menu := models.Menu{
		Nama:     strings.TrimSpace(req.Nama),
		Kategori: req.Kategori,
		Harga:    req.Harga,
		Tersedia: req.Tersedia == "1",
		Foto:     savedFileName,
	}

	if err := config.DB.Create(&menu).Error; err != nil {
		if savedFileName != nil {
			deletePhotoFile(*savedFileName)
		}
		return c.Redirect().With("error", "Gagal menyimpan menu ke database.").To("/menus/create")
	}

	return c.Redirect().With("success", "Menu berhasil ditambahkan!").To("/menus")
}

func (ctl *MenuController) Edit(c fiber.Ctx) error {
	var menu models.Menu
	if err := config.DB.First(&menu, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.ErrNotFound
		}
		return err
	}

	tersedia := ""
	if menu.Tersedia {
		tersedia = "1"
	}

	old := requests.MenuRequest{
		Nama:     menu.Nama,
		Kategori: menu.Kategori,
		Harga:    menu.Harga,
		Tersedia: tersedia,
	}

	return c.Render("menus/edit", fiber.Map{
		"Title":  "Edit Menu",
		"Active": "menus",
		"Menu":   menu,
		"Old":    old,
		"Errors": map[string]string{},
	})
}

func (ctl *MenuController) Update(c fiber.Ctx) error {
	var menu models.Menu
	if err := config.DB.First(&menu, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.ErrNotFound
		}
		return err
	}

	var req requests.MenuRequest
	if err := c.Bind().Form(&req); err != nil {
		return c.Redirect().With("error", "Format input tidak valid.").To(fmt.Sprintf("/menus/%d/edit", menu.ID))
	}

	errs := helpers.ValidateStruct(req)

	var newFileName *string
	fileHeader, err := c.FormFile("foto")
	if err == nil && fileHeader != nil && fileHeader.Size > 0 {
		fileName, fileErr := validateAndSavePhoto(c, fileHeader)
		if fileErr != "" {
			errs["foto"] = fileErr
		} else {
			newFileName = &fileName
		}
	}

	if len(errs) > 0 {
		if newFileName != nil {
			deletePhotoFile(*newFileName)
		}
		return c.Status(fiber.StatusUnprocessableEntity).Render("menus/edit", fiber.Map{
			"Title":  "Edit Menu",
			"Active": "menus",
			"Menu":   menu,
			"Old":    req,
			"Errors": errs,
		})
	}

	oldPhoto := menu.Foto

	menu.Nama = strings.TrimSpace(req.Nama)
	menu.Kategori = req.Kategori
	menu.Harga = req.Harga
	menu.Tersedia = req.Tersedia == "1"
	if newFileName != nil {
		menu.Foto = newFileName
	}

	if err := config.DB.Save(&menu).Error; err != nil {
		if newFileName != nil {
			deletePhotoFile(*newFileName)
		}
		return c.Redirect().With("error", "Gagal memperbarui data menu.").To(fmt.Sprintf("/menus/%d/edit", menu.ID))
	}

	if newFileName != nil && oldPhoto != nil && *oldPhoto != "" {
		deletePhotoFile(*oldPhoto)
	}

	return c.Redirect().With("success", "Menu berhasil diperbarui!").To("/menus")
}

func (ctl *MenuController) Destroy(c fiber.Ctx) error {
	var menu models.Menu
	if err := config.DB.First(&menu, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.ErrNotFound
		}
		return err
	}

	if err := config.DB.Delete(&menu).Error; err != nil {
		return c.Redirect().With("error", "Menu tidak dapat dihapus karena sudah tercatat dalam pesanan.").To("/menus")
	}

	if menu.Foto != nil && *menu.Foto != "" {
		deletePhotoFile(*menu.Foto)
	}

	return c.Redirect().With("success", "Menu berhasil dihapus!").To("/menus")
}

func validateAndSavePhoto(c fiber.Ctx, fh *multipart.FileHeader) (string, string) {
	const maxSize = 1 * 1024 * 1024
	if fh.Size > maxSize {
		return "", "Ukuran foto maksimal 1 MB."
	}

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return "", "Format foto harus berupa JPG atau PNG."
	}

	uniqueName := fmt.Sprintf("menu_%d%s", time.Now().UnixNano(), ext)
	savePath := filepath.Join("public", "uploads", uniqueName)

	if err := c.SaveFile(fh, savePath); err != nil {
		return "", "Gagal menyimpan file foto ke server."
	}

	return uniqueName, ""
}

func deletePhotoFile(filename string) {
	path := filepath.Join("public", "uploads", filename)
	_ = os.Remove(path)
}