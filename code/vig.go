// Author: Amer Karim
package main

import (
	"fmt"
	"strings"
	"unicode"
)

func vig(t, k string, d int) string {
	var o strings.Builder
	j := 0
	for _, ch := range t {
		if unicode.IsLetter(ch) {
			b := 'a'
			if unicode.IsUpper(ch) {
				b = 'A'
			}
			s := (int(unicode.ToUpper(rune(k[j%len(k)]))) - 65) * d
			o.WriteRune(rune(((int(ch-b)+s)%26+26)%26) + b)
			j++
		} else {
			o.WriteRune(ch)
		}
	}
	return o.String()
}

func main() {
	m := "Every day with you feels like the best day of my life."
	e := vig(m, "HEART", 1)
	fmt.Println(e)
	fmt.Println(vig(e, "HEART", -1) == m)
}
