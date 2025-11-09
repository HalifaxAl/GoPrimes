
# Identify Prime v2

Small Go program that finds prime numbers using big integers. It applies cheap digit-based heuristics (evenness, divisible by 3, trailing 5) before doing trial division by previously found primes.

## Features
- Finds prime numbers using efficient heuristics and trial division
- Default output is the first 25 primes, but you can specify any count
- Displays primes in 10 columns for readability
- Measures and reports the duration of the analysis (nanoseconds)
- `--file` option writes output to a timestamped file in `/tmp/identifyprime`

## Requirements
- Go 1.20 or newer

## Usage

### Build and run
```bash
cd /home/alex/Projects/goprimes
go run ./cmd/identifyprime
```

### Find a custom number of primes
```bash
go run ./cmd/identifyprime 100
```

### Write output to a file (recommended for large counts)
```bash
go run ./cmd/identifyprime 2500 --file
```
Output will be saved to `/tmp/identifyprime/primes_output_2500_YYYYMMDD_HHMMSS.txt`.

### Command-line options
- `[count]` (optional): Number of primes to find (must be >0, default is 25)
- `--file` (optional): Write output to a timestamped file in `/tmp/identifyprime` instead of printing to console

## Example output
```
		 2     3     5     7    11    13    17    19    23    29
	 ...

Elapsed time: 1234567 nanoseconds
```

## Run tests
```bash
go test ./...
```

## License
MIT (or specify your license here)
