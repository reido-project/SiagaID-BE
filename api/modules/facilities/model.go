package facilities

import "time"

const (
	faskes = "Faskes"
	polisi = "Polisi"
	damkar = "Damkar"

	telepon   = "Telepon"
	whatsapp  = "Whatsapp"
	emergency = "Emergency"

	berbayar = "Berbayar"
	gratis   = "Gratis"
)

type Facility struct {
	id           uint
	category     string
	name         string
	address      string
	district     district
	city         city
	contactTypes []string
	latitude     float32
	longitude    float32
	distanceKm   float32
}

type district struct {
	id   uint
	name string
}

type city struct {
	id   uint
	name string
}

type contact struct {
	id           uint
	contactType  string
	price        string
	contact      string
	lastVerified time.Time
}
