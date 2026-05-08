package internal

import (
	"fmt"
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

func FormatInput(input []string, airports []Airport) []string {

	inputTimeLayout := "2006-01-02T15:04Z07:00"
	formatted := []string{}

	for _, line := range input {

		//Formatting Codes======================================================================
		for _, airport := range airports {

			if strings.Contains(line, "##"+airport.icao_code) {

				//Malformed Row Check===========================================================
				if airport.name == "" || airport.icao_code == "" || airport.isoCountry == "" || airport.municipality == "" || airport.iata_code == "" || airport.coordinates == "" {
					fmt.Println("\033[31mAirport data is \033[04mkhallaass!\033[0m")
					os.Exit(0)
				}

				//Trash Trailing Check==========================================================
				startIndex := strings.Index(line, "##")
				endIndex := strings.Index(line, "##") + 5

				if startIndex != 0 {
					if unicode.IsDigit(rune(line[startIndex-1])) || unicode.IsLetter(rune(line[startIndex-1])) {
						continue
					}
				}

				// fmt.Printf("line:%s\n length of line: %d\nstartInd: %d - %s\nendInd: %d - %s\n\n\n", line, len(line), startIndex, string(line[startIndex]), endIndex, string(line[endIndex]))
				if len(line) > endIndex+1 {
					if unicode.IsDigit(rune(line[endIndex+1])) || unicode.IsLetter(rune(line[endIndex+1])) {
						continue
					}
				}

				if strings.Contains(airport.name, "\uFFFD") || airport.name == "" {
					fmt.Println("\033[31m" + "Airport name is malformed... " + "\033[1m" + "or missing... " + "\033[4m" + " or a secret agent... or a prankster... or" + "\033[0m")
					os.Exit(0)
				}

				line = strings.Replace(line, "##"+airport.icao_code, "\033[92m"+airport.name+"\033[0m", -1)
			}

			if strings.Contains(line, "#"+airport.iata_code) {

				//Malformed Row Check===========================================================
				if airport.name == "" || airport.icao_code == "" || airport.isoCountry == "" || airport.municipality == "" || airport.iata_code == "" || airport.coordinates == "" {
					fmt.Println("\033[31mAirport data is \033[04mkhallaass!\033[0m")
					os.Exit(0)
				}

				//Trash Trailing Check==========================================================
				startIndex := strings.Index(line, "#")
				endIndex := strings.Index(line, "#") + 3
				// fmt.Printf("CHECK\n%s", string(line[endIndex]))
				// fmt.Printf("%s", string(line[endIndex]))

				if startIndex != 0 {
					if unicode.IsDigit(rune(line[startIndex-1])) || unicode.IsLetter(rune(line[startIndex-1])) {
						continue
					}
				}

				if len(line) > endIndex+1 {
					if unicode.IsDigit(rune(line[endIndex+1])) || unicode.IsLetter(rune(line[endIndex+1])) {
						// fmt.Printf("Entered===============Suffic\n%s", string(line[endIndex+1]))
						continue
					}
				}

				if strings.Contains(airport.name, "\uFFFD") || airport.name == "" {
					fmt.Println("\033[31m" + "Airport name is malformed... " + "\033[1m" + "or missing... " + "\033[4m" + " or a secret agent... or a prankster... or" + "\033[0m")
					os.Exit(0)
				}

				line = strings.Replace(line, "#"+airport.iata_code, "\033[92m"+airport.name+"\033[0m", -1)
			}

			if strings.Contains(line, "*\033[92m"+airport.name) {
				if strings.Contains(airport.municipality, "\uFFFD") || airport.municipality == "" {
					fmt.Println("\033[31m" + "Airport name is malformed... " + "\033[1m" + "or missing... " + "\033[4m" + " or a secret agent... or a prankster... or" + "\033[0m")
					os.Exit(0)
				}

				line = strings.Replace(line, "*\033[92m"+airport.name, "\033[92m"+airport.municipality, -1)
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
							continue
						}
						line = strings.Replace(line, line[j:j+endIndex+1], "\033[34m"+parsedTime.Format("02 Jan 2006")+"\033[0m", 1)

					} else if line[j:j+4] == "T12(" && !(unicode.IsDigit(rune(line[j-1]))) && !(unicode.IsLetter(rune(line[j-1]))) {
						if len(line) > endIndex+j+1 {
							if unicode.IsDigit(rune(line[j+endIndex+1])) || unicode.IsLetter(rune(line[j+endIndex+1])) {
								continue
							}
						}

						parsedTime, err := time.Parse(inputTimeLayout, line[j+4:j+endIndex])
						if err != nil {
							continue
						}
						line = strings.Replace(line, line[j:j+endIndex+1], "\033[34m"+parsedTime.Format("03:04PM (-07:00)")+"\033[0m", 1)

					} else if line[j:j+4] == "T24(" && !(unicode.IsDigit(rune(line[j-1]))) && !(unicode.IsLetter(rune(line[j-1]))) {
						if len(line) > endIndex+j+1 {
							if unicode.IsDigit(rune(line[j+endIndex+1])) || unicode.IsLetter(rune(line[j+endIndex+1])) {
								continue
							}
						}

						parsedTime, err := time.Parse(inputTimeLayout, line[j+4:j+endIndex])
						if err != nil {
							continue
						}

						line = strings.Replace(line, line[j:j+endIndex+1], "\033[34m"+parsedTime.Format("15:04 (-07:00)")+"\033[0m", 1)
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
