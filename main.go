// L1.8 — установка бита в числе
package main

import "fmt"

// Ставится бит в 1
func setBit(n int64, i uint) int64 {
	return n | (1 << i)
}

// Ставится бит в 0 (AND NOT)
func clearBit(n int64, i uint) int64 {
	return n &^ (1 << i)
}

// Универсальная функция (в зависимости от b ставим 1 или 0)
func setBitTo(n int64, i uint, b bool) int64 {
	if b {
		return setBit(n, i)
	}
	return clearBit(n, i)
}

func main() {
	var n int64 = 5   // 0101
	var i uint = 0    // индекс бита
	bitValue := false // false - 0, true - 1

	fmt.Printf("before: %064b (%d)\n", n, n)
	n = setBitTo(n, i, bitValue)
	fmt.Printf("after : %064b (%d)\n", n, n)
}
