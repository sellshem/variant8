package main

import (
	"fmt"

	"variant8/pkg/deliverycalc"

	"github.com/fatih/color"
)

func main() {
	length := 50.0
	width := 40.0
	height := 30.0
	divisor := 5000.0
	weight := 8.5
	pricePerKg := 4.2
	remoteFee := 10.0
	city := "Berlin"

	cost, err := deliverycalc.DeliveryCost(
		length, width, height, divisor,
		weight, pricePerKg,
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	err = deliverycalc.ApplyRemoteAreaFee(&cost, remoteFee)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	report, err := deliverycalc.FormatDeliveryReport(city, weight, cost)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	color.Cyan("\n=== DELIVERY REPORT ===")
	fmt.Println(report)
}
