# Identify Prime v1

Small Go program that finds the first 25 prime numbers using big integers. It applies cheap digit-based heuristics (evenness, divisible by 3, trailing 5) before doing trial division by previously found primes.

Build and run

```bash
cd /home/alex/Projects/goprimes
go run ./cmd/identifyprime
```

Run tests

```bash
go test ./...
```
