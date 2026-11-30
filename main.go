package main

import "fmt"

var cur = preset17() // текущие данные задания

// taskLine - краткая строка с данными для шапки меню
func taskLine() string {
	return fmt.Sprintf("%s, P = %v, c(m) = %d, m = %d..%d",
		cur.name, cur.P, cur.target, cur.mLow, cur.mHigh)
}

// пункт 1: проверка на примере из пособия (таблица 12, K = 7)
func menuManualCheck() {
	fmt.Println("\n--- Пример из пособия (таблица 12, K = 7) ---")
	s := sboxFromBasis(basisManual)
	P := []int{3, 0, 1, 2}
	want := map[int]int{0: 9, 2: 1, 3: 6, 4: 10, 6: 11, 7: 8, 8: 8} // таблица 12: L -> C
	same := 0
	for L, c := range want {
		if cipherOut(L, s, 7, P) == c {
			same++
		}
	}
	fmt.Printf("Таблица 12 воспроизведена: %d из %d\n\n", same, len(want))

	// ломаем этот шифр (ключ K = 7 "забываем")
	t := task{name: "пример пособия", sbox: s, P: P, useCnt: 9}
	t.C = make([]int, 9)
	for x := 0; x < 9; x++ {
		t.C[x] = cipherOut(x, s, 7, P)
	}
	showDetailedSystem(t)
	fmt.Println()
	key := findKey(t, true)
	//if key == 7 {
	//	fmt.Println("Как в пособии: K = 0111 = 7")
	//}
}

// пункт 2: системы (3.1) и (3.2)
func menuSystem() {
	fmt.Println("\n--- Системы (3.1) и (3.2) ---")
	showSystem(cur)
}

// пункт 3: поиск ключа
func menuFindKey() {
	fmt.Println("\n--- Поиск ключа ---")
	findKey(cur, true)
}

// пункт 4: расшифровка
func menuDecrypt() {
	fmt.Println("\n--- Расшифровка c(m) ---")
	key := findKey(cur, false)
	decryptMessage(cur, key)
}

// пункт 5: данные задания (показать и при желании сменить)
func menuData() {
	fmt.Println("\n--- Данные задания:", cur.name, "---")
	fmt.Println("S =", cur.sbox)
	fmt.Printf("P = %v\nC = %v (используем X = 0..%d)\n", cur.P, cur.C, cur.useCnt-1)
	fmt.Printf("c(m) = %d, m = %d..%d\n", cur.target, cur.mLow, cur.mHigh)

	fmt.Println("\nСменить: 1 - вариант 17 (из условия), 2 - вариант 14, 3 - ввести вручную, Enter - не менять")
	switch readLine("Выбор: ") {
	case "1":
		cur = preset17()
	case "2":
		cur = preset14()
	case "3":
		var basis [][]int
		for j := 0; j < 4; j++ {
			f := parseBits(readLine(fmt.Sprintf("F%d (16 значений 0/1): ", j+1)))
			if len(f) != 16 {
				fmt.Println("Нужно ровно 16 значений.")
				return
			}
			basis = append(basis, f)
		}
		P := parseInts(readLine("Перестановка P (4 числа): "))
		C := parseInts(readLine("Таблица C (числа через пробел): "))
		if len(P) != 4 || len(C) == 0 {
			fmt.Println("Неправильный ввод.")
			return
		}
		cnt := readInt("Сколько значений C использовать (X = 0..?): ")
		if cnt < 1 || cnt > len(C) {
			fmt.Println("Неправильное количество.")
			return
		}
		cur = task{
			name:   "вручную",
			sbox:   sboxFromBasis(basis),
			P:      P,
			C:      C,
			useCnt: cnt,
			target: readInt("c(m): "),
			mLow:   readInt("m от: "),
			mHigh:  readInt("m до: "),
		}
	default:
		return
	}
	fmt.Println("Данные заменены:", taskLine())
}

// пункт 6: самопроверка - свой ключ, шифруем и взламываем
func menuSelfTest() {
	fmt.Println("\n--- Самопроверка ---")
	K := readInt("Ключ K (0..15): ")
	if K < 0 || K > 15 {
		fmt.Println("Ключ должен быть от 0 до 15.")
		return
	}
	t := cur
	t.C = make([]int, 16)
	for x := 0; x < 16; x++ {
		t.C[x] = cipherOut(x, t.sbox, K, t.P)
	}
	t.useCnt = 9
	fmt.Printf("Таблица C (X = 0..8) для K = %04b: %v\n", K, t.C[:9])
	key := findKey(t, false)
	if key == K {
		fmt.Printf("Найден K = %04b = %d. Верно.\n", key, key)
	} else {
		fmt.Printf("Найден K = %04b, а задан %04b. Не совпало.\n", key, K)
	}
}

func main() {
	for {
		fmt.Println()
		fmt.Println("===== ЛР3: взлом 3-раундового шифра Фейстеля =====")
		fmt.Println("Данные:", taskLine())
		fmt.Println("1. Пример из пособия")
		fmt.Println("2. Системы")
		fmt.Println("3. Поиск ключа")
		fmt.Println("4. Расшифровать c(m)")
		fmt.Println("5. Данные задания")
		fmt.Println("6. Самопроверка (свой ключ)")
		fmt.Println("0. Выход")

		switch readLine("Пункт: ") {
		case "1":
			menuManualCheck()
		case "2":
			menuSystem()
		case "3":
			menuFindKey()
		case "4":
			menuDecrypt()
		case "5":
			menuData()
		case "6":
			menuSelfTest()
		case "0":
			return
		default:
			fmt.Println("Нет такого пункта.")
		}
	}
}
