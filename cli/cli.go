package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"wcoin/contract"
	"wcoin/consensus"
	"wcoin/node"
)

// CLI 交互式命令行界面
type CLI struct {
	Node    *node.Node
	Scanner *bufio.Scanner
}

// NewCLI 创建 CLI 实例
func NewCLI(n *node.Node) *CLI {
	return &CLI{
		Node:    n,
		Scanner: bufio.NewScanner(os.Stdin),
	}
}

// Run 启动命令行交互循环
func (c *CLI) Run() {
	c.printBanner()
	c.printHelp()

	for {
		fmt.Print("\nwcoin> ")
		if !c.Scanner.Scan() {
			break
		}

		input := strings.TrimSpace(c.Scanner.Text())
		if input == "" {
			continue
		}

		parts := strings.Fields(input)
		command := strings.ToLower(parts[0])
		args := parts[1:]

		switch command {
		case "help", "h":
			c.printHelp()
		case "create_wallet", "cw":
			c.handleCreateWallet(args)
		case "list_wallets", "lw":
			c.handleListWallets()
		case "balance", "bal":
			c.handleBalance(args)
		case "mine", "m":
			c.handleMine(args)
		case "send", "s":
			c.handleSend(args)
		case "chain", "c":
			c.handleChain()
		case "blocks", "b":
			c.handleBlocks()
		case "deploy", "d":
			c.handleDeploy(args)
		case "call":
			c.handleCall(args)
		case "contracts":
			c.handleListContracts()
		case "stake":
			c.handleStake(args)
		case "set_consensus", "sc":
			c.handleSetConsensus(args)
		case "connect":
			c.handleConnect(args)
		case "peers":
			c.handlePeers()
		case "slashings":
			c.handleSlashings()
		case "gas":
			c.handleGasInfo()
		case "exit", "quit", "q":
			c.Node.Shutdown()
			fmt.Println("👋 再见！WCoin 节点已关闭。")
			return
		default:
			fmt.Printf("❓ 未知命令: %s (输入 'help' 查看可用命令)\n", command)
		}
	}
}

// printBanner 打印欢迎横幅
func (c *CLI) printBanner() {
	fmt.Println("╔══════════════════════════════════════════════════════╗")
	fmt.Println("║              🪙  WCoin Blockchain  🪙                ║")
	fmt.Println("║      Enhanced Bitcoin Learning Project               ║")
	fmt.Println("║   PoW + PoS | Smart Contracts | P2P | Gas | CLI     ║")
	fmt.Println("╚══════════════════════════════════════════════════════╝")
	fmt.Println()
}

// printHelp 打印帮助信息
func (c *CLI) printHelp() {
	fmt.Println("📖 可用命令:")
	fmt.Println("  ┌───────────────────────────────────────────────────────────────────┐")
	fmt.Println("  │ 钱包管理                                                          │")
	fmt.Println("  │   create_wallet <名称>       创建新钱包 (别名: cw)                │")
	fmt.Println("  │   list_wallets               列出所有钱包 (别名: lw)              │")
	fmt.Println("  │   balance <钱包名>           查询余额 (别名: bal)                 │")
	fmt.Println("  ├───────────────────────────────────────────────────────────────────┤")
	fmt.Println("  │ 挖矿与交易                                                        │")
	fmt.Println("  │   mine <钱包名>              挖矿/出块 (别名: m)                  │")
	fmt.Println("  │   send <钱包名> <地址> <金额>  转账 (别名: s)                     │")
	fmt.Println("  ├───────────────────────────────────────────────────────────────────┤")
	fmt.Println("  │ 区块链查询                                                        │")
	fmt.Println("  │   chain                      查看区块链信息 (别名: c)             │")
	fmt.Println("  │   blocks                     查看所有区块 (别名: b)               │")
	fmt.Println("  ├───────────────────────────────────────────────────────────────────┤")
	fmt.Println("  │ 智能合约                                                          │")
	fmt.Println("  │   deploy <钱包名> <类型>     部署合约 (counter/token/vault)        │")
	fmt.Println("  │   call <合约地址>            调用合约                              │")
	fmt.Println("  │   contracts                  列出所有合约                          │")
	fmt.Println("  │   gas                        查看 Gas 消耗表                      │")
	fmt.Println("  ├───────────────────────────────────────────────────────────────────┤")
	fmt.Println("  │ 共识机制                                                          │")
	fmt.Println("  │   stake <钱包名> <金额>      质押代币 (PoS)                       │")
	fmt.Println("  │   set_consensus <pow|pos>    切换共识模式 (别名: sc)               │")
	fmt.Println("  │   slashings                  查看惩罚记录                         │")
	fmt.Println("  ├───────────────────────────────────────────────────────────────────┤")
	fmt.Println("  │ P2P 网络                                                          │")
	fmt.Println("  │   connect <地址:端口>        连接到远程节点                        │")
	fmt.Println("  │   peers                      查看已连接节点                        │")
	fmt.Println("  ├───────────────────────────────────────────────────────────────────┤")
	fmt.Println("  │ 其他                                                              │")
	fmt.Println("  │   help                       显示帮助 (别名: h)                   │")
	fmt.Println("  │   exit                       退出程序 (别名: q)                   │")
	fmt.Println("  └───────────────────────────────────────────────────────────────────┘")
}

// handleCreateWallet 处理创建钱包命令
func (c *CLI) handleCreateWallet(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: create_wallet <钱包名称>")
		return
	}

	name := args[0]
	w, err := c.Node.CreateWallet(name)
	if err != nil {
		fmt.Printf("❌ %v\n", err)
		return
	}

	fmt.Printf("✅ 钱包 '%s' 创建成功!\n", name)
	fmt.Printf("   地址: %s\n", w.GetAddress())
}

// handleListWallets 处理列出钱包命令
func (c *CLI) handleListWallets() {
	wallets := c.Node.ListWallets()
	if len(wallets) == 0 {
		fmt.Println("📭 还没有创建任何钱包，使用 'create_wallet <名称>' 创建一个")
		return
	}

	fmt.Println("💰 钱包列表:")
	for name, w := range wallets {
		balance := c.Node.GetBalanceByAddress(w.Address)
		stake := c.Node.PoS.GetStake(w.Address)
		rewards := c.Node.PoS.GetRewards(w.Address)
		line := fmt.Sprintf("   [%s] 地址: %s | 余额: %.2f WCoin", name, w.GetAddress(), balance)
		if stake > 0 {
			line += fmt.Sprintf(" | 质押: %.2f", stake)
		}
		if rewards > 0 {
			line += fmt.Sprintf(" | 验证者奖励: %.2f", rewards)
		}
		fmt.Println(line)
	}
}

// handleBalance 处理查询余额命令
func (c *CLI) handleBalance(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: balance <钱包名称>")
		return
	}

	balance, err := c.Node.GetBalance(args[0])
	if err != nil {
		fmt.Printf("❌ %v\n", err)
		return
	}

	fmt.Printf("💰 钱包 '%s' 余额: %.2f WCoin\n", args[0], balance)
}

// handleMine 处理挖矿命令
func (c *CLI) handleMine(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: mine <钱包名称>")
		return
	}

	block, err := c.Node.Mine(args[0])
	if err != nil {
		fmt.Printf("❌ %v\n", err)
		return
	}

	fmt.Printf("📦 新区块: %s\n", block.String())

	balance, _ := c.Node.GetBalance(args[0])
	fmt.Printf("💰 当前余额: %.2f WCoin\n", balance)
}

// handleSend 处理转账命令
func (c *CLI) handleSend(args []string) {
	if len(args) < 3 {
		fmt.Println("用法: send <发送钱包名> <接收地址> <金额>")
		fmt.Println("提示: 可以用钱包名代替地址")
		return
	}

	fromWallet := args[0]
	toAddr := args[1]
	amount, err := strconv.ParseFloat(args[2], 64)
	if err != nil {
		fmt.Printf("❌ 无效的金额: %s\n", args[2])
		return
	}

	if w, ok := c.Node.GetWallet(toAddr); ok {
		toAddr = w.GetAddress()
	}

	tx, err := c.Node.Send(fromWallet, toAddr, amount)
	if err != nil {
		fmt.Printf("❌ %v\n", err)
		return
	}

	fmt.Printf("✅ 交易已提交到交易池!\n")
	fmt.Printf("   %s\n", tx.String())
	fmt.Println("💡 提示: 执行 'mine <钱包名>' 来打包交易到区块中")
}

// handleChain 处理查看链信息命令
func (c *CLI) handleChain() {
	fmt.Println(c.Node.GetChainInfo())
}

// handleBlocks 处理查看区块命令
func (c *CLI) handleBlocks() {
	blocks := c.Node.Blockchain.GetBlocks()
	fmt.Printf("📦 区块链共 %d 个区块:\n\n", len(blocks))
	for _, block := range blocks {
		fmt.Printf("  %s\n", block.String())
		if block.Validator != "" && block.Validator != "genesis" {
			fmt.Printf("    Validator: %s\n", block.Validator)
			if block.Signature != "" {
				fmt.Printf("    Signature: ✅ 已签名\n")
			}
		}
		if block.Difficulty > 0 {
			fmt.Printf("    Difficulty: %d\n", block.Difficulty)
		}
		for _, tx := range block.Transactions {
			fmt.Printf("    └─ %s\n", tx.String())
		}
		fmt.Println()
	}
}

// handleDeploy 处理部署合约命令
func (c *CLI) handleDeploy(args []string) {
	if len(args) < 2 {
		fmt.Println("用法: deploy <钱包名> <合约类型> [参数]")
		fmt.Println("合约类型: counter, token, vault")
		return
	}

	walletName := args[0]
	contractType := args[1]

	var extraArgs []int64
	if len(args) > 2 {
		val, err := strconv.ParseInt(args[2], 10, 64)
		if err != nil {
			fmt.Printf("❌ 无效的参数: %s\n", args[2])
			return
		}
		extraArgs = append(extraArgs, val)
	}

	addr, err := c.Node.DeployContract(walletName, contractType, extraArgs...)
	if err != nil {
		fmt.Printf("❌ %v\n", err)
		return
	}

	fmt.Printf("✅ 合约部署成功!\n")
	fmt.Printf("   合约地址: %s\n", addr)
	fmt.Printf("   合约类型: %s\n", contractType)
}

// handleCall 处理调用合约命令
func (c *CLI) handleCall(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: call <合约地址>")
		return
	}

	contractAddr := args[0]

	ct, exists := c.Node.ContractEngine.GetContract(contractAddr)
	if !exists {
		fmt.Printf("❌ 合约不存在: %s\n", contractAddr)
		return
	}

	fmt.Printf("📋 调用合约: %s\n", ct.Description)

	var instructions []contract.Instruction

	if _, hasCounter := ct.Storage["counter"]; hasCounter {
		instructions = nil
	} else if _, hasSupply := ct.Storage["total_supply"]; hasSupply {
		instructions = []contract.Instruction{
			{OpCode: contract.OpLoad, StrArg: "total_supply"},
			{OpCode: contract.OpHalt},
		}
	} else if _, hasVault := ct.Storage["vault_balance"]; hasVault {
		instructions = []contract.Instruction{
			{OpCode: contract.OpLoad, StrArg: "vault_balance"},
			{OpCode: contract.OpPush, Operand: 100},
			{OpCode: contract.OpAdd},
			{OpCode: contract.OpStore, StrArg: "vault_balance"},
			{OpCode: contract.OpHalt},
		}
	} else {
		instructions = []contract.Instruction{
			{OpCode: contract.OpHalt},
		}
	}

	result, err := c.Node.CallContract(contractAddr, instructions)
	if err != nil {
		fmt.Printf("❌ 调用失败: %v\n", err)
		return
	}

	if result.Success {
		fmt.Printf("✅ 合约执行成功!\n")
		fmt.Printf("   Gas 消耗: %d (手续费: %.6f WCoin)\n", result.GasUsed, result.GasFee)
		fmt.Printf("   栈顶值: %d\n", result.StackTop)
		if len(result.Storage) > 0 {
			fmt.Println("   合约状态:")
			for k, v := range result.Storage {
				fmt.Printf("     %s = %d\n", k, v)
			}
		}
		if len(result.Transfers) > 0 {
			fmt.Println("   转账记录:")
			for _, t := range result.Transfers {
				fmt.Printf("     -> %s : %.2f WCoin\n", t.Recipient, t.Amount)
			}
		}
	} else {
		fmt.Printf("❌ 合约执行失败: %s\n", result.Error)
		fmt.Printf("   已消耗 Gas: %d\n", result.GasUsed)
	}
}

// handleListContracts 处理列出合约命令
func (c *CLI) handleListContracts() {
	contracts := c.Node.ContractEngine.ListContracts()
	if len(contracts) == 0 {
		fmt.Println("📭 还没有部署任何合约")
		return
	}

	fmt.Println("📜 已部署合约:")
	for _, ct := range contracts {
		fmt.Printf("  [%s]\n", ct.Address)
		fmt.Printf("    描述: %s\n", ct.Description)
		fmt.Printf("    部署者: %s\n", ct.Owner[:12]+"...")
		fmt.Printf("    指令数: %d\n", len(ct.Code))
		if len(ct.Storage) > 0 {
			fmt.Println("    状态:")
			for k, v := range ct.Storage {
				fmt.Printf("      %s = %d\n", k, v)
			}
		}
		fmt.Println()
	}
}

// handleStake 处理质押命令
func (c *CLI) handleStake(args []string) {
	if len(args) < 2 {
		fmt.Println("用法: stake <钱包名> <金额>")
		fmt.Println("注意: 最低质押金额为 10 WCoin")
		return
	}

	walletName := args[0]
	amount, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		fmt.Printf("❌ 无效的金额: %s\n", args[1])
		return
	}

	err = c.Node.Stake(walletName, amount)
	if err != nil {
		fmt.Printf("❌ %v\n", err)
		return
	}

	fmt.Printf("✅ 质押成功！如需使用 PoS 出块，请先切换到 PoS 模式: set_consensus pos\n")
}

// handleSetConsensus 处理切换共识命令
func (c *CLI) handleSetConsensus(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: set_consensus <pow|pos>")
		fmt.Printf("当前模式: %s\n", c.Node.Consensus.Name())
		return
	}

	err := c.Node.SwitchConsensus(args[0])
	if err != nil {
		fmt.Printf("❌ %v\n", err)
	}
}

// handleConnect 处理连接远程节点命令
func (c *CLI) handleConnect(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: connect <地址:端口>")
		fmt.Println("示例: connect localhost:9001")
		return
	}

	err := c.Node.ConnectPeer(args[0])
	if err != nil {
		fmt.Printf("❌ %v\n", err)
	}
}

// handlePeers 处理查看节点列表命令
func (c *CLI) handlePeers() {
	if c.Node.P2PServer == nil {
		fmt.Println("💻 当前为单机模式，未启动 P2P 网络")
		fmt.Println("💡 使用 -p2p <port> 参数启动节点以启用 P2P")
		return
	}

	addrs := c.Node.P2PServer.GetPeerAddrs()
	if len(addrs) == 0 {
		fmt.Println("📭 未连接任何节点")
		fmt.Println("💡 使用 'connect <地址:端口>' 连接远程节点")
		return
	}

	fmt.Printf("🌐 已连接 %d 个节点:\n", len(addrs))
	for _, addr := range addrs {
		fmt.Printf("   🔗 %s\n", addr)
	}
}

// handleSlashings 处理查看惩罚记录命令
func (c *CLI) handleSlashings() {
	records := c.Node.PoS.GetSlashRecords()
	if len(records) == 0 {
		fmt.Println("✅ 没有惩罚记录")
		return
	}

	fmt.Printf("⚠️ 惩罚记录 (%d 条):\n", len(records))
	for i, r := range records {
		addr := r.Validator
		if len(addr) > 12 {
			addr = addr[:12] + "..."
		}
		fmt.Printf("  %d. 验证者: %s | 原因: %s | 扣除: %.2f WCoin\n",
			i+1, addr, r.Reason, r.Amount)
	}
}

// handleGasInfo 处理查看 Gas 信息命令
func (c *CLI) handleGasInfo() {
	fmt.Println("⛽ Gas 消耗表:")
	fmt.Println("  ┌──────────┬───────────┬──────────────────────┐")
	fmt.Println("  │ 操作码   │ Gas 消耗  │ 说明                 │")
	fmt.Println("  ├──────────┼───────────┼──────────────────────┤")

	ops := []struct {
		op   byte
		name string
		desc string
	}{
		{contract.OpPush, "PUSH", "将值压入栈顶"},
		{contract.OpPop, "POP", "弹出栈顶元素"},
		{contract.OpAdd, "ADD", "加法运算"},
		{contract.OpSub, "SUB", "减法运算"},
		{contract.OpMul, "MUL", "乘法运算"},
		{contract.OpLoad, "LOAD", "读取合约状态"},
		{contract.OpStore, "STORE", "写入合约状态"},
		{contract.OpTransfer, "TRANSFER", "转账操作"},
		{contract.OpHalt, "HALT", "停机"},
	}

	for _, o := range ops {
		gas := contract.GasCostTable[o.op]
		fmt.Printf("  │ %-8s │ %6d    │ %-20s │\n", o.name, gas, o.desc)
	}

	fmt.Println("  └──────────┴───────────┴──────────────────────┘")
	fmt.Printf("  Gas 上限: %d | Gas 价格: %.4f WCoin/Gas\n",
		contract.DefaultGasLimit, contract.GasPrice)

	// 显示 PoW 动态难度信息
	if _, ok := c.Node.Consensus.(*consensus.ProofOfWork); ok {
		fmt.Printf("\n📊 PoW 动态难度: 当前难度 %d, 每 %d 个区块自动调整\n",
			c.Node.PoW.Difficulty, c.Node.PoW.DifficultyAdjustInterval)
	}
}
