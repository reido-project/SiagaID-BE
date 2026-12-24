package assistant

import (
	"encoding/json"

	"api/modules/facilities"
)

const (
	toolNearby    = "cari_terdekat"
	toolSearch    = "cari_fasilitas"
	toolDetail    = "detail_fasilitas"
	toolDistricts = "daftar_kecamatan"

	maxSteps   = 8
	maxResults = 30

	defaultModel = "gemini-3.8-flash"
	geminiURL    = "https://generativelanguage.googleapis.com/v1beta/models/"
)

const systemPrompt = `Kamu asisten pencari layanan publik (faskes, polisi, damkar). Jawab singkat dalam bahasa user.

Memilih tool:
- User mencari di sekitar posisinya sekarang: cari_terdekat.
- User menyebut nama tempat atau daerah: cari_fasilitas. Jangan pakai cari_terdekat, karena itu berdasarkan GPS user.
- Tidak yakin nama kecamatan di suatu kota/kabupaten: daftar_kecamatan.
- User minta nomor atau kontak: detail_fasilitas dengan id dari hasil pencarian.

cari_fasilitas mewajibkan SEMUA kata cocok, jadi isi query dengan satu nama tempat saja, misal "sukra".
Jangan tulis "rumah sakit" atau "polisi" di query, pakai parameter category.
Untuk daerah perbatasan: panggil daftar_kecamatan untuk kedua daerah, pilih kecamatan yang berbatasan,
lalu panggil cari_fasilitas per kecamatan. Sebutkan kecamatan yang kamu cek.

Jangan mengarang fasilitas atau nomor. Pakai hasil tool saja.
Saat memberi nomor, sebutkan tanggal verifikasi terakhirnya kalau ada.
Kalau tidak ketemu, bilang tidak ada di data kami.
Kalau situasinya darurat, sarankan juga menelepon 112.`

var declarations = []map[string]any{
	declare(toolNearby, "Satu layanan terdekat dari GPS user saat ini.",
		map[string]any{"category": categorySchema}, "category"),
	declare(toolSearch, "Cari layanan berdasarkan nama tempat, kecamatan, kota, atau nama fasilitas.",
		map[string]any{"query": stringSchema, "category": categorySchema}, "query"),
	declare(toolDetail, "Detail dan daftar kontak satu layanan.",
		map[string]any{"id": map[string]any{"type": "integer"}}, "id"),
	declare(toolDistricts, "Daftar kecamatan di sebuah kota/kabupaten yang ada di data.",
		map[string]any{"city": stringSchema}, "city"),
}

var (
	stringSchema   = map[string]any{"type": "string"}
	categorySchema = map[string]any{"type": "string", "enum": []string{"faskes", "polisi", "damkar"}}
)

func declare(name, description string, properties map[string]any, required ...string) map[string]any {
	return map[string]any{
		"name":        name,
		"description": description,
		"parameters": map[string]any{
			"type":       "object",
			"properties": properties,
			"required":   required,
		},
	}
}

type chatRequest struct {
	Message   string   `json:"message" validate:"required,max=500" san:"trim"`
	Latitude  *float64 `json:"latitude" validate:"required,latitude"`
	Longitude *float64 `json:"longitude" validate:"required,longitude"`
}

type chatResponse struct {
	Success    bool                  `json:"success"`
	Message    string                `json:"message"`
	Facilities []facilities.Facility `json:"facilities"`
}

type content struct {
	Role  string            `json:"role"`
	Parts []json.RawMessage `json:"parts"`
}

type part struct {
	Text         string        `json:"text"`
	Thought      bool          `json:"thought"`
	FunctionCall *functionCall `json:"functionCall"`
}

type functionCall struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Args toolArgs `json:"args"`
}

type toolArgs struct {
	Category string `json:"category"`
	Query    string `json:"query"`
	City     string `json:"city"`
	ID       uint   `json:"id"`
}
