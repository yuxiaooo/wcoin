package consensus

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	"wcoin/core"
)

// SlashingPenaltyRate 惩罚扣除比例（扣除质押的 50%）
const SlashingPenaltyRate = 0.5

// ValidatorInfo 验证者信息
type ValidatorInfo struct {
	Address    string             // 验证者地址
	Stake      float64            // 质押金额
	PublicKey  *ecdsa.PublicKey    // 验证者公钥（用于验证区块签名）
	PrivateKey *ecdsa.PrivateKey  // 验证者私钥（用于签名区块，仅本地节点持有）
	PubKeyHex  string             // 公钥 hex 编码（用于网络传输和存储）
	Rewards    float64            // 累计验证者奖励
	Slashed    bool               // 是否已被惩罚
}

// SlashRecord 惩罚记录
type SlashRecord struct {
	Validator string  `json:"validator"` // 被惩罚的验证者地址
	Reason    string  `json:"reason"`    // 惩罚原因
	Amount    float64 `json:"amount"`    // 扣除金额
	Timestamp int64   `json:"timestamp"` // 惩罚时间
}

// ProofOfStake 权益证明共识机制
// 验证者通过质押代币获得出块权，质押越多被选中的概率越高
// 使用基于权重的确定性选择算法
type ProofOfStake struct {
	Validators   map[string]*ValidatorInfo // 验证者地址 -> 验证者信息
	MinStake     float64                   // 最低质押金额
	SlashRecords []SlashRecord             // 惩罚记录
	// 用于双签检测：blockIndex -> validatorAddr -> blockHash
	BlockSignatures map[int64]map[string]string
}

// NewProofOfStake 创建一个新的 PoS 共识实例
func NewProofOfStake() *ProofOfStake {
	return &ProofOfStake{
		Validators:      make(map[string]*ValidatorInfo),
		MinStake:        10.0,
		SlashRecords:    make([]SlashRecord, 0),
		BlockSignatures: make(map[int64]map[string]string),
	}
}

// AddStake 添加质押
// addr: 验证者地址
// amount: 质押金额
// privateKey: 验证者私钥（用于出块时签名）
func (pos *ProofOfStake) AddStake(addr string, amount float64, privateKey *ecdsa.PrivateKey) error {
	if amount < pos.MinStake {
		return fmt.Errorf("质押金额 %.2f 低于最低要求 %.2f WCoin", amount, pos.MinStake)
	}

	if info, exists := pos.Validators[addr]; exists {
		if info.Slashed {
			return fmt.Errorf("验证者 %s 已被惩罚，无法继续质押", addr[:12]+"...")
		}
		info.Stake += amount
	} else {
		pubKey := &privateKey.PublicKey
		xHex := hex.EncodeToString(pubKey.X.Bytes())
		yHex := hex.EncodeToString(pubKey.Y.Bytes())

		pos.Validators[addr] = &ValidatorInfo{
			Address:    addr,
			Stake:      amount,
			PublicKey:  pubKey,
			PrivateKey: privateKey,
			PubKeyHex:  fmt.Sprintf("%s|%s", xHex, yHex),
			Rewards:    0,
			Slashed:    false,
		}
	}

	fmt.Printf("🔒 质押成功: %s 质押了 %.2f WCoin (总质押: %.2f)\n",
		addr[:12]+"...", amount, pos.Validators[addr].Stake)
	return nil
}

// RemoveStake 移除质押
func (pos *ProofOfStake) RemoveStake(addr string, amount float64) error {
	info, exists := pos.Validators[addr]
	if !exists {
		return fmt.Errorf("地址 %s 没有质押记录", addr)
	}
	if info.Slashed {
		return fmt.Errorf("验证者已被惩罚，质押已锁定")
	}
	if amount > info.Stake {
		return fmt.Errorf("解除质押金额 %.2f 超过当前质押 %.2f", amount, info.Stake)
	}
	info.Stake -= amount
	if info.Stake <= 0 {
		delete(pos.Validators, addr)
	}
	return nil
}

