package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"prettifier/helpfunc"
	"strings"
)

// Declare and initialize the global map for airports
var airports = make(map[string][]string)

func main() {
	inputFile, outputFile, airportFile, err := helpfunc.CheckArguments(os.Args)
	if err != nil {
		if err.Error() == "help message called" {
			os.Exit(0)
		}
		if err.Error() == "wrong number of arguments" {
			fmt.Fprintf(os.Stderr, "wrong number of arguments\n")
			os.Exit(1)
		}
	}

	err = helpfunc.LoadAirports(airportFile, airports)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "Airport lookup not found.\n")
			os.Exit(1)
		} else if err.Error() == "malformed file" {
			fmt.Fprintf(os.Stderr, "Airport lookup malformed.\n")
			os.Exit(1)
		} else {
			fmt.Fprintf(os.Stderr, "Error reading airport file: %s\n", err)
			os.Exit(1)
		}
	}

	input, err := os.Open(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Input not found.\n")
		os.Exit(1)
	}
	defer input.Close()

	output, err := os.Create(outputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "output not created.\n")
		os.Exit(1)
	}
	defer output.Close()

	scanner := bufio.NewScanner(input)
	writer := bufio.NewWriter(output)

	countEmptyLine := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// print only one empty line
		if line == "" {
			if countEmptyLine == 0 {
				writer.WriteString("\n")
			}
			countEmptyLine++
		} else {
			countEmptyLine = 0
		}

		if line != "" {
			// transform airport line
			if strings.Contains(line, "#") {
				line = helpfunc.GetAirportLine(line, airports)
			}

			// transform date/time lines
			if strings.Contains(line, "D(") ||
				strings.Contains(line, "T12(") ||
				strings.Contains(line, "T24(") {

				line = helpfunc.GetDateTimeLine(line)
			}

			// replace \v, \r, \f with \n
			line = strings.ReplaceAll(line, "\f", "\n")
			line = strings.ReplaceAll(line, "\v", "\n")
			line = strings.ReplaceAll(line, "\r", "\n")
			line = strings.ReplaceAll(line, "\n\n", "\n")

			// print airport line
			writer.WriteString(line)
			writer.WriteString("\n")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file: %s\n", err)
		os.Exit(1)
	}

	writer.Flush()

}
