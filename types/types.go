package types

type Person struct {
	Name      string   `json:"name"`
	BirthYear string   `json:"birth_year"`
	EyeColor  string   `json:"eye_color"`
	Gender    string   `json:"gender"`
	HairColor string   `json:"hair_color"`
	Height    string   `json:"height"`
	Mass      string   `json:"mass"`
	SkinColor string   `json:"skin_color"`
	HomeWorld string   `json:"home_world"`
	Films     []string `json:"films"`
	Species   []string `json:"species"`
	StarShips []string `json:"star_ships"`
	Vehicles  []string `json:"vehicles"`
	URL       string   `json:"url"`
	Created   string   `json:"created"`
	Edited    string   `json:"edited"`
}
