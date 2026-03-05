# quote-3dprint

A CLI tool to generate cost quotes for 3D printing projects.

## Requirements

- [Go](https://go.dev/dl/) 1.18+

## How to run

```bash
go run main.go
```

You will be prompted for:

1. **Total weight** of the project in grams
2. **Total print time** in minutes

The tool then calculates and displays a full quote breakdown including material cost, power consumption, printer depreciation, error risk margin (15%), and profit.
