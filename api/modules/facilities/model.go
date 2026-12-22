package facilities

import "time"

const (
	faskes = "Faskes"
	polisi = "Polisi"
	damkar = "Damkar"

	telepon  = "Telepon"
	whatsapp = "Whatsapp"

	berbayar = "Berbayar"
	gratis   = "Gratis"

	facilitiesTable        = "facilities"
	districtsTable         = "districts"
	citiesTable            = "cities"
	contactsTable          = "contacts"
	contactToFacilityTable = "_ContactToFacility"

	idCol                 = "id"
	nameCol               = "name"
	slugCol               = "slug"
	facilityCategoryCol   = "category"
	facilityAddressCol    = "address"
	facilityDistrictIDCol = "district_id"
	facilityLatitudeCol   = "latitude"
	facilityLongitudeCol  = "longitude"
	districtCityIDCol     = "city_id"

	contactTypeCol         = "type"
	contactPriceCol        = "price"
	contactValueCol        = "contact"
	contactLastVerifiedCol = "last_verified"

	cfContactIDCol  = "A"
	cfFacilityIDCol = "B"
)

var categoryEnumMap = map[string]string{
	"faskes": faskes,
	"polisi": polisi,
	"damkar": damkar,
}

type Facility struct {
	ID           uint     `json:"id"`
	Category     string   `json:"category"`
	Name         string   `json:"name"`
	Address      string   `json:"address"`
	District     District `json:"district"`
	City         City     `json:"city"`
	ContactTypes []string `json:"contactTypes"`
	Latitude     float64  `json:"latitude"`
	Longitude    float64  `json:"longitude"`
	DistanceKm   *float64 `json:"distanceKm,omitempty"`
}

type District struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type City struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type Contact struct {
	ID           uint       `json:"id"`
	Type         string     `json:"type"`
	Price        string     `json:"price"`
	Contact      string     `json:"contact"`
	LastVerified *time.Time `json:"lastVerified"`
}

type facilityRow struct {
	ID           uint    `db:"id"`
	Category     string  `db:"category"`
	Name         string  `db:"name"`
	Address      string  `db:"address"`
	DistrictID   uint    `db:"district_id"`
	DistrictName string  `db:"district_name"`
	CityID       uint    `db:"city_id"`
	CityName     string  `db:"city_name"`
	Latitude     float64 `db:"latitude"`
	Longitude    float64 `db:"longitude"`
}

type contactRow struct {
	ID           uint       `db:"id"`
	Type         string     `db:"type"`
	Price        string     `db:"price"`
	Contact      string     `db:"contact"`
	LastVerified *time.Time `db:"last_verified"`
}

type contactTypeRow struct {
	FacilityID uint   `db:"facility_id"`
	Type       string `db:"type"`
}

type searchQuery struct {
	Query string `query:"query" validate:"max=100" san:"trim"`
}

type nearbyQuery struct {
	Category  string   `query:"category" validate:"required,oneof=faskes polisi damkar" san:"trim,lower"`
	Latitude  *float64 `query:"latitude" validate:"required,latitude"`
	Longitude *float64 `query:"longitude" validate:"required,longitude"`
}

type facilityListResponse struct {
	Success bool       `json:"success"`
	Data    []Facility `json:"data"`
	Total   int        `json:"total"`
}

type facilitySingleResponse struct {
	Success bool     `json:"success"`
	Data    Facility `json:"data"`
}

type facilityDetailResponse struct {
	Success  bool      `json:"success"`
	Facility Facility  `json:"facility"`
	Contact  []Contact `json:"contact"`
}