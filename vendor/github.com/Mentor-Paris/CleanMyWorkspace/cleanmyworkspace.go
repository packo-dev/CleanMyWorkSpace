package CleanMyWorkspace

import (
	"strings"
)

// GenererateWorkSpace parse la représentation textuelle fournie et retourne
// un pointeur vers [][]*string correspondant au souk.
func GenererateWorkSpace() *[][]*string {
	raw := `|nil|Emballage de fast-food|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|Canette de soda|Goblet|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|
|nil|nil|Canette de soda|nil|Paquet de confiserie|nil|nil|Goblet|nil|nil|Paquet de confiserie|nil|nil|nil|nil|nil|Emballage de fast-food|nil|Goblet|nil|Goblet|nil|nil|Goblet|nil|Paquet de confiserie|Emballage de fast-food|nil|nil|nil|nil|nil|nil|nil|nil|
|nil|nil|nil|Goblet|Mouchoir en papier|nil|nil|nil|Papier de brouillon|nil|Mouchoir en papier|nil|nil|nil|nil|nil|Reste de nuggets|nil|nil|nil|nil|nil|Canette de soda|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|
|Papier de brouillon|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|nil|Canette de soda|Paquet de confiserie|nil|nil|Goblet|Goblet|nil|Emballage de fast-food|nil|nil|nil|nil|Emballage de sandwich|Mouchoir en papier|nil|nil|nil|nil|Mouchoir en papier|nil|nil|
|nil|nil|nil|nil|Emballage de sandwich|nil|nil|nil|nil|nil|nil|Canette de soda|nil|Paquet de confiserie|nil|Goblet|nil|nil|nil|nil|nil|nil|nil|Reste de nuggets|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Emballage de fast-food|
|nil|nil|nil|nil|Reste de nuggets|nil|nil|Paquet de confiserie|nil|nil|nil|nil|Emballage de fast-food|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Emballage de fast-food|nil|nil|
|nil|Emballage de sandwich|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|nil|nil|Emballage de fast-food|nil|nil|nil|nil|nil|Mouchoir en papier|nil|Reste de nuggets|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Papier de brouillon|nil|nil|
|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Papier de brouillon|nil|nil|Reste de nuggets|nil|nil|nil|nil|Paquet de confiserie|Papier de brouillon|nil|nil|nil|nil|
|nil|Canette de soda|nil|Papier de brouillon|nil|nil|Emballage de sandwich|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|Papier de brouillon|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|
|nil|nil|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|nil|nil|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|Papier de brouillon|nil|Mouchoir en papier|nil|nil|
|nil|nil|nil|nil|nil|nil|nil|Emballage de fast-food|nil|nil|nil|nil|Papier de brouillon|nil|nil|nil|nil|Paquet de confiserie|nil|nil|nil|nil|nil|nil|nil|nil|Reste de nuggets|nil|nil|Mouchoir en papier|Reste de nuggets|Emballage de sandwich|nil|nil|nil|
|nil|Reste de nuggets|Reste de nuggets|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|Goblet|nil|nil|nil|nil|nil|nil|nil|nil|Emballage de sandwich|nil|Emballage de sandwich|Paquet de confiserie|nil|nil|nil|nil|nil|
|nil|nil|nil|nil|nil|Papier de brouillon|Canette de soda|nil|nil|nil|nil|Goblet|Papier de brouillon|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|nil|nil|nil|
|nil|nil|nil|Emballage de sandwich|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Emballage de fast-food|nil|nil|nil|nil|nil|Goblet|nil|nil|nil|nil|nil|nil|Reste de nuggets|Paquet de confiserie|nil|
|nil|nil|nil|Canette de soda|nil|nil|Emballage de sandwich|nil|nil|nil|Reste de nuggets|nil|nil|nil|nil|nil|Goblet|Reste de nuggets|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Reste de nuggets|Papier de brouillon|nil|nil|nil|
|nil|Reste de nuggets|nil|nil|nil|nil|nil|nil|nil|Emballage de sandwich|Reste de nuggets|Paquet de confiserie|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Emballage de sandwich|Goblet|Mouchoir en papier|Canette de soda|nil|nil|nil|
|nil|nil|Reste de nuggets|Goblet|nil|nil|nil|Paquet de confiserie|Goblet|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|Goblet|Emballage de sandwich|Canette de soda|nil|nil|nil|Reste de nuggets|nil|nil|nil|Emballage de sandwich|
|nil|nil|Papier de brouillon|nil|nil|Goblet|nil|nil|nil|nil|Canette de soda|nil|nil|nil|Reste de nuggets|nil|Canette de soda|nil|nil|Emballage de sandwich|nil|Papier de brouillon|nil|nil|nil|nil|nil|nil|Reste de nuggets|nil|nil|nil|nil|nil|nil|
|nil|nil|nil|nil|nil|nil|nil|nil|nil|Canette de soda|nil|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|nil|Emballage de sandwich|nil|Emballage de fast-food|nil|nil|Emballage de fast-food|nil|nil|nil|Goblet|nil|nil|nil|Canette de soda|nil|
|nil|nil|nil|nil|nil|Paquet de confiserie|nil|Emballage de fast-food|Papier de brouillon|nil|nil|Reste de nuggets|nil|Mouchoir en papier|nil|nil|nil|nil|nil|Paquet de confiserie|Papier de brouillon|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|nil|nil|
|nil|nil|nil|nil|Emballage de sandwich|Papier de brouillon|nil|nil|nil|nil|nil|nil|nil|nil|nil|Paquet de confiserie|Reste de nuggets|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|Papier de brouillon|nil|Papier de brouillon|nil|nil|Papier de brouillon|Goblet|nil|nil|nil|
|Canette de soda|nil|nil|Goblet|nil|nil|nil|nil|Canette de soda|nil|nil|nil|Mouchoir en papier|nil|Reste de nuggets|Goblet|nil|nil|Canette de soda|Paquet de confiserie|nil|nil|nil|nil|Papier de brouillon|Mouchoir en papier|nil|nil|nil|nil|nil|nil|nil|nil|Reste de nuggets|
|nil|nil|nil|nil|nil|Emballage de fast-food|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|Reste de nuggets|nil|nil|nil|nil|nil|Emballage de fast-food|Emballage de sandwich|Reste de nuggets|Emballage de sandwich|nil|nil|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|Paquet de confiserie|
|Papier de brouillon|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Papier de brouillon|Canette de soda|nil|nil|Goblet|nil|nil|Papier de brouillon|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|Goblet|nil|nil|nil|nil|Emballage de sandwich|nil|
|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Emballage de fast-food|nil|nil|nil|nil|Emballage de sandwich|nil|nil|nil|nil|nil|Papier de brouillon|Canette de soda|Goblet|Canette de soda|nil|nil|nil|nil|Mouchoir en papier|Paquet de confiserie|nil|
|nil|nil|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Emballage de sandwich|nil|nil|nil|nil|nil|Emballage de sandwich|Emballage de sandwich|nil|Goblet|nil|nil|
|nil|nil|nil|nil|nil|Emballage de sandwich|Emballage de sandwich|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Goblet|nil|nil|nil|nil|nil|nil|
|Emballage de sandwich|nil|nil|nil|Papier de brouillon|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Emballage de sandwich|nil|nil|nil|nil|nil|Paquet de confiserie|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|
|nil|nil|nil|nil|Emballage de fast-food|nil|Emballage de fast-food|nil|Reste de nuggets|nil|Paquet de confiserie|nil|nil|Paquet de confiserie|nil|nil|nil|Paquet de confiserie|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|
|nil|nil|Papier de brouillon|nil|nil|nil|Papier de brouillon|nil|nil|Goblet|nil|nil|nil|Goblet|Goblet|nil|nil|nil|nil|nil|Emballage de sandwich|nil|Goblet|nil|nil|Emballage de sandwich|Canette de soda|nil|nil|Paquet de confiserie|nil|nil|nil|Reste de nuggets|nil|
|nil|nil|nil|nil|nil|nil|nil|Goblet|nil|nil|nil|nil|nil|Reste de nuggets|nil|Emballage de sandwich|Papier de brouillon|Emballage de sandwich|nil|nil|nil|nil|Emballage de fast-food|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|nil|
|Reste de nuggets|nil|nil|nil|Papier de brouillon|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|nil|Emballage de sandwich|Mouchoir en papier|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|Emballage de fast-food|Paquet de confiserie|nil|nil|nil|
|nil|nil|nil|Goblet|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Canette de soda|nil|Paquet de confiserie|nil|nil|Reste de nuggets|Emballage de sandwich|nil|nil|nil|Papier de brouillon|nil|
|Canette de soda|nil|nil|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|nil|nil|Paquet de confiserie|Reste de nuggets|nil|nil|nil|nil|nil|nil|nil|Emballage de sandwich|nil|nil|nil|nil|Emballage de fast-food|Papier de brouillon|nil|nil|nil|nil|nil|nil|
|nil|nil|nil|nil|Reste de nuggets|nil|Papier de brouillon|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|nil|nil|nil|Papier de brouillon|nil|nil|nil|nil|Reste de nuggets|nil|Reste de nuggets|Paquet de confiserie|nil|nil|nil|nil|nil|
|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|nil|Emballage de sandwich|nil|Papier de brouillon|nil|nil|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|Reste de nuggets|nil|nil|nil|Goblet|
|Canette de soda|nil|Paquet de confiserie|nil|Emballage de fast-food|Papier de brouillon|nil|nil|Goblet|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|nil|Paquet de confiserie|nil|nil|nil|nil|Emballage de fast-food|nil|Paquet de confiserie|Goblet|
|Reste de nuggets|nil|nil|nil|nil|nil|nil|nil|Mouchoir en papier|nil|nil|nil|Canette de soda|Mouchoir en papier|nil|nil|nil|nil|Emballage de sandwich|nil|nil|Mouchoir en papier|nil|nil|nil|nil|nil|nil|nil|nil|Emballage de fast-food|Canette de soda|nil|nil|nil| `

	lines := strings.Split(raw, "\n")
	var ws [][]*string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		// parts[0] is empty due to leading |
		var row []*string
		for i := 1; i < len(parts)-1; i++ {
			cell := strings.TrimSpace(parts[i])
			if cell == "nil" || cell == "" {
				row = append(row, nil)
			} else {
				// create a new string for each cell to avoid pointer aliasing
				s := cell
				row = append(row, &s)
			}
		}
		ws = append(ws, row)
	}
	return &ws
}
