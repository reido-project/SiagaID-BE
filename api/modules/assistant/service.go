package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"api/modules/facilities"
)

type facilityFinder interface {
	Search(query string) ([]facilities.Facility, error)
	Nearby(category string, latitude, longitude float64) (*facilities.Facility, error)
	Detail(id uint) (*facilities.Facility, []facilities.Contact, error)
	Districts(city string) ([]string, error)
}

type service struct {
	repo   *repository
	finder facilityFinder
}

func newService(repo *repository, finder facilityFinder) *service {
	return &service{repo: repo, finder: finder}
}

func (s *service) chat(ctx context.Context, req *chatRequest) (*chatResponse, error) {
	first, err := json.Marshal(map[string]string{"text": req.Message})
	if err != nil {
		return nil, err
	}

	history := []content{{Role: "user", Parts: []json.RawMessage{first}}}
	var found []facilities.Facility
	seen := map[uint]bool{}

	for range maxSteps {
		reply, err := s.repo.generate(ctx, history)
		if err != nil {
			return nil, err
		}

		var text strings.Builder
		var results []json.RawMessage

		for _, raw := range reply.Parts {
			var p part
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, err
			}

			call := p.FunctionCall
			if call == nil {
				if !p.Thought {
					text.WriteString(p.Text)
				}
				continue
			}

			output := map[string]any{}
			result, list, err := s.run(call, *req.Latitude, *req.Longitude)
			if err != nil {
				// detail error cukup di log, jangan sampai bocor ke user lewat AI
				log.Printf("assistant: tool %s: %v", call.Name, err)
				output["error"] = "data tidak ditemukan atau gagal diambil"
			} else {
				output["result"] = result
			}
			for _, f := range list {
				if !seen[f.ID] {
					seen[f.ID] = true
					found = append(found, f)
				}
			}

			functionResponse := map[string]any{"name": call.Name, "response": output}
			if call.ID != "" {
				functionResponse["id"] = call.ID
			}
			data, err := json.Marshal(map[string]any{"functionResponse": functionResponse})
			if err != nil {
				return nil, err
			}
			results = append(results, data)
		}

		if len(results) == 0 {
			return &chatResponse{Success: true, Message: text.String(), Facilities: found}, nil
		}

		// balasan model dikirim balik utuh, termasuk thoughtSignature
		history = append(history, reply, content{Role: "user", Parts: results})
	}

	return nil, errors.New("assistant: terlalu banyak pemanggilan tool")
}

// run mengembalikan hasil untuk AI dan daftar fasilitas untuk response.
func (s *service) run(call *functionCall, latitude, longitude float64) (any, []facilities.Facility, error) {
	args := call.Args

	switch call.Name {
	case toolNearby:
		facility, err := s.finder.Nearby(strings.ToLower(args.Category), latitude, longitude)
		if err != nil {
			return nil, nil, err
		}
		return facility, []facilities.Facility{*facility}, nil

	case toolSearch:
		// query kosong akan mengembalikan seluruh isi tabel
		if strings.TrimSpace(args.Query) == "" {
			return nil, nil, errors.New("query kosong")
		}
		all, err := s.finder.Search(args.Query)
		if err != nil {
			return nil, nil, err
		}
		var list []facilities.Facility
		for _, f := range all {
			if args.Category == "" || strings.EqualFold(f.Category, args.Category) {
				list = append(list, f)
			}
		}
		total := len(list)
		list = list[:min(total, maxResults)]
		return map[string]any{"data": list, "total": total}, list, nil

	case toolDetail:
		facility, contacts, err := s.finder.Detail(args.ID)
		if err != nil {
			return nil, nil, err
		}
		return map[string]any{"facility": facility, "contact": contacts}, []facilities.Facility{*facility}, nil

	case toolDistricts:
		if strings.TrimSpace(args.City) == "" {
			return nil, nil, errors.New("city kosong")
		}
		names, err := s.finder.Districts(args.City)
		return names, nil, err
	}

	return nil, nil, fmt.Errorf("tool tidak dikenal: %s", call.Name)
}
