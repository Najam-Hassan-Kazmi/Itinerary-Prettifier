package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode"
)

type Airport struct {
	name         string
	isoCountry   string
	municipality string
	icao_code    string
	iata_code    string
	coordinates  string
}

func main() {

	if len(os.Args) != 4 {
		fmt.Println("itinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv")
		os.Exit(0)
	}

	// fmt.Printf("Passed\n%d\n\n\n\n", len(os.Args))

	inputFile, outputFile, airportFile := os.Args[1], os.Args[2], os.Args[3]

	//Exception Handling==============================================================
	if inputFile == "" {
		fmt.Println("Input file is 404!")
		os.Exit(0)
	}

	//Help Message====================================================================
	if os.Args[1] == "-h" {
		fmt.Printf("itinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv")
	}

	airportList := getAirportData(airportFile)
	input := readInput(inputFile)

	formattedInput := formatInput(input, airportList)

	output(formattedInput, outputFile)

}

//Other Functions====================================================================

func getAirportData(filePath string) []Airport {
	dataPointer, err := os.Open(filePath)

	if err != nil {
		fmt.Println("Did you give the correct airport-lookup.csv path?")
	}

	dataBytes, err := io.ReadAll(dataPointer)

	if err != nil {
		fmt.Println("Problem reading the csv file!")
		os.Exit(0)
	}

	reader := csv.NewReader(bytes.NewReader(dataBytes))
	readableData := [][]string{}

	for {
		entry, err := reader.Read()
		if err != nil && err != io.EOF {
			fmt.Printf("Entered IF ERROR ! nil: %v\n\n\n\n", err)
			break
		} else if err == io.EOF {
			break
		}

		readableData = append(readableData, entry)
	}

	titleRow := readableData[0]

	var nameColumn int
	var isoCountryColumn int
	var municipalityColumn int
	var icaoCodeColumn int
	var iataCodeColumn int
	var coordinatesColumn int

	//Checking Title Row Validity===================================================================
	titleString := strings.Join(titleRow, " ")
	neededHeaders := []string{"name", "iso_country", "municipality", "icao_code", "iata_code", "coordinates"}

	for i, _ := range titleRow {
		if !strings.Contains(titleString, neededHeaders[i]) {
			fmt.Printf("Title row is messed up!\n%s: %s", titleString, neededHeaders[i])
			os.Exit(0)
		}
	}

	for i, title := range titleRow {
		switch title {
		case "name":
			nameColumn = i
		case "iso_country":
			isoCountryColumn = i
		case "municipality":
			municipalityColumn = i
		case "icao_code":
			icaoCodeColumn = i
		case "iata_code":
			iataCodeColumn = i
		case "coordinates":
			coordinatesColumn = i
		}
	}

	airportsList := []Airport{}

	var airport Airport

	for row, _ := range readableData {
		airport.name = readableData[row][nameColumn]
		airport.isoCountry = readableData[row][isoCountryColumn]
		airport.municipality = readableData[row][municipalityColumn]
		airport.icao_code = readableData[row][icaoCodeColumn]
		airport.iata_code = readableData[row][iataCodeColumn]
		airport.coordinates = readableData[row][coordinatesColumn]
		airportsList = append(airportsList, airport)
	}

	return airportsList
}

func readInput(filePath string) []string {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Input file is 404!")
	}

	readableData := string(data)

	//Removing Line Break Characters==============================================================
	readableData = strings.ReplaceAll(readableData, "\v", "\n")
	readableData = strings.ReplaceAll(readableData, "\r", "\n")
	readableData = strings.ReplaceAll(readableData, "\f", "\n")

	lines := strings.Split(readableData, "\n")
	emptyLineCount := 0
	linesData := []string{}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			if emptyLineCount == 0 {
				emptyLineCount++
				linesData = append(linesData, line)
			}
		} else {
			emptyLineCount = 0
			linesData = append(linesData, line)
		}
	}
	return linesData
}

