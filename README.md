# WCoin - 加强版 Bitcoin 学习项目

一个使用 Go 语言从零实现的加强版 Bitcoin 学习项目，支持 PoW + PoS 混合共识、智能合约、P2P 网络等特性。

## 特性

### 核心区块链
- 区块结构、链式哈希、创世区块
- 账户余额模型
- 交易签名验证（ECDSA P256）
- Merkle 树

### 共识机制
- **PoW 工作量证明**：SHA-256 前导零验证，支持动态难度调整（每 10 个区块自动调整）
- **PoS 权益证明**：质押权重选择验证者，验证者私钥签名区块
- **Slashing 惩罚**：双签检测，自动扣除 50% 质押
- **验证者奖励**：自动追踪累计验证者奖励
- 运行时切换 PoW / PoS

### 经济模型
- 初始奖励 50 WCoin
- 每 100 个区块奖励减半（学习项目，方便测试）
- 最低奖励 0.001 WCoin

### 智能合约
- 栈式虚拟机（8 种操作码）
- **Gas 机制**：每种操作码消耗不同 Gas，防止资源滥用
- 3 个内置合约模板：计数器、代币、保险箱
- 合约持久化状态存储

### P2P 网络
- **Protobuf 协议**：节点间通信使用 Protocol Buffers 序列化（高效、紧凑、强类型）
- **长度前缀帧协议**：`[4字节大端长度][protobuf Envelope]`，支持可变大小消息
- TCP 区块广播和交易广播
- 区块链同步（最长链规则，收到 REQUEST_CHAIN 自动回送）
- 心跳保活（Ping/Pong）
- 节点发现和对等连接

### 存储 & 安全
- 区块链数据自动持久化到 JSON 文件
- 分叉检测和最长链选择
- 孤块缓存和自动连接
- 原子写入保证数据一致性

## 项目结构

```
wcoin/
├── go.mod                 # Go module（依赖 google.golang.org/protobuf）
├── main.go                # 程序入口（支持 CLI 参数）
├── core/
│   ├── block.go           # 区块结构、哈希计算、区块签名
│   ├── transaction.go     # 交易、ECDSA 签名、奖励减半
│   ├── blockchain.go      # 区块链管理、持久化、分叉检测
│   └── merkle.go          # Merkle 树
├── consensus/
│   ├── consensus.go       # 共识接口
│   ├── pow.go             # PoW 工作量证明 + 动态难度
│   └── pos.go             # PoS 权益证明 + 签名 + Slashing
├── wallet/wallet.go       # 钱包（密钥对、地址、签名）
├── contract/
│   ├── vm.go              # 栈式虚拟机 + Gas 机制
│   └── engine.go          # 合约引擎 + 内置合约
├── p2p/
│   ├── p2p.go             # P2P TCP 网络（protobuf 协议）
│   └── convert.go         # core <-> protobuf 类型转换
├── proto/
│   ├── message.proto      # Protobuf 消息定义
│   └── pb/
│       └── message.pb.go  # protoc 生成的 Go 代码
├── node/node.go           # 节点管理层（协调所有模块）
├── cli/cli.go             # 交互式命令行
└── README.md              # 本文件
```

## 快速开始

### 编译

```bash
cd wcoin
CGO_ENABLED=0 go build -o wcoin .
```

### 单机运行

```bash
# PoW 模式（默认）
./wcoin

# PoS 模式
./wcoin pos
```

### P2P 多节点运行

```bash
# 终端 1：启动节点 A
./wcoin -p2p :9000

# 终端 2：启动节点 B 并连接到 A
./wcoin -p2p :9001 -connect localhost:9000
```

## 命令参考

### 钱包管理
| 命令 | 说明 |
|------|------|
| `create_wallet <名称>` | 创建新钱包 |
| `list_wallets` | 列出所有钱包（含余额、质押、奖励） |
| `balance <钱包名>` | 查询余额 |

### 挖矿与交易
| 命令 | 说明 |
|------|------|
| `mine <钱包名>` | 挖矿/出块，奖励发到指定钱包 |
| `send <钱包名> <地址> <金额>` | 转账（支持钱包名代替地址） |

### 区块链查询
| 命令 | 说明 |
|------|------|
| `chain` | 查看链信息（高度、共识、奖励等） |
| `blocks` | 查看所有区块详情 |

### 智能合约
| 命令 | 说明 |
|------|------|
| `deploy <钱包名> <类型>` | 部署合约（counter/token/vault） |
| `call <合约地址>` | 调用合约 |
| `contracts` | 列出所有合约 |
| `gas` | 查看 Gas 消耗表 |

### 共识机制
| 命令 | 说明 |
|------|------|
| `stake <钱包名> <金额>` | 质押代币（PoS，最低 10 WCoin） |
| `set_consensus <pow\|pos>` | 切换共识模式 |
| `slashings` | 查看惩罚记录 |

### P2P 网络
| 命令 | 说明 |
|------|------|
| `connect <地址:端口>` | 连接远程节点 |
| `peers` | 查看已连接节点 |

## Gas 消耗表

| 操作码 | Gas | 说明 |
|--------|-----|------|
| PUSH | 2 | 栈操作 |
| POP | 2 | 栈操作 |
| ADD | 3 | 算术运算 |
| SUB | 3 | 算术运算 |
| MUL | 5 | 乘法 |
| LOAD | 5 | 读取状态 |
| STORE | 20 | 写入状态 |
| TRANSFER | 100 | 转账 |
| HALT | 0 | 停机 |

Gas 上限: 100,000 | Gas 价格: 0.001 WCoin/Gas

