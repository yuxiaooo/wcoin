package consensus

import (
	"wcoin/core"
)

// Consensus 定义共识机制的统一接口
// PoW 和 PoS 都实现此接口，Node 层通过接口调用，支持运行时切换
//
// TODO: 未来可完善 - 支持 DPoS（委托权益证明）
// TODO: 未来可完善 - 支持 PBFT（实用拜占庭容错）
type Consensus interface {
	// CreateBlock 基于待处理交易和前一个区块，创建新区块
	// prevBlock: 链上最后一个区块
	// transactions: 待打包的交易列表
	// minerAddr: 挖矿/出块者的地址（用于发放奖励）
	CreateBlock(prevBlock *core.Block, transactions []*core.Transaction, minerAddr string) (*core.Block, error)

	// ValidateBlock 验证一个区块是否满足共识规则
	// block: 待验证的区块
	// prevBlock: 前一个区块
	ValidateBlock(block *core.Block, prevBlock *core.Block) bool

	// Name 返回共识机制名称
	Name() string
}
