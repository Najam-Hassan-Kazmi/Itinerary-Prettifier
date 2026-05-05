package main

import (
	"fmt"
	"os"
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
		fmt.Println("\033[31m" + "Wrong Command!" + "\033[0m" + "\nitinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv")
		os.Exit(0)
	}

	inputFile, outputFile, airportFile := os.Args[1], os.Args[2], os.Args[3]

	//Exception Handling==============================================================
	if inputFile == "" {
		fmt.Println("Input file is 404!" + "\033[31m" + " YOU **** 🤬" + "\033[0m")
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