func formatInput(input []string, airports []Airport) []string {

	inputTimeLayout := "2006-01-02T15:04Z07:00"
	formatted := []string{}

	for _, line := range input {

		//Formatting Codes======================================================================
		for _, airport := range airports {

			if strings.Contains(line, "##"+airport.icao_code) {
				if strings.Contains(airport.name, "\uFFFD") || airport.name == "" {
					fmt.Println("Airport name is malformed... or missing... or a secret agent... or a prankster... or")
					os.Exit(0)
				}

				line = strings.Replace(line, "##"+airport.icao_code, airport.name, -1)
			}

			if strings.Contains(line, "#"+airport.iata_code) {
				if strings.Contains(airport.name, "\uFFFD") || airport.name == "" {
					fmt.Println("Airport name is malformed... or missing... or a secret agent... or a prankster... or")
					os.Exit(0)
				}

				line = strings.Replace(line, "#"+airport.iata_code, airport.name, -1)
			}

			if strings.Contains(line, "*"+airport.name) {
				fmt.Println(airport.name, airport.municipality)
				if strings.Contains(airport.municipality, "\uFFFD") || airport.municipality == "" {
					fmt.Println("City name is malformed... or missing... or a secret agent... or a prankster... or")
					os.Exit(0)
				}

				line = strings.Replace(line, "*"+airport.name, airport.municipality, -1)
			}
		}

		//Formatting Date and Time======================================================================
		if strings.Contains(line, "D(") || strings.Contains(line, "T12(") || strings.Contains(line, "T24(") {
			for j := range line {

				if len(line)-j >= 20 {

					endIndex := strings.Index(line[j:], ")")

					if line[j:j+2] == "D(" && !(unicode.IsDigit(rune(line[j-1]))) && !(unicode.IsLetter(rune(line[j-1]))) {
						if len(line) > endIndex+j+1 {
							if unicode.IsDigit(rune(line[j+endIndex+1])) || unicode.IsLetter(rune(line[j+endIndex+1])) {
								continue
							}
						}

						parsedTime, err := time.Parse(inputTimeLayout, line[j+2:j+endIndex])
						if err != nil {
							formatted = append(formatted, line)
							continue
						}
						line = strings.Replace(line, line[j:j+endIndex+1], parsedTime.Format("02 Jan 2006"), 1)

					} else if line[j:j+4] == "T12(" && !(unicode.IsDigit(rune(line[j-1]))) && !(unicode.IsLetter(rune(line[j-1]))) {
						if len(line) > endIndex+j+1 {
							if unicode.IsDigit(rune(line[j+endIndex+1])) || unicode.IsLetter(rune(line[j+endIndex+1])) {
								continue
							}
						}

						parsedTime, err := time.Parse(inputTimeLayout, line[j+4:j+endIndex])
						if err != nil {
							formatted = append(formatted, line)
							continue
						}
						line = strings.Replace(line, line[j:j+endIndex+1], parsedTime.Format("03:04PM (-07:00)"), 1)

					} else if line[j:j+4] == "T24(" && !(unicode.IsDigit(rune(line[j-1]))) && !(unicode.IsLetter(rune(line[j-1]))) {
						if len(line) > endIndex+j+1 {
							if unicode.IsDigit(rune(line[j+endIndex+1])) || unicode.IsLetter(rune(line[j+endIndex+1])) {
								continue
							}
						}

						parsedTime, err := time.Parse(inputTimeLayout, line[j+4:j+endIndex])
						if err != nil {
							formatted = append(formatted, line)
							continue
						}

						line = strings.Replace(line, line[j:j+endIndex+1], parsedTime.Format("15:04 (-07:00)"), 1)
					}
				} else {
					break
				}
			}
		}

		formatted = append(formatted, line)
	}

	return formatted
}

func output(outputContent []string, filePath string) {
	file, _ := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)

	for _, line := range outputContent {
		file.WriteString(line)
		file.WriteString(string('\n'))
		fmt.Println(line)
	}
}
