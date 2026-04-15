package core

import (
	"crypto/sha256"
	"encoding/hex"
)

// ComputeMerkleRoot 计算一组交易哈希的 Merkle 树根
// 采用经典的二叉 Merkle 树算法：
// 1. 叶子节点为各交易的哈希值
// 2. 两两配对，计算父节点哈希
// 3. 如果节点数为奇数，最后一个节点复制自身配对
// 4. 重复直到只剩一个根节点
//
// TODO: 未来可完善 - 支持 Merkle Proof（SPV 轻节点验证）
func ComputeMerkleRoot(txHashes []string) string {
	if len(txHashes) == 0 {
		return hashPair("", "")
	}
	if len(txHashes) == 1 {
		return txHashes[0]
	}

	// 逐层计算，直到只剩一个根哈希
	currentLevel := txHashes
	for len(currentLevel) > 1 {
		nextLevel := []string{}

		for i := 0; i < len(currentLevel); i += 2 {
			if i+1 < len(currentLevel) {
				// 两两配对计算哈希
				nextLevel = append(nextLevel, hashPair(currentLevel[i], currentLevel[i+1]))
			} else {
				// 奇数个节点时，最后一个自身配对
				nextLevel = append(nextLevel, hashPair(currentLevel[i], currentLevel[i]))
			}
		}

		currentLevel = nextLevel
	}

	return currentLevel[0]
}

// hashPair 计算两个哈希值拼接后的 SHA-256 哈希
func hashPair(a, b string) string {
	combined := a + b
	hash := sha256.Sum256([]byte(combined))
	return hex.EncodeToString(hash[:])
}
