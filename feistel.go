package main

// Шифр из ЛР3: блок 8 бит = левая половина L (4 бита) и правая R (4 бита).
// Один раунд:  (L, R) -> (R + f(L), L),  где f(L) = P( S(L) + K ).
// Ключ K один и тот же во всех трёх раундах. Биты везде нумеруются от старшего.

// permute применяет перестановку: i-й бит результата это бит P[i] числа z.
// Пример: P = [3,0,1,2] даёт (z3, z0, z1, z2), как в пособии.
func permute(z int, P []int) int {
	res := 0
	for i := 0; i < 4; i++ {
		bit := (z >> (3 - P[i])) & 1
		res = res*2 + bit
	}
	return res
}

// feistelF - функция Фейстеля: s-бокс, сложение с ключом, перестановка
func feistelF(L int, s []int, K int, P []int) int {
	return permute(s[L]^K, P)
}

// encrypt - три раунда шифрования, возвращает пару (левая, правая) половины
func encrypt(L, R int, s []int, K int, P []int) (int, int) {
	for round := 0; round < 3; round++ {
		L, R = R^feistelF(L, s, K, P), L
	}
	return L, R
}

// cipherOut - значение C(X): правая половина результата при входе (L = X, R = 0).
// Именно это значение лежит в перехваченной таблице.
func cipherOut(X int, s []int, K int, P []int) int {
	_, right := encrypt(X, 0, s, K, P)
	return right
}

// keyBit возвращает бит k_j ключа K = (k0, k1, k2, k3), k0 - старший бит
func keyBit(K, j int) int {
	return (K >> (3 - j)) & 1
}
