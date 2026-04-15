package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Blockchain 表示整条区块链
// 管理区块列表、账户余额和待处理交易池
// 支持持久化存储、分叉检测和最长链选择
type Blockchain struct {
	Blocks     []*Block           // 区块列表（有序，主链）
	Balances   map[string]float64 // 账户余额映射：地址 -> 余额
	PendingTxs []*Transaction     // 待处理交易池（mempool）
	mu         sync.RWMutex       // 并发读写锁
	DataDir    string             // 数据持久化目录（空字符串表示不持久化）

	// 分叉管理
	OrphanBlocks map[string]*Block // 孤块缓存：blockHash -> block（收到但暂时无法连接的区块）
	// TODO: 未来可完善 - 支持区块裁剪（Pruning）
	// TODO: 未来可完善 - 实现 UTXO 模型替代账户模型
}

// PersistData 持久化数据结构
type PersistData struct {
	Blocks   []*Block           `json:"blocks"`
	Balances map[string]float64 `json:"balances"`
}

// NewBlockchain 创建一条新的区块链（包含创世区块）
// dataDir: 持久化数据目录，传空字符串则不持久化
func NewBlockchain(dataDir string) *Blockchain {
	bc := &Blockchain{
		Balances:     make(map[string]float64),
		PendingTxs:   make([]*Transaction, 0),
		DataDir:      dataDir,
		OrphanBlocks: make(map[string]*Block),
	}

	// 尝试从磁盘恢复
	if dataDir != "" {
		if bc.loadFromDisk() {
			fmt.Printf("📂 从磁盘恢复区块链数据: %d 个区块\n", len(bc.Blocks))
			return bc
		}
	}

	// 无法恢复或不持久化，创建新链
	genesis := CreateGenesisBlock()
	bc.Blocks = []*Block{genesis}

	if dataDir != "" {
		_ = bc.saveToDisk()
	}

	return bc
}

// GetLatestBlock 获取链上最新的区块
func (bc *Blockchain) GetLatestBlock() *Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	return bc.Blocks[len(bc.Blocks)-1]
}

// AddBlock 将一个新区块添加到链上
// 添加前会验证区块的基本结构，并应用区块中的交易到账户余额
func (bc *Blockchain) AddBlock(block *Block) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	lastBlock := bc.Blocks[len(bc.Blocks)-1]

	// 基本验证
	if block.PrevHash != lastBlock.Hash {
		// 不是直接连接到主链末尾，可能是分叉或孤块
		// 缓存为孤块
		bc.OrphanBlocks[block.Hash] = block
		return fmt.Errorf("区块 PrevHash 不匹配（已缓存为孤块）: 期望 %s, 实际 %s",
			lastBlock.Hash[:16]+"...", block.PrevHash[:16]+"...")
	}
	if block.Index != lastBlock.Index+1 {
		return fmt.Errorf("区块索引不连续: 期望 %d, 实际 %d", lastBlock.Index+1, block.Index)
	}

	// 应用区块中的交易到账户余额
	for _, tx := range block.Transactions {
		bc.applyTransaction(tx)
	}

	// 从待处理交易池中移除已打包的交易
	bc.removePendingTransactions(block.Transactions)

	bc.Blocks = append(bc.Blocks, block)

	// 检查孤块是否可以连接
	bc.processOrphanBlocks()

	// 持久化
	if bc.DataDir != "" {
		_ = bc.saveToDisk()
	}

	return nil
}

// processOrphanBlocks 尝试将孤块连接到主链
func (bc *Blockchain) processOrphanBlocks() {
	changed := true
	for changed {
		changed = false
		lastBlock := bc.Blocks[len(bc.Blocks)-1]
		for hash, orphan := range bc.OrphanBlocks {
			if orphan.PrevHash == lastBlock.Hash && orphan.Index == lastBlock.Index+1 {
				// 可以连接
				for _, tx := range orphan.Transactions {
					bc.applyTransaction(tx)
				}
				bc.removePendingTransactions(orphan.Transactions)
				bc.Blocks = append(bc.Blocks, orphan)
				delete(bc.OrphanBlocks, hash)
				changed = true
				fmt.Printf("📦 孤块 #%d 已连接到主链\n", orphan.Index)
				break
			}
		}
	}
}

// TryReplaceChain 尝试用更长的链替换当前链（最长链规则）
// newBlocks: 候选链的区块列表
// 返回是否替换成功
func (bc *Blockchain) TryReplaceChain(newBlocks []*Block) bool {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	// 最长链规则：只接受更长的链
	if len(newBlocks) <= len(bc.Blocks) {
		return false
	}

	// 验证候选链的完整性
	if !validateBlockSequence(newBlocks) {
		fmt.Println("⚠️ 候选链验证失败，拒绝替换")
		return false
	}

	fmt.Printf("🔄 发现更长的链 (%d > %d)，正在替换...\n", len(newBlocks), len(bc.Blocks))

	// 替换链并重新计算余额
	bc.Blocks = newBlocks
	bc.Balances = make(map[string]float64)
	for _, block := range bc.Blocks {
		for _, tx := range block.Transactions {
			bc.applyTransaction(tx)
		}
	}

	// 持久化
	if bc.DataDir != "" {
		_ = bc.saveToDisk()
	}

	fmt.Printf("✅ 链替换完成，当前高度: %d\n", len(bc.Blocks)-1)
	return true
}

