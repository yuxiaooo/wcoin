package core

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"time"
)

// Block 表示区块链中的一个区块
// 包含区块头信息和交易列表，通过哈希链接形成区块链
type Block struct {
	Index        int64          `json:"index"`         // 区块高度（在链中的位置）
	Timestamp    int64          `json:"timestamp"`     // 区块创建时间戳（Unix 秒）
	Transactions []*Transaction `json:"transactions"`  // 区块中包含的交易列表
	PrevHash     string         `json:"prev_hash"`     // 前一个区块的哈希值，形成链式结构
	Hash         string         `json:"hash"`          // 当前区块的哈希值
	Nonce        int64          `json:"nonce"`          // PoW 挖矿时使用的随机数
	MerkleRoot   string         `json:"merkle_root"`   // 交易 Merkle 树根哈希
	Validator    string         `json:"validator"`      // PoS 模式下出块验证者的地址
	Signature    string         `json:"signature"`      // PoS 模式下验证者对区块的 ECDSA 签名
	Difficulty   int            `json:"difficulty"`     // PoW 难度值（前导零个数）
}

// NewBlock 创建一个新的区块
// prevHash: 前一个区块的哈希
// transactions: 要打包到区块中的交易列表
func NewBlock(index int64, transactions []*Transaction, prevHash string) *Block {
	block := &Block{
		Index:        index,
		Timestamp:    time.Now().Unix(),
		Transactions: transactions,
		PrevHash:     prevHash,
		Nonce:        0,
	}

	// 计算交易的 Merkle Root
	txHashes := make([]string, len(transactions))
	for i, tx := range transactions {
		txHashes[i] = tx.TxHash
	}
	block.MerkleRoot = ComputeMerkleRoot(txHashes)

	// 计算区块哈希
	block.Hash = block.CalculateHash()
	return block
}

// CreateGenesisBlock 创建创世区块（区块链的第一个区块）
// 创世区块没有前置区块，PrevHash 为全零
func CreateGenesisBlock() *Block {
	// 创世区块包含一笔特殊的 coinbase 交易
	genesisTx := NewCoinbaseTransaction("genesis", 0)
	block := &Block{
		Index:        0,
		Timestamp:    time.Now().Unix(),
		Transactions: []*Transaction{genesisTx},
		PrevHash:     "0000000000000000000000000000000000000000000000000000000000000000",
		Nonce:        0,
		Validator:    "genesis",
	}
	block.MerkleRoot = ComputeMerkleRoot([]string{genesisTx.TxHash})
	block.Hash = block.CalculateHash()
	return block
}

// CalculateHash 计算区块的 SHA-256 哈希值
// 哈希输入包含区块的所有关键字段，确保任何字段的修改都会导致哈希变化
func (b *Block) CalculateHash() string {
	record := fmt.Sprintf("%d%d%s%s%d%s",
		b.Index,
		b.Timestamp,
		b.MerkleRoot,
		b.PrevHash,
		b.Nonce,
		b.Validator,
	)
	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

// Serialize 将区块序列化为 JSON 字节数组
func (b *Block) Serialize() ([]byte, error) {
	return json.MarshalIndent(b, "", "  ")
}

// String 返回区块的可读字符串表示
func (b *Block) String() string {
	return fmt.Sprintf("Block #%d [Hash: %s... | PrevHash: %s... | Txs: %d | Nonce: %d]",
		b.Index,
		truncateHash(b.Hash),
		truncateHash(b.PrevHash),
		len(b.Transactions),
		b.Nonce,
	)
}

// truncateHash 截取哈希的前 16 个字符用于显示
func truncateHash(hash string) string {
	if len(hash) > 16 {
		return hash[:16]
	}
	return hash
}

// SignBlock 使用验证者私钥对区块进行签名（PoS 模式使用）
// 签名覆盖区块哈希，确保只有被选中的验证者能产生有效区块
func (b *Block) SignBlock(privateKey *ecdsa.PrivateKey) error {
	hashBytes, err := hex.DecodeString(b.Hash)
	if err != nil {
		return fmt.Errorf("解码区块哈希失败: %v", err)
	}

	r, s, err := ecdsa.Sign(rand.Reader, privateKey, hashBytes)
	if err != nil {
		return fmt.Errorf("签名区块失败: %v", err)
	}

	b.Signature = fmt.Sprintf("%s|%s",
		hex.EncodeToString(r.Bytes()),
		hex.EncodeToString(s.Bytes()))
	return nil
}

// VerifyBlockSignature 验证区块的验证者签名
// pubKey: 验证者公钥
// 返回签名是否有效
func (b *Block) VerifyBlockSignature(pubKey *ecdsa.PublicKey) bool {
	if b.Signature == "" {
		return false
	}

	hashBytes, err := hex.DecodeString(b.Hash)
	if err != nil {
		return false
	}

	parts := splitBlockSig(b.Signature, "|")
	if len(parts) != 2 {
		return false
	}

	rBytes, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}
	sBytes, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}

	r := new(big.Int).SetBytes(rBytes)
	s := new(big.Int).SetBytes(sBytes)
	return ecdsa.Verify(pubKey, hashBytes, r, s)
}

// VerifyBlockSignatureFromHex 使用 hex 编码的公钥验证区块签名
func (b *Block) VerifyBlockSignatureFromHex(pubKeyHex string) bool {
	parts := splitBlockSig(pubKeyHex, "|")
	if len(parts) != 2 {
		return false
	}
	xBytes, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}
	yBytes, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}
	pubKey := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(xBytes),
		Y:     new(big.Int).SetBytes(yBytes),
	}
	return b.VerifyBlockSignature(pubKey)
}

// splitBlockSig 简单字符串分割
func splitBlockSig(s, sep string) []string {
	result := []string{}
	current := ""
	sepLen := len(sep)
	for i := 0; i < len(s); i++ {
		if i+sepLen <= len(s) && s[i:i+sepLen] == sep {
			result = append(result, current)
			current = ""
			i += sepLen - 1
		} else {
			current += string(s[i])
		}
	}
	result = append(result, current)
	return result
}
