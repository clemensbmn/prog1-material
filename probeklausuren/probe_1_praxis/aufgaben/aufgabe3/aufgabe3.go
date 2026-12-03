package aufgabe3

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
ZUSATZBEDINGUNG: Die Funktion muss rekursiv sein.
//*/
//
////*MEIN VERSUCH*
//// LongestOddRun erwartet eine Liste von Zahlen und liefert die Länge der
//// längsten Folge direkt aufeinanderfolgender ungerader Zahlen.
//func LongestOddRun(list []int) int {
//	count := 0
//	for pos, val := range list {
//		if pos == 0 {
//			if val%2 == 1 {
//				count = 1
//			}
//
//		} else if val%2 == 1 {
//			if list[pos-1]%2 == 1 {
//				count = count + 1
//			}
//
//		} else {
//
//		}
//	}
//	return count
//}

func LongestOddRun(list []int) int {
	longest, current := 0, 0
	for _, n := range list {
		if n%2 != 0 {
			current++
			if current > longest {
				longest = current
			}
		} else {
			current = 0
		}
	}
	return longest
}
