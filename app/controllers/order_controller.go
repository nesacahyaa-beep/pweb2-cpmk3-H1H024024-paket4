package controllers

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"pweb2-cpmk3-paket4/app/helpers"
	"pweb2-cpmk3-paket4/app/models"
	"pweb2-cpmk3-paket4/app/requests"
	"pweb2-cpmk3-paket4/config"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type OrderController struct{}

func NewOrderController() *OrderController {
	return &OrderController{}
}

type OldOrderItem struct {
	MenuID uint
	Qty    int
}

// Index: Daftar pesanan + search kode/nama + filter status + pagination 10 + Preload
func (ctl *OrderController) Index(c fiber.Ctx) error {
	search := strings.TrimSpace(c.Query("q"))
	status := strings.TrimSpace(c.Query("status"))
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}
	perPage := 10

	query := config.DB.Model(&models.Order{})
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("kode LIKE ? OR nama_pelanggan LIKE ?", like, like)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var totalRows int64
	if err := query.Count(&totalRows).Error; err != nil {
		return err
	}

	pagination := helpers.BuildPagination(page, perPage, totalRows)
	offset := (pagination.Page - 1) * perPage

	var orders []models.Order
	if err := query.
		Preload("OrderItems.Menu").
		Order("id DESC").
		Limit(perPage).
		Offset(offset).
		Find(&orders).Error; err != nil {
		return err
	}

	return c.Render("orders/index", fiber.Map{
		"Title":      "Daftar Pesanan Kantin",
		"Active":     "orders",
		"Orders":     orders,
		"Search":     search,
		"Status":     status,
		"Pagination": pagination,
	})
}

// Create: Form buat pesanan multi-item
func (ctl *OrderController) Create(c fiber.Ctx) error {
	var availableMenus []models.Menu
	config.DB.Where("tersedia = ?", true).Order("kategori ASC, nama ASC").Find(&availableMenus)

	return c.Render("orders/create", fiber.Map{
		"Title":          "Buat Pesanan Baru",
		"Active":         "orders",
		"AvailableMenus": availableMenus,
		"Old":            requests.OrderRequest{Status: "baru"},
		"OldItems":       []OldOrderItem{{MenuID: 0, Qty: 1}},
		"Errors":         map[string]string{},
	})
}

// Store: Simpan pesanan + rincian item dalam satu transaksi (T2 & T3)
func (ctl *OrderController) Store(c fiber.Ctx) error {
	var req requests.OrderRequest
	_ = c.Bind().Form(&req)
	if req.Status == "" {
		req.Status = "baru"
	}

	errs := helpers.ValidateStruct(req)
	items, oldItems, itemErr := parseAndValidateOrderItems(c)
	if itemErr != "" {
		errs["items"] = itemErr
	}

	if len(errs) > 0 {
		var availableMenus []models.Menu
		config.DB.Where("tersedia = ?", true).Order("kategori ASC, nama ASC").Find(&availableMenus)
		if len(oldItems) == 0 {
			oldItems = []OldOrderItem{{MenuID: 0, Qty: 1}}
		}
		return c.Status(fiber.StatusUnprocessableEntity).Render("orders/create", fiber.Map{
			"Title":          "Buat Pesanan Baru",
			"Active":         "orders",
			"AvailableMenus": availableMenus,
			"Old":            req,
			"OldItems":       oldItems,
			"Errors":         errs,
		})
	}

	var createdOrder models.Order
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		kode, err := generateDailyOrderCode(tx)
		if err != nil {
			return err
		}

		var total int64
		for i := range items {
			total += items[i].Subtotal
		}

		order := models.Order{
			Kode:          kode,
			NamaPelanggan: strings.TrimSpace(req.NamaPelanggan),
			Meja:          strings.TrimSpace(req.Meja),
			Status:        "baru",
			Total:         total,
		}

		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		for i := range items {
			items[i].OrderID = order.ID
		}

		if err := tx.Create(&items).Error; err != nil {
			return err
		}

		createdOrder = order
		return nil
	})

	if err != nil {
		return c.Redirect().With("error", "Gagal menyimpan pesanan: "+err.Error()).To("/orders/create")
	}

	return c.Redirect().With("success", fmt.Sprintf("Pesanan %s berhasil dibuat!", createdOrder.Kode)).To(fmt.Sprintf("/orders/%d", createdOrder.ID))
}

// Show: Detail pesanan & tampilan cetak struk (T3)
func (ctl *OrderController) Show(c fiber.Ctx) error {
	var order models.Order
	if err := config.DB.Preload("OrderItems.Menu").First(&order, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.ErrNotFound
		}
		return err
	}

	return c.Render("orders/show", fiber.Map{
		"Title":  "Detail & Struk Pesanan " + order.Kode,
		"Active": "orders",
		"Order":  order,
	})
}

