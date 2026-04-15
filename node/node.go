package node

import (
	"fmt"
	"os"
	"path/filepath"

	"wcoin/consensus"
	"wcoin/contract"
	"wcoin/core"
	"wcoin/p2p"
	"wcoin/wallet"
)

// Node 是区块链节点的核心管理层
// 持有区块链、钱包集合、合约引擎、共识机制和 P2P 网络
type Node struct {
	Blockchain     *core.Blockchain          // 区块链实例
	Wallets        map[string]*wallet.Wallet  // 钱包集合：名称 -> 钱包
	ContractEngine *contract.ContractEngine  // 合约引擎
	Consensus      consensus.Consensus       // 当前共识机制
	PoW            *consensus.ProofOfWork    // PoW 实例
	PoS            *consensus.ProofOfStake   // PoS 实例
	P2PServer      *p2p.P2PServer            // P2P 网络服务器（可为 nil 表示单机模式）
	DataDir        string                    // 数据存储目录
}

// NewNode 创建一个新的区块链节点
// consensusType: "pow" 或 "pos"
// p2pAddr: P2P 监听地址（如 ":9000"），空字符串表示单机模式不启动 P2P
func NewNode(consensusType string, p2pAddr string) *Node {
	pow := consensus.NewProofOfWork(4)
	pos := consensus.NewProofOfStake()

	// 数据目录：当前目录下的 .wcoin_data
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".wcoin_data")
	if p2pAddr != "" {
		// 多节点时用端口号区分数据目录
		dataDir = filepath.Join(homeDir, ".wcoin_data_"+p2pAddr)
	}

	n := &Node{
		Blockchain:     core.NewBlockchain(dataDir),
		Wallets:        make(map[string]*wallet.Wallet),
		ContractEngine: contract.NewContractEngine(),
		PoW:            pow,
		PoS:            pos,
		DataDir:        dataDir,
	}

	switch consensusType {
	case "pos":
		n.Consensus = pos
	default:
		n.Consensus = pow
	}

	// 启动 P2P 服务器
	if p2pAddr != "" {
		n.P2PServer = p2p.NewP2PServer(p2pAddr)
		err := n.P2PServer.Start()
		if err != nil {
			fmt.Printf("⚠️ P2P 启动失败: %v (将以单机模式运行)\n", err)
			n.P2PServer = nil
		} else {
			n.setupP2PHandlers()
		}
	}

	fmt.Printf("🚀 WCoin 节点启动成功! 共识模式: %s\n", n.Consensus.Name())
	fmt.Printf("📦 区块链高度: %d | 最新 Hash: %s\n",
		n.Blockchain.GetBlockCount()-1,
		n.Blockchain.GetLatestBlock().Hash[:32]+"...")
	if n.P2PServer != nil {
		fmt.Printf("🌐 P2P 监听: %s\n", p2pAddr)
	} else {
		fmt.Println("💻 运行模式: 单机")
	}
	fmt.Println()

	return n
}

// setupP2PHandlers 设置 P2P 消息回调
func (n *Node) setupP2PHandlers() {
	// 收到新区块
	n.P2PServer.OnNewBlock = func(block *core.Block) {
		// 验证区块
		prevBlock := n.Blockchain.GetLatestBlock()
		if n.Consensus.ValidateBlock(block, prevBlock) {
			err := n.Blockchain.AddBlock(block)
			if err != nil {
				fmt.Printf("⚠️ 添加远程区块失败: %v\n", err)
			} else {
				fmt.Printf("📡 已接收并添加远程区块 #%d\n", block.Index)
				// 如果是 PoW，检查是否需要调整难度
				if powConsensus, ok := n.Consensus.(*consensus.ProofOfWork); ok {
					powConsensus.AdjustDifficulty(n.Blockchain.GetBlocks())
				}
			}
		} else {
			// 验证失败，可能链不同步，请求对方完整链
			fmt.Printf("⚠️ 远程区块 #%d 验证失败，可能需要同步\n", block.Index)
		}
	}

	// 收到新交易
	n.P2PServer.OnNewTx = func(tx *core.Transaction) {
		err := n.Blockchain.AddTransaction(tx)
		if err != nil {
			// 交易无效或重复，忽略
		} else {
			fmt.Printf("📡 已接收远程交易: %s\n", tx.TxHash[:16]+"...")
		}
	}

	// 收到链同步请求：回送本地链
	n.P2PServer.OnRequestChain = func(peerAddr string) {
		n.P2PServer.SendChain(peerAddr, n.Blockchain.GetBlocks())
	}

	// 收到链同步数据
	n.P2PServer.OnChainSync = func(blocks []*core.Block) {
		// 最长链规则：如果对方链更长且有效，替换本地链
		if n.Blockchain.TryReplaceChain(blocks) {
			fmt.Println("📡 区块链已同步到最长链")
			// 同步后调整难度
			if powConsensus, ok := n.Consensus.(*consensus.ProofOfWork); ok {
				powConsensus.AdjustDifficulty(n.Blockchain.GetBlocks())
			}
		}
	}
}

