package main

import (
	"fmt"
	"os"

	"wcoin/cli"
	"wcoin/node"
)

func main() {
	// 解析启动参数
	// 用法：./wcoin [选项]
	//   -c pow|pos    指定共识模式（默认 pow）
	//   -p2p :端口    启动 P2P 网络监听
	//   -connect 地址  启动后连接到指定节点
	consensusType := "pow"
	p2pAddr := ""
	connectAddr := ""

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "pow", "pos":
			consensusType = args[i]
		case "-c":
			if i+1 < len(args) {
				i++
				consensusType = args[i]
			}
		case "-p2p":
			if i+1 < len(args) {
				i++
				p2pAddr = args[i]
			}
		case "-connect":
			if i+1 < len(args) {
				i++
				connectAddr = args[i]
			}
		case "-h", "--help", "help":
			printUsage()
			return
		default:
			fmt.Printf("❌ 未知参数: %s\n", args[i])
			printUsage()
			return
		}
	}

	// 创建节点
	n := node.NewNode(consensusType, p2pAddr)

	// 如果指定了初始连接节点
	if connectAddr != "" && n.P2PServer != nil {
		err := n.ConnectPeer(connectAddr)
		if err != nil {
			fmt.Printf("⚠️ 连接初始节点失败: %v\n", err)
		}
	}

	// 启动 CLI
	c := cli.NewCLI(n)
	c.Run()
}

func printUsage() {
	fmt.Println("WCoin - 加强版 Bitcoin 学习项目")
	fmt.Println()
	fmt.Println("用法: wcoin [选项]")
	fmt.Println()
	fmt.Println("选项:")
	fmt.Println("  pow              使用 PoW 共识模式 (默认)")
	fmt.Println("  pos              使用 PoS 共识模式")
	fmt.Println("  -c <pow|pos>     指定共识模式")
	fmt.Println("  -p2p <:端口>     启动 P2P 网络监听")
	fmt.Println("  -connect <地址>  启动后连接到指定节点")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  wcoin                              # 单机 PoW 模式")
	fmt.Println("  wcoin pos                          # 单机 PoS 模式")
	fmt.Println("  wcoin -p2p :9000                   # 启动 P2P 节点 (端口 9000)")
	fmt.Println("  wcoin -p2p :9001 -connect :9000    # 启动并连接到节点 9000")
	fmt.Println()
	fmt.Println("新特性:")
	fmt.Println("  ⛽ Gas 机制       每种 VM 操作码消耗不同的 Gas")
	fmt.Println("  ✍️  区块签名       PoS 验证者用私钥签名区块")
	fmt.Println("  ⚠️  Slashing      检测双签行为并惩罚恶意验证者")
	fmt.Println("  📊 动态难度       PoW 每 10 个区块自动调整难度")
	fmt.Println("  💰 奖励减半       每 100 个区块奖励减半")
	fmt.Println("  💾 持久化存储     区块链数据自动保存到磁盘")
	fmt.Println("  🔗 分叉处理       最长链规则 + 孤块处理")
	fmt.Println("  🌐 P2P 网络       TCP 节点通信、区块同步、交易广播")
}
