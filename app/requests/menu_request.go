package requests

type MenuRequest struct {
	Nama     string `form:"nama" validate:"required,min=3,max=120"`
	Kategori string `form:"kategori" validate:"required,oneof=makanan minuman snack"`
	Harga    int64  `form:"harga" validate:"required,gt=0"`
	Tersedia string `form:"tersedia"` // "1" jika dicentang, "" jika tidak
}