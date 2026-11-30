package main

import "fmt"

// showApproximationDetails prints the linear approximation table and the
// selected approximation for each output bit of the S-box.
func showApproximationDetails(s []int) {
	T := buildLAT(s)
	fmt.Println("\nТаблица линейных аппроксимаций T[b][a] = N(a·X = b·Y) - 8:")
	fmt.Print(" b\\a  ")
	for a := 0; a < 16; a++ {
		fmt.Printf(" %2X", a)
	}
	fmt.Println()
	for b := 0; b < 16; b++ {
		fmt.Printf(" %2X   ", b)
		for a := 0; a < 16; a++ {
			fmt.Printf(" %2d", T[b][a])
		}
		fmt.Println()
	}
	fmt.Println("Строка b задаёт маску битов Y, столбец a — маску битов X; знак показывает направление смещения.")

	aps := allApprox(s)
	fmt.Println("\nВыбор уравнений (для каждого Yj берём наибольшее |T| в строке соответствующего бита):")
	for j, ap := range aps {
		b := 1 << (3 - j)
		fmt.Printf("  Y%d: a = %X, T[%X][%X] = %d, c = %d; %s; совпадений %d из %d\n",
			j, ap.a, b, ap.a, ap.t, ap.c, eqString(ap, j), len(s)-len(ap.errs), len(s))
	}

	fmt.Println("\nПроверка выбранных аппроксимаций на всех входах:")
	fmt.Println("   X   S(X)   Y истинное   Y по уравнениям   Ошибки")
	for x, y := range s {
		var predicted int
		var failed []int
		for j, ap := range aps {
			bit := parity(ap.a&x) ^ ap.c
			predicted = predicted*2 + bit
			if bit != (y>>(3-j))&1 {
				failed = append(failed, j)
			}
		}
		errs := "-"
		if len(failed) > 0 {
			errs = ""
			for i, j := range failed {
				if i > 0 {
					errs += ","
				}
				errs += fmt.Sprintf("Y%d", j)
			}
		}
		fmt.Printf("  %04b   %04b      %04b          %04b         %s\n", x, y, y, predicted, errs)
	}
}

func showApproxEquations(t task) {
	aps := allApprox(t.sbox)
	fmt.Println("\nСистема аппроксимаций (3.1):")
	for j, ap := range aps {
		fmt.Println("  " + eqString(ap, j))
	}
	fmt.Println("Err =", setString(errList(aps)))
}

func showUEquations(t task) {
	u := twoRounds(allApprox(t.sbox), t.P)
	fmt.Printf("\nСистема (3.2), P = %v:\n", t.P)
	for i := 0; i < 4; i++ {
		fmt.Printf("  u%d = %s\n", i, formString(u[i]))
	}
}

func showUEquationsForZeroRight(t task) {
	u := twoRounds(allApprox(t.sbox), t.P)
	fmt.Println("\nДля таблицы C входной блок равен (X, 0), поэтому x4 = x5 = x6 = x7 = 0:")
	for i := 0; i < 4; i++ {
		u[i] &^= 15 << 4
		fmt.Printf("  u%d = %s\n", i, formString(u[i]))
	}
}

// showDetailedSystem is used by menu item 1, where the derivation is part of
// the worked example.
func showDetailedSystem(t task) {
	showApproximationDetails(t.sbox)
	showApproxEquations(t)

	fmt.Println("\nПереход от аппроксимаций s-блока к системе с u и k:")
	fmt.Println("  Обозначим через X = (x0,...,x3) левую половину входа, а вход шифра возьмём (X, 0).")
	fmt.Println("  В (3.1) каждый бит выхода s-блока Y заменяется линейной аппроксимацией.")
	fmt.Println("  Поэтому приближённая функция раунда имеет вид f̂(L) = P(Ŝ(L) XOR K).")
	fmt.Println("  Для раунда (L,R) -> (R XOR f̂(L), L) получаем:")
	fmt.Println("    (L1,R1) = (f̂(X), X)")
	fmt.Println("    (L2,R2) = (X XOR f̂(f̂(X)), f̂(X))")
	fmt.Println("    (L3,R3) = (f̂(X) XOR f̂(X XOR f̂(f̂(X))), X XOR f̂(f̂(X)))")
	fmt.Println("  Таблица C содержит правую половину после 3 раундов, значит C(X) ≈ R3.")
	fmt.Println("  Обозначаем R3 через u: u = X XOR f̂(f̂(X)). Подстановка (3.1), ключа K и перестановки P")
	fmt.Println("  даёт линейные уравнения u_i через x0..x7, k0..k3 и, возможно, константу.")
	showUEquations(t)
	showUEquationsForZeroRight(t)
}

// showSystem выводит систему, множество Err и систему
func showSystem(t task) {
	showApproxEquations(t)
	showUEquations(t)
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
		fmt.Println("\nПодставляем u_i ≈ C_i в уравнения (3.2) и переносим слагаемые по XOR:")
		fmt.Println("  ключевая часть = C_i XOR слагаемые с x XOR свободный член.")
		fmt.Println("Система для определения ключа:")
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
