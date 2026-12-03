package aufgabe1

import "strings"

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ShortestAbc erwartet eine Liste von Strings und liefert
// das kürzeste Element, das mit der Buchstabenfolge "abc" beginnt.
// Liefert den leeren String, falls es kein solches Element gibt.
func ShortestAbc(list []string) string {
	shortest := -1
	for pos, val := range list {
		if strings.HasPrefix(val, "abc") {
			if shortest == -1 || len(val) < len(list[shortest]) {
				shortest = pos
			}
		}
	}
	if shortest != -1 {
		return list[shortest]

	}
	return ""
}
