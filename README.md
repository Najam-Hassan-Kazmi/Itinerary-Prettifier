# Prettifier
![Banner](./assets/banner.png)
A command-line tool that transforms airport codes into readable airport names and cities, while formatting ISO timestamps into human-readable dates and times.

## Features

- Converts ICAO/IATA codes (e.g., `#LHR`, `##EDDW`) to full airport names or city names
- Formats ISO timestamps into readable formats

<br><br>
### This input:
![Input](./assets/input.png)

<br><br>
### Converts to:
![Output on Terminal](./assets/printed-output.png)



- Identifies malformed or corrupted airport data with clear error messages
![Error Message](./assets/funny-error.png)

## Usage

```bash
go run . ./input.txt ./output.txt ./airport-lookup.csv
```

## Project Structure
```
prettifier/
├── main.go
├── internal/
│   ├── FormatInput.go
│   ├── GetAirportData.go
│   ├── GetAirportData.go
│   ├── Output.go
│   └── Header.go
├── assets/
│   ├── banner.png
│   ├── program-header.png
│   ├── printed-output.png
│   ├── input.png
│   └── funny-error.png
├── input.txt
├── output.txt
├── airport-lookup.csv
└── go.mod
```

![Header Art](./assets/program-header.png)


# Thanks for your attention!
