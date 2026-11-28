package helpfunc_test


import (
	"prettifier/helpfunc"
	"testing"
)


// --------------------------------------------------------------------
// Tests for GetDateTimeLine()
// --------------------------------------------------------------------
func TestGetDateTimeLine(t *testing.T) {
	tests := []struct{
		name string
		input string
		want string
	}{
		{"Empty", "", ""},
		{"Valid time T12", "T12(2069-04-24T19:18-02:00)", "07:18PM (-02:00)"},
		{"Valid time T12 zulu", "T12(2080-05-04T14:54Z)", "02:54PM (+00:00)"},
		{"Valid time T24", "T24(2032-07-17T04:08+13:00)", "04:08 (+13:00)"},
		{"Valid time T24 zulu", "T24(2084-04-13T17:54Z)", "17:54 (+00:00)"},
		{"Valid date", "D(2007-04-05T12:30-02:00)", "05 Apr 2007"},
		{"T13", "T13(2007-04-05T12:30-02:00)", "T13(2007-04-05T12:30-02:00)"},
		{"Missing zero in offset", "T12(2007-04-05T12:30-2:00)", "T12(2007-04-05T12:30-2:00)"},
		{"Missing zero in day", "T12(2007-04-5T12:30-2:00)", "T12(2007-04-5T12:30-2:00)"},
		{"Not valid date (30.2.2007)", "D(2007-02-30T12:30-02:00)", "D(2007-02-30T12:30-02:00)"},
		{"No prefix", "(2007-04-05T12:30-02:00)", "(2007-04-05T12:30-02:00)"},
	}

	for _, tt := range tests {
		got := helpfunc.GetDateTimeLine(tt.input)
		if got != tt.want {
			t.Errorf("%s: got = %s, want = %s", tt.name, got, tt.want)
		}
	}
}

// --------------------------------------------------------------------
// Tests for GetAirportLine()
// --------------------------------------------------------------------
func TestGetAirportLine(t *testing.T) {
var mockAirports = make(map[string][]string)
mockAirports["HAJ"] = []string{"Hannover Airport", "Hannover"}
mockAirports["EDDW"] = []string{"Bremen Airport", "Bremen"}
mockAirports["LAX"] = []string{"Los Angeles International Airport", "Los Angeles"}
mockAirports["EGLL"] = []string{"London Heathrow Airport", "London"}
mockAirports["HEL"] = []string{"Helsinki Vantaa Airport", "Vantaa"}

tests := []struct{
		name string
		input string
		want string
	}{
		{"Empty", "", ""},
		{"Spaces", " ", " "},
		{"Valid #", "#HAJ", "Hannover Airport"},
		{"Valid ##", "##EDDW", "Bremen Airport"},
		{"Valid *#", "*#LAX", "Los Angeles"},
		{"Valid *##", "*##EGLL", "London"},
		{"no prefix", "HEL", "HEL"},
		{"only *", "*HEL", "*HEL"},
		{"Not Valid", "#ZZZ", "ZZZ"},
		{"Not Valid", "##ZZZZ", "ZZZZ"},
		{"Space after #", "# HAJ", "# HAJ"},
	}

	for _, tt := range tests {
		got := helpfunc.GetAirportLine(tt.input, mockAirports)
		if got != tt.want {
			t.Errorf("%s: got = %s, want = %s", tt.name, got, tt.want)
		}
	}
}
