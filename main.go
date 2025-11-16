package main

import (
	"fmt"
	"mortgage-compare/mortgage"
)

func main() {
	generalParams := mortgage.MortgageParams{
		PropertyPrice:      11000000,
		Savings:            3000000,
		MonthlyPayment:     120000,
		AnnualMortgageRate: 0.05,
		AnnualBonus:        300000,
	}

	depositStrategyParams := mortgage.DepositStrategyParams{
		MortgageParams:    generalParams,
		AnnualDepositRate: 0.145,
	}

	earlyPaymentParams := mortgage.EarlyPaymentParams{
		MortgageParams: generalParams,
	}

	earlyPaymentResult := mortgage.EarlyPayment(earlyPaymentParams)
	fmt.Printf("Результаты досрочного погашения:\n")
	fmt.Printf("Общее количество месяцев: %d\n", earlyPaymentResult.Months)
	fmt.Printf("Общая сумма выплат: %.2f\n", earlyPaymentResult.TotalPaid)
	fmt.Printf("Переплата по процентам: %.2f\n", earlyPaymentResult.TotalInterest)
	fmt.Println("\n------------------------------\n")
	minimalPaymentWithDeposit := mortgage.MinimalPaymentWithDeposit(depositStrategyParams)
	fmt.Printf("Результаты погашения с использованием вклада:\n")
	fmt.Printf("Общее количество месяцев: %d\n", minimalPaymentWithDeposit.Months)
	fmt.Printf("Общая сумма выплат по ипотеке: %.2f\n", minimalPaymentWithDeposit.TotalPaid)
	fmt.Printf("Переплата по процентам: %.2f\n", minimalPaymentWithDeposit.TotalInterest)
	fmt.Printf("Количество денег на вкладе: %.2f\n", minimalPaymentWithDeposit.DepositBank)
	fmt.Printf("Оставшаяся сумма ипотеки: %.2f\n", minimalPaymentWithDeposit.RemainingLoan)
}
