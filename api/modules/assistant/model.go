package assistant

import "api/modules/facilities"

type request struct {
	message   string
	latitude  float32
	longitude float32
}

type response struct {
	message    string
	facilities []facilities.Facility
}
