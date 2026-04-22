package entity

import (
	"github.com/shopspring/decimal"
)

type TransferType string

const (
	// 可用转可用
	AVAILABLE_TO_AVAILABLE TransferType = "AVAILABLE_TO_AVAILABLE"

	// 可用转冻结
	AVAILABLE_TO_FROZEN TransferType = "AVAILABLE_TO_FROZEN"

	// 冻结转可用
	FROZEN_TO_AVAILABLE TransferType = "FROZEN_TO_AVAILABLE"
)

type Asset struct {
	// 可用
	Avaialbe decimal.Decimal

	// 冻结
	Frozen decimal.Decimal
}

type AssetType string

const (
	BTC  AssetType = "BTC"
	ETH  AssetType = "ETH"
	USDT AssetType = "USDT"
)
