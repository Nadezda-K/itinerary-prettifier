# Itinerary Prettifier

Itinerary Prettifier is a Go command-line tool that reads a plain-text flight itinerary, expands airport codes using a CSV lookup, formats dates and times, and writes the result to an output file.

## Setup

Install Go 1.25.0 or later. The project uses only the Go standard library.

Clone the repository and enter its directory. Replace `<repository-url>` with the repository link.

```sh
git clone https://gitea.kood.tech/nadezdakorepanova/prettifier prettifier
cd prettifier
```

Run the tool directly with `go run .` or build a standalone executable:

```sh
go build -o itinerary-prettifier .
```

## Usage

Pass the input itinerary, output destination, and airport lookup CSV in that order.

```sh
go run . ./path/to/input.txt ./path/to/output.txt ./path/to/airport-short-mixed.csv
```

A successful run writes the itinerary to the output path without printing it to the terminal. An existing file at that path is replaced when opened for writing.

To display usage, run:

```sh
go run . -h
```

The tool also accepts `--help` and `help`.

## Itinerary formats

These examples use airport records from the bundled lookup.

| Input | Output |
| --- | --- |
| `#BUA` | Buka Airport |
| `##AYBK` | Buka Airport |
| `*#BUA` or `*##AYBK` | Buka Island |
| `D(2007-04-05T12:30-02:00)` | `05 Apr 2007` |
| `T12(2007-04-05T12:30-02:00)` | `12:30PM (-02:00)` |
| `T24(2007-04-06T06:15Z)` | `06:15 (+00:00)` |

Use a single hash for a three-letter IATA code and a double hash for a four-letter ICAO code. Prefix either form with an asterisk to use the airport's municipality. Dates and times use an ISO 8601 timestamp with a numeric offset or `Z`.

## Airport lookup CSV

The full lookup is bundled at `examples/airport-lookup.csv`. You can also download it from Hive. [Download airport-lookup.csv](https://intra.hive.fi/api/file?gitpath=content/coding-fundamentals/coding-fundamentals-go-hive/itinerary/prettifier/_config/resources/airport-lookup.csv)


## Bonuses

The city-name and reordered-column bonuses are implemented. The loader locates the name, municipality, and airport codes by header name, so their positions can vary.

The city-name and reordered-column bonuses are implemented. The loader locates the name, municipality, and airport codes by header name, so their positions can vary.

## Example files

The `examples/` folder contains several sample input files, different airport lookup CSVs, and a sample output file.

| File in `examples/` | What it demonstrates |
| --- | --- |
| `input.txt` | A sample itinerary with airport and city codes, dates, times, and repeated blank lines. |
| `output.txt` | A sample of formatted itinerary text. |
| `input-no-colon.txt` | Airport and city codes embedded in sentences, including unknown codes. |
| `control_characters.txt` | Vertical whitespace alongside date tokens. |
| `airport-lookup.csv` | The full airport lookup bundled with the project. |
| `airport-short-mixed.csv` | A small lookup with reordered columns. |
| `airport-malformed.csv` | A lookup with an empty airport name for checking error handling. |

## Repository structure

```text
.
├── README.md
├── go.mod
├── main.go                         # Command-line entry point and file processing
├── helpfunc/
│   ├── helpers.go                  # Argument handling and airport CSV loading
│   └── transformers.go             # Airport, date, and time formatting
├── tests_files/
│   └── transformers_test.go        # Unit tests for formatting
└── examples/
    ├── airport-lookup.csv
    ├── airport-malformed.csv
    ├── airport-short-mixed.csv
    ├── control_characters.txt
    ├── input-no-colon.txt
    ├── input.txt
    └── output.txt
```