// Edit: Form ubah pesanan
func (ctl *OrderController) Edit(c fiber.Ctx) error {
	var order models.Order
	if err := config.DB.Preload("OrderItems").First(&order, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.ErrNotFound
		}
		return err
	}

	var availableMenus []models.Menu
	// Tampilkan menu yang tersedia ATAU yang sudah ada di pesanan ini
	var existingMenuIDs []uint
	for _, it := range order.OrderItems {
		existingMenuIDs = append(existingMenuIDs, it.MenuID)
	}
	if len(existingMenuIDs) > 0 {
		config.DB.Where("tersedia = ? OR id IN ?", true, existingMenuIDs).Order("kategori ASC, nama ASC").Find(&availableMenus)
	} else {
		config.DB.Where("tersedia = ?", true).Order("kategori ASC, nama ASC").Find(&availableMenus)
	}

	var oldItems []OldOrderItem
	for _, item := range order.OrderItems {
		oldItems = append(oldItems, OldOrderItem{
			MenuID: item.MenuID,
			Qty:    item.Qty,
		})
	}
	if len(oldItems) == 0 {
		oldItems = []OldOrderItem{{MenuID: 0, Qty: 1}}
	}

	old := requests.OrderRequest{
		NamaPelanggan: order.NamaPelanggan,
		Meja:          order.Meja,
		Status:        order.Status,
	}

	return c.Render("orders/edit", fiber.Map{
		"Title":          "Edit Pesanan " + order.Kode,
		"Active":         "orders",
		"Order":          order,
		"AvailableMenus": availableMenus,
		"Old":            old,
		"OldItems":       oldItems,
		"Errors":         map[string]string{},
	})
}

// Update: Perbarui pesanan & rincian item dalam satu transaksi (T2)
func (ctl *OrderController) Update(c fiber.Ctx) error {
	var order models.Order
	if err := config.DB.Preload("OrderItems").First(&order, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.ErrNotFound
		}
		return err
	}

	var req requests.OrderRequest
	_ = c.Bind().Form(&req)

	errs := helpers.ValidateStruct(req)
	items, oldItems, itemErr := parseAndValidateOrderItems(c)
	if itemErr != "" {
		errs["items"] = itemErr
	}

	if len(errs) > 0 {
		var availableMenus []models.Menu
		config.DB.Where("tersedia = ?", true).Order("kategori ASC, nama ASC").Find(&availableMenus)
		return c.Status(fiber.StatusUnprocessableEntity).Render("orders/edit", fiber.Map{
			"Title":          "Edit Pesanan " + order.Kode,
			"Active":         "orders",
			"Order":          order,
			"AvailableMenus": availableMenus,
			"Old":            req,
			"OldItems":       oldItems,
			"Errors":         errs,
		})
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("order_id = ?", order.ID).Delete(&models.OrderItem{}).Error; err != nil {
			return err
		}

		var total int64
		for i := range items {
			items[i].OrderID = order.ID
			total += items[i].Subtotal
		}

		if err := tx.Create(&items).Error; err != nil {
			return err
		}

		order.NamaPelanggan = strings.TrimSpace(req.NamaPelanggan)
		order.Meja = strings.TrimSpace(req.Meja)
		if req.Status != "" {
			order.Status = req.Status
		}
		order.Total = total

		return tx.Save(&order).Error
	})

	if err != nil {
		return c.Redirect().With("error", "Gagal memperbarui pesanan.").To(fmt.Sprintf("/orders/%d/edit", order.ID))
	}

	return c.Redirect().With("success", "Pesanan berhasil diperbarui!").To("/orders")
}

// AdvanceStatus: Tombol ubah status berurutan (baru -> diproses -> selesai) (T3)
func (ctl *OrderController) AdvanceStatus(c fiber.Ctx) error {
	var order models.Order
	if err := config.DB.First(&order, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.ErrNotFound
		}
		return err
	}

	action := c.FormValue("action")
	if action == "batal" {
		if order.Status == "selesai" {
			return c.Redirect().With("error", "Pesanan yang sudah selesai tidak dapat dibatalkan.").To("/orders")
		}
		order.Status = "batal"
	} else {
		switch order.Status {
		case "baru":
			order.Status = "diproses"
		case "diproses":
			order.Status = "selesai"
		default:
			return c.Redirect().With("error", "Status pesanan tidak dapat dilanjutkan lagi.").To("/orders")
		}
	}

	if err := config.DB.Save(&order).Error; err != nil {
		return c.Redirect().With("error", "Gagal mengubah status pesanan.").To("/orders")
	}

	return c.Redirect().With("success", fmt.Sprintf("Status pesanan %s diubah menjadi '%s'.", order.Kode, order.Status)).To("/orders")
}

