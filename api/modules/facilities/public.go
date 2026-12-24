package facilities

import "github.com/doug-martin/goqu/v9"

// API adalah pintu masuk facilities untuk module lain.
type API struct {
	service *service
}

func NewAPI(db *goqu.Database) *API {
	return &API{service: newService(newRepository(db))}
}

func (a *API) Search(query string) ([]Facility, error) {
	response, err := a.service.search(&searchQuery{Query: query})
	if err != nil {
		return nil, err
	}

	return response.Data, nil
}

func (a *API) Nearby(category string, latitude, longitude float64) (*Facility, error) {
	response, err := a.service.nearby(&nearbyQuery{
		Category:  category,
		Latitude:  &latitude,
		Longitude: &longitude,
	})
	if err != nil {
		return nil, err
	}

	return &response.Data, nil
}

func (a *API) Detail(id uint) (*Facility, []Contact, error) {
	response, err := a.service.detail(id)
	if err != nil {
		return nil, nil, err
	}

	return &response.Facility, response.Contact, nil
}
