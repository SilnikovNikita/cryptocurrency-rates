package entities

type Currency struct {
	Symbol                      string
	Price                       float64
	Timestamp                   int64
	CurrentDayLow               float64
	CurrentDayHigh              float64
	CurrentHourChangePercentage float64
}
