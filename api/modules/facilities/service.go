package facilities

import (
	"math"
	"strings"

	"gitlab.com/Norvet/nvterr"
)

const earthRadiusKm = 6371.0

type service struct {
	repo *repository
}

func newService(repo *repository) *service {
	return &service{repo: repo}
}

func (s *service) search(req *searchQuery) (*facilityListResponse, error) {
	normalized := strings.ReplaceAll(strings.ToLower(req.Query), "-", " ")
	tokens := strings.Fields(normalized)

	rows, err := s.repo.search(tokens)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return &facilityListResponse{
			Success: true,
			Data:    []Facility{},
			Total:   0,
		}, nil
	}

	ids := make([]uint, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}

	contactTypesMap, err := s.repo.findContactTypesByFacilityIDs(ids)
	if err != nil {
		return nil, err
	}

	data := make([]Facility, 0, len(rows))
	for _, row := range rows {
		data = append(data, toFacility(row, contactTypesMap[row.ID], nil))
	}

	return &facilityListResponse{
		Success: true,
		Data:    data,
		Total:   len(data),
	}, nil
}

func (s *service) nearby(req *nearbyQuery) (*facilitySingleResponse, error) {
	category, ok := categoryEnumMap[req.Category]
	if !ok {
		return nil, nvterr.ErrBadRequest
	}

	rows, err := s.repo.findByCategory(category)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return nil, nvterr.ErrNotFound
	}

	nearestRow := rows[0]
	minDist := haversineKm(*req.Latitude, *req.Longitude, nearestRow.Latitude, nearestRow.Longitude)

	for _, row := range rows[1:] {
		dist := haversineKm(*req.Latitude, *req.Longitude, row.Latitude, row.Longitude)
		if dist < minDist {
			minDist = dist
			nearestRow = row
		}
	}

	contactTypesMap, err := s.repo.findContactTypesByFacilityIDs([]uint{nearestRow.ID})
	if err != nil {
		return nil, err
	}

	roundedDist := math.Round(minDist*100) / 100

	return &facilitySingleResponse{
		Success: true,
		Data:    toFacility(nearestRow, contactTypesMap[nearestRow.ID], &roundedDist),
	}, nil
}

func (s *service) detail(id uint) (*facilityDetailResponse, error) {
	row, err := s.repo.findByID(id)
	if err != nil {
		return nil, err
	}

	if row == nil {
		return nil, nvterr.ErrNotFound
	}

	contacts, err := s.repo.findContactsByFacilityID(row.ID)
	if err != nil {
		return nil, err
	}

	return &facilityDetailResponse{
		Success:  true,
		Facility: toFacility(*row, extractContactTypes(contacts), nil),
		Contact:  contacts,
	}, nil
}

func toFacility(row facilityRow, contactTypes []string, distanceKm *float64) Facility {
	if contactTypes == nil {
		contactTypes = []string{}
	}

	return Facility{
		ID:       row.ID,
		Category: row.Category,
		Name:     row.Name,
		Address:  row.Address,
		District: District{
			ID:   row.DistrictID,
			Name: row.DistrictName,
		},
		City: City{
			ID:   row.CityID,
			Name: row.CityName,
		},
		ContactTypes: contactTypes,
		Latitude:     row.Latitude,
		Longitude:    row.Longitude,
		DistanceKm:   distanceKm,
	}
}

func extractContactTypes(contacts []Contact) []string {
	seen := make(map[string]struct{}, len(contacts))
	types := make([]string, 0, len(contacts))

	for _, c := range contacts {
		if _, exists := seen[c.Type]; !exists {
			seen[c.Type] = struct{}{}
			types = append(types, c.Type)
		}
	}

	return types
}

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0
	radLat1 := lat1 * math.Pi / 180.0
	radLat2 := lat2 * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(radLat1)*math.Cos(radLat2)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}