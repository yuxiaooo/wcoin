package core

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"
)

// Transaction 表示一笔交易
// 支持普通转账交易和 Coinbase（挖矿奖励）交易
type Transaction struct {
	Sender    string  `json:"sender"`    // 发送者地址（coinbase 交易为 "coinbase"）
	Recipient string  `json:"recipient"` // 接收者地址
	Amount    float64 `json:"amount"`    // 交易金额
	Timestamp int64   `json:"timestamp"` // 交易创建时间戳
	TxHash    string  `json:"tx_hash"`   // 交易哈希（唯一标识）
	Signature string  `json:"signature"` // ECDSA 签名（hex 编码，格式为 r|s）
	PubKey    string  `json:"pub_key"`   // 发送者公钥（hex 编码，用于验签）
}

// MiningReward 基础挖矿奖励金额
const MiningReward = 50.0

// HalvingInterval 奖励减半区块间隔（类似 Bitcoin 的 210000，学习项目中设为 100 方便测试）
const HalvingInterval int64 = 100

// GetBlockReward 根据区块高度计算当前区块奖励
// 每 HalvingInterval 个区块，奖励减半一次
// 例如：区块 0-99 奖励 50，100-199 奖励 25，200-299 奖励 12.5，以此类推
func GetBlockReward(blockIndex int64) float64 {
	halvings := blockIndex / HalvingInterval
	reward := MiningReward
	for i := int64(0); i < halvings; i++ {
		reward /= 2.0
		if reward < 0.001 {
			// 最低奖励 0.001 WCoin，防止降到 0
			return 0.001
		}
	}
	return reward
}

// NewTransaction 创建一笔普通交易（未签名）
func NewTransaction(sender, recipient string, amount float64) *Transaction {
	tx := &Transaction{
		Sender:    sender,
		Recipient: recipient,
		Amount:    amount,
		Timestamp: time.Now().Unix(),
	}
	tx.TxHash = tx.CalculateHash()
	return tx
}

// NewCoinbaseTransaction 创建一笔 Coinbase 交易（挖矿/出块奖励）
// Coinbase 交易没有发送者，由系统发放给矿工/验证者
// 奖励金额根据区块高度自动计算（含减半机制）
func NewCoinbaseTransaction(minerAddr string, blockIndex int64) *Transaction {
	reward := GetBlockReward(blockIndex)
	tx := &Transaction{
		Sender:    "coinbase",
		Recipient: minerAddr,
		Amount:    reward,
		Timestamp: time.Now().Unix(),
	}
	tx.TxHash = tx.CalculateHash()
	return tx
}

// CalculateHash 计算交易哈希
// 哈希不包含签名字段，确保签名前后哈希一致
func (tx *Transaction) CalculateHash() string {
	record := fmt.Sprintf("%s%s%f%d", tx.Sender, tx.Recipient, tx.Amount, tx.Timestamp)
	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

// SignTransaction 使用私钥对交易进行 ECDSA 签名
func (tx *Transaction) SignTransaction(privateKey *ecdsa.PrivateKey) error {
	if tx.Sender == "coinbase" {
		return nil
	}

	hashBytes, err := hex.DecodeString(tx.TxHash)
	if err != nil {
		return fmt.Errorf("解码交易哈希失败: %v", err)
	}

	r, s, err := ecdsa.Sign(rand.Reader, privateKey, hashBytes)
	if err != nil {
		return fmt.Errorf("签名失败: %v", err)
	}

	// 将签名 r, s 编码为 hex 字符串，用 "|" 分隔
	tx.Signature = fmt.Sprintf("%s|%s", hex.EncodeToString(r.Bytes()), hex.EncodeToString(s.Bytes()))

	// 存储公钥用于验签
	pubKey := privateKey.PublicKey
	tx.PubKey = encodePublicKey(&pubKey)

	return nil
}

// VerifyTransaction 验证交易签名的有效性
func (tx *Transaction) VerifyTransaction() bool {
	if tx.Sender == "coinbase" {
		return true
	}

	if tx.Signature == "" || tx.PubKey == "" {
		return false
	}

	pubKey, err := decodePublicKey(tx.PubKey)
	if err != nil {
		return false
	}

	r, s, err := decodeSignature(tx.Signature)
	if err != nil {
		return false
	}

	hashBytes, err := hex.DecodeString(tx.TxHash)
	if err != nil {
		return false
	}

	return ecdsa.Verify(pubKey, hashBytes, r, s)
}

// String 返回交易的可读字符串表示
func (tx *Transaction) String() string {
	return fmt.Sprintf("Tx [%s -> %s : %.2f WCoin | Hash: %s...]",
		truncateAddr(tx.Sender),
		truncateAddr(tx.Recipient),
		tx.Amount,
		truncateHash(tx.TxHash),
	)
}

// encodePublicKey 将 ECDSA 公钥编码为 hex 字符串
func encodePublicKey(pub *ecdsa.PublicKey) string {
	xBytes := pub.X.Bytes()
	yBytes := pub.Y.Bytes()
	return fmt.Sprintf("%s|%s", hex.EncodeToString(xBytes), hex.EncodeToString(yBytes))
}

// decodePublicKey 从 hex 字符串解码 ECDSA 公钥
func decodePublicKey(pubKeyStr string) (*ecdsa.PublicKey, error) {
	parts := splitString(pubKeyStr, "|")
	if len(parts) != 2 {
		return nil, fmt.Errorf("无效的公钥格式")
	}

	xBytes, err := hex.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("解码公钥 X 失败: %v", err)
	}
	yBytes, err := hex.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("解码公钥 Y 失败: %v", err)
	}

	pub := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(xBytes),
		Y:     new(big.Int).SetBytes(yBytes),
	}
	return pub, nil
}

// decodeSignature 从 hex 字符串解码 ECDSA 签名
func decodeSignature(sigStr string) (*big.Int, *big.Int, error) {
	parts := splitString(sigStr, "|")
	if len(parts) != 2 {
		return nil, nil, fmt.Errorf("无效的签名格式")
	}

	rBytes, err := hex.DecodeString(parts[0])
	if err != nil {
		return nil, nil, fmt.Errorf("解码签名 r 失败: %v", err)
	}
	sBytes, err := hex.DecodeString(parts[1])
	if err != nil {
		return nil, nil, fmt.Errorf("解码签名 s 失败: %v", err)
	}

	r := new(big.Int).SetBytes(rBytes)
	s := new(big.Int).SetBytes(sBytes)
	return r, s, nil
}

// splitString 按分隔符分割字符串
func splitString(s, sep string) []string {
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

// truncateAddr 截取地址前 12 个字符用于显示
func truncateAddr(addr string) string {
	if len(addr) > 12 {
		return addr[:12] + "..."
	}
	return addr
}
