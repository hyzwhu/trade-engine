CREATE TABLE `trade_orders` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `sequence_id` bigint(20) NOT NULL COMMENT '序列号',
  `user_id` bigint(20) NOT NULL COMMENT '用户 ID',
  `direction` tinyint(2) NOT NULL COMMENT '交易方向: 0: 买单; 1: 卖单',
  `status` tinyint(4) NOT NULL COMMENT '状态 0:等待成交 1:完全成交 2:部分成交 3:部分成交后取消 4:完全取消',
  `price` VARCHAR(20) NOT NULL COMMENT '价格',
  `version` varchar(20) NOT NULL DEFAULT '' COMMENT '版本号',
  `quantity` varchar(20) NOT NULL DEFAULT '' COMMENT '交易数量',
  `unfilled_quantity` varchar(20) NOT NULL DEFAULT '' COMMENT '未成交数量',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_sequence_id` (`sequence_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单表';