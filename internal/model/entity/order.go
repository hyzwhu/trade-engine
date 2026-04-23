// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Order is the golang structure for table order.
type Order struct {
	Id               uint64      `json:"id"               orm:"id"                ` //
	SequenceId       int64       `json:"sequenceId"       orm:"sequence_id"       ` // 序列号
	UserId           int64       `json:"userId"           orm:"user_id"           ` // 用户 ID
	Direction        int         `json:"direction"        orm:"direction"         ` // 交易方向: 0: 买单; 1: 卖单
	Status           int         `json:"status"           orm:"status"            ` // 状态 0:等待成交 1:完全成交 2:部分成交 3:部分成交后取消 4:完全取消
	Price            string      `json:"price"            orm:"price"             ` // 价格
	Version          string      `json:"version"          orm:"version"           ` // 版本号
	Quantity         string      `json:"quantity"         orm:"quantity"          ` // 交易数量
	UnfilledQuantity string      `json:"unfilledQuantity" orm:"unfilled_quantity" ` // 未成交数量
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"        ` //
	UpdatedAt        *gtime.Time `json:"updatedAt"        orm:"updated_at"        ` //
}

type OrderStatus int

const (
	PENDING       OrderStatus = iota // 0: 等待成交
	FULLY_FILLED                     // 1: 完全成交
	PARTIAL_FILLED                   // 2: 部分成交
)

type Direction int

const (
	BUY Direction = iota
	SELL
)
