package load

type AllocUnit struct {
	ID    string
	Rated float64
}

type Allocation struct {
	UnitID string
	Share  float64
	Total  float64
}

func Allocate(units []AllocUnit, total float64) []Allocation {
	rows := make([]Allocation, 0, len(units))
	if total <= 0 || len(units) == 0 {
		return rows
	}
	var rated float64
	for _, u := range units {
		rated += u.Rated
	}
	for _, u := range units {
		share := total
		if rated > 0 {
			share = total * u.Rated / rated
		}
		rows = append(rows, Allocation{UnitID: u.ID, Share: share, Total: total})
	}
	return rows
}

func Utilization(allocations []Allocation) float64 {
	if len(allocations) == 0 {
		return 0
	}
	var share float64
	total := allocations[0].Total
	for _, a := range allocations {
		share += a.Share
	}
	if total <= 0 {
		return 0
	}
	return share / total
}

func SpareCapacity(allocations []Allocation, capacity float64) float64 {
	used := Utilization(allocations) * capacity
	spare := capacity - used
	if spare < 0 {
		return 0
	}
	return spare
}
