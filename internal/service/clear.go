package service

import (
	"context"
	"trade/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/shopspring/decimal"
)

func ClearMatchResult(matchResult MatchResult) error {

	taker := matchResult.TakeOrder

	switch taker.Direction {
	case int(entity.BUY):
		for _, matchRecordDetail := range matchResult.MatchDetailRecordList {

			maker := matchRecordDetail.MakerOrder
			matched := matchRecordDetail.Quantity

			takerPriceDecimal, _ := decimal.NewFromString(taker.Price)
			makerPriceDecimal, _ := decimal.NewFromString(maker.Price)

			if takerPriceDecimal.Compare(makerPriceDecimal) > 0 {
				TryUnfreeze(taker.UserId, entity.USDT, takerPriceDecimal.Sub(makerPriceDecimal).Mul(matched))
			}

			//开始转账
			if succ, err := TryTransfer(entity.FROZEN_TO_AVAILABLE, taker.UserId, maker.UserId, entity.USDT, makerPriceDecimal.Mul(matched), true); err != nil {
				glog.Error(context.TODO(), "In ClearMatchResult, TryTransfer taker to maker, Failed", err)
				return err
			} else if !succ {
				glog.Error(context.TODO(), "In ClearMatchResult, TryTransfer  taker to maker,Failed")
				return err
			}

			if succ, err := TryTransfer(entity.FROZEN_TO_AVAILABLE, maker.UserId, taker.UserId, entity.BTC, matched, true); err != nil {
				glog.Error(context.TODO(), "In ClearMatchResult, TryTransfer maker to taker Failed", err)
				return err
			} else if !succ {
				glog.Error(context.TODO(), "In ClearMatchResult, TryTransfer maker to taker Failed")
				return err
			}

			makerUnfilledQuantity, _ := decimal.NewFromString(maker.UnfilledQuantity)
			if makerUnfilledQuantity.IsZero() {
				RemoveOrder(maker.Id)
			}

		}
		takerUnfilledQuantity, _ := decimal.NewFromString(taker.UnfilledQuantity)
		if takerUnfilledQuantity.IsZero() {
			RemoveOrder(taker.Id)
		}

	case int(entity.SELL):
		for _, matchRecordDetail := range matchResult.MatchDetailRecordList {

			maker := matchRecordDetail.MakerOrder
			matched := matchRecordDetail.Quantity

			makerPriceDecimal, _ := decimal.NewFromString(maker.Price)

			//开始转账
			if succ, err := TryTransfer(entity.FROZEN_TO_AVAILABLE, taker.UserId, maker.UserId, entity.BTC, matched, true); err != nil {
				glog.Error(context.TODO(), "In ClearMatchResult, TryTransfer taker to maker, Failed", err)
				return err
			} else if !succ {
				glog.Error(context.TODO(), "In ClearMatchResult, TryTransfer  taker to maker,Failed")
				return err
			}

			if succ, err := TryTransfer(entity.FROZEN_TO_AVAILABLE, maker.UserId, taker.UserId, entity.USDT, makerPriceDecimal.Mul(matched), true); err != nil {
				glog.Error(context.TODO(), "In ClearMatchResult, TryTransfer maker to taker Failed", err)
				return err
			} else if !succ {
				glog.Error(context.TODO(), "In ClearMatchResult, TryTransfer maker to taker Failed")
				return err
			}

			makerUnfilledQuantity, _ := decimal.NewFromString(maker.UnfilledQuantity)
			if makerUnfilledQuantity.IsZero() {
				RemoveOrder(maker.Id)
			}

		}
		takerUnfilledQuantity, _ := decimal.NewFromString(taker.UnfilledQuantity)
		if takerUnfilledQuantity.IsZero() {
			RemoveOrder(taker.Id)
		}

	default:
		return gerror.New("ClearMatchResult: invalid direction")
	}

	return nil
}

func ClearCancelOrder(order entity.Order) error {
	orderUnfilledQuantity, _ := decimal.NewFromString(order.UnfilledQuantity)
	switch order.Direction {
	case int(entity.BUY):
		if succ, err := TryUnfreeze(order.UserId, entity.USDT, orderUnfilledQuantity.Mul(decimal.RequireFromString(order.Price))); err != nil {
			return err
		} else if !succ {
			return err
		}
	case int(entity.SELL):
		if succ, err := TryUnfreeze(order.UserId, entity.BTC, orderUnfilledQuantity); err != nil {
			return err
		} else if !succ {
			return err
		}
	default:
		return gerror.New("ClearCancelOrder: invalid direction")
	}
	return nil
}
