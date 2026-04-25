package service

import (
	"trade/internal/model/entity"

	"github.com/shopspring/decimal"
)

var (
	BuyBook                     = NewOrderBook(entity.BUY)
	SellBook                    = NewOrderBook(entity.SELL)
	MarketPrice decimal.Decimal = decimal.Zero
	SequenceId  int64
)

type MatchResult struct {
	TakeOrder             entity.Order
	MatchDetailRecordList []entity.MatchDetailRecord
}

func NewMatchResult(order entity.Order) *MatchResult {
	return &MatchResult{
		TakeOrder:             order,
		MatchDetailRecordList: []entity.MatchDetailRecord{},
	}
}

func ProcessOrder(sequenceId int64, order entity.Order) *MatchResult {
	matchResult := NewMatchResult(order)
	switch order.Direction {
	case int(entity.BUY):
		// 买单：对手盘是卖盘(SellBook)，未成交放入买盘(BuyBook)
		matchResult.processOrder(sequenceId, order, SellBook, BuyBook)

	case int(entity.SELL):
		// 卖单：对手盘是买盘(BuyBook)，未成交放入卖盘(SellBook)
		matchResult.processOrder(sequenceId, order, BuyBook, SellBook)

	default:
		panic("invalid direction")
	}
	return matchResult
}

// processOrder 撮合核心逻辑
// makerBook: 对手盘订单簿（买单传卖盘，卖单传买盘）
// anotherBook: taker 未完全成交后放入的订单簿（买单放买盘，卖单放卖盘）
func (v *MatchResult) processOrder(sequenceId int64, takerOrder entity.Order, makerBook, anotherBook *OrderBook) {
	SequenceId = sequenceId
	ts := takerOrder.CreatedAt

	takerUnfilledQty := decimal.RequireFromString(takerOrder.UnfilledQuantity)

	for {
		// 获取对手盘最优报价
		makerOrder, err := makerBook.GetFirst()
		if err != nil || makerOrder == nil {
			// 对手盘不存在，退出
			break
		}

		makerPrice := decimal.RequireFromString(makerOrder.Price)
		takerPrice := decimal.RequireFromString(takerOrder.Price)

		if takerOrder.Direction == int(entity.BUY) && takerPrice.LessThan(makerPrice) {
			// 买入价低于卖盘最低价，无法成交
			break
		} else if takerOrder.Direction == int(entity.SELL) && takerPrice.GreaterThan(makerPrice) {
			// 卖出价高于买盘最高价，无法成交
			break
		}

		// 以 Maker 价格成交
		MarketPrice = makerPrice

		makerUnfilledQty := decimal.RequireFromString(makerOrder.UnfilledQuantity)

		// 本次撮合数量取两者较小值
		matchedQty := decimal.Min(takerUnfilledQty, makerUnfilledQty)

		// 记录成交明细
		v.MatchDetailRecordList = append(v.MatchDetailRecordList, entity.MatchDetailRecord{
			Price:      makerPrice,
			Quantity:   matchedQty,
			TakerOrder: takerOrder,
			MakerOrder: *makerOrder,
		})

		// 更新剩余未成交量
		takerUnfilledQty = takerUnfilledQty.Sub(matchedQty)
		makerUnfilledQty = makerUnfilledQty.Sub(matchedQty)

		// 处理对手盘（Maker）成交情况
		if makerUnfilledQty.IsZero() {
			// 对手盘完全成交，从订单簿中删除
			makerOrder.UnfilledQuantity = makerUnfilledQty.String()
			makerOrder.Status = int(entity.FULLY_FILLED)
			makerOrder.UpdatedAt = ts
			_ = makerBook.Remove(*makerOrder)
		} else {
			// 对手盘部分成交，更新剩余量
			makerOrder.UnfilledQuantity = makerUnfilledQty.String()
			makerOrder.Status = int(entity.PARTIAL_FILLED)
			makerOrder.UpdatedAt = ts
			// 注意：红黑树中存的是值拷贝，需要先删后插来更新节点
			_ = makerBook.Remove(*makerOrder)
			_ = makerBook.Add(*makerOrder)
		}

		// Taker 订单完全成交，退出循环
		if takerUnfilledQty.IsZero() {
			takerOrder.UnfilledQuantity = takerUnfilledQty.String()
			takerOrder.Status = int(entity.FULLY_FILLED)
			takerOrder.UpdatedAt = ts
			return
		}
	}

	// Taker 订单未完全成交时，放入对应订单簿
	if takerUnfilledQty.IsPositive() {
		takerOrder.UnfilledQuantity = takerUnfilledQty.String()
		originalQty := decimal.RequireFromString(takerOrder.Quantity)
		if takerUnfilledQty.Equal(originalQty) {
			takerOrder.Status = int(entity.PENDING) // 完全未成交
		} else {
			takerOrder.Status = int(entity.PARTIAL_FILLED) // 部分成交后挂单
		}
		takerOrder.UpdatedAt = ts
		_ = anotherBook.Add(takerOrder)
	}
}
