package domain

type Specifications struct {
	Color      string  `json:"color"`
	Weight     float64 `json:"weight"`
	WeightUnit string  `json:"weight_unit"`
}
type Product struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	ImageURL       string         `json:"image_url"`
	Description    string         `json:"description"`
	Price          float64        `json:"price"`
	Rating         float64        `json:"rating"`
	Specifications Specifications `json:"specifications"`
}
