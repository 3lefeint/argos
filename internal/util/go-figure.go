package util

import (
	"github.com/common-nighthawk/go-figure"
)

// PrintFigure prints the provided application name in ASCII art style.
// The function sets the log output to standard error and uses the
// go-figure package to generate and print the ASCII art.
func PrintFigure(str string) {
	// Create a new ASCII art figure with the provided application name
	myFigure := figure.NewFigure(str, "", true)

	// Print the ASCII art figure to the console
	myFigure.Print()
}