// CreateWallet 创建一个新钱包
func (n *Node) CreateWallet(name string) (*wallet.Wallet, error) {
	if _, exists := n.Wallets[name]; exists {
		return nil, fmt.Errorf("钱包名称 '%s' 已存在", name)
	}

	w, err := wallet.NewWallet()
	if err != nil {
		return nil, fmt.Errorf("创建钱包失败: %v", err)
	}

	n.Wallets[name] = w
	return w, nil
}

// GetWallet 根据名称获取钱包
func (n *Node) GetWallet(name string) (*wallet.Wallet, bool) {
	w, ok := n.Wallets[name]
	return w, ok
}

// GetWalletByAddress 根据地址查找钱包
func (n *Node) GetWalletByAddress(addr string) (*wallet.Wallet, string) {
	for name, w := range n.Wallets {
		if w.Address == addr {
			return w, name
		}
	}
	return nil, ""
}

// ListWallets 列出所有钱包
func (n *Node) ListWallets() map[string]*wallet.Wallet {
	return n.Wallets
}

// Mine 执行挖矿/出块
func (n *Node) Mine(walletName string) (*core.Block, error) {
	w, exists := n.Wallets[walletName]
	if !exists {
		return nil, fmt.Errorf("钱包 '%s' 不存在，请先创建钱包", walletName)
	}

	prevBlock := n.Blockchain.GetLatestBlock()
	pendingTxs := n.Blockchain.GetPendingTransactions()

	block, err := n.Consensus.CreateBlock(prevBlock, pendingTxs, w.Address)
	if err != nil {
		return nil, fmt.Errorf("出块失败: %v", err)
	}

	err = n.Blockchain.AddBlock(block)
	if err != nil {
		return nil, fmt.Errorf("添加区块失败: %v", err)
	}

	// PoW 动态难度调整
	if powConsensus, ok := n.Consensus.(*consensus.ProofOfWork); ok {
		powConsensus.AdjustDifficulty(n.Blockchain.GetBlocks())
	}

	// P2P 广播新区块
	if n.P2PServer != nil {
		n.P2PServer.BroadcastBlock(block)
	}

	return block, nil
}

// Send 发送一笔交易
func (n *Node) Send(fromWallet string, toAddr string, amount float64) (*core.Transaction, error) {
	w, exists := n.Wallets[fromWallet]
	if !exists {
		return nil, fmt.Errorf("钱包 '%s' 不存在", fromWallet)
	}

	if amount <= 0 {
		return nil, fmt.Errorf("转账金额必须大于 0")
	}

	balance := n.Blockchain.GetBalance(w.Address)
	if balance < amount {
		return nil, fmt.Errorf("余额不足: 当前 %.2f WCoin, 需要 %.2f WCoin", balance, amount)
	}

	tx := core.NewTransaction(w.Address, toAddr, amount)

	err := w.SignTransaction(tx)
	if err != nil {
		return nil, fmt.Errorf("签名交易失败: %v", err)
	}

	err = n.Blockchain.AddTransaction(tx)
	if err != nil {
		return nil, fmt.Errorf("提交交易失败: %v", err)
	}

	// P2P 广播新交易
	if n.P2PServer != nil {
		n.P2PServer.BroadcastTx(tx)
	}

	return tx, nil
}

// GetBalance 查询钱包余额
func (n *Node) GetBalance(walletName string) (float64, error) {
	w, exists := n.Wallets[walletName]
	if !exists {
		return 0, fmt.Errorf("钱包 '%s' 不存在", walletName)
	}
	return n.Blockchain.GetBalance(w.Address), nil
}

// GetBalanceByAddress 根据地址查询余额
func (n *Node) GetBalanceByAddress(addr string) float64 {
	return n.Blockchain.GetBalance(addr)
}

