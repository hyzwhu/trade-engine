package service

import (
	"trade/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/shopspring/decimal"
)

var UserAssets = map[int64]map[entity.AssetType]*entity.Asset{}

func TryTransfer(transferType entity.TransferType, fromUser, toUser int64, assetType entity.AssetType, amount decimal.Decimal, checkBalance bool) (bool, error) {
	if amount.IsNegative() {
		return false, gerror.New("Negative amount")
	}

	// 获取源用户资产
	fromAsset, err := getAssets(fromUser, assetType)
	if err != nil {
		return false, err
	}
	if fromAsset == nil {
		fromAsset = initAsset(fromUser, assetType)
	}

	// 获取目标用户资产
	toAsset, err := getAssets(toUser, assetType)
	if err != nil {
		return false, err
	}
	if toAsset == nil {
		toAsset = initAsset(toUser, assetType)
	}

	switch transferType {
	case entity.AVAILABLE_TO_AVAILABLE:
		if checkBalance && fromAsset.Avaialbe.LessThan(amount) {
			return false, gerror.New("Insufficient balance")
		}
		fromAsset.Avaialbe = fromAsset.Avaialbe.Sub(amount)
		toAsset.Avaialbe = toAsset.Avaialbe.Add(amount)
	case entity.AVAILABLE_TO_FROZEN:
		if checkBalance && fromAsset.Avaialbe.LessThan(amount) {
			return false, gerror.New("Insufficient balance")
		}
		fromAsset.Avaialbe = fromAsset.Avaialbe.Sub(amount)
		toAsset.Frozen = toAsset.Frozen.Add(amount)
	case entity.FROZEN_TO_AVAILABLE:
		// TODO: 实现冻结转可用的逻辑
		if checkBalance && fromAsset.Frozen.LessThan(amount) {
			return false, gerror.New("Insufficient balance")
		}
		fromAsset.Frozen = fromAsset.Frozen.Sub(amount)
		toAsset.Avaialbe = toAsset.Avaialbe.Add(amount)
	default:
		return false, gerror.New("Invalid transfer type")
	}

	return true, nil
}

func Transfer(transType entity.TransferType, fromUser, toUser int64, assetType entity.AssetType, amount decimal.Decimal) error {
	if succ, err := TryTransfer(transType, fromUser, toUser, assetType, amount, true); err != nil {
		return err
	} else if !succ {
		return gerror.New("failed to transfer")
	}
	return nil
}

func TryFreeze(userId int64, assetType entity.AssetType, amount decimal.Decimal) (bool, error) {
	return TryTransfer(entity.AVAILABLE_TO_FROZEN, userId, userId, assetType, amount, true)
}

func TryUnfreeze(userId int64, assetType entity.AssetType, amount decimal.Decimal) (bool, error) {
	return TryTransfer(entity.FROZEN_TO_AVAILABLE, userId, userId, assetType, amount, true)
}

func initAsset(userId int64, assetType entity.AssetType) *entity.Asset {
	if _, exist := UserAssets[userId]; !exist {
		personalAsset := initPersonalAsset()
		UserAssets[userId] = personalAsset
	}

	zeroAsset := new(entity.Asset)
	zeroAsset.Avaialbe = decimal.Zero
	zeroAsset.Frozen = decimal.Zero
	UserAssets[userId][assetType] = zeroAsset
	return zeroAsset
}

func initPersonalAsset() map[entity.AssetType]*entity.Asset {
	return map[entity.AssetType]*entity.Asset{}
}

func GetAssets(userId int64) (map[entity.AssetType]*entity.Asset, error) {
	if assets, exist := UserAssets[userId]; exist {
		return assets, nil
	} else {
		return nil, nil
	}
}

func getAssets(userId int64, assetType entity.AssetType) (*entity.Asset, error) {
	assets, err := GetAssets(userId)
	if err != nil {
		return nil, err
	}

	if assets == nil {
		return nil, nil
	}

	return assets[assetType], nil
}
