package entity

import "github.com/shopspring/decimal"

type MatchDetailRecord struct {
	Price      decimal.Decimal
	Quantity   decimal.Decimal
	TakerOrder Order
	MakerOrder Order
}
