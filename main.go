package main

import (
	"fmt"
	"piscine/quests"
	"strings"

	"github.com/01-edu/z01"
)

func main() {

	// testing the First Rune function
	fmt.Println(strings.Repeat("=", 10))
	firstWord := "Maleek"
	secondWord := "Ola"
	fmt.Println("testing the FirstRune function with strings '", firstWord, "' and '", secondWord, "'")
	fmt.Println(string(quests.FirstRune(firstWord))) // using the builtin string() function to convert the rune back to string
	z01.PrintRune(quests.FirstRune(secondWord))      // using z01's PrintRune function to print the rune as string directly
	fmt.Println()
	fmt.Println("for the sake of clarity , the int32 runes for these words are :")
	fmt.Println([]rune(firstWord))
	fmt.Println([]rune(secondWord))

	// testing the LastRune function
	fmt.Println(strings.Repeat("=", 10))
	fmt.Println("testing the LastRune function with strings '", firstWord, "' and '", secondWord, "'")
	fmt.Println(string(quests.LastRune(firstWord))) // using the builtin string() function to convert the rune back to string
	z01.PrintRune(quests.LastRune(secondWord))      // using z01's PrintRune function to print the rune as string directly
	fmt.Println()

	// testing the NRune function
	fmt.Println(strings.Repeat("=", 10))
	fmt.Println("testing the NRune function by returning the rune at index 2 for strings '", firstWord, "' and '", secondWord, "'")
	fmt.Println(string(quests.NRune(firstWord, 2)))
	fmt.Println(string(quests.NRune(secondWord, 2)))

}