// validateBlockSequence 验证一组区块的哈希链接是否完整
func validateBlockSequence(blocks []*Block) bool {
	if len(blocks) == 0 {
		return false
	}
	for i := 1; i < len(blocks); i++ {
		if blocks[i].PrevHash != blocks[i-1].Hash {
			return false
		}
		if blocks[i].Index != blocks[i-1].Index+1 {
			return false
		}
		if blocks[i].CalculateHash() != blocks[i].Hash {
			return false
		}
	}
	return true
}

// applyTransaction 将交易应用到账户余额
func (bc *Blockchain) applyTransaction(tx *Transaction) {
	if tx.Sender == "coinbase" {
		bc.Balances[tx.Recipient] += tx.Amount
	} else {
		bc.Balances[tx.Sender] -= tx.Amount
		bc.Balances[tx.Recipient] += tx.Amount
	}
}

// removePendingTransactions 从待处理池中移除已打包的交易
func (bc *Blockchain) removePendingTransactions(blockTxs []*Transaction) {
	packed := make(map[string]bool)
	for _, tx := range blockTxs {
		packed[tx.TxHash] = true
	}

	remaining := make([]*Transaction, 0)
	for _, tx := range bc.PendingTxs {
		if !packed[tx.TxHash] {
			remaining = append(remaining, tx)
		}
	}
	bc.PendingTxs = remaining
}

// AddTransaction 将一笔交易添加到待处理交易池
func (bc *Blockchain) AddTransaction(tx *Transaction) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	if !tx.VerifyTransaction() {
		return fmt.Errorf("交易签名验证失败")
	}

	if tx.Sender != "coinbase" {
		balance := bc.Balances[tx.Sender]
		if balance < tx.Amount {
			return fmt.Errorf("余额不足: 当前 %.2f WCoin, 需要 %.2f WCoin", balance, tx.Amount)
		}
	}

	bc.PendingTxs = append(bc.PendingTxs, tx)
	return nil
}

// GetBalance 查询指定地址的余额
func (bc *Blockchain) GetBalance(address string) float64 {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	return bc.Balances[address]
}

// GetPendingTransactions 获取待处理交易列表的副本
func (bc *Blockchain) GetPendingTransactions() []*Transaction {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	txs := make([]*Transaction, len(bc.PendingTxs))
	copy(txs, bc.PendingTxs)
	return txs
}

// ValidateChain 验证整条区块链的完整性
func (bc *Blockchain) ValidateChain() bool {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	for i := 1; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]
		prevBlock := bc.Blocks[i-1]

		if currentBlock.Hash != currentBlock.CalculateHash() {
			fmt.Printf("❌ 区块 #%d 哈希不正确\n", currentBlock.Index)
			return false
		}
		if currentBlock.PrevHash != prevBlock.Hash {
			fmt.Printf("❌ 区块 #%d 的 PrevHash 不匹配\n", currentBlock.Index)
			return false
		}
	}
	return true
}

// GetBlocks 返回所有区块的副本
func (bc *Blockchain) GetBlocks() []*Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	blocks := make([]*Block, len(bc.Blocks))
	copy(blocks, bc.Blocks)
	return blocks
}

// GetBlockCount 返回区块数量
func (bc *Blockchain) GetBlockCount() int {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	return len(bc.Blocks)
}

// GetBlockByHash 根据哈希查找区块
func (bc *Blockchain) GetBlockByHash(hash string) *Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	for _, block := range bc.Blocks {
		if block.Hash == hash {
			return block
		}
	}
	return nil
}

// GetBlockByIndex 根据高度查找区块
func (bc *Blockchain) GetBlockByIndex(index int64) *Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	if index >= 0 && index < int64(len(bc.Blocks)) {
		return bc.Blocks[index]
	}
	return nil
}

// ──────────── 持久化存储 ────────────

// saveToDisk 将区块链数据写入磁盘
func (bc *Blockchain) saveToDisk() error {
	if bc.DataDir == "" {
		return nil
	}

	if err := os.MkdirAll(bc.DataDir, 0755); err != nil {
		return fmt.Errorf("创建数据目录失败: %v", err)
	}

	data := PersistData{
		Blocks:   bc.Blocks,
		Balances: bc.Balances,
	}

	jsonBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化区块链数据失败: %v", err)
	}

	filePath := filepath.Join(bc.DataDir, "blockchain.json")
	// 先写临时文件再重命名，保证原子性
	tmpPath := filePath + ".tmp"
	if err := os.WriteFile(tmpPath, jsonBytes, 0644); err != nil {
		return fmt.Errorf("写入数据文件失败: %v", err)
	}
	if err := os.Rename(tmpPath, filePath); err != nil {
		return fmt.Errorf("重命名数据文件失败: %v", err)
	}

	return nil
}

// loadFromDisk 从磁盘恢复区块链数据
func (bc *Blockchain) loadFromDisk() bool {
	if bc.DataDir == "" {
		return false
	}

	filePath := filepath.Join(bc.DataDir, "blockchain.json")
	jsonBytes, err := os.ReadFile(filePath)
	if err != nil {
		return false
	}

	var data PersistData
	if err := json.Unmarshal(jsonBytes, &data); err != nil {
		fmt.Printf("⚠️ 解析区块链数据失败: %v，将创建新链\n", err)
		return false
	}

	if len(data.Blocks) == 0 {
		return false
	}

	bc.Blocks = data.Blocks
	bc.Balances = data.Balances
	if bc.Balances == nil {
		bc.Balances = make(map[string]float64)
	}
	return true
}

// ClearPersistence 清除持久化数据（重置区块链）
func (bc *Blockchain) ClearPersistence() error {
	if bc.DataDir == "" {
		return nil
	}
	filePath := filepath.Join(bc.DataDir, "blockchain.json")
	return os.Remove(filePath)
}
