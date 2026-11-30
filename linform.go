package main

import "fmt"

// Линейная форма над F2 хранится как число-маска:
//   биты 0..7   это x0..x7 (входной блок, x0..x3 левая половина, x4..x7 правая),
//   биты 8..11  это k0..k3 (ключ),
//   бит 12      это константа 1.
// Сложение форм это обычный XOR масок.

const constBit = 1 << 12

func xBit(i int) int { return 1 << i }
func kBit(j int) int { return 1 << (8 + j) }

// formF - функция Фейстеля для ПРИБЛИЖЁННОГО s-бокса, посчитанная символьно:
// на вход четыре формы (биты L), на выход четыре формы (биты f(L)).
func formF(L [4]int, aps []approx, P []int) [4]int {
	var z [4]int
	for j, ap := range aps {
		v := 0
		if ap.c == 1 {
			v = constBit
		}
		for i := 0; i < 4; i++ {
			if (ap.a>>(3-i))&1 == 1 {
				v ^= L[i] // Yj = сумма тех Xi, где в маске a стоит 1
			}
		}
		z[j] = v ^ kBit(j) // сложение с ключом
	}
	var out [4]int
	for i := 0; i < 4; i++ {
		out[i] = z[P[i]] // перестановка
	}
	return out
}

// twoRounds возвращает u0..u3: левую половину после двух раундов
// (это правая половина результата третьего раунда), выраженную через x0..x7 и k0..k3.
// Это и есть система (3.2).
func twoRounds(aps []approx, P []int) [4]int {
	var L, R [4]int
	for i := 0; i < 4; i++ {
		L[i] = xBit(i)
		R[i] = xBit(4 + i)
	}
	f1 := formF(L, aps, P)
	var L2 [4]int
	for i := 0; i < 4; i++ {
		L2[i] = R[i] ^ f1[i] // первый раунд: новая левая = R + f(L)
	}
	f2 := formF(L2, aps, P)
	var u [4]int
	for i := 0; i < 4; i++ {
		u[i] = L[i] ^ f2[i] // второй раунд: новая левая = L + f(L2)
	}
	return u
}

// formString записывает форму в виде "x1 + x2 + k2 + 1"
func formString(f int) string {
	s := ""
	add := func(name string) {
		if s != "" {
			s += " + "
		}
		s += name
	}
	for i := 0; i < 8; i++ {
		if (f>>i)&1 == 1 {
			add(fmt.Sprintf("x%d", i))
		}
	}
	for j := 0; j < 4; j++ {
		if (f>>(8+j))&1 == 1 {
			add(fmt.Sprintf("k%d", j))
		}
	}
	if f&constBit != 0 {
		add("1")
	}
	if s == "" {
		s = "0"
	}
	return s
}
