package util

import (
	"math/rand"
)

func RandomNumber() int {
	// Generate a random number between 1 and 9.
	return rand.Intn(9) + 1
}
