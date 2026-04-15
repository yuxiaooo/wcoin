package contract

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// ContractEngine 合约引擎
// 管理已部署的合约，提供部署和调用功能
//
// TODO: 未来可完善 - 支持合约升级机制
// TODO: 未来可完善 - 支持合约间调用
// TODO: 未来可完善 - 支持事件日志（Event Log）
type ContractEngine struct {
	Contracts map[string]*Contract // 已部署合约，key 为合约地址
}

// Contract 表示一个已部署的智能合约
type Contract struct {
	Address      string            `json:"address"`       // 合约地址
	Owner        string            `json:"owner"`         // 部署者地址
	Code         []Instruction     `json:"code"`          // 合约字节码（指令序列）
	Storage      map[string]int64  `json:"storage"`       // 合约持久化状态
	DeployedAt   int64             `json:"deployed_at"`   // 部署时间戳
	Description  string            `json:"description"`   // 合约描述
}

// NewContractEngine 创建一个新的合约引擎
func NewContractEngine() *ContractEngine {
	return &ContractEngine{
		Contracts: make(map[string]*Contract),
	}
}

// Deploy 部署一个新合约
// sender: 部署者地址
// code: 合约字节码（指令序列）
// description: 合约描述
// 返回合约地址
func (ce *ContractEngine) Deploy(sender string, code []Instruction, description string) (string, error) {
	if len(code) == 0 {
		return "", fmt.Errorf("合约代码不能为空")
	}

	// 生成合约地址：SHA-256(sender + timestamp + code_length)
	addrData := fmt.Sprintf("%s%d%d", sender, time.Now().UnixNano(), len(code))
	hash := sha256.Sum256([]byte(addrData))
	contractAddr := "contract_" + hex.EncodeToString(hash[:10])

	contract := &Contract{
		Address:     contractAddr,
		Owner:       sender,
		Code:        code,
		Storage:     make(map[string]int64),
		DeployedAt:  time.Now().Unix(),
		Description: description,
	}

	ce.Contracts[contractAddr] = contract
	return contractAddr, nil
}

// Call 调用一个已部署的合约
// contractAddr: 合约地址
// extraInstructions: 额外的指令（调用参数，会追加到合约代码后执行）
// 返回执行结果
func (ce *ContractEngine) Call(contractAddr string, extraInstructions []Instruction) (*ExecutionResult, error) {
	contract, exists := ce.Contracts[contractAddr]
	if !exists {
		return nil, fmt.Errorf("合约不存在: %s", contractAddr)
	}

	// 创建 VM 实例，传入合约当前存储状态的副本
	storageCopy := make(map[string]int64)
	for k, v := range contract.Storage {
		storageCopy[k] = v
	}
	vm := NewVM(storageCopy, 0)

	// 合并合约代码和调用参数
	allInstructions := make([]Instruction, 0, len(contract.Code)+len(extraInstructions))
	allInstructions = append(allInstructions, contract.Code...)
	allInstructions = append(allInstructions, extraInstructions...)

	// 执行
	result := vm.Execute(allInstructions)

	// 如果执行成功，更新合约存储状态
	if result.Success {
		contract.Storage = result.Storage
	}

	return &result, nil
}

// GetContract 获取合约信息
func (ce *ContractEngine) GetContract(addr string) (*Contract, bool) {
	c, ok := ce.Contracts[addr]
	return c, ok
}

// ListContracts 列出所有已部署的合约
func (ce *ContractEngine) ListContracts() []*Contract {
	contracts := make([]*Contract, 0, len(ce.Contracts))
	for _, c := range ce.Contracts {
		contracts = append(contracts, c)
	}
	return contracts
}

// GetBuiltinCounter 返回内置的计数器合约模板
// 功能：维护一个计数器，支持递增操作
func GetBuiltinCounter() ([]Instruction, string) {
	code := []Instruction{
		// 加载当前计数器值
		{OpCode: OpLoad, StrArg: "counter"},
		// 压入增量 1
		{OpCode: OpPush, Operand: 1},
		// 相加
		{OpCode: OpAdd},
		// 存回计数器
		{OpCode: OpStore, StrArg: "counter"},
		// 停机
		{OpCode: OpHalt},
	}
	return code, "计数器合约：每次调用计数器 +1"
}

// GetBuiltinToken 返回内置的简单代币合约模板
// 功能：初始化代币总量，存储到合约状态中
// 调用时可通过额外指令执行转账
func GetBuiltinToken(totalSupply int64) ([]Instruction, string) {
	code := []Instruction{
		// 设置代币总供应量
		{OpCode: OpPush, Operand: totalSupply},
		{OpCode: OpStore, StrArg: "total_supply"},
		// 停机
		{OpCode: OpHalt},
	}
	return code, fmt.Sprintf("代币合约：总供应量 %d", totalSupply)
}

// GetBuiltinVault 返回内置的保险箱合约模板
// 功能：存入和读取一个数值
func GetBuiltinVault() ([]Instruction, string) {
	code := []Instruction{
		// 这个合约的代码会在部署时执行，初始化 vault 值为 0
		{OpCode: OpPush, Operand: 0},
		{OpCode: OpStore, StrArg: "vault_balance"},
		{OpCode: OpHalt},
	}
	return code, "保险箱合约：存入和读取数值"
}
