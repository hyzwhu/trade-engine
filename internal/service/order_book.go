package service

import (
	"context"
	"trade/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mikenye/gotrees/rbtree"
	"github.com/shopspring/decimal"
)

type OrderBook struct {
	Direction entity.Direction
	Book      *rbtree.Tree[OrderKey, entity.Order]
}

type OrderKey struct {
	SequenceId int64
	Price      decimal.Decimal
}

func NewOrderBook(direction entity.Direction) *OrderBook {
	comparator, err := directionComparator(direction)
	if err != nil {
		glog.Error(context.TODO(), err)
		panic(err)
	}
	return &OrderBook{
		Direction: direction,
		Book:      rbtree.New[OrderKey, entity.Order](comparator),
	}
}

func directionComparator(direction entity.Direction) (func(OrderKey, OrderKey) bool, error) {
	switch direction {
	case entity.BUY:
		return func(a, b OrderKey) bool {
			//价格高在前
			cmp := a.Price.Cmp(b.Price)
			if cmp > 0 {
				return true
			} else if cmp < 0 {
				return false
			}
			return a.SequenceId < b.SequenceId
		}, nil
	case entity.SELL:
		return func(a, b OrderKey) bool {
			//价格低在前
			cmp := a.Price.Cmp(b.Price)
			if cmp < 0 {
				return true
			} else if cmp > 0 {
				return false
			}
			return a.SequenceId < b.SequenceId
		}, nil
	default:
		return nil, gerror.New("invalid direction")
	}
}

// GetFirst 获取红黑树中的第一个元素（根据比较器定义的最优先元素）
// 对于买单：价格最高的订单（最优买单）
// 对于卖单：价格最低的订单（最优卖单）
func (ob *OrderBook) GetFirst() (*entity.Order, error) {
	if ob.Book == nil || ob.Book.Size() == 0 {
		return nil, gerror.New("order book is empty")
	}

	// Min() 需要传入根节点作为起始节点
	// 从根节点开始查找最小的节点（根据比较器定义）
	root := ob.Book.Root()
	node := ob.Book.Min(root)
	if ob.Book.IsNil(node) {
		return nil, gerror.New("failed to get first order")
	}

	order := ob.Book.Value(node)
	return &order, nil
}

// Remove 从订单簿中删除指定订单
func (ob *OrderBook) Remove(order entity.Order) error {
	if ob.Book == nil || ob.Book.Size() == 0 {
		return gerror.New("order book is empty")
	}

	// 构建订单键
	key := OrderKey{
		SequenceId: order.SequenceId,
		Price:      decimal.RequireFromString(order.Price),
	}

	// 查找订单节点
	node, found := ob.Book.Search(key)
	if !found {
		return gerror.Newf("order not found: sequenceId=%d, price=%s", order.SequenceId, order.Price)
	}

	// 删除节点
	ob.Book.Delete(node)
	return nil
}

// Add 向订单簿中添加新订单
func (ob *OrderBook) Add(order entity.Order) error {
	if ob.Book == nil {
		return gerror.New("order book is not initialized")
	}

	// 构建订单键
	key := OrderKey{
		SequenceId: order.SequenceId,
		Price:      decimal.RequireFromString(order.Price),
	}

	// 插入订单到红黑树
	// Insert Returns: true if a new node was inserted, false if an existing node was updated.
	_, inserted := ob.Book.Insert(key, order)
	if !inserted {
		// 如果订单已存在，可以选择返回错误或允许更新
		// 这里选择返回错误，因为通常订单ID应该是唯一的
		return gerror.Newf("order already exists: sequenceId=%d, price=%s", order.SequenceId, order.Price)
	}

	return nil
}

// Exist 检查订单是否存在于订单簿中
func (ob *OrderBook) Exist(order entity.Order) (bool, error) {
	if ob.Book == nil || ob.Book.Size() == 0 {
		return false, nil
	}

	// 构建订单键
	key := OrderKey{
		SequenceId: order.SequenceId,
		Price:      decimal.RequireFromString(order.Price),
	}

	// 搜索订单
	_, found := ob.Book.Search(key)
	return found, nil
}

func (ob *OrderBook) GetOrderBook(maxDepth int) []entity.OrderBookItem {
	res := make([]entity.OrderBookItem, 0, maxDepth)
	if ob.Book == nil || ob.Book.Size() == 0 {
		return res
	}

	for node := ob.Book.Min(ob.Book.Root()); !ob.Book.IsNil(node); node = ob.Book.Successor(node) {
		order := ob.Book.Value(node)
		price := decimal.RequireFromString(order.Price)
		quantity := decimal.RequireFromString(order.UnfilledQuantity)

		if len(res) == 0 {
			res = append(res, entity.OrderBookItem{
				Price:    price,
				Quantity: quantity,
			})
		} else {
			lastIdx := len(res) - 1
			if res[lastIdx].Price.Equal(price) {
				res[lastIdx].Quantity = res[lastIdx].Quantity.Add(quantity)
			} else {
				if len(res) >= maxDepth {
					break
				}
				res = append(res, entity.OrderBookItem{
					Price:    price,
					Quantity: quantity,
				})
			}
		}
	}
	return res
}
