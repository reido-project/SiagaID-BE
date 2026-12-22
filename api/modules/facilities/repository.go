package facilities

import (
	"strings"
	"time"

	"github.com/doug-martin/goqu/v9"
)

type repository struct {
	db *goqu.Database
}

func newRepository(db *goqu.Database) *repository {
	return &repository{db: db}
}

func (r *repository) baseFacilityQuery() *goqu.SelectDataset {
	return r.db.
		From(goqu.T(facilitiesTable).As("f")).
		Join(
			goqu.T(districtsTable).As("d"),
			goqu.On(goqu.I("f."+facilityDistrictIDCol).Eq(goqu.I("d."+idCol))),
		).
		Join(
			goqu.T(citiesTable).As("c"),
			goqu.On(goqu.I("d."+districtCityIDCol).Eq(goqu.I("c."+idCol))),
		).
		Select(
			goqu.I("f."+idCol),
			goqu.I("f."+facilityCategoryCol),
			goqu.I("f."+nameCol),
			goqu.I("f."+facilityAddressCol),
			goqu.I("d."+idCol).As("district_id"),
			goqu.I("d."+nameCol).As("district_name"),
			goqu.I("c."+idCol).As("city_id"),
			goqu.I("c."+nameCol).As("city_name"),
			goqu.I("f."+facilityLatitudeCol),
			goqu.I("f."+facilityLongitudeCol),
		)
}

func (r *repository) search(tokens []string) ([]facilityRow, error) {
	dataset := r.baseFacilityQuery()

	for _, token := range tokens {
		pattern := "%" + escapeLike(token) + "%"
		dataset = dataset.Where(
			goqu.Or(
				goqu.L("? ILIKE ? ESCAPE '!'", goqu.I("f."+nameCol), pattern),
				goqu.L("? ILIKE ? ESCAPE '!'", goqu.I("f."+facilityAddressCol), pattern),
				goqu.L("? ILIKE ? ESCAPE '!'", goqu.I("d."+nameCol), pattern),
				goqu.L("? ILIKE ? ESCAPE '!'", goqu.I("d."+slugCol), pattern),
				goqu.L("? ILIKE ? ESCAPE '!'", goqu.I("c."+nameCol), pattern),
				goqu.L("? ILIKE ? ESCAPE '!'", goqu.I("c."+slugCol), pattern),
			),
		)
	}

	var rows []facilityRow
	err := dataset.
		Order(goqu.I("f." + idCol).Asc()).
		Prepared(true).
		ScanStructs(&rows)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (r *repository) findByCategory(category string) ([]facilityRow, error) {
	var rows []facilityRow
	err := r.baseFacilityQuery().
		Where(goqu.I("f." + facilityCategoryCol).Eq(category)).
		Prepared(true).
		ScanStructs(&rows)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (r *repository) findByID(id uint) (*facilityRow, error) {
	var row facilityRow
	found, err := r.baseFacilityQuery().
		Where(goqu.I("f." + idCol).Eq(id)).
		Prepared(true).
		ScanStruct(&row)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}

	return &row, nil
}

func (r *repository) findContactTypesByFacilityIDs(facilityIDs []uint) (map[uint][]string, error) {
	result := make(map[uint][]string, len(facilityIDs))
	if len(facilityIDs) == 0 {
		return result, nil
	}

	var rows []contactTypeRow
	err := r.db.
		From(goqu.T(contactToFacilityTable).As("cf")).
		Join(
			goqu.T(contactsTable).As("ct"),
			goqu.On(goqu.I("cf."+cfContactIDCol).Eq(goqu.I("ct."+idCol))),
		).
		Select(
			goqu.I("cf."+cfFacilityIDCol).As("facility_id"),
			goqu.I("ct."+contactTypeCol).As("type"),
		).
		Distinct().
		Where(goqu.I("cf." + cfFacilityIDCol).In(facilityIDs)).
		Order(
			goqu.I("cf."+cfFacilityIDCol).Asc(),
			goqu.I("ct."+contactTypeCol).Asc(),
		).
		Prepared(true).
		ScanStructs(&rows)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		result[row.FacilityID] = append(result[row.FacilityID], row.Type)
	}

	return result, nil
}

func (r *repository) findContactsByFacilityID(facilityID uint) ([]Contact, error) {
	var rows []contactRow
	err := r.db.
		From(goqu.T(contactsTable).As("ct")).
		Join(
			goqu.T(contactToFacilityTable).As("cf"),
			goqu.On(goqu.I("cf."+cfContactIDCol).Eq(goqu.I("ct."+idCol))),
		).
		Select(
			goqu.I("ct."+idCol),
			goqu.I("ct."+contactTypeCol),
			goqu.I("ct."+contactPriceCol),
			goqu.I("ct."+contactValueCol),
			goqu.I("ct."+contactLastVerifiedCol),
		).
		Where(goqu.I("cf." + cfFacilityIDCol).Eq(facilityID)).
		Order(goqu.I("ct." + idCol).Asc()).
		Prepared(true).
		ScanStructs(&rows)
	if err != nil {
		return nil, err
	}

	contacts := make([]Contact, 0, len(rows))
	for _, row := range rows {
		var lastVerified *time.Time
		if row.LastVerified != nil {
			t := row.LastVerified.UTC()
			lastVerified = &t
		}

		contacts = append(contacts, Contact{
			ID:           row.ID,
			Type:         row.Type,
			Price:        row.Price,
			Contact:      row.Contact,
			LastVerified: lastVerified,
		})
	}

	return contacts, nil
}

func escapeLike(s string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s)
}