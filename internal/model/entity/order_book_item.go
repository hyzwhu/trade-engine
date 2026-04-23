package entity

import "github.com/shopspring/decimal"

type OrderBookItem struct {
	Price    decimal.Decimal
	Quantity decimal.Decimal
}
