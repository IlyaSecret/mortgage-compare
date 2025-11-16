package mortgage

const minimalDownPayment = 0.2

func MinimalPaymentWithDeposit(params DepositStrategyParams) DepositStrategyResult {
	var result DepositStrategyResult
	result.Months = 0
	result.TotalPaid = 0
	result.TotalInterest = 0

	loanAmount := params.PropertyPrice * (1 - minimalDownPayment)
	depositAmount := params.Savings - (params.PropertyPrice * minimalDownPayment)
	annuityPayment := CalculateAnnualPayment(loanAmount, params.AnnualMortgageRate, 30)

	for loanAmount > depositAmount {
		result.Months++

		monthlyInterest := loanAmount * params.AnnualMortgageRate / 12
		loanAmount += monthlyInterest

		loanMonthlyPayment := annuityPayment
		if loanAmount < annuityPayment {
			loanMonthlyPayment = loanAmount
		}

		extraPayment := params.MonthlyPayment - loanMonthlyPayment
		if extraPayment < 0 {
			extraPayment = 0
		}

		loanAmount -= loanMonthlyPayment
		result.TotalPaid += loanMonthlyPayment
		result.TotalInterest += monthlyInterest

		depositAmount += depositAmount * (params.AnnualDepositRate / 12)
		depositAmount += extraPayment

		if result.Months%12 == 0 {
			depositAmount += params.AnnualBonus
		}
	}

	result.DepositBank = depositAmount
	result.RemainingLoan = loanAmount
	return result
}

func EarlyPayment(params EarlyPaymentParams) EarlyPaymentResult {
	var result EarlyPaymentResult
	result.Months = 0
	result.TotalPaid = 0
	result.TotalInterest = 0

	loanAmount := params.PropertyPrice - params.Savings
	remainingLoan := loanAmount

	for remainingLoan > 0 {
		result.Months++
		payment := params.MonthlyPayment
		monthlyInterest := remainingLoan * (params.AnnualMortgageRate / 12)
		result.TotalInterest += monthlyInterest
		remainingLoan += monthlyInterest

		if result.Months%12 == 0 {
			payment += params.AnnualBonus
		}

		if payment > remainingLoan {
			payment = remainingLoan
		}

		remainingLoan -= payment
		result.TotalPaid += payment
	}

	return result
}