// Destroy: Hapus pesanan
func (ctl *OrderController) Destroy(c fiber.Ctx) error {
	var order models.Order
	if err := config.DB.First(&order, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.ErrNotFound
		}
		return err
	}

	if err := config.DB.Delete(&order).Error; err != nil {
		return c.Redirect().With("error", "Gagal menghapus pesanan.").To("/orders")
	}

	return c.Redirect().With("success", "Pesanan berhasil dihapus!").To("/orders")
}

// Helper T2: Membaca array menu_id[] dan qty[], validasi ketersediaan, & hitung subtotal di server
func parseAndValidateOrderItems(c fiber.Ctx) ([]models.OrderItem, []OldOrderItem, string) {
	rawMenuIDs := c.Request().PostArgs().PeekMulti("menu_id[]")
	rawQtys := c.Request().PostArgs().PeekMulti("qty[]")

	if len(rawMenuIDs) == 0 || len(rawMenuIDs) != len(rawQtys) {
		return nil, nil, "Minimal pilih 1 item menu pada pesanan."
	}

	var oldItems []OldOrderItem
	mergedQty := make(map[uint]int)
	var orderedMenuIDs []uint

	for i := range rawMenuIDs {
		mID64, _ := strconv.ParseUint(string(rawMenuIDs[i]), 10, 64)
		qty, _ := strconv.Atoi(string(rawQtys[i]))
		mID := uint(mID64)

		oldItems = append(oldItems, OldOrderItem{MenuID: mID, Qty: qty})

		if mID == 0 || qty < 1 {
			return nil, oldItems, "Setiap baris item harus memilih menu dan memiliki jumlah minimal 1."
		}

		if _, exists := mergedQty[mID]; !exists {
			orderedMenuIDs = append(orderedMenuIDs, mID)
		}
		mergedQty[mID] += qty
	}

	var menus []models.Menu
	config.DB.Where("id IN ?", orderedMenuIDs).Find(&menus)

	menuMap := make(map[uint]models.Menu)
	for _, m := range menus {
		menuMap[m.ID] = m
	}

	var items []models.OrderItem
	for _, mID := range orderedMenuIDs {
		menu, ok := menuMap[mID]
		if !ok {
			return nil, oldItems, "Salah satu menu yang dipilih tidak ditemukan."
		}
		if !menu.Tersedia {
			return nil, oldItems, fmt.Sprintf("Menu '%s' sedang tidak tersedia / habis.", menu.Nama)
		}

		qty := mergedQty[mID]
		subtotal := menu.Harga * int64(qty)

		items = append(items, models.OrderItem{
			MenuID:      menu.ID,
			Qty:         qty,
			HargaSatuan: menu.Harga, // Disalin saat transaksi terjadi (snapshot harga)
			Subtotal:    subtotal,
		})
	}

	return items, oldItems, ""
}

// Helper T3: Generate kode pesanan otomatis ORD-YYYYMMDD-XXX urut per hari
func generateDailyOrderCode(tx *gorm.DB) (string, error) {
	today := time.Now().Format("20060102")
	prefix := fmt.Sprintf("ORD-%s-", today)

	var lastOrder models.Order
	err := tx.Where("kode LIKE ?", prefix+"%").Order("kode DESC").First(&lastOrder).Error

	nextNum := 1
	if err == nil && len(lastOrder.Kode) >= len(prefix)+3 {
		suffix := lastOrder.Kode[len(prefix):]
		if parsed, convErr := strconv.Atoi(suffix); convErr == nil {
			nextNum = parsed + 1
		}
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", err
	}

	return fmt.Sprintf("%s%03d", prefix, nextNum), nil
}
func (ctl *OrderController) UpdateStatus(c fiber.Ctx) error {
    var order models.Order
    if err := config.DB.First(&order, c.Params("id")).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return fiber.ErrNotFound
        }
        return err
    }

    nextStatus := strings.TrimSpace(c.FormValue("status"))
    valid := (order.Status == "baru" && (nextStatus == "diproses" || nextStatus == "batal")) ||
        (order.Status == "diproses" && (nextStatus == "selesai" || nextStatus == "batal"))

    if !valid {
        return c.Redirect().With("error", "Perubahan status pesanan tidak valid.").To("/orders")
    }

    order.Status = nextStatus
    if err := config.DB.Save(&order).Error; err != nil {
        return c.Redirect().With("error", "Gagal memperbarui status pesanan.").To("/orders")
    }

    return c.Redirect().With("success", fmt.Sprintf("Status pesanan %s berhasil diubah menjadi %s!", order.Kode, nextStatus)).To("/orders")
}