// GetStake 查询地址的质押金额
func (pos *ProofOfStake) GetStake(addr string) float64 {
	if info, exists := pos.Validators[addr]; exists {
		return info.Stake
	}
	return 0
}

// GetRewards 查询验证者累计奖励
func (pos *ProofOfStake) GetRewards(addr string) float64 {
	if info, exists := pos.Validators[addr]; exists {
		return info.Rewards
	}
	return 0
}

// Slash 惩罚恶意验证者
// 扣除 SlashingPenaltyRate 比例的质押，并标记为已惩罚
func (pos *ProofOfStake) Slash(addr string, reason string) error {
	info, exists := pos.Validators[addr]
	if !exists {
		return fmt.Errorf("验证者不存在: %s", addr)
	}

	penalty := info.Stake * SlashingPenaltyRate
	info.Stake -= penalty
	info.Slashed = true

	record := SlashRecord{
		Validator: addr,
		Reason:    reason,
		Amount:    penalty,
		Timestamp: time.Now().Unix(),
	}
	pos.SlashRecords = append(pos.SlashRecords, record)

	fmt.Printf("⚠️ Slashing: 验证者 %s 被惩罚! 原因: %s | 扣除: %.2f WCoin\n",
		addr[:12]+"...", reason, penalty)

	if info.Stake <= 0 {
		delete(pos.Validators, addr)
	}

	return nil
}

// CheckDoubleSign 检测双签行为
// 如果同一验证者在同一高度签了不同的区块哈希，判定为双签
func (pos *ProofOfStake) CheckDoubleSign(blockIndex int64, validator string, blockHash string) bool {
	if _, exists := pos.BlockSignatures[blockIndex]; !exists {
		pos.BlockSignatures[blockIndex] = make(map[string]string)
	}

	if prevHash, exists := pos.BlockSignatures[blockIndex][validator]; exists {
		if prevHash != blockHash {
			// 双签检测到！
			_ = pos.Slash(validator, fmt.Sprintf("双签: 在高度 %d 签了不同的区块", blockIndex))
			return true
		}
	}

	pos.BlockSignatures[blockIndex][validator] = blockHash
	return false
}

// SelectValidator 基于权重选择验证者
func (pos *ProofOfStake) SelectValidator(prevBlockHash string) (string, error) {
	// 过滤有效验证者（未被惩罚且质押大于0）
	activeValidators := make(map[string]float64)
	for addr, info := range pos.Validators {
		if !info.Slashed && info.Stake > 0 {
			activeValidators[addr] = info.Stake
		}
	}

	if len(activeValidators) == 0 {
		return "", fmt.Errorf("没有有效验证者，请先使用 stake 命令质押代币")
	}

	var totalStake float64
	for _, stake := range activeValidators {
		totalStake += stake
	}

	seed := sha256.Sum256([]byte(prevBlockHash + fmt.Sprintf("%d", time.Now().Unix())))
	randNum := new(big.Int).SetBytes(seed[:])
	totalStakeBig := new(big.Int).SetUint64(uint64(totalStake * 100))
	if totalStakeBig.Sign() == 0 {
		return "", fmt.Errorf("总质押量为零")
	}
	randNum.Mod(randNum, totalStakeBig)
	target := float64(randNum.Uint64()) / 100.0

	var cumulative float64
	for addr, stake := range activeValidators {
		cumulative += stake
		if cumulative >= target {
			return addr, nil
		}
	}

	for addr := range activeValidators {
		return addr, nil
	}
	return "", fmt.Errorf("选择验证者失败")
}

