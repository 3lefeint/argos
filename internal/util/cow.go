package util

import (
	cowsay "github.com/Code-Hex/Neo-cowsay/v2"
)

func Cow() (message string) {
	cow, err := cowsay.New(
		cowsay.BallonWidth(40),
		cowsay.Random(),
	)
	if err != nil {
		panic(err)
	}
	say, err := cow.Say("Tüdelü")
	if err != nil {
		panic(err)
	}
	message = say
	return
}
