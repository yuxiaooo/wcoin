package consensus

import (
	"fmt"
	"strings"
	"time"

	"wcoin/core"
)

// ProofOfWork 工作量证明共识机制
// 类似 Bitcoin 的 PoW，矿工通过不断尝试 Nonce 值，找到满足难度要求的区块哈希
// 难度要求：区块哈希的前 Difficulty 个字符必须为 "0"
// 支持动态难度调整：每 DifficultyAdjustInterval 个区块根据实际出块时间自动调整
type ProofOfWork struct {
	Difficulty               int   // 当前难度值（哈希前导零个数）
	DifficultyAdjustInterval int64 // 难度调整区块间隔（每 N 个区块调整一次）
	TargetBlockTime          int64 // 目标出块时间（秒）
	MinDifficulty            int   // 最低难度
	MaxDifficulty            int   // 最高难度
}

// NewProofOfWork 创建一个新的 PoW 共识实例
// difficulty: 初始挖矿难度
func NewProofOfWork(difficulty int) *ProofOfWork {
	if difficulty < 1 {
		difficulty = 1
	}
	return &ProofOfWork{
		Difficulty:               difficulty,
		DifficultyAdjustInterval: 10,  // 每 10 个区块调整一次（学习项目，设小一些方便测试）
		TargetBlockTime:          10,  // 目标出块时间 10 秒
		MinDifficulty:            1,   // 最低难度
		MaxDifficulty:            8,   // 最高难度
	}
}

// AdjustDifficulty 根据历史出块时间动态调整难度
// blocks: 当前链上的所有区块（至少需要 DifficultyAdjustInterval+1 个区块才会调整）
func (pow *ProofOfWork) AdjustDifficulty(blocks []*core.Block) {
	n := int64(len(blocks))
	if n < pow.DifficultyAdjustInterval+1 {
		return
	}

	// 只在 interval 倍数时调整
	if (n-1)%pow.DifficultyAdjustInterval != 0 {
		return
	}

	// 计算最近 N 个区块的实际出块时间
	startBlock := blocks[n-pow.DifficultyAdjustInterval-1]
	endBlock := blocks[n-1]
	actualTime := endBlock.Timestamp - startBlock.Timestamp
	expectedTime := pow.DifficultyAdjustInterval * pow.TargetBlockTime

	if actualTime <= 0 {
		actualTime = 1
	}

	oldDifficulty := pow.Difficulty

	// 出块太快 -> 增加难度
	// 出块太慢 -> 降低难度
	// 为避免剧烈波动，每次最多调整 1 级
	if actualTime < expectedTime/2 {
		// 实际时间不到预期一半，出块太快，难度 +1
		pow.Difficulty++
	} else if actualTime > expectedTime*2 {
		// 实际时间超过预期两倍，出块太慢，难度 -1
		pow.Difficulty--
	}

	// 确保在合理范围内
	if pow.Difficulty < pow.MinDifficulty {
		pow.Difficulty = pow.MinDifficulty
	}
	if pow.Difficulty > pow.MaxDifficulty {
		pow.Difficulty = pow.MaxDifficulty
	}

	if pow.Difficulty != oldDifficulty {
		fmt.Printf("📊 难度调整: %d -> %d (实际出块: %ds, 目标: %ds)\n",
			oldDifficulty, pow.Difficulty, actualTime, expectedTime)
	}
}

// CreateBlock 通过 PoW 挖矿创建新区块
func (pow *ProofOfWork) CreateBlock(prevBlock *core.Block, transactions []*core.Transaction, minerAddr string) (*core.Block, error) {
	// 创建 coinbase 交易（含减半机制）
	coinbaseTx := core.NewCoinbaseTransaction(minerAddr, prevBlock.Index+1)
	allTxs := append([]*core.Transaction{coinbaseTx}, transactions...)

	block := core.NewBlock(prevBlock.Index+1, allTxs, prevBlock.Hash)
	block.Difficulty = pow.Difficulty

	fmt.Printf("⛏️  开始 PoW 挖矿 (难度: %d, 奖励: %.4f WCoin)...\n", pow.Difficulty, coinbaseTx.Amount)
	startTime := time.Now()

	target := strings.Repeat("0", pow.Difficulty)
	nonce := int64(0)
	for {
		block.Nonce = nonce
		hash := block.CalculateHash()
		if strings.HasPrefix(hash, target) {
			block.Hash = hash
			elapsed := time.Since(startTime)
			fmt.Printf("✅ 挖矿成功! Nonce: %d | 耗时: %v | Hash: %s\n", nonce, elapsed, hash[:32]+"...")
			return block, nil
		}
		nonce++

		if nonce%100000 == 0 {
			fmt.Printf("   尝试中... Nonce: %d\n", nonce)
		}
	}
}

// ValidateBlock 验证区块是否满足 PoW 规则
func (pow *ProofOfWork) ValidateBlock(block *core.Block, prevBlock *core.Block) bool {
	if block.PrevHash != prevBlock.Hash {
		return false
	}
	if block.Index != prevBlock.Index+1 {
		return false
	}

	// 验证哈希是否满足难度要求
	target := strings.Repeat("0", pow.Difficulty)
	if !strings.HasPrefix(block.Hash, target) {
		return false
	}

	calculatedHash := block.CalculateHash()
	if calculatedHash != block.Hash {
		return false
	}

	return true
}

// Name 返回共识名称
func (pow *ProofOfWork) Name() string {
	return fmt.Sprintf("PoW (难度: %d)", pow.Difficulty)
}
