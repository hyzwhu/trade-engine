package service

import (
	"testing"
	"trade/internal/model/entity"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// resetAssets 重置全局资产状态，保证每个测试用例互不干扰
func resetAssets() {
	UserAssets = map[int64]map[entity.AssetType]*entity.Asset{}
	ActiveOrders = map[uint64]entity.Order{}
	UserOrders = map[int64]map[uint64]entity.Order{}
}

// initUserAsset 为指定用户初始化资产（可用余额 + 冻结余额）
func initUserAsset(userId int64, assetType entity.AssetType, available, frozen string) {
	if _, ok := UserAssets[userId]; !ok {
		UserAssets[userId] = map[entity.AssetType]*entity.Asset{}
	}
	UserAssets[userId][assetType] = &entity.Asset{
		Avaialbe: decimal.RequireFromString(available),
		Frozen:   decimal.RequireFromString(frozen),
	}
}

// getAvailable 安全取得用户资产可用余额（不存在返回 0）
func getAvailable(userId int64, assetType entity.AssetType) decimal.Decimal {
	if assets, ok := UserAssets[userId]; ok {
		if a, ok := assets[assetType]; ok {
			return a.Avaialbe
		}
	}
	return decimal.Zero
}

// getFrozen 安全取得用户资产冻结余额（不存在返回 0）
func getFrozen(userId int64, assetType entity.AssetType) decimal.Decimal {
	if assets, ok := UserAssets[userId]; ok {
		if a, ok := assets[assetType]; ok {
			return a.Frozen
		}
	}
	return decimal.Zero
}

// makeMatchResult 构建一个 MatchResult 用于测试
func makeMatchResult(takerOrder entity.Order, details []entity.MatchDetailRecord) MatchResult {
	return MatchResult{
		TakeOrder:             takerOrder,
		MatchDetailRecordList: details,
	}
}

// ============================================================
// ClearMatchResult — BUY 方向
// ============================================================

// 买单撮合：taker 出价 == maker 出价，无需退款差价
// taker(userId=1) USDT 冻结 1000 → 支付给 maker(userId=2)
// maker(userId=2) BTC  冻结 10   → 转给 taker(userId=1)
func TestClearMatchResult_Buy_EqualPrice(t *testing.T) {
	resetAssets()

	takerUserId := int64(1)
	makerUserId := int64(2)

	// taker 冻结了 price*qty = 100*10 = 1000 USDT
	initUserAsset(takerUserId, entity.USDT, "0", "1000")
	// maker 冻结了 qty = 10 BTC
	initUserAsset(makerUserId, entity.BTC, "0", "10")

	takerOrder := entity.Order{
		Id:               1,
		UserId:           takerUserId,
		Direction:        int(entity.BUY),
		Price:            "100",
		Quantity:         "10",
		UnfilledQuantity: "0", // 完全成交
	}
	makerOrder := entity.Order{
		Id:               2,
		UserId:           makerUserId,
		Direction:        int(entity.SELL),
		Price:            "100",
		Quantity:         "10",
		UnfilledQuantity: "0", // 完全成交
	}

	// 预先将两个订单加入 ActiveOrders，以便 RemoveOrder 能找到
	ActiveOrders[1] = takerOrder
	ActiveOrders[2] = makerOrder

	matchResult := makeMatchResult(takerOrder, []entity.MatchDetailRecord{
		{
			Price:      decimal.RequireFromString("100"),
			Quantity:   decimal.RequireFromString("10"),
			TakerOrder: takerOrder,
			MakerOrder: makerOrder,
		},
	})

	err := ClearMatchResult(matchResult)
	assert.NoError(t, err)

	// taker USDT 冻结 1000 → 全部转给 maker，冻结归零
	assert.True(t, getFrozen(takerUserId, entity.USDT).IsZero())
	// maker 收到 1000 USDT 可用
	assert.True(t, decimal.RequireFromString("1000").Equal(getAvailable(makerUserId, entity.USDT)))

	// maker BTC 冻结 10 → 全部转给 taker，冻结归零
	assert.True(t, getFrozen(makerUserId, entity.BTC).IsZero())
	// taker 收到 10 BTC 可用
	assert.True(t, decimal.RequireFromString("10").Equal(getAvailable(takerUserId, entity.BTC)))

	// 双方订单均已完全成交，应被移除
	_, takerExist := ActiveOrders[1]
	assert.False(t, takerExist, "taker 订单应已被删除")
	_, makerExist := ActiveOrders[2]
	assert.False(t, makerExist, "maker 订单应已被删除")
}

// 买单撮合：taker 出价 > maker 出价，差价应退还给 taker
// taker(userId=1) 出价 110，maker 出价 100，qty=5
// 差价 = (110-100)*5 = 50 USDT 应从冻结中退回给 taker 可用
func TestClearMatchResult_Buy_TakerPriceHigher_Refund(t *testing.T) {
	resetAssets()

	takerUserId := int64(1)
	makerUserId := int64(2)

	// taker 冻结了按自己报价计算的金额：110*5=550 USDT
	initUserAsset(takerUserId, entity.USDT, "0", "550")
	// maker 冻结了 5 BTC
	initUserAsset(makerUserId, entity.BTC, "0", "5")

	takerOrder := entity.Order{
		Id:               10,
		UserId:           takerUserId,
		Direction:        int(entity.BUY),
		Price:            "110",
		Quantity:         "5",
		UnfilledQuantity: "0",
	}
	makerOrder := entity.Order{
		Id:               11,
		UserId:           makerUserId,
		Direction:        int(entity.SELL),
		Price:            "100",
		Quantity:         "5",
		UnfilledQuantity: "0",
	}

	ActiveOrders[10] = takerOrder
	ActiveOrders[11] = makerOrder

	matchResult := makeMatchResult(takerOrder, []entity.MatchDetailRecord{
		{
			Price:      decimal.RequireFromString("100"),
			Quantity:   decimal.RequireFromString("5"),
			TakerOrder: takerOrder,
			MakerOrder: makerOrder,
		},
	})

	err := ClearMatchResult(matchResult)
	assert.NoError(t, err)

	// taker 实际支付 maker 价格 * qty = 100*5 = 500 USDT（从冻结转出）
	// 差价 50 USDT 通过 TryUnfreeze 退回到 taker 可用
	// 所以 taker 可用余额应为 50，冻结余额为 0
	assert.True(t, decimal.RequireFromString("50").Equal(getAvailable(takerUserId, entity.USDT)),
		"差价应退回 taker 可用余额")
	assert.True(t, getFrozen(takerUserId, entity.USDT).IsZero(),
		"taker USDT 冻结应清零")

	// maker 收到 500 USDT
	assert.True(t, decimal.RequireFromString("500").Equal(getAvailable(makerUserId, entity.USDT)))
	// taker 收到 5 BTC
	assert.True(t, decimal.RequireFromString("5").Equal(getAvailable(takerUserId, entity.BTC)))
}

// 买单撮合：taker 部分成交，unfilledQuantity > 0，taker 订单不应被删除
func TestClearMatchResult_Buy_TakerPartialFilled_OrderKept(t *testing.T) {
	resetAssets()

	takerUserId := int64(1)
	makerUserId := int64(2)

	initUserAsset(takerUserId, entity.USDT, "0", "1000")
	initUserAsset(makerUserId, entity.BTC, "0", "5")

	takerOrder := entity.Order{
		Id:               20,
		UserId:           takerUserId,
		Direction:        int(entity.BUY),
		Price:            "100",
		Quantity:         "10",
		UnfilledQuantity: "5", // 还剩 5 未成交
	}
	makerOrder := entity.Order{
		Id:               21,
		UserId:           makerUserId,
		Direction:        int(entity.SELL),
		Price:            "100",
		Quantity:         "5",
		UnfilledQuantity: "0",
	}

	ActiveOrders[20] = takerOrder
	ActiveOrders[21] = makerOrder

	matchResult := makeMatchResult(takerOrder, []entity.MatchDetailRecord{
		{
			Price:      decimal.RequireFromString("100"),
			Quantity:   decimal.RequireFromString("5"),
			TakerOrder: takerOrder,
			MakerOrder: makerOrder,
		},
	})

	err := ClearMatchResult(matchResult)
	assert.NoError(t, err)

	// maker 完全成交，应被删除
	_, makerExist := ActiveOrders[21]
	assert.False(t, makerExist, "maker 完全成交应被删除")

	// taker 部分成交，应保留
	_, takerExist := ActiveOrders[20]
	assert.True(t, takerExist, "taker 部分成交应保留")
}

// ============================================================
// ClearMatchResult — SELL 方向
// ============================================================

// 卖单撮合：taker 出 BTC，换取 USDT
// taker(userId=3) BTC 冻结 10 → 转给 maker(userId=4)
// maker(userId=4) USDT 冻结 1000 → 转给 taker(userId=3)
func TestClearMatchResult_Sell_FullMatch(t *testing.T) {
	resetAssets()

	takerUserId := int64(3)
	makerUserId := int64(4)

	// taker 卖出 10 BTC，冻结 10 BTC
	initUserAsset(takerUserId, entity.BTC, "0", "10")
	// maker 买入，冻结 price*qty = 100*10 = 1000 USDT
	initUserAsset(makerUserId, entity.USDT, "0", "1000")

	takerOrder := entity.Order{
		Id:               30,
		UserId:           takerUserId,
		Direction:        int(entity.SELL),
		Price:            "100",
		Quantity:         "10",
		UnfilledQuantity: "0",
	}
	makerOrder := entity.Order{
		Id:               31,
		UserId:           makerUserId,
		Direction:        int(entity.BUY),
		Price:            "100",
		Quantity:         "10",
		UnfilledQuantity: "0",
	}

	ActiveOrders[30] = takerOrder
	ActiveOrders[31] = makerOrder

	matchResult := makeMatchResult(takerOrder, []entity.MatchDetailRecord{
		{
			Price:      decimal.RequireFromString("100"),
			Quantity:   decimal.RequireFromString("10"),
			TakerOrder: takerOrder,
			MakerOrder: makerOrder,
		},
	})

	err := ClearMatchResult(matchResult)
	assert.NoError(t, err)

	// taker BTC 冻结 → 归零
	assert.True(t, getFrozen(takerUserId, entity.BTC).IsZero())
	// taker 收到 1000 USDT 可用
	assert.True(t, decimal.RequireFromString("1000").Equal(getAvailable(takerUserId, entity.USDT)))

	// maker USDT 冻结 → 归零
	assert.True(t, getFrozen(makerUserId, entity.USDT).IsZero())
	// maker 收到 10 BTC 可用
	assert.True(t, decimal.RequireFromString("10").Equal(getAvailable(makerUserId, entity.BTC)))

	// 双方订单均被删除
	_, takerExist := ActiveOrders[30]
	assert.False(t, takerExist)
	_, makerExist := ActiveOrders[31]
	assert.False(t, makerExist)
}

// 卖单多笔撮合：taker 依次与多个 maker 成交
func TestClearMatchResult_Sell_MultipleDetails(t *testing.T) {
	resetAssets()

	takerUserId := int64(5)
	makerUserId1 := int64(6)
	makerUserId2 := int64(7)

	// taker 卖出 8 BTC，冻结 8 BTC
	initUserAsset(takerUserId, entity.BTC, "0", "8")
	// maker1 买 3 BTC @ 102，冻结 306 USDT
	initUserAsset(makerUserId1, entity.USDT, "0", "306")
	// maker2 买 5 BTC @ 100，冻结 500 USDT
	initUserAsset(makerUserId2, entity.USDT, "0", "500")

	takerOrder := entity.Order{
		Id:               40,
		UserId:           takerUserId,
		Direction:        int(entity.SELL),
		Price:            "99",
		Quantity:         "8",
		UnfilledQuantity: "0",
	}
	makerOrder1 := entity.Order{
		Id:               41,
		UserId:           makerUserId1,
		Direction:        int(entity.BUY),
		Price:            "102",
		Quantity:         "3",
		UnfilledQuantity: "0",
	}
	makerOrder2 := entity.Order{
		Id:               42,
		UserId:           makerUserId2,
		Direction:        int(entity.BUY),
		Price:            "100",
		Quantity:         "5",
		UnfilledQuantity: "0",
	}

	ActiveOrders[40] = takerOrder
	ActiveOrders[41] = makerOrder1
	ActiveOrders[42] = makerOrder2

	matchResult := makeMatchResult(takerOrder, []entity.MatchDetailRecord{
		{
			Price:      decimal.RequireFromString("102"),
			Quantity:   decimal.RequireFromString("3"),
			TakerOrder: takerOrder,
			MakerOrder: makerOrder1,
		},
		{
			Price:      decimal.RequireFromString("100"),
			Quantity:   decimal.RequireFromString("5"),
			TakerOrder: takerOrder,
			MakerOrder: makerOrder2,
		},
	})

	err := ClearMatchResult(matchResult)
	assert.NoError(t, err)

	// taker 收到：102*3 + 100*5 = 306 + 500 = 806 USDT
	assert.True(t, decimal.RequireFromString("806").Equal(getAvailable(takerUserId, entity.USDT)))
	// maker1 收到 3 BTC
	assert.True(t, decimal.RequireFromString("3").Equal(getAvailable(makerUserId1, entity.BTC)))
	// maker2 收到 5 BTC
	assert.True(t, decimal.RequireFromString("5").Equal(getAvailable(makerUserId2, entity.BTC)))
}

// ============================================================
// ClearMatchResult — 无效方向
// ============================================================

func TestClearMatchResult_InvalidDirection_ReturnsError(t *testing.T) {
	resetAssets()

	takerOrder := entity.Order{
		Id:               99,
		UserId:           1,
		Direction:        999, // 非法方向
		Price:            "100",
		Quantity:         "10",
		UnfilledQuantity: "0",
	}

	matchResult := makeMatchResult(takerOrder, nil)
	err := ClearMatchResult(matchResult)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid direction")
}

// ============================================================
// ClearCancelOrder — BUY 方向
// ============================================================

// 取消买单：应将冻结的 USDT（price * unfilledQty）解冻
func TestClearCancelOrder_Buy_UnfreezeUSDT(t *testing.T) {
	resetAssets()

	userId := int64(10)
	// 冻结了 price*qty = 100*5 = 500 USDT
	initUserAsset(userId, entity.USDT, "200", "500")

	order := entity.Order{
		UserId:           userId,
		Direction:        int(entity.BUY),
		Price:            "100",
		Quantity:         "5",
		UnfilledQuantity: "5",
	}

	err := ClearCancelOrder(order)
	assert.NoError(t, err)

	// 500 USDT 从冻结退回可用
	assert.True(t, decimal.RequireFromString("700").Equal(getAvailable(userId, entity.USDT)),
		"可用余额应增加 500")
	assert.True(t, getFrozen(userId, entity.USDT).IsZero(),
		"冻结余额应清零")
}

// 取消买单：部分成交后取消，仅解冻剩余未成交部分对应的 USDT
func TestClearCancelOrder_Buy_PartialFilled_UnfreezeRemaining(t *testing.T) {
	resetAssets()

	userId := int64(11)
	// 原始冻结 100*10=1000，已成交 4，剩余冻结 100*6=600
	initUserAsset(userId, entity.USDT, "0", "600")

	order := entity.Order{
		UserId:           userId,
		Direction:        int(entity.BUY),
		Price:            "100",
		Quantity:         "10",
		UnfilledQuantity: "6", // 剩余未成交
	}

	err := ClearCancelOrder(order)
	assert.NoError(t, err)

	assert.True(t, decimal.RequireFromString("600").Equal(getAvailable(userId, entity.USDT)))
	assert.True(t, getFrozen(userId, entity.USDT).IsZero())
}

// ============================================================
// ClearCancelOrder — SELL 方向
// ============================================================

// 取消卖单：应将冻结的 BTC（unfilledQty）解冻
func TestClearCancelOrder_Sell_UnfreezeBTC(t *testing.T) {
	resetAssets()

	userId := int64(20)
	// 冻结了 qty = 8 BTC
	initUserAsset(userId, entity.BTC, "2", "8")

	order := entity.Order{
		UserId:           userId,
		Direction:        int(entity.SELL),
		Price:            "100",
		Quantity:         "8",
		UnfilledQuantity: "8",
	}

	err := ClearCancelOrder(order)
	assert.NoError(t, err)

	// 8 BTC 从冻结退回可用
	assert.True(t, decimal.RequireFromString("10").Equal(getAvailable(userId, entity.BTC)),
		"可用余额应增加 8")
	assert.True(t, getFrozen(userId, entity.BTC).IsZero(),
		"冻结余额应清零")
}

// 取消卖单：部分成交后取消
func TestClearCancelOrder_Sell_PartialFilled_UnfreezeRemaining(t *testing.T) {
	resetAssets()

	userId := int64(21)
	// 原始冻结 10 BTC，已成交 3，冻结余 7 BTC
	initUserAsset(userId, entity.BTC, "0", "7")

	order := entity.Order{
		UserId:           userId,
		Direction:        int(entity.SELL),
		Price:            "100",
		Quantity:         "10",
		UnfilledQuantity: "7",
	}

	err := ClearCancelOrder(order)
	assert.NoError(t, err)

	assert.True(t, decimal.RequireFromString("7").Equal(getAvailable(userId, entity.BTC)))
	assert.True(t, getFrozen(userId, entity.BTC).IsZero())
}

// ============================================================
// ClearCancelOrder — 无效方向
// ============================================================

func TestClearCancelOrder_InvalidDirection_ReturnsError(t *testing.T) {
	resetAssets()

	order := entity.Order{
		UserId:           1,
		Direction:        999,
		Price:            "100",
		Quantity:         "5",
		UnfilledQuantity: "5",
	}

	err := ClearCancelOrder(order)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid direction")
}

// 冻结余额不足时，TryUnfreeze 应返回错误
func TestClearCancelOrder_Buy_InsufficientFrozen_ReturnsError(t *testing.T) {
	resetAssets()

	userId := int64(30)
	// 冻结只有 100，但要解冻 500
	initUserAsset(userId, entity.USDT, "0", "100")

	order := entity.Order{
		UserId:           userId,
		Direction:        int(entity.BUY),
		Price:            "100",
		Quantity:         "5",
		UnfilledQuantity: "5", // 需要解冻 100*5=500
	}

	err := ClearCancelOrder(order)
	assert.Error(t, err)
}
