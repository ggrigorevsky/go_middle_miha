package main

import (
	"fmt"
)

func main() {
	text := "Текст для шифра"
	r := []rune(text)
	for i := 0; i < len(r); i++ {
		switch {
		case r[i] >= 1040 && r[i] <= 1068 || r[i] >= 1072 && r[i] <= 1100:
			r[i] = r[i] + 3
		case r[i] >= 1069 && r[i] <= 1071 || r[i] >= 1101 && r[i] <= 1103:
			r[i] = r[i] - 29
		}
	}
	fmt.Println(string(r))
}
