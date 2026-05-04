package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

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
			// fmt.Printf("Entered IF ERROR ! nil: %v\n\n\n\n", err)
			break
		} else if err == io.EOF {
			break
		}

		readableData = append(readableData, entry)
	}

	titleRow := readableData[0]

	if len(titleRow) != 6 {
		fmt.Printf("Nearly Headless Nick! Head Row is malformed.")
		os.Exit(0)
	}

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
		default:
			fmt.Printf("Title row is messed up!\n%s: %s", titleString, neededHeaders[i])
			os.Exit(0)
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
