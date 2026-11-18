package requests

type OrderRequest struct {
	NamaPelanggan string `form:"nama_pelanggan" validate:"required,min=2,max=120"`
	Meja          string `form:"meja" validate:"required,max=20"`
	Status        string `form:"status" validate:"omitempty,oneof=baru diproses selesai batal"`
}