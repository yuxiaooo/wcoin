package contract

import (
	"fmt"
)

// 操作码定义
// 栈式虚拟机指令集，每个操作码消耗不同的 Gas
const (
	OpPush     byte = 0x01 // 将值压入栈顶
	OpPop      byte = 0x02 // 弹出栈顶元素
	OpAdd      byte = 0x10 // 弹出两个值相加，结果压栈
	OpSub      byte = 0x11 // 弹出两个值相减（次顶 - 栈顶），结果压栈
	OpMul      byte = 0x12 // 弹出两个值相乘，结果压栈
	OpStore    byte = 0x20 // 弹出 key 和 value，存储到合约状态 storage[key] = value
	OpLoad     byte = 0x21 // 弹出 key，从合约状态加载 value 压栈
	OpTransfer byte = 0x30 // 弹出 amount 和 recipient，记录转账操作
	OpHalt     byte = 0xFF // 停机，结束执行
)

// Gas 消耗表：每种操作码消耗不同的 Gas
// 存储类操作最贵（涉及状态修改），算术运算便宜，转账操作较贵
var GasCostTable = map[byte]uint64{
	OpPush:     2,    // 栈操作：低成本
	OpPop:      2,    // 栈操作：低成本
	OpAdd:      3,    // 算术运算：低成本
	OpSub:      3,    // 算术运算：低成本
	OpMul:      5,    // 乘法稍贵
	OpStore:    20,   // 存储写入：高成本（状态修改）
	OpLoad:     5,    // 存储读取：中等成本
	OpTransfer: 100,  // 转账操作：最高成本
	OpHalt:     0,    // 停机：免费
}

// DefaultGasLimit 默认 Gas 上限
const DefaultGasLimit uint64 = 100000

// MaxStackSize 栈最大深度，防止栈溢出
const MaxStackSize = 256

// GasPrice 单位 Gas 价格（WCoin），用于计算手续费
// TODO: 未来可完善 - 实现动态 Gas 价格（根据网络拥堵程度调整）
const GasPrice float64 = 0.001

// Instruction 表示一条虚拟机指令
// OpCode 为操作码，Operand 为操作数（部分指令不需要操作数）
type Instruction struct {
	OpCode  byte   `json:"opcode"`
	Operand int64  `json:"operand,omitempty"`
	StrArg  string `json:"str_arg,omitempty"` // 字符串参数（用于 STORE/LOAD 的 key 和 TRANSFER 的地址）
}

// VM 栈式虚拟机
// 执行合约字节码（指令序列），维护执行栈和合约状态
type VM struct {
	Stack     []int64            // 执行栈
	Storage   map[string]int64   // 合约持久化存储（key-value）
	Transfers []TransferRecord   // 本次执行产生的转账记录
	GasUsed   uint64             // 已消耗的 Gas
	GasLimit  uint64             // Gas 上限
	Halted    bool               // 是否已停机
}

// TransferRecord 记录合约执行中产生的转账
type TransferRecord struct {
	Recipient string  `json:"recipient"` // 转账接收地址
	Amount    float64 `json:"amount"`    // 转账金额
}

// ExecutionResult 虚拟机执行结果
type ExecutionResult struct {
	Success   bool              `json:"success"`
	Storage   map[string]int64  `json:"storage"`    // 执行后的合约状态
	Transfers []TransferRecord  `json:"transfers"`  // 产生的转账记录
	StackTop  int64             `json:"stack_top"`   // 栈顶值（如果有）
	GasUsed   uint64            `json:"gas_used"`    // 消耗的 Gas 总量
	GasFee    float64           `json:"gas_fee"`     // 手续费（GasUsed * GasPrice）
	Error     string            `json:"error,omitempty"`
}

// NewVM 创建一个新的虚拟机实例
// storage: 合约的当前持久化状态，新合约传空 map
// gasLimit: Gas 上限，传 0 则使用默认值
func NewVM(storage map[string]int64, gasLimit uint64) *VM {
	if storage == nil {
		storage = make(map[string]int64)
	}
	if gasLimit == 0 {
		gasLimit = DefaultGasLimit
	}
	return &VM{
		Stack:     make([]int64, 0),
		Storage:   storage,
		Transfers: make([]TransferRecord, 0),
		GasUsed:   0,
		GasLimit:  gasLimit,
		Halted:    false,
	}
}

// Execute 执行一组指令
func (vm *VM) Execute(instructions []Instruction) ExecutionResult {
	for _, inst := range instructions {
		if vm.Halted {
			break
		}

		// 计算本条指令的 Gas 消耗
		gasCost, ok := GasCostTable[inst.OpCode]
		if !ok {
			gasCost = 10 // 未知操作码默认消耗 10 Gas
		}

		// 检查 Gas 是否足够
		if vm.GasUsed+gasCost > vm.GasLimit {
			return ExecutionResult{
				Success: false,
				GasUsed: vm.GasUsed,
				GasFee:  float64(vm.GasUsed) * GasPrice,
				Error:   fmt.Sprintf("Gas 不足: 已消耗 %d, 需要 %d, 上限 %d", vm.GasUsed, vm.GasUsed+gasCost, vm.GasLimit),
			}
		}

		// 扣除 Gas
		vm.GasUsed += gasCost

		err := vm.executeInstruction(inst)
		if err != nil {
			return ExecutionResult{
				Success: false,
				GasUsed: vm.GasUsed,
				GasFee:  float64(vm.GasUsed) * GasPrice,
				Error:   err.Error(),
			}
		}
	}

	result := ExecutionResult{
		Success:   true,
		Storage:   vm.Storage,
		Transfers: vm.Transfers,
		GasUsed:   vm.GasUsed,
		GasFee:    float64(vm.GasUsed) * GasPrice,
	}

	if len(vm.Stack) > 0 {
		result.StackTop = vm.Stack[len(vm.Stack)-1]
	}

	return result
}

// executeInstruction 执行单条指令
func (vm *VM) executeInstruction(inst Instruction) error {
	switch inst.OpCode {
	case OpPush:
		if len(vm.Stack) >= MaxStackSize {
			return fmt.Errorf("栈溢出: 栈深度已达上限 %d", MaxStackSize)
		}
		vm.Stack = append(vm.Stack, inst.Operand)

	case OpPop:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("栈为空，无法执行 POP")
		}
		vm.Stack = vm.Stack[:len(vm.Stack)-1]

	case OpAdd:
		a, b, err := vm.popTwo()
		if err != nil {
			return fmt.Errorf("ADD 失败: %v", err)
		}
		vm.Stack = append(vm.Stack, a+b)

	case OpSub:
		a, b, err := vm.popTwo()
		if err != nil {
			return fmt.Errorf("SUB 失败: %v", err)
		}
		vm.Stack = append(vm.Stack, a-b)

	case OpMul:
		a, b, err := vm.popTwo()
		if err != nil {
			return fmt.Errorf("MUL 失败: %v", err)
		}
		vm.Stack = append(vm.Stack, a*b)

	case OpStore:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("STORE 失败: 栈为空")
		}
		value := vm.Stack[len(vm.Stack)-1]
		vm.Stack = vm.Stack[:len(vm.Stack)-1]
		key := inst.StrArg
		if key == "" {
			return fmt.Errorf("STORE 失败: 缺少 key 参数")
		}
		vm.Storage[key] = value

	case OpLoad:
		key := inst.StrArg
		if key == "" {
			return fmt.Errorf("LOAD 失败: 缺少 key 参数")
		}
		if len(vm.Stack) >= MaxStackSize {
			return fmt.Errorf("栈溢出")
		}
		value, exists := vm.Storage[key]
		if !exists {
			value = 0
		}
		vm.Stack = append(vm.Stack, value)

	case OpTransfer:
		if len(vm.Stack) == 0 {
			return fmt.Errorf("TRANSFER 失败: 栈为空")
		}
		amount := vm.Stack[len(vm.Stack)-1]
		vm.Stack = vm.Stack[:len(vm.Stack)-1]
		recipient := inst.StrArg
		if recipient == "" {
			return fmt.Errorf("TRANSFER 失败: 缺少接收地址")
		}
		vm.Transfers = append(vm.Transfers, TransferRecord{
			Recipient: recipient,
			Amount:    float64(amount),
		})

	case OpHalt:
		vm.Halted = true

	default:
		return fmt.Errorf("未知操作码: 0x%02x", inst.OpCode)
	}

	return nil
}

// popTwo 从栈中弹出两个值
// 返回 (次顶元素, 栈顶元素)
func (vm *VM) popTwo() (int64, int64, error) {
	if len(vm.Stack) < 2 {
		return 0, 0, fmt.Errorf("栈中元素不足，需要 2 个，当前 %d 个", len(vm.Stack))
	}
	b := vm.Stack[len(vm.Stack)-1]
	a := vm.Stack[len(vm.Stack)-2]
	vm.Stack = vm.Stack[:len(vm.Stack)-2]
	return a, b, nil
}

// EstimateGas 预估执行一组指令需要的 Gas
func EstimateGas(instructions []Instruction) uint64 {
	var total uint64
	for _, inst := range instructions {
		cost, ok := GasCostTable[inst.OpCode]
		if !ok {
			cost = 10
		}
		total += cost
	}
	return total
}

// OpCodeName 返回操作码的可读名称
func OpCodeName(op byte) string {
	switch op {
	case OpPush:
		return "PUSH"
	case OpPop:
		return "POP"
	case OpAdd:
		return "ADD"
	case OpSub:
		return "SUB"
	case OpMul:
		return "MUL"
	case OpStore:
		return "STORE"
	case OpLoad:
		return "LOAD"
	case OpTransfer:
		return "TRANSFER"
	case OpHalt:
		return "HALT"
	default:
		return fmt.Sprintf("UNKNOWN(0x%02x)", op)
	}
}
