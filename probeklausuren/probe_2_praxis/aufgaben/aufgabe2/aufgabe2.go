package aufgabe2

import "slices"

/* AUFGABENSTELLUNG: Vervollständigen Sie unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// FilterDigits erwartet einen String s und liefert einen String zurück,
// der aus s entsteht, indem alle Ziffern entfernt werden.
// Alle anderen Zeichen sollen unverändert bleiben.
func FilterDigits(s string) string {
	result := ""
	digit := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	for i := range s {
		if !slices.Contains(digit, s[i:i+1]) {
			result += s[i : i+1]
		}
	}
	return result
}