// Stake 质押代币（PoS 模式下使用）
// 需要传入私钥用于后续出块签名
func (n *Node) Stake(walletName string, amount float64) error {
	w, exists := n.Wallets[walletName]
	if !exists {
		return fmt.Errorf("钱包 '%s' 不存在", walletName)
	}

	balance := n.Blockchain.GetBalance(w.Address)
	if balance < amount {
		return fmt.Errorf("余额不足以质押: 当前 %.2f WCoin, 需要 %.2f WCoin", balance, amount)
	}

	// 传入私钥用于后续区块签名
	return n.PoS.AddStake(w.Address, amount, w.PrivateKey)
}

// SwitchConsensus 切换共识模式
func (n *Node) SwitchConsensus(mode string) error {
	switch mode {
	case "pow":
		n.Consensus = n.PoW
	case "pos":
		n.Consensus = n.PoS
	default:
		return fmt.Errorf("不支持的共识模式: %s (可选: pow, pos)", mode)
	}
	fmt.Printf("🔄 共识模式已切换为: %s\n", n.Consensus.Name())
	return nil
}

// DeployContract 部署智能合约
func (n *Node) DeployContract(walletName string, contractType string, args ...int64) (string, error) {
	w, exists := n.Wallets[walletName]
	if !exists {
		return "", fmt.Errorf("钱包 '%s' 不存在", walletName)
	}

	var code []contract.Instruction
	var desc string

	switch contractType {
	case "counter":
		code, desc = contract.GetBuiltinCounter()
	case "token":
		supply := int64(1000000)
		if len(args) > 0 {
			supply = args[0]
		}
		code, desc = contract.GetBuiltinToken(supply)
	case "vault":
		code, desc = contract.GetBuiltinVault()
	default:
		return "", fmt.Errorf("未知合约类型: %s (可选: counter, token, vault)", contractType)
	}

	addr, err := n.ContractEngine.Deploy(w.Address, code, desc)
	if err != nil {
		return "", fmt.Errorf("部署合约失败: %v", err)
	}

	// 执行初始化
	_, err = n.ContractEngine.Call(addr, nil)
	if err != nil {
		return "", fmt.Errorf("合约初始化失败: %v", err)
	}

	return addr, nil
}

// CallContract 调用智能合约
func (n *Node) CallContract(contractAddr string, instructions []contract.Instruction) (*contract.ExecutionResult, error) {
	result, err := n.ContractEngine.Call(contractAddr, instructions)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ConnectPeer 连接到远程节点
func (n *Node) ConnectPeer(addr string) error {
	if n.P2PServer == nil {
		return fmt.Errorf("P2P 未启动，请使用 -p2p 参数启动节点")
	}
	return n.P2PServer.ConnectToPeer(addr)
}

// SyncChainToPeer 向指定节点发送本地链
func (n *Node) SyncChainToPeer(addr string) {
	if n.P2PServer == nil {
		return
	}
	n.P2PServer.SendChain(addr, n.Blockchain.GetBlocks())
}

// GetChainInfo 获取区块链信息摘要
func (n *Node) GetChainInfo() string {
	bc := n.Blockchain
	blocks := bc.GetBlocks()
	latestBlock := blocks[len(blocks)-1]
	reward := core.GetBlockReward(latestBlock.Index + 1)

	info := fmt.Sprintf("=== WCoin 区块链信息 ===\n")
	info += fmt.Sprintf("区块数量: %d\n", len(blocks))
	info += fmt.Sprintf("链高度: %d\n", latestBlock.Index)
	info += fmt.Sprintf("共识模式: %s\n", n.Consensus.Name())
	info += fmt.Sprintf("待处理交易: %d\n", len(bc.GetPendingTransactions()))
	info += fmt.Sprintf("当前出块奖励: %.4f WCoin\n", reward)
	info += fmt.Sprintf("链有效性: %v\n", bc.ValidateChain())
	info += fmt.Sprintf("最新区块: %s\n", latestBlock.String())

	if n.P2PServer != nil {
		info += fmt.Sprintf("P2P 节点数: %d\n", n.P2PServer.GetPeerCount())
	}

	return info
}

// Shutdown 优雅关闭节点
func (n *Node) Shutdown() {
	if n.P2PServer != nil {
		n.P2PServer.Stop()
	}
	fmt.Println("👋 节点已关闭")
}
