package main

import (
	"flag"
	"fmt"

	"github.com/aeb05/taxcz"
)

func main() {
	// Define command-line flags
	income := flag.Float64("income", 3666568.0, "Total income in CZK")
	expenseRate := flag.Float64("pausal", 0.60, "Flat-rate expense deduction (e.g., 0.60 for 60%)")
	flag.Parse()

	// Create calculator for 2026
	calc := taxcz.NewOSVC2026(*expenseRate)

	// Calculate taxes
	result := calc.Calculate(*income)

	// Print results
	fmt.Printf("OSVC Tax Calculation for 2026\n")
	fmt.Printf("==============================\n\n")
	fmt.Printf("Income:                      %15.2f CZK\n", result.Income)
	fmt.Printf("Tax Base:                    %15.2f CZK\n", result.TaxBase)
	fmt.Printf("Income Tax:                  %15.2f CZK\n", result.IncomeTax)
	fmt.Printf("Social/Health Base:          %15.2f CZK\n", result.SocialHealthBase)
	fmt.Printf("Social Insurance:            %15.2f CZK\n", result.SocialInsurance)
	fmt.Printf("Health Insurance:            %15.2f CZK\n", result.HealthInsurance)
	fmt.Printf("\n")
	fmt.Printf("Total Tax:                   %15.2f CZK\n", result.TotalTax)
	fmt.Printf("\n")
	fmt.Printf("Net Income:                  %15.2f CZK\n", result.Income-result.TotalTax)
}
