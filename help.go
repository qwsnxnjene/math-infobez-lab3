package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

// readLine печатает приглашение и читает строку с клавиатуры
func readLine(prompt string) string {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		fmt.Println()
		os.Exit(0) // ввод закончился
	}
	return strings.TrimSpace(line)
}

// readInt читает целое число (пока не введут нормально)
func readInt(prompt string) int {
	for {
		x, err := strconv.Atoi(readLine(prompt))
		if err == nil {
			return x
		}
		fmt.Println("  Нужно целое число, попробуйте ещё раз.")
	}
}

// parseInts достаёт из строки числа, всё остальное считается разделителем
func parseInts(s string) []int {
	var res []int
	parts := strings.FieldsFunc(s, func(r rune) bool { return r < '0' || r > '9' })
	for _, p := range parts {
		x, _ := strconv.Atoi(p)
		res = append(res, x)
	}
	return res
}

// parseBits достаёт из строки нули и единицы
func parseBits(s string) []int {
	var bits []int
	for _, ch := range s {
		if ch == '0' {
			bits = append(bits, 0)
		} else if ch == '1' {
			bits = append(bits, 1)
		}
	}
	return bits
}

// parity - чётность числа единичных бит.
// parity(a & x) это скалярное произведение a*x по модулю 2
func parity(x int) int {
	p := 0
	for x > 0 {
		p ^= x & 1
		x >>= 1
	}
	return p
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func contains(list []int, x int) bool {
	for _, v := range list {
		if v == x {
			return true
		}
	}
	return false
}
