package aufgabe3

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountPalindromes erwartet eine Liste von Strings.
// CountPalindromes liefert die Anzahl der Palindrome in der Liste,
// also der Strings, die vorwärts und rückwärts gelesen gleich sind.
// Groß- und Kleinschreibung wird dabei unterschieden.
// Der leere String gilt ebenfalls als Palindrom.
func CountPalindromes(list []string) int {
	result := 0

	// Den string el umdrehen, damit man ihn vergleichen kann.

	for _, el := range list {
		el_rev := ""
		for i := range el {
			el_rev += string(el[len(el)-1-i])
		}
		//wenn el ein Palindrom ist,...
		if el == el_rev {
			result++

		}
	}

	return result
}
