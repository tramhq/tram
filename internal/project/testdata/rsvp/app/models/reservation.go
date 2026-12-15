package models

import "github.com/tramhq/tram/db"

func (p ReservationParams) Validate() error {
	if p.Seats < 1 || p.Seats > 4 {
		return db.Invalid("Reserve between one and four seats.")
	}
	return nil
}

func (r Reservation) Published() string {
	return r.CreatedAt.UTC().Format("2 Jan 2006, 15:04 UTC")
}
