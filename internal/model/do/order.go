// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Order is the golang structure of table order for DAO operations like Where/Data.
type Order struct {
	g.Meta           `orm:"table:order, do:true"`
	Id               any         //
	SequenceId       any         // 序列号
	UserId           any         // 用户 ID
	Direction        any         // 交易方向: 0: 买单; 1: 卖单
	Status           any         // 状态 0:等待成交 1:完全成交 2:部分成交 3:部分成交后取消 4:完全取消
	Price            any         // 价格
	Version          any         // 版本号
	Quantity         any         // 交易数量
	UnfilledQuantity any         // 未成交数量
	CreatedAt        *gtime.Time //
	UpdatedAt        *gtime.Time //
}
