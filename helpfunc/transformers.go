package helpfunc

import (
	"regexp"
	"strings"
	"time"
)

// --------------------------------------------------------------------
// extractAirportCode() find code for airport
// --------------------------------------------------------------------
func ExtractAirportCode(line string) string {
	var airportCode string
	re := regexp.MustCompile(`#([a-zA-Z]+)`)
	matches := re.FindStringSubmatch(line)

	if len(matches) == 0 {
		return airportCode
	}
	airportCode = matches[1]

	if strings.Contains(matches[1], "#") {
		airportCode = ExtractAirportCode(matches[1])
	}

	return airportCode
}

// --------------------------------------------------------------------
// getAirportLine() formates airport line
// --------------------------------------------------------------------
func GetAirportLine(line string, airports map[string][]string) string {
	var modifiedLine string
	if strings.Contains(line, "#") {
		airportCode := ExtractAirportCode(line)

		if len(airportCode) == 0 {
			modifiedLine = line
			return modifiedLine
		}

		re := regexp.MustCompile(`(#+)([A-Za-z]{4}|[A-Za-z]{3})`)
		matches := re.FindStringSubmatch(line)

		//if iataCode.MatchString(line) || icaoCode.MatchString(line) {
		if matches[1]=="##" && len(matches[2])==4 ||
			matches[1]=="#" && len(matches[2])==3 {
			var printText string
			_, ok := airports[airportCode]

			if !ok {
				modifiedLine = line
				return modifiedLine
			}

			printText = airports[airportCode][0]
			if strings.Contains(line, "*#") {
				printText = airports[airportCode][1]
			}

			sep := airportCode
			before, after, _ := strings.Cut(line, sep)

			re := regexp.MustCompile(`(?:#\S*)`)
			if strings.Contains(before, "*#") {
				re = regexp.MustCompile(`(?:\*#\S*)`)
			}
			before = re.ReplaceAllString(before, "")

			modifiedLine = before + printText + after
			modifiedLine = GetAirportLine(modifiedLine, airports)

		} else {
			modifiedLine = line
		}

	} else {
		modifiedLine = line
	}
	return modifiedLine
}

// --------------------------------------------------------------------
// getDateTimeLine() transformes and prints lines with datte and time in
// --------------------------------------------------------------------
func GetDateTimeLine(line string) string {
	var modifiedLine string
	re := regexp.MustCompile(`(D|T12|T24)\(([^)]+)\)`)
	matches := re.FindStringSubmatch(line)

	if len(matches) == 3 {
		pattern, formatType, rawTime := matches[0], matches[1], matches[2]

		t, err := time.Parse("2006-01-02T15:04Z07:00", rawTime)
		if err != nil {
			modifiedLine = line
		} else {
			var formattedStr string
			switch formatType {
			case "D":
				formattedStr = t.Format("02 Jan 2006")
			case "T12":
				formattedStr = t.Format("03:04PM (-07:00)")
			case "T24":
				formattedStr = t.Format("15:04 (-07:00)")
			}

			before, after, _ := strings.Cut(line, pattern)

			modifiedLine = before + formattedStr + after
			modifiedLine = GetDateTimeLine(modifiedLine)
		}
	} else {
		modifiedLine = line
	}
	return modifiedLine
}
