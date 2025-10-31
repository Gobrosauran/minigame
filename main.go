package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	num := 1
	fmt.Println("Get Ready:")
	fmt.Println("")

	for {
		fmt.Println("the bird saw the pipe!")
		fmt.Println("🐤 🔋🔋")
		fmt.Println("")
		time.Sleep(500 * time.Millisecond)

		fmt.Println("the bird flew through the pipe!")
		fmt.Println("🔋🐤 🔋")
		fmt.Println("Score:", num)
		fmt.Println("--------------------")
		fmt.Println("")
		num++

		if rand.Intn(10) == 0 {
			fmt.Println("The bird hit the pipe!")
			fmt.Println("🔋 🐤💥")
			fmt.Println("Game Over! Final Score:", num)
			break
		}

	}
}
