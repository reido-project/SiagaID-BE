package assistant

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"api/modules/facilities"

	"gitlab.com/Norvet/nvterr"
	"gitlab.com/Norvet/nvtlog"
)

type facilityFinder interface {
	Search(query string) ([]facilities.Facility, error)
	Nearby(category string, latitude, longitude float64) (*facilities.Facility, error)
	Detail(id uint) (*facilities.Facility, []facilities.Contact, error)
}

type service struct {
	repo   *repository
	finder facilityFinder
}

func newService(repo *repository, finder facilityFinder) *service {
	return &service{repo: repo, finder: finder}
}

func (s *service) chat(ctx context.Context, req *chatRequest) (*chatResponse, error) {
	reply, err := s.repo.generate(ctx, req.Message)
	if err != nil {
		return nil, err
	}

	var text strings.Builder
	var found []facilities.Facility
	seen := map[uint]bool{}
	searched := false
	var notes strings.Builder
	total := 0

	for _, p := range reply.Parts {
		call := p.FunctionCall
		if call == nil {
			if !p.Thought {
				text.WriteString(p.Text)
			}
			continue
		}

		searched = true
		nvtlog.Info(nil, fmt.Errorf("assistant: calling tool %s with arguments %+v", call.Name, call.Args))
		if a := &call.Args; call.Name == toolNearPlace {
			// tanpa koordinat yang masuk akal, jangan diam-diam pakai GPS user
			if a.Latitude == 0 || a.Longitude == 0 || math.Abs(a.Latitude) > 90 || math.Abs(a.Longitude) > 180 {
				return &chatResponse{Success: true, Message: "Saya tidak tahu letak " + a.Place + ". Sebutkan nama kecamatannya."}, nil
			}
			if _, err := fmt.Fprintf(&notes, "Jarak dihitung dari perkiraan titik %s.\n", a.Place); err != nil {
				return nil, err
			}
		}
		list, count, err := s.run(call, *req.Latitude, *req.Longitude)
		if err != nil && !errors.Is(err, nvterr.ErrNotFound) {
			return nil, err
		}
		total += count
		for _, f := range list {
			if !seen[f.ID] {
				seen[f.ID] = true
				found = append(found, f)
			}
		}
	}

	if !searched {
		return &chatResponse{Success: true, Message: text.String()}, nil
	}

	message, err := s.answer(found, total, notes.String())
	if err != nil {
		return nil, err
	}

	return &chatResponse{Success: true, Message: message, Facilities: found}, nil
}

func (s *service) run(call *functionCall, latitude, longitude float64) ([]facilities.Facility, int, error) {
	args := call.Args

	switch call.Name {
	case toolNearby, toolNearPlace:
		if call.Name == toolNearPlace {
			latitude, longitude = args.Latitude, args.Longitude
		}
		facility, err := s.finder.Nearby(strings.ToLower(args.Category), latitude, longitude)
		if err != nil {
			return nil, 0, err
		}
		return []facilities.Facility{*facility}, 1, nil

	case toolSearch:
		// query kosong akan mengembalikan seluruh isi tabel
		if strings.TrimSpace(args.Query) == "" {
			return nil, 0, nil
		}
		all, err := s.finder.Search(args.Query)
		if err != nil {
			return nil, 0, err
		}
		var list []facilities.Facility
		for _, f := range all {
			if args.Category == "" || strings.EqualFold(f.Category, args.Category) {
				list = append(list, f)
			}
		}
		return list[:min(len(list), maxResults)], len(list), nil
	}

	nvtlog.Warn(nil, fmt.Errorf("assistant: unknown tool: %s", call.Name))
	return nil, 0, nil
}

func (s *service) answer(found []facilities.Facility, total int, notes string) (string, error) {
	if len(found) == 0 {
		return "Maaf, layanan tersebut belum ada di data kami.\n\nDalam keadaan darurat, hubungi 112.", nil
	}

	var b strings.Builder
	b.WriteString("Berikut layanan yang ditemukan:\n\n")
	for i, f := range found {
		_, contacts, err := s.finder.Detail(f.ID)
		if err != nil {
			return "", err
		}

		if len(found) > 1 {
			if _, err := fmt.Fprintf(&b, "%d. ", i+1); err != nil {
				return "", err
			}
		}
		b.WriteString(f.Name + "\n")
		if f.DistanceKm != nil {
			km := strings.Replace(fmt.Sprintf("%.2f", *f.DistanceKm), ".", ",", 1)
			b.WriteString("Jarak: " + km + " km\n")
		}
		if len(contacts) == 0 {
			b.WriteString("Nomor kontak belum tersedia\n")
		}
		for _, c := range contacts {
			if _, err := fmt.Fprintf(&b, "%s: %s (%s", c.Type, localNumber(c.Contact), c.Price); err != nil {
				return "", err
			}
			if c.LastVerified != nil {
				if _, err := fmt.Fprintf(&b, ", diverifikasi %s", c.LastVerified.Format("02-01-2006")); err != nil {
					return "", err
				}
			}
			b.WriteString(")\n")
		}
		b.WriteString("\n")
	}

	if total > len(found) {
		if _, err := fmt.Fprintf(&b, "Menampilkan %d dari %d hasil. Sebutkan kecamatan atau nama yang lebih spesifik.\n", len(found), total); err != nil {
			return "", err
		}
	}
	if notes != "" {
		b.WriteString(notes + "\n")
	}
	b.WriteString("Dalam keadaan darurat, hubungi 112.")

	return b.String(), nil
}

// localNumber restores the leading 0 that mobile numbers lose when stored as numbers.
func localNumber(contact string) string {
	if strings.HasPrefix(contact, "8") && len(contact) >= 10 {
		return "0" + contact
	}
	return contact
}
