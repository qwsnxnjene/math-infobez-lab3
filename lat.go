package main

import "fmt"

// buildLAT строит таблицу линейной аппроксимации s-бокса 4x4 (как в ЛР1):
// T[b][a] = (сколько x удовлетворяют a*X = b*Y, где Y = S(x)) - 8.
// Строка b - маска выходов (Y0 старший бит), столбец a - маска входов (X0 старший бит).
func buildLAT(s []int) [][]int {
	T := make([][]int, 16)
	for b := range T {
		T[b] = make([]int, 16)
		for a := range T[b] {
			count := 0
			for x := range s {
				if parity(a&x) == parity(b&s[x]) {
					count++
				}
			}
			T[b][a] = count - 8
		}
	}
	return T
}

// approx - линейная аппроксимация одной базисной функции: Yj = a*X + c
type approx struct {
	a    int   // маска коэффициентов при X0..X3
	c    int   // свободный член
	t    int   // значение в таблице LAT
	errs []int // аргументы, на которых аппроксимация ошибается
}

// allApprox для каждого выхода Yj берёт наибольший по модулю элемент в его строке LAT.
// Если он отрицательный, в уравнение добавляется +1.
func allApprox(s []int) []approx {
	T := buildLAT(s)
	var res []approx
	for j := 0; j < 4; j++ {
		b := 1 << (3 - j) // строка, соответствующая одному Yj
		ap := approx{}
		best := -1
		for a := 0; a < 16; a++ {
			if abs(T[b][a]) > best {
				best = abs(T[b][a])
				ap.a = a
			}
		}
		ap.t = T[b][ap.a]
		if ap.t < 0 {
			ap.c = 1
		}
		for x := range s {
			y := (s[x] >> (3 - j)) & 1
			if y != parity(ap.a&x)^ap.c {
				ap.errs = append(ap.errs, x)
			}
		}
		res = append(res, ap)
	}
	return res
}

// eqString записывает уравнение, например "Y3 = X0 + X3"
func eqString(ap approx, j int) string {
	terms := ""
	for i := 0; i < 4; i++ {
		if (ap.a>>(3-i))&1 == 1 {
			if terms != "" {
				terms += " + "
			}
			terms += fmt.Sprintf("X%d", i)
		}
	}
	if ap.c == 1 {
		if terms == "" {
			terms = "1"
		} else {
			terms += " + 1"
		}
	}
	if terms == "" {
		terms = "0"
	}
	return fmt.Sprintf("Y%d = %s", j, terms)
}

// errList - аргументы, на которых ошибаются уравнения (3.1), в порядке уравнений
// (как в пособии: Err = {5, 1, 15, 10}). Повторы выбрасываем.
func errList(aps []approx) []int {
	var res []int
	for _, ap := range aps {
		for _, x := range ap.errs {
			if !contains(res, x) {
				res = append(res, x)
			}
		}
	}
	return res
}

// setString печатает список как множество: {5, 1, 15, 10}
func setString(list []int) string {
	s := "{"
	for i, x := range list {
		if i > 0 {
			s += ", "
		}
		s += fmt.Sprint(x)
	}
	return s + "}"
}
