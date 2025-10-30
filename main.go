package main

import (
	"fmt"
	mentor "github.com/Mentor-Paris/CleanMyWorkspace"
	"github.com/packo-dev/CleanMyWorkSpace/Clean"
)

func printWorkspace(ws *[][]*string) {
	for _, row := range *ws {
		fmt.Print("|")
		for _, cell := range row {
			if cell == nil {
				fmt.Print("nil|")
			} else {
				fmt.Printf("%s|", *cell)
			}
		}
		fmt.Println()
	}
}

func main() {
	ws := mentor.GenererateWorkSpace()
	fmt.Println("Souk initial:")
	printWorkspace(ws)
	cleaned := Clean.CleanWorkSpace(ws)
	fmt.Println("\nSouk nettoyé:")
	printWorkspace(cleaned)
}
