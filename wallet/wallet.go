package wallet

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"wcoin/core"
)

// Wallet 表示一个钱包，持有 ECDSA 密钥对
// 钱包用于生成地址、签署交易
//
// TODO: 未来可完善 - 支持钱包导入/导出（私钥序列化）
// TODO: 未来可完善 - 支持 HD 钱包（分层确定性钱包，BIP32/BIP44）
// TODO: 未来可完善 - 支持助记词（BIP39）
type Wallet struct {
	PrivateKey *ecdsa.PrivateKey // ECDSA 私钥
	PublicKey  *ecdsa.PublicKey  // ECDSA 公钥
	Address    string            // 钱包地址（公钥哈希派生）
}

// NewWallet 创建一个新钱包
// 使用 P256（secp256r1）椭圆曲线生成密钥对
// TODO: 未来可完善 - 使用 secp256k1 曲线（Bitcoin 使用的曲线），需要引入第三方库
func NewWallet() (*Wallet, error) {
	// 生成 ECDSA 密钥对
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("生成密钥对失败: %v", err)
	}

	w := &Wallet{
		PrivateKey: privateKey,
		PublicKey:  &privateKey.PublicKey,
	}

	// 从公钥派生地址
	w.Address = w.deriveAddress()
	return w, nil
}

// deriveAddress 从公钥派生钱包地址
// 算法：SHA-256(公钥X || 公钥Y) 的前 20 字节，hex 编码
// 类似 Bitcoin 的地址生成流程（简化版，省略了 RIPEMD-160 和 Base58Check）
// TODO: 未来可完善 - 使用 RIPEMD-160 + Base58Check 编码生成更标准的地址
func (w *Wallet) deriveAddress() string {
	pubBytes := elliptic.Marshal(w.PublicKey.Curve, w.PublicKey.X, w.PublicKey.Y)
	hash := sha256.Sum256(pubBytes)
	// 取前 20 字节作为地址（类似以太坊的地址长度）
	return hex.EncodeToString(hash[:20])
}

// GetAddress 返回钱包地址
func (w *Wallet) GetAddress() string {
	return w.Address
}

// SignTransaction 使用钱包私钥签署交易
func (w *Wallet) SignTransaction(tx *core.Transaction) error {
	if tx.Sender != w.Address {
		return fmt.Errorf("无法签署: 交易发送者 (%s) 与钱包地址 (%s) 不匹配", tx.Sender, w.Address)
	}
	return tx.SignTransaction(w.PrivateKey)
}

// GetPublicKeyHex 返回公钥的 hex 编码字符串
func (w *Wallet) GetPublicKeyHex() string {
	pubBytes := elliptic.Marshal(w.PublicKey.Curve, w.PublicKey.X, w.PublicKey.Y)
	return hex.EncodeToString(pubBytes)
}

// String 返回钱包的可读字符串表示
func (w *Wallet) String() string {
	return fmt.Sprintf("Wallet [Address: %s]", w.Address)
}
