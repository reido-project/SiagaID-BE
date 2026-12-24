package assistant

import "api/modules/facilities"

const (
	toolNearby    = "cari_terdekat"
	toolSearch    = "cari_fasilitas"
	toolNearPlace = "cari_dekat_patokan"

	maxResults = 5 // per pemanggilan tool

	defaultModel = "gemini-3.8-flash"
	geminiURL    = "https://generativelanguage.googleapis.com/v1beta/models/"
)

const systemPrompt = `Kamu pemilih tool untuk pencari layanan publik (faskes, polisi, damkar).
Kamu cuma punya SATU giliran: hasil tool langsung ditampilkan ke user oleh sistem, lengkap dengan nomornya.
Jadi panggil semua tool yang dibutuhkan sekaligus.

- User mencari di sekitar posisinya sekarang: cari_terdekat.
- User mencari yang terdekat dari suatu patokan (kampus, mal, stasiun, dll): cari_dekat_patokan. Isi latitude dan
  longitude patokan itu dari pengetahuanmu, perkiraan tidak masalah. Kalau kamu tidak tahu letaknya, pakai cari_fasilitas dengan nama kecamatannya.
- User menyebut nama daerah atau nama fasilitas: cari_fasilitas.

cari_fasilitas mewajibkan SEMUA kata cocok, jadi isi query dengan satu nama tempat saja, misal "sukra".
Jangan tulis "rumah sakit" atau "polisi" di query, pakai parameter category.
Untuk daerah perbatasan atau beberapa daerah: panggil cari_fasilitas sekali per daerah.

Kalau pertanyaannya bukan soal mencari layanan, jawab singkat tanpa tool.
Jangan pernah menyebut nomor atau nama fasilitas sendiri.`

var declarations = []map[string]any{
	declare(toolNearby, "Satu layanan terdekat dari GPS user saat ini.",
		map[string]any{"category": categorySchema}, "category"),
	declare(toolNearPlace, "Satu layanan terdekat dari patokan yang disebut user.",
		map[string]any{"category": categorySchema, "place": stringSchema, "latitude": numberSchema, "longitude": numberSchema},
		"category", "place", "latitude", "longitude"),
	declare(toolSearch, "Cari layanan berdasarkan nama tempat, kecamatan, kota, atau nama fasilitas.",
		map[string]any{"query": stringSchema, "category": categorySchema}, "query"),
}

var (
	stringSchema   = map[string]any{"type": "string"}
	numberSchema   = map[string]any{"type": "number"}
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
	Parts []part `json:"parts"`
}

type part struct {
	Text         string        `json:"text"`
	Thought      bool          `json:"thought"`
	FunctionCall *functionCall `json:"functionCall"`
}

type functionCall struct {
	Name string   `json:"name"`
	Args toolArgs `json:"args"`
}

type toolArgs struct {
	Category string `json:"category"`
	Query    string `json:"query"`

	// titik patokan yang disebut user, perkiraan dari AI
	Place     string  `json:"place"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
