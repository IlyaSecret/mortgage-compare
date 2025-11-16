package mortgage

type MortgageParams struct {
	PropertyPrice      float64
	Savings            float64
	MonthlyPayment     float64
	AnnualMortgageRate float64
	AnnualBonus        float64
}

type EarlyPaymentParams struct {
	MortgageParams
}

type DepositStrategyParams struct {
	MortgageParams
	AnnualDepositRate float64
}

type Result struct {
	Months        int
	TotalPaid     float64
	TotalInterest float64
}

type EarlyPaymentResult struct {
	Result
}

type DepositStrategyResult struct {
	Result
	DepositBank   float64
	RemainingLoan float64
}
