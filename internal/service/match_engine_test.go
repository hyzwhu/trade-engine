package service

import (
	"testing"
	"trade/internal/model/entity"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// resetEngine 重置全局状态，保证每个测试用例互不干扰
func resetEngine() {
	BuyBook = NewOrderBook(entity.BUY)
	SellBook = NewOrderBook(entity.SELL)
	MarketPrice = decimal.Zero
	SequenceId = 0
}

// newOrder 快速构建一个测试用订单
func newOrder(seqId int64, direction entity.Direction, price, quantity string) entity.Order {
	return entity.Order{
		SequenceId:       seqId,
		Direction:        int(direction),
		Price:            price,
		Quantity:         quantity,
		UnfilledQuantity: quantity,
		Status:           int(entity.PENDING),
		CreatedAt:        gtime.Now(),
		UpdatedAt:        gtime.Now(),
	}
}

// ------------------------------------------------------------
// 场景一：对手盘为空，Taker 直接挂单
// 买单进来，卖盘为空 → 买单放入买盘，无成交记录
// ------------------------------------------------------------
func TestProcessOrder_NoMaker_TakerPending(t *testing.T) {
	resetEngine()

	buyOrder := newOrder(1, entity.BUY, "100", "10")
	result := ProcessOrder(1, buyOrder)

	// 无成交记录
	assert.Empty(t, result.MatchDetailRecordList)

	// 买盘应有 1 条挂单
	first, err := BuyBook.GetFirst()
	assert.NoError(t, err)
	assert.NotNil(t, first)
	assert.Equal(t, int64(1), first.SequenceId)
	assert.Equal(t, "10", first.UnfilledQuantity)
	assert.Equal(t, int(entity.PENDING), first.Status)

	// MarketPrice 未变动
	assert.True(t, MarketPrice.IsZero())
}

// ------------------------------------------------------------
// 场景二：价格不满足条件，无法撮合
// 买盘已有报价 100，新来卖单报价 105（高于买盘最高价）→ 无成交，卖单挂入卖盘
// ------------------------------------------------------------
func TestProcessOrder_PriceGap_NoMatch(t *testing.T) {
	resetEngine()

	// 先挂一个买单
	buyOrder := newOrder(1, entity.BUY, "100", "10")
	ProcessOrder(1, buyOrder)

	// 来一个卖单，报价高于买盘最高价
	sellOrder := newOrder(2, entity.SELL, "105", "5")
	result := ProcessOrder(2, sellOrder)

	// 无成交
	assert.Empty(t, result.MatchDetailRecordList)

	// 买盘仍有挂单
	buyFirst, err := BuyBook.GetFirst()
	assert.NoError(t, err)
	assert.Equal(t, int64(1), buyFirst.SequenceId)

	// 卖盘也有挂单
	sellFirst, err := SellBook.GetFirst()
	assert.NoError(t, err)
	assert.Equal(t, int64(2), sellFirst.SequenceId)
}

// ------------------------------------------------------------
// 场景三：买单价格等于卖单价格，应能撮合
// ------------------------------------------------------------
func TestProcessOrder_PriceEqual_ShouldMatch(t *testing.T) {
	resetEngine()

	// 卖盘价格 100，买单价格 100 → 应能成交
	sellOrder := newOrder(1, entity.SELL, "100", "5")
	ProcessOrder(1, sellOrder)

	buyOrder := newOrder(2, entity.BUY, "100", "5")
	result := ProcessOrder(2, buyOrder)

	assert.Len(t, result.MatchDetailRecordList, 1)
}

// ------------------------------------------------------------
// 场景四：Taker 完全成交（数量与 Maker 相等）
// 卖盘挂单 price=100, qty=10；买单 price=100, qty=10 → 完全成交
// ------------------------------------------------------------
func TestProcessOrder_FullMatch_EqualQuantity(t *testing.T) {
	resetEngine()

	// 先挂一个卖单（Maker）
	sellOrder := newOrder(1, entity.SELL, "100", "10")
	ProcessOrder(1, sellOrder)

	// 买单（Taker）进来，完全撮合
	buyOrder := newOrder(2, entity.BUY, "100", "10")
	result := ProcessOrder(2, buyOrder)

	// 应有 1 条成交记录
	assert.Len(t, result.MatchDetailRecordList, 1)
	rec := result.MatchDetailRecordList[0]
	assert.True(t, decimal.RequireFromString("100").Equal(rec.Price))
	assert.True(t, decimal.RequireFromString("10").Equal(rec.Quantity))

	// 成交价格更新
	assert.True(t, decimal.RequireFromString("100").Equal(MarketPrice))

	// 买盘和卖盘均应为空
	_, err := BuyBook.GetFirst()
	assert.Error(t, err, "买盘应为空")

	_, err = SellBook.GetFirst()
	assert.Error(t, err, "卖盘应为空")
}

// ------------------------------------------------------------
// 场景五：Taker 数量 < Maker，Maker 部分成交，Taker 完全成交
// 卖盘挂单 qty=20；买单 qty=10 → 买单完全成交，卖盘剩余 10
// ------------------------------------------------------------
func TestProcessOrder_TakerFullFill_MakerPartial(t *testing.T) {
	resetEngine()

	// Maker：卖单 qty=20
	sellOrder := newOrder(1, entity.SELL, "100", "20")
	ProcessOrder(1, sellOrder)

	// Taker：买单 qty=10
	buyOrder := newOrder(2, entity.BUY, "100", "10")
	result := ProcessOrder(2, buyOrder)

	// 1 条成交记录，成交量 10
	assert.Len(t, result.MatchDetailRecordList, 1)
	assert.True(t, decimal.RequireFromString("10").Equal(result.MatchDetailRecordList[0].Quantity))

	// 卖盘剩余挂单未成交量应为 10
	sellFirst, err := SellBook.GetFirst()
	assert.NoError(t, err)
	assert.Equal(t, "10", sellFirst.UnfilledQuantity)
	assert.Equal(t, int(entity.PARTIAL_FILLED), sellFirst.Status)

	// 买盘应为空（Taker 完全成交不挂单）
	_, err = BuyBook.GetFirst()
	assert.Error(t, err, "买盘应为空")
}

// ------------------------------------------------------------
// 场景六：Taker 数量 > Maker，Maker 完全成交，Taker 部分成交后挂单
// 卖盘挂单 qty=5；买单 qty=10 → 卖单完全成交，买单剩余 5 挂入买盘
// ------------------------------------------------------------
func TestProcessOrder_MakerFullFill_TakerPartial(t *testing.T) {
	resetEngine()

	// Maker：卖单 qty=5
	sellOrder := newOrder(1, entity.SELL, "100", "5")
	ProcessOrder(1, sellOrder)

	// Taker：买单 qty=10
	buyOrder := newOrder(2, entity.BUY, "100", "10")
	result := ProcessOrder(2, buyOrder)

	// 1 条成交记录，成交量 5
	assert.Len(t, result.MatchDetailRecordList, 1)
	assert.True(t, decimal.RequireFromString("5").Equal(result.MatchDetailRecordList[0].Quantity))

	// 卖盘应为空（Maker 完全成交）
	_, err := SellBook.GetFirst()
	assert.Error(t, err, "卖盘应为空")

	// 买盘应有剩余挂单，qty=5，状态 PARTIAL_FILLED
	buyFirst, err := BuyBook.GetFirst()
	assert.NoError(t, err)
	assert.Equal(t, "5", buyFirst.UnfilledQuantity)
	assert.Equal(t, int(entity.PARTIAL_FILLED), buyFirst.Status)
}

// ------------------------------------------------------------
// 场景七：Taker 依次吃掉多个 Maker
// 卖盘：seq=1 price=99 qty=3，seq=2 price=100 qty=4
// 买单：price=101 qty=10 → 先撮合 price=99(qty=3)，再撮合 price=100(qty=4)，剩余 3 挂入买盘
// ------------------------------------------------------------
func TestProcessOrder_MultiMakerFill(t *testing.T) {
	resetEngine()

	// 先放两个卖单（Maker），价格不同
	sellOrder1 := newOrder(1, entity.SELL, "99", "3")
	ProcessOrder(1, sellOrder1)

	sellOrder2 := newOrder(2, entity.SELL, "100", "4")
	ProcessOrder(2, sellOrder2)

	// 买单（Taker），价格足够高，可以吃掉两档
	buyOrder := newOrder(3, entity.BUY, "101", "10")
	result := ProcessOrder(3, buyOrder)

	// 应有 2 条成交记录
	assert.Len(t, result.MatchDetailRecordList, 2)

	// 第一笔：price=99, qty=3
	rec0 := result.MatchDetailRecordList[0]
	assert.True(t, decimal.RequireFromString("99").Equal(rec0.Price))
	assert.True(t, decimal.RequireFromString("3").Equal(rec0.Quantity))

	// 第二笔：price=100, qty=4
	rec1 := result.MatchDetailRecordList[1]
	assert.True(t, decimal.RequireFromString("100").Equal(rec1.Price))
	assert.True(t, decimal.RequireFromString("4").Equal(rec1.Quantity))

	// 最终成交价为最后一个 Maker 价格
	assert.True(t, decimal.RequireFromString("100").Equal(MarketPrice))

	// 卖盘已清空
	_, err := SellBook.GetFirst()
	assert.Error(t, err, "卖盘应为空")

	// 买盘剩余 10-3-4=3，状态 PARTIAL_FILLED
	buyFirst, err := BuyBook.GetFirst()
	assert.NoError(t, err)
	assert.Equal(t, "3", buyFirst.UnfilledQuantity)
	assert.Equal(t, int(entity.PARTIAL_FILLED), buyFirst.Status)
}

// ------------------------------------------------------------
// 场景八：卖单吃掉多个买单 Maker
// 买盘：seq=1 price=102 qty=2，seq=2 price=101 qty=3
// 卖单：price=100 qty=6 → 先撮合 price=102(qty=2)，再撮合 price=101(qty=3)，剩余 1 挂入卖盘
// ------------------------------------------------------------
func TestProcessOrder_SellTaker_MultiMakerFill(t *testing.T) {
	resetEngine()

	buyOrder1 := newOrder(1, entity.BUY, "102", "2")
	ProcessOrder(1, buyOrder1)

	buyOrder2 := newOrder(2, entity.BUY, "101", "3")
	ProcessOrder(2, buyOrder2)

	sellOrder := newOrder(3, entity.SELL, "100", "6")
	result := ProcessOrder(3, sellOrder)

	assert.Len(t, result.MatchDetailRecordList, 2)

	// 第一笔：价格最高的买单先撮合，price=102, qty=2
	rec0 := result.MatchDetailRecordList[0]
	assert.True(t, decimal.RequireFromString("102").Equal(rec0.Price))
	assert.True(t, decimal.RequireFromString("2").Equal(rec0.Quantity))

	// 第二笔：price=101, qty=3
	rec1 := result.MatchDetailRecordList[1]
	assert.True(t, decimal.RequireFromString("101").Equal(rec1.Price))
	assert.True(t, decimal.RequireFromString("3").Equal(rec1.Quantity))

	// 买盘已清空
	_, err := BuyBook.GetFirst()
	assert.Error(t, err, "买盘应为空")

	// 卖盘剩余 6-2-3=1，状态 PARTIAL_FILLED
	sellFirst, err := SellBook.GetFirst()
	assert.NoError(t, err)
	assert.Equal(t, "1", sellFirst.UnfilledQuantity)
	assert.Equal(t, int(entity.PARTIAL_FILLED), sellFirst.Status)
}

// ------------------------------------------------------------
// 场景九：无效方向 panic
// ------------------------------------------------------------
func TestProcessOrder_InvalidDirection_Panic(t *testing.T) {
	resetEngine()
	assert.Panics(t, func() {
		ProcessOrder(1, entity.Order{
			Direction:        999,
			Price:            "100",
			Quantity:         "10",
			UnfilledQuantity: "10",
		})
	})
}

// ------------------------------------------------------------
// 场景十：SequenceId 更新
// ------------------------------------------------------------
func TestProcessOrder_SequenceIdUpdated(t *testing.T) {
	resetEngine()
	order := newOrder(42, entity.BUY, "100", "5")
	ProcessOrder(42, order)
	assert.Equal(t, int64(42), SequenceId)
}

// ------------------------------------------------------------
// 场景十一：成交记录正确记录 TakerOrder 和 MakerOrder
// ------------------------------------------------------------
func TestProcessOrder_MatchDetail_OrdersRecorded(t *testing.T) {
	resetEngine()

	sellOrder := newOrder(1, entity.SELL, "100", "5")
	ProcessOrder(1, sellOrder)

	buyOrder := newOrder(2, entity.BUY, "100", "5")
	result := ProcessOrder(2, buyOrder)

	assert.Len(t, result.MatchDetailRecordList, 1)
	rec := result.MatchDetailRecordList[0]

	// TakeOrder 应记录买单信息
	assert.Equal(t, int64(2), rec.TakerOrder.SequenceId)
	assert.Equal(t, int(entity.BUY), rec.TakerOrder.Direction)

	// MakerOrder 应记录卖单信息
	assert.Equal(t, int64(1), rec.MakerOrder.SequenceId)
	assert.Equal(t, int(entity.SELL), rec.MakerOrder.Direction)
}

// ------------------------------------------------------------
// 场景十二：买单价格低于卖盘最低价，无法成交，买单挂入买盘
// ------------------------------------------------------------
func TestProcessOrder_BuyPriceLowerThanSell_Pending(t *testing.T) {
	resetEngine()

	sellOrder := newOrder(1, entity.SELL, "100", "5")
	ProcessOrder(1, sellOrder)

	buyOrder := newOrder(2, entity.BUY, "99", "5")
	result := ProcessOrder(2, buyOrder)

	assert.Empty(t, result.MatchDetailRecordList)

	buyFirst, err := BuyBook.GetFirst()
	assert.NoError(t, err)
	assert.Equal(t, int64(2), buyFirst.SequenceId)
	assert.Equal(t, int(entity.PENDING), buyFirst.Status)
}
