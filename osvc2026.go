package taxcz

// Tax calculation constants for 2026 (verified with Czech Financial Administration)
const (
	// MaxIncomeForPausalDefault is the maximum income for flat-rate expense deduction (paušální výdaje)
	// Above this amount, the expense rate only applies to the first 2,000,000 CZK
	MaxIncomeForPausalDefault = 2000000

	// TaxBracket1LimitDefault is the income threshold for the first tax bracket
	// Calculated as 36× average monthly salary for 2026
	TaxBracket1LimitDefault = 1762812

	// TaxRate1Default is the tax rate for the first bracket (income up to 1,762,812 CZK)
	TaxRate1Default = 0.15 // 15%

	// TaxRate2Default is the tax rate for the second bracket (income above 1,762,812 CZK)
	TaxRate2Default = 0.23 // 23%

	// TaxDiscountDefault is the basic taxpayer discount (sleva na poplatníka)
	TaxDiscountDefault = 30840

	// SocialInsuranceRateDefault is the social insurance rate for OSVČ
	SocialInsuranceRateDefault = 0.292 // 29.2%

	// HealthInsuranceRateDefault is the health insurance rate for OSVČ
	HealthInsuranceRateDefault = 0.135 // 13.5%

	// BaseReductionRateDefault is the reduction rate applied to tax base for social/health insurance
	// Insurance is calculated from 50% of the tax base
	BaseReductionRateDefault = 0.5 // 50%
)

// OSVC2026 calculates taxes for self-employed individuals (OSVČ) in Czech Republic for 2026
type OSVC2026 struct {
	// Tax calculation constants for 2026
	MaxIncomeForPausal  float64 // Maximum income for flat-rate expense deduction
	ExpenseRate         float64 // Flat-rate expense deduction rate (e.g., 0.60 for 60%)
	TaxBracket1Limit    float64 // First tax bracket limit
	TaxRate1            float64 // Tax rate for first bracket (15%)
	TaxRate2            float64 // Tax rate for second bracket (23%)
	TaxDiscount         float64 // Tax discount
	SocialInsuranceRate float64 // Social insurance rate (29.2%)
	HealthInsuranceRate float64 // Health insurance rate (13.5%)
	BaseReductionRate   float64 // Base reduction rate for social/health (50%)
}

// NewOSVC2026 creates a new OSVC2026 calculator with default 2026 values
// expenseRate: flat-rate expense deduction (e.g., 0.60 for 60%)
func NewOSVC2026(expenseRate float64) *OSVC2026 {
	return &OSVC2026{
		MaxIncomeForPausal:  MaxIncomeForPausalDefault,
		ExpenseRate:         expenseRate,
		TaxBracket1Limit:    TaxBracket1LimitDefault,
		TaxRate1:            TaxRate1Default,
		TaxRate2:            TaxRate2Default,
		TaxDiscount:         TaxDiscountDefault,
		SocialInsuranceRate: SocialInsuranceRateDefault,
		HealthInsuranceRate: HealthInsuranceRateDefault,
		BaseReductionRate:   BaseReductionRateDefault,
	}
}

// TaxResult contains the breakdown of all tax calculations
type TaxResult struct {
	Income           float64 // Total income
	TaxBase          float64 // Tax base (after expense deduction)
	IncomeTax        float64 // Income tax
	SocialHealthBase float64 // Base for social and health insurance
	SocialInsurance  float64 // Social insurance
	HealthInsurance  float64 // Health insurance
	TotalTax         float64 // Total tax
}

// Calculate computes all taxes for the given income
func (o *OSVC2026) Calculate(income float64) *TaxResult {
	result := &TaxResult{
		Income: income,
	}

	// Calculate tax base
	result.TaxBase = o.calculateTaxBase(income)

	// Calculate income tax
	result.IncomeTax = o.calculateIncomeTax(result.TaxBase)

	// Calculate base for social and health insurance
	socialHealthBase := result.TaxBase * o.BaseReductionRate
	result.SocialHealthBase = socialHealthBase

	// Calculate social insurance
	result.SocialInsurance = socialHealthBase * o.SocialInsuranceRate

	// Calculate health insurance
	result.HealthInsurance = socialHealthBase * o.HealthInsuranceRate

	// Calculate total tax
	result.TotalTax = result.IncomeTax + result.SocialInsurance + result.HealthInsurance

	return result
}

// calculateTaxBase computes the tax base after applying the flat-rate expense deduction
func (o *OSVC2026) calculateTaxBase(income float64) float64 {
	// If income exceeds max pausal, apply expense rate only to max amount
	if income > o.MaxIncomeForPausal {
		excess := income - o.MaxIncomeForPausal
		return (o.MaxIncomeForPausal * (1 - o.ExpenseRate)) + excess
	}

	return income * (1 - o.ExpenseRate)
}

// calculateIncomeTax computes the income tax based on the tax base
func (o *OSVC2026) calculateIncomeTax(taxBase float64) float64 {
	if taxBase > o.TaxBracket1Limit {
		return (o.TaxBracket1Limit * o.TaxRate1) +
			((taxBase - o.TaxBracket1Limit) * o.TaxRate2) -
			o.TaxDiscount
	}

	return (taxBase * o.TaxRate1) - o.TaxDiscount
}