// CreateBlock 通过 PoS 创建新区块
// 1. 选择验证者
// 2. 创建区块并添加奖励交易
// 3. 使用验证者私钥签名区块
func (pos *ProofOfStake) CreateBlock(prevBlock *core.Block, transactions []*core.Transaction, minerAddr string) (*core.Block, error) {
	validator, err := pos.SelectValidator(prevBlock.Hash)
	if err != nil {
		return nil, fmt.Errorf("PoS 出块失败: %v", err)
	}

	validatorInfo, exists := pos.Validators[validator]
	if !exists || validatorInfo.PrivateKey == nil {
		return nil, fmt.Errorf("验证者 %s 的私钥不可用", validator[:12]+"...")
	}

	fmt.Printf("🏆 PoS 选中验证者: %s\n", validator[:12]+"...")

	// 创建 coinbase 交易（验证者奖励，含减半机制）
	coinbaseTx := core.NewCoinbaseTransaction(validator, prevBlock.Index+1)
	allTxs := append([]*core.Transaction{coinbaseTx}, transactions...)

	// 创建区块
	block := core.NewBlock(prevBlock.Index+1, allTxs, prevBlock.Hash)
	block.Validator = validator

	block.Nonce = time.Now().UnixNano()
	block.Hash = block.CalculateHash()

	// 使用验证者私钥签名区块
	err = block.SignBlock(validatorInfo.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("区块签名失败: %v", err)
	}

	// 双签检测
	if pos.CheckDoubleSign(block.Index, validator, block.Hash) {
		return nil, fmt.Errorf("双签检测触发，出块被拒绝")
	}

	// 累计验证者奖励
	validatorInfo.Rewards += coinbaseTx.Amount

	fmt.Printf("✅ PoS 出块成功! Block #%d | Validator: %s | Reward: %.2f WCoin\n",
		block.Index, validator[:12]+"...", coinbaseTx.Amount)
	return block, nil
}

// ValidateBlock 验证区块是否满足 PoS 规则
// 包含严格验证者身份检查和区块签名验证
func (pos *ProofOfStake) ValidateBlock(block *core.Block, prevBlock *core.Block) bool {
	// 1. 检查前块哈希链接
	if block.PrevHash != prevBlock.Hash {
		return false
	}

	// 2. 检查区块索引连续性
	if block.Index != prevBlock.Index+1 {
		return false
	}

	// 3. 严格验证者身份检查
	if block.Validator == "" {
		return false
	}
	validatorInfo, isValidator := pos.Validators[block.Validator]
	if !isValidator {
		fmt.Printf("⚠️ 区块 #%d 的验证者 %s 不在注册列表中\n", block.Index, block.Validator[:12]+"...")
		return false
	}
	if validatorInfo.Slashed {
		fmt.Printf("⚠️ 区块 #%d 的验证者 %s 已被惩罚\n", block.Index, block.Validator[:12]+"...")
		return false
	}

	// 4. 验证区块签名
	if block.Signature == "" {
		fmt.Printf("⚠️ 区块 #%d 缺少验证者签名\n", block.Index)
		return false
	}
	if validatorInfo.PublicKey != nil {
		if !block.VerifyBlockSignature(validatorInfo.PublicKey) {
			fmt.Printf("⚠️ 区块 #%d 验证者签名无效\n", block.Index)
			return false
		}
	}

	// 5. 验证哈希正确性
	calculatedHash := block.CalculateHash()
	if calculatedHash != block.Hash {
		return false
	}

	// 6. 双签检测
	if pos.CheckDoubleSign(block.Index, block.Validator, block.Hash) {
		return false
	}

	return true
}

// Name 返回共识名称
func (pos *ProofOfStake) Name() string {
	active := 0
	for _, info := range pos.Validators {
		if !info.Slashed {
			active++
		}
	}
	return fmt.Sprintf("PoS (验证者: %d)", active)
}

// GetValidatorPublicKeyHex 获取验证者的公钥 hex 编码
func (pos *ProofOfStake) GetValidatorPublicKeyHex(addr string) string {
	if info, exists := pos.Validators[addr]; exists {
		return info.PubKeyHex
	}
	return ""
}

// GetSlashRecords 获取所有惩罚记录
func (pos *ProofOfStake) GetSlashRecords() []SlashRecord {
	return pos.SlashRecords
}

// encodePublicKeyPos 编码公钥为 hex
func encodePublicKeyPos(pub *ecdsa.PublicKey) string {
	pubBytes := elliptic.Marshal(pub.Curve, pub.X, pub.Y)
	return hex.EncodeToString(pubBytes)
}
