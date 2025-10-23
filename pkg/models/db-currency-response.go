package models

type CurrencyDbResponse struct {
	Symbol             string
	Current_price      float64
	Min_price          float64
	Max_price          float64
	Volatility_percent float64
}
