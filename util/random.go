package util

import "math/rand"

func GenerateRandomNumber(min, max int) int {
	return rand.Intn(max-min+1) + min
}

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}
