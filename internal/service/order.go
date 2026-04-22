package service

import (
	"trade/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/shopspring/decimal"
)

var ActiveOrders = map[uint64]entity.Order{}
var UserOrders = map[int64]map[uint64]entity.Order{}

func init() {
	ActiveOrders = make(map[uint64]entity.Order)
	UserOrders = make(map[int64]map[uint64]entity.Order)
}

func CreateOrder(sequenceId int64, ts int64, orderId uint64, userId int64, direction entity.Direction, price, quantity decimal.Decimal) (*entity.Order, error) {
	switch direction {
	case entity.BUY:
		succ, err := TryFreeze(userId, entity.USDT, price.Mul(quantity))
		if err != nil {
			return nil, err
		} else if !succ {
			return nil, err
		}
	case entity.SELL:
		if succ, err := TryFreeze(userId, entity.BTC, quantity); err != nil {
			return nil, err
		} else if !succ {
			return nil, err
		}
	default:
		return nil, gerror.New("invalid direction")
	}

	order := entity.Order{
		Id:               orderId,
		SequenceId:       sequenceId,
		UserId:           userId,
		Direction:        int(direction),
		Price:            price.String(),
		Quantity:         quantity.String(),
		UnfilledQuantity: quantity.String(),
		CreatedAt:        gtime.NewFromTimeStamp(ts),
		UpdatedAt:        gtime.NewFromTimeStamp(ts),
	}

	ActiveOrders[orderId] = order

	if uActiveOrders, ok := UserOrders[userId]; !ok {
		UserOrders[userId] = map[uint64]entity.Order{
			orderId: order,
		}
	} else {
		uActiveOrders[orderId] = order
	}

	return &order, nil
}

func GetActiveOrders() map[uint64]entity.Order {
	return ActiveOrders
}

func GetOrder(orderId uint64) entity.Order {
	return ActiveOrders[orderId]
}

func GetUserOrders(userId int64) map[uint64]entity.Order {
	return UserOrders[userId]
}

func RemoveOrder(orderId uint64) error {
	removeOrder, exist := ActiveOrders[orderId]
	if !exist {
		return gerror.New("order not exist")
	} else {
		delete(ActiveOrders, orderId)
	}

	if uActiveOrders, ok := UserOrders[removeOrder.UserId]; !ok {
		return gerror.New("user order not exist")
	} else {
		delete(uActiveOrders, orderId)
	}
	return nil
}
