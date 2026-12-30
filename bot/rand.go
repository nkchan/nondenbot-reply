package main

import "math/rand/v2"

func RandomChoice(data []string) string {
	return data[rand.IntN(len(data))]
}
