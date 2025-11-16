package mortgage

import "math"

func CalculateAnnualPayment(LoanAmount float64,
	AnnualMortgageRate float64,
	MortgageTerm int) float64 {
	r := AnnualMortgageRate / 12

	annuityPayment := LoanAmount * (r / (1 - math.Pow(1+r, float64(-MortgageTerm*12))))

	return annuityPayment
}
