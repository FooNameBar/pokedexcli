package pokeapi

type Resource struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type LocationAreas struct {
	Count    int        `json:"count"`
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	Results  []Resource `json:"results"`
}

type LocationAreaInfo struct {
	Id                     int                `json:"id"`
	Name                   string             `json:"name"`
	Game_index             int                `json:"game_index"`
	Encounter_method_rates []map[string]any   `json:"encounter_method_rates"`
	Location               Resource           `json:"location"`
	Names                  []map[string]any   `json:"names"`
	Pokemon_encounters     []PokemenEncounter `json:"pokemon_encounters"`
}

type PokemenEncounter struct {
	Pokemon         Resource         `json:"pokemon"`
	Version_details []map[string]any `json:"version_details"`
}

type Pokemon struct {
	Id                       int              `json:"id"`
	Name                     string           `json:"name"`
	Base_experience          int              `json:"base_experience"`
	Height                   int              `json:"height"`
	Is_default               bool             `json:"is_default"`
	Order                    int              `json:"order"`
	Weight                   int              `json:"weight"`
	Abilities                []map[string]any `json:"abilities"`
	Forms                    []map[string]any `json:"forms"`
	Game_indices             []map[string]any `json:"game_indices"`
	Held_items               []map[string]any `json:"held_items"`
	Location_area_encounters string           `json:"location_area_encounters"`
	Moves                    []map[string]any `json:"moves"`
	Species                  map[string]any   `json:"species"`
	Sprites                  map[string]any `json:"sprites"`
	Cries                    map[string]any   `json:"cries"`
	Stats                    []PokemonStats   `json:"stats"`
	Types                    []PokemonTypes   `json:"types"`
	Past_types               []map[string]any `json:"past_types"`
	Past_abilities           []map[string]any `json:"past_abilities"`
}

type PokemonTypes struct {
	Slot int      `json:"slot"`
	Type Resource `json:"Type"`
}

type PokemonStats struct {
	Base_stat int      `json:"base_stat"`
	Effort    int      `json:"effort"`
	Stat      Resource `json:"stat"`
}
