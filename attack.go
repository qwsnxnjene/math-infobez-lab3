package main

import "fmt"

// showSystem выводит систему, множество Err и систему
func showSystem(t task) {
	aps := allApprox(t.sbox)
	fmt.Println("Система:")
	for j, ap := range aps {
		fmt.Println("  " + eqString(ap, j))
	}
	fmt.Println("Err =", setString(errList(aps)))

	u := twoRounds(aps, t.P)
	fmt.Printf("\nСистема, P = %v:\n", t.P)
	for i := 0; i < 4; i++ {
		fmt.Printf("  u%d = %s\n", i, formString(u[i]))
	}
}

// matches считает, на скольких значениях таблицы C ключ K даёт настоящий шифр
func matches(t task, K int) int {
	count := 0
	for x := 0; x < t.useCnt; x++ {
		if cipherOut(x, t.sbox, K, t.P) == t.C[x] {
			count++
		}
	}
	return count
}

// findKey ищет ключ: подставляем значения C(X),
// для каждой координаты берём значение, которое встречается чаще, решаем систему.
// verbose = false - ничего не печатает, только возвращает ключ.
func findKey(t task, verbose bool) int {
	aps := allApprox(t.sbox)
	errs := errList(aps)
	u := twoRounds(aps, t.P)

	var xs []int
	for x := 0; x < t.useCnt; x++ {
		if !contains(errs, x) {
			xs = append(xs, x)
		}
	}

	var keyMask [4]int // бит j маски означает, что в уравнение i входит k_j
	if verbose {
		fmt.Println("Err =", setString(errs))
		fmt.Println("\nСистема:")
	}
	for i := 0; i < 4; i++ {
		keyMask[i] = (u[i] >> 8) & 15
		left, right := "", fmt.Sprintf("u%d", i)
		for j := 0; j < 4; j++ {
			if (keyMask[i]>>j)&1 == 1 {
				if left != "" {
					left += " + "
				}
				left += fmt.Sprintf("k%d", j)
			}
		}
		for b := 0; b < 4; b++ {
			if (u[i]>>b)&1 == 1 {
				right += fmt.Sprintf(" + x%d", b)
			}
		}
		if (u[i]>>12)&1 == 1 {
			right += " + 1"
		}
		if verbose {
			if left == "" {
				fmt.Printf("  u%d от ключа не зависит, пропускаем\n", i)
			} else {
				fmt.Printf("  %s = %s\n", left, right)
			}
		}
	}

	var votes [4][2]int
	if verbose {
		fmt.Println("\nТаблица:")
		fmt.Println("  L(X)   C(X)   Z")
	}
	for _, x := range xs {
		z := ""
		for i := 0; i < 4; i++ {
			if keyMask[i] == 0 {
				z += "-"
				continue
			}
			xpart := 0
			for b := 0; b < 4; b++ {
				if (u[i]>>b)&1 == 1 {
					xpart ^= (x >> (3 - b)) & 1
				}
			}
			ci := (t.C[x] >> (3 - i)) & 1
			rhs := ci ^ xpart ^ ((u[i] >> 12) & 1)
			votes[i][rhs]++
			z += fmt.Sprint(rhs)
		}
		if verbose {
			fmt.Printf("  %04b   %04b   %s\n", x, t.C[x], z)
		}
	}

	// для каждой координаты берём значение, которое встречается чаще
	var rhs [4]int
	zBest := ""
	for i := 0; i < 4; i++ {
		if keyMask[i] == 0 {
			zBest += "-"
			continue
		}
		if votes[i][1] > votes[i][0] {
			rhs[i] = 1
		}
		zBest += fmt.Sprint(rhs[i])
	}
	if verbose {
		fmt.Println("По большинству: Z =", zBest)
	}

	// решаем систему перебором 16 ключей
	var sols []int
	for K := 0; K < 16; K++ {
		good := true
		for i := 0; i < 4; i++ {
			if keyMask[i] == 0 {
				continue
			}
			sum := 0
			for j := 0; j < 4; j++ {
				if (keyMask[i]>>j)&1 == 1 {
					sum ^= keyBit(K, j)
				}
			}
			if sum != rhs[i] {
				good = false
			}
		}
		if good {
			sols = append(sols, K)
		}
	}

	// выбор ключа. Если решений несколько (не все биты вошли в систему)
	// или нет ни одного, смотрим, какой ключ лучше сходится с таблицей C.
	cands := sols
	if len(cands) == 0 {
		for K := 0; K < 16; K++ {
			cands = append(cands, K)
		}
	}
	key := cands[0]
	for _, K := range cands {
		if matches(t, K) > matches(t, key) {
			key = K
		}
	}
	if verbose {
		fmt.Printf("\nK = %04b = %d", key, key)
		if len(sols) != 1 {
			fmt.Print("   (в систему вошли не все биты, выбран по таблице C)")
		}
		fmt.Printf("\nПроверка по таблице C: %d из %d\n", matches(t, key), t.useCnt)
	}
	return key
}

// decryptMessage находит m из диапазона, для которого C(m) = c(m)
func decryptMessage(t task, K int) {
	fmt.Printf("K = %04b = %d\n", K, K)
	fmt.Printf("m -> C(m) для m = %d..%d:\n  ", t.mLow, t.mHigh)
	var found []int
	for m := t.mLow; m <= t.mHigh; m++ {
		c := cipherOut(m, t.sbox, K, t.P)
		fmt.Printf("%d->%d  ", m, c)
		if c == t.target {
			found = append(found, m)
		}
	}
	ans := setString(found)
	if len(found) == 1 {
		ans = fmt.Sprint(found[0])
	}
	fmt.Printf("\n\nc(m) = %d  =>  m = %s\n", t.target, ans)
}
