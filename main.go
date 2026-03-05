package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type QuoteBreakdown struct {
	WeightGrams          float64
	PrintTimeMinutes     float64
	ErrorRiskPct         float64
	AdjustedWeightGrams  float64
	AdjustedTimeHours    float64
	FilamentPricePerKg   float64
	MaterialCost         float64
	PowerConsumptionCost float64
	DepreciationCost     float64
	Subtotal             float64
	Profit               float64
	FinalPrice           float64
	ProfitPct            float64
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Input total weight of project (grams): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	weight, err := strconv.ParseFloat(input, 64)
	if err != nil || weight <= 0 {
		fmt.Fprintln(os.Stderr, "Please enter a valid weight in grams (e.g. 123.4)")
		os.Exit(2)
	}

	fmt.Print("Input total print time (minutes): ")
	input, _ = reader.ReadString('\n')
	input = strings.TrimSpace(input)

	printTimeMinutes, err := strconv.ParseFloat(input, 64)
	if err != nil || printTimeMinutes <= 0 {
		fmt.Fprintln(os.Stderr, "Please enter a valid print time in minutes (e.g. 90)")
		os.Exit(2)
	}

	// ====== FIXED VARIABLES ======
	const filamentPricePerKg = 110.00 // R$ per kg
	const profitPct = 0.50            // 50% profit margin
	const machinePowerW = 1300.0      // printer power in watts
	const kWhCost = 0.953             // R$ per kWh
	const depreciationPerHour = 2.5   // R$2,50 per hour
	const errorRiskPct = 0.15         // 15% error risk
	// =============================

	// Apply error risk: add 15% to filament and time
	adjustedWeight := weight * (1 + errorRiskPct)
	adjustedTimeHours := (printTimeMinutes / 60.0) * (1 + errorRiskPct)

	// Material cost
	filamentKg := adjustedWeight / 1000.0
	materialCost := filamentKg * filamentPricePerKg

	// Power consumption cost
	powerKWh := (machinePowerW / 1000.0) * adjustedTimeHours
	powerConsumptionCost := powerKWh * kWhCost

	// Printer depreciation cost
	depreciationCost := depreciationPerHour * adjustedTimeHours

	// Subtotal before profit
	subtotal := materialCost + powerConsumptionCost + depreciationCost

	// Profit applied on subtotal
	profit := subtotal * profitPct

	finalPrice := subtotal + profit

	q := QuoteBreakdown{
		WeightGrams:          weight,
		PrintTimeMinutes:     printTimeMinutes,
		ErrorRiskPct:         errorRiskPct,
		AdjustedWeightGrams:  adjustedWeight,
		AdjustedTimeHours:    adjustedTimeHours,
		FilamentPricePerKg:   filamentPricePerKg,
		MaterialCost:         materialCost,
		PowerConsumptionCost: powerConsumptionCost,
		DepreciationCost:     depreciationCost,
		Subtotal:             subtotal,
		Profit:               profit,
		FinalPrice:           finalPrice,
		ProfitPct:            profitPct,
	}

	printQuote(q)
}

func printQuote(q QuoteBreakdown) {
	fmt.Println("=== 3D Print Quote ===")
	fmt.Printf("Weight:              %.2f g\n", q.WeightGrams)
	fmt.Printf("Print time:          %.0f min\n", q.PrintTimeMinutes)
	fmt.Printf("Error risk:          %.0f%%\n", q.ErrorRiskPct*100)
	fmt.Printf("Adjusted weight:     %.2f g\n", q.AdjustedWeightGrams)
	fmt.Printf("Adjusted time:       %.2f hours\n", q.AdjustedTimeHours)
	fmt.Printf("Filament price:      %.2f per kg\n", q.FilamentPricePerKg)
	fmt.Println()

	fmt.Printf("Material cost:       %.2f\n", round2(q.MaterialCost))
	fmt.Printf("Power consumption:   %.2f\n", round2(q.PowerConsumptionCost))
	fmt.Printf("Printer depreciation:%.2f\n", round2(q.DepreciationCost))
	fmt.Printf("Subtotal:            %.2f\n", round2(q.Subtotal))
	fmt.Printf("Profit:              %.2f (%.0f%%)\n", round2(q.Profit), q.ProfitPct*100)
	fmt.Println("---------------------------")
	fmt.Printf("Final price:         %.2f\n", round2(q.FinalPrice))
}
