package service

import (
	"testing"
	"trade/internal/model/entity"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestOrderBook_BuyDirection(t *testing.T) {
	ob := NewOrderBook(entity.BUY)

	// Add some buy orders
	// sequenceId 1, price 100
	err := ob.Add(entity.Order{SequenceId: 1, Price: "100"})
	assert.NoError(t, err)

	// sequenceId 2, price 101 (higher price, should be first)
	err = ob.Add(entity.Order{SequenceId: 2, Price: "101"})
	assert.NoError(t, err)

	// sequenceId 3, price 101 (same price, sequenceId 2 should be before 3)
	err = ob.Add(entity.Order{SequenceId: 3, Price: "101"})
	assert.NoError(t, err)

	// sequenceId 4, price 99
	err = ob.Add(entity.Order{SequenceId: 4, Price: "99"})
	assert.NoError(t, err)

	// Get first should be sequenceId 2 (highest price, lowest sequenceId)
	first, err := ob.GetFirst()
	assert.NoError(t, err)
	assert.NotNil(t, first)
	assert.Equal(t, int64(2), first.SequenceId)

	// Remove sequenceId 2
	err = ob.Remove(*first)
	assert.NoError(t, err)

	// Get first should now be sequenceId 3
	first, err = ob.GetFirst()
	assert.NoError(t, err)
	assert.NotNil(t, first)
	assert.Equal(t, int64(3), first.SequenceId)

	// Remove sequenceId 3
	err = ob.Remove(*first)
	assert.NoError(t, err)

	// Get first should now be sequenceId 1
	first, err = ob.GetFirst()
	assert.NoError(t, err)
	assert.NotNil(t, first)
	assert.Equal(t, int64(1), first.SequenceId)
}

func TestOrderBook_SellDirection(t *testing.T) {
	ob := NewOrderBook(entity.SELL)

	// Add some sell orders
	// sequenceId 1, price 100
	err := ob.Add(entity.Order{SequenceId: 1, Price: "100"})
	assert.NoError(t, err)

	// sequenceId 2, price 99 (lower price, should be first)
	err = ob.Add(entity.Order{SequenceId: 2, Price: "99"})
	assert.NoError(t, err)

	// sequenceId 3, price 99 (same price, sequenceId 2 should be before 3)
	err = ob.Add(entity.Order{SequenceId: 3, Price: "99"})
	assert.NoError(t, err)

	// sequenceId 4, price 101
	err = ob.Add(entity.Order{SequenceId: 4, Price: "101"})
	assert.NoError(t, err)

	// Get first should be sequenceId 2 (lowest price, lowest sequenceId)
	first, err := ob.GetFirst()
	assert.NoError(t, err)
	assert.NotNil(t, first)
	assert.Equal(t, int64(2), first.SequenceId)

	// Remove sequenceId 2
	err = ob.Remove(*first)
	assert.NoError(t, err)

	// Get first should now be sequenceId 3
	first, err = ob.GetFirst()
	assert.NoError(t, err)
	assert.NotNil(t, first)
	assert.Equal(t, int64(3), first.SequenceId)

	// Remove sequenceId 3
	err = ob.Remove(*first)
	assert.NoError(t, err)

	// Get first should now be sequenceId 1
	first, err = ob.GetFirst()
	assert.NoError(t, err)
	assert.NotNil(t, first)
	assert.Equal(t, int64(1), first.SequenceId)
}

func TestOrderBook_Exist(t *testing.T) {
	ob := NewOrderBook(entity.BUY)

	// Order does not exist
	exist, err := ob.Exist(entity.Order{SequenceId: 1, Price: "100"})
	assert.NoError(t, err)
	assert.False(t, exist)

	// Add order
	err = ob.Add(entity.Order{SequenceId: 1, Price: "100"})
	assert.NoError(t, err)

	// Order should exist
	exist, err = ob.Exist(entity.Order{SequenceId: 1, Price: "100"})
	assert.NoError(t, err)
	assert.True(t, exist)

	// Order with same sequenceId but different price should NOT exist
	exist, err = ob.Exist(entity.Order{SequenceId: 1, Price: "101"})
	assert.NoError(t, err)
	assert.False(t, exist)
}

func TestOrderBook_Empty(t *testing.T) {
	ob := NewOrderBook(entity.BUY)

	// GetFirst on empty
	first, err := ob.GetFirst()
	assert.Error(t, err)
	assert.Nil(t, first)

	// Remove on empty
	err = ob.Remove(entity.Order{SequenceId: 1, Price: "100"})
	assert.Error(t, err)
}

func TestOrderBook_AddDuplicate(t *testing.T) {
	ob := NewOrderBook(entity.BUY)

	order := entity.Order{SequenceId: 1, Price: "100"}
	err := ob.Add(order)
	assert.NoError(t, err)

	err = ob.Add(order)
	assert.Error(t, err)
}

func TestOrderBook_InvalidDirection(t *testing.T) {
	assert.Panics(t, func() {
		NewOrderBook(entity.Direction(999))
	})
}

func TestOrderBook_GetOrderBook(t *testing.T) {
	ob := NewOrderBook(entity.BUY)

	// add prices in random order
	ob.Add(entity.Order{SequenceId: 1, Price: "100", UnfilledQuantity: "1.5"})
	ob.Add(entity.Order{SequenceId: 2, Price: "100", UnfilledQuantity: "2.5"})
	ob.Add(entity.Order{SequenceId: 3, Price: "101", UnfilledQuantity: "1.0"})
	ob.Add(entity.Order{SequenceId: 4, Price: "99", UnfilledQuantity: "5.0"})
	ob.Add(entity.Order{SequenceId: 5, Price: "98", UnfilledQuantity: "3.0"})
	ob.Add(entity.Order{SequenceId: 6, Price: "101", UnfilledQuantity: "0.5"})

	// It's a BUY order book, so highest price comes first:
	// 101: 1.5
	// 100: 4.0
	// 99:  5.0
	// 98:  3.0

	res := ob.GetOrderBook(3)
	assert.Equal(t, 3, len(res))

	// check 101
	assert.True(t, decimal.RequireFromString("101").Equal(res[0].Price))
	assert.True(t, decimal.RequireFromString("1.5").Equal(res[0].Quantity))

	// check 100
	assert.True(t, decimal.RequireFromString("100").Equal(res[1].Price))
	assert.True(t, decimal.RequireFromString("4.0").Equal(res[1].Quantity))

	// check 99
	assert.True(t, decimal.RequireFromString("99").Equal(res[2].Price))
	assert.True(t, decimal.RequireFromString("5").Equal(res[2].Quantity))

	// Test maxDepth larger than available items
	res = ob.GetOrderBook(10)
	assert.Equal(t, 4, len(res))
	assert.True(t, decimal.RequireFromString("98").Equal(res[3].Price))
	assert.True(t, decimal.RequireFromString("3").Equal(res[3].Quantity))

	// Test empty order book
	obEmpty := NewOrderBook(entity.BUY)
	resEmpty := obEmpty.GetOrderBook(5)
	assert.Equal(t, 0, len(resEmpty))
}