## 使用示例

```
wcoin> create_wallet alice
✅ 钱包 'alice' 创建成功!

wcoin> mine alice
⛏️  开始 PoW 挖矿 (难度: 4, 奖励: 50.0000 WCoin)...
✅ 挖矿成功! Nonce: 17995 | 耗时: 7ms

wcoin> stake alice 50
🔒 质押成功: ... 质押了 50.00 WCoin

wcoin> set_consensus pos
🔄 共识模式已切换为: PoS (验证者: 1)

wcoin> mine alice
🏆 PoS 选中验证者: ...
✅ PoS 出块成功! Block #2 | Reward: 50.00 WCoin

wcoin> deploy alice counter
✅ 合约部署成功!
   合约地址: contract_xxx

wcoin> gas
⛽ Gas 消耗表: ...
```

## 技术亮点

- **极简依赖**：仅依赖 `google.golang.org/protobuf`，核心逻辑全部使用 Go 标准库
- **动态难度调整**：PoW 每 10 个区块根据出块速度自动调整（±1 级，范围 1-8）
- **奖励减半**：每 100 个区块减半，模拟 Bitcoin 经济模型
- **Gas 计费**：每种 VM 操作码独立定价，存储写入最贵，停机免费
- **验证者签名**：PoS 出块时用 ECDSA 私钥签名，验证时校验签名有效性
- **Slashing 惩罚**：检测双签行为，扣除 50% 质押
- **持久化存储**：原子写入 JSON 文件，重启自动恢复
- **最长链规则**：收到更长的有效链自动替换本地链
- **P2P Protobuf 协议**：protobuf 序列化 + 长度前缀帧协议，支持区块/交易广播和链同步

## P2P 协议详解

节点间通信采用 **Protocol Buffers** 序列化 + **长度前缀帧**传输协议。

### 帧格式

```
┌────────────────┬──────────────────────────────┐
│ 4 字节 (大端)   │ protobuf Envelope 字节       │
│ 消息长度        │ (最大 10MB)                   │
└────────────────┴──────────────────────────────┘
```

### Envelope 结构

```protobuf
message Envelope {
  MessageType type      = 1;  // 消息类型
  bytes       payload   = 2;  // 载荷（具体消息的序列化）
  string      from      = 3;  // 发送者地址
  int64       timestamp = 4;  // 时间戳
}
```

### 消息类型

| 类型 | 说明 | 载荷 |
|------|------|------|
| `MSG_NEW_BLOCK` | 广播新区块 | `NewBlockPayload` |
| `MSG_NEW_TX` | 广播新交易 | `NewTxPayload` |
| `MSG_REQUEST_CHAIN` | 请求完整链 | 空 |
| `MSG_RESPONSE_CHAIN` | 响应完整链 | `ResponseChainPayload` |
| `MSG_PING` | 心跳探测 | 空 |
| `MSG_PONG` | 心跳响应 | 空 |
| `MSG_PEER_LIST` | 节点列表同步 | `PeerListPayload` |

### 重新生成 Protobuf 代码

如果修改了 `proto/message.proto`，需要重新生成：

```bash
# 安装 protoc-gen-go（需要 v1.33.0+）
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.33.0

# 生成 Go 代码
protoc --go_out=proto/pb --go_opt=paths=source_relative -I=proto proto/message.proto
```

## 架构概览

```
┌─────────────────────────────────────────────────────────┐
│                        CLI 层                            │
│                     (cli/cli.go)                         │
│              用户交互、命令解析、结果展示                    │
├─────────────────────────────────────────────────────────┤
│                       Node 层                            │
│                   (node/node.go)                         │
│          协调 Blockchain / Consensus / P2P 等模块         │
├──────────┬──────────┬──────────┬────────────────────────┤
│Blockchain│Consensus │ Contract │       P2P 网络          │
│(core/)   │(consensus│(contract/│     (p2p/ + proto/)    │
│          │  /)      │  )       │                        │
│ 区块管理  │ PoW 挖矿 │ 栈式 VM  │ protobuf 序列化        │
│ 余额状态  │ PoS 质押 │ Gas 机制 │ 长度前缀帧协议          │
│ 交易池   │ 动态难度  │ 内置合约 │ 区块/交易广播           │
│ 持久化   │ Slashing │ 合约引擎 │ 链同步                  │
│ 分叉检测  │ 验证者签名│          │ 心跳保活               │
├──────────┴──────────┴──────────┴────────────────────────┤
│                      Wallet 层                           │
│                  (wallet/wallet.go)                      │
│            ECDSA P256 密钥对、地址派生、签名                │
└─────────────────────────────────────────────────────────┘
```

## 与 Bitcoin 的对比

| 特性 | Bitcoin | WCoin |
|------|---------|-------|
| 共识 | PoW | PoW + PoS 可切换 |
| 交易模型 | UTXO | 账户余额模型 |
| 智能合约 | Script (有限) | 栈式 VM + Gas |
| 奖励减半 | 每 210,000 区块 | 每 100 区块 (学习用) |
| 签名曲线 | secp256k1 | P256 (secp256r1) |
| 网络协议 | 自定义二进制 | Protobuf + TCP |
| 难度调整 | 每 2016 区块 | 每 10 区块 |
| 出块时间 | ~10 分钟 | 目标 10 秒 |

## 环境要求

- Go 1.21+
- protoc (Protocol Buffers 编译器) — 仅修改 `.proto` 文件时需要
- protoc-gen-go v1.33.0+ — 仅修改 `.proto` 文件时需要

## License

MIT License
