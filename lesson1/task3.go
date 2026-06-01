package lesson1

import (
	"fmt"
	"unicode/utf8"
)

func Task3() {
	Runes()
}

func Runes() {
	s := "abracadabra 世界"
	fmt.Println("length", len(s))                         // 18 - кол-во байт
	fmt.Println("real length", utf8.RuneCountInString(s)) // 14 - кол-во символов
	for i, c := range s {
		fmt.Printf("Position %d of '%s'\n", i, string(c)) // 1..12, 15 - "перескок"  связан с тем, что 世 занимает байт
	}
	fmt.Println(s[1], string(s[1])) // так тоже можно, выведет число (byte) и символ
	// s[1] = 'c'                   // а вот так нельзя, не скомпилируется, потому что строки иммутабельны

	// изменить строку напрямую нельзя, но можно преобразовать ее в слайс рун
	runes := []rune(s)
	runes[1] = 'c'
	fmt.Println(string(runes))

	// разные виды кавычек
	fmt.Println("Line1\nLine2") // Две строки
	fmt.Println('A')            // 65 (код символа)
	fmt.Println(`Line1\nLine2`) // Буквально "Line1\nLine2"

}
