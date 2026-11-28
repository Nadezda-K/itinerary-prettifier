package helpfunc

import (
	//"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// --------------------------------------------------------------------
// loadAirports load airport info to a slice of strings
// --------------------------------------------------------------------
func LoadAirports(filename string, data map[string][]string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	//scanner := bufio.NewScanner(file)
	reader := csv.NewReader(file)
	nameID, cityID, iataID, icaoID := -1, -1, -1, -1
	i := 0
	//for scanner.Scan() {
	for {
		//line := strings.TrimSpace(scanner.Text())
		//columns := strings.SplitN(line, ",", 6)
		columns, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if len(columns) != 6 {
			return errors.New("malformed file")
		} else {
			for k, column := range columns {
				column = strings.TrimSpace(column)
				if column == "" {
					return errors.New("malformed file")
				}

				if i == 0 {
					switch column {
					case "name":
						nameID = k
					case "icao_code":
						icaoID = k
					case "iata_code":
						iataID = k
					case "municipality":
						cityID = k
					}
				}
			}

			data[strings.TrimSpace(columns[icaoID])] = []string{strings.TrimSpace(columns[nameID]),
				strings.TrimSpace(columns[cityID])}
			data[strings.TrimSpace(columns[iataID])] = []string{strings.TrimSpace(columns[nameID]),
				strings.TrimSpace(columns[cityID])}
		}
		i++
	}

	return nil
}

// --------------------------------------------------------------------
// checkArguments checks the command-line arguments and returns the filename.
// --------------------------------------------------------------------
func CheckArguments(arguments []string) (string, string, string, error) {
	// The program needs exactly one filename. Help words show the help text.
	if len(arguments) != 4 {
		HelpMessage()
		return "", "", "", errors.New("wrong number of arguments")
	}
	if arguments[1] == "help" ||
		arguments[1] == "--help" ||
		arguments[1] == "-h" {
		HelpMessage()
		return "", "", "", errors.New("help message called")
	}
	return arguments[1], arguments[2], arguments[3], nil
}

// --------------------------------------------------------------------
// helpMessage prints simple instructions for starting the program.
// --------------------------------------------------------------------
func HelpMessage() {
	fmt.Println()
	fmt.Println("itinerary usage:")
	fmt.Println("go run . path/to/inputfile path/to/outputfile path/to/airport-lookup.csv")
	fmt.Println()
}

//
