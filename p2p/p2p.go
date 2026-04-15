package p2p

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	"wcoin/core"
	pb "wcoin/proto/pb"
)

// Peer 代表一个远程节点连接
type Peer struct {
	Addr string   // 对端地址 host:port
	Conn net.Conn // TCP 连接
	mu   sync.Mutex // 写锁，保证并发写安全
}

// P2PServer P2P 网络服务器
// 使用 protobuf 进行消息序列化，TCP 长度前缀帧协议通信
//
// 帧协议格式: [4 字节大端长度][protobuf Envelope 字节]
type P2PServer struct {
	ListenAddr string            // 本节点监听地址
	Peers      map[string]*Peer  // 已连接的对端：addr -> Peer
	mu         sync.RWMutex
	listener   net.Listener
	quit       chan struct{}

	// 回调函数：由 Node 层设置，收到消息后通知上层处理
	OnNewBlock      func(block *core.Block)
	OnNewTx         func(tx *core.Transaction)
	OnChainSync     func(blocks []*core.Block)
	OnRequestChain  func(peerAddr string) // 对方请求链数据时回调
}

// NewP2PServer 创建 P2P 服务器实例
func NewP2PServer(listenAddr string) *P2PServer {
	return &P2PServer{
		ListenAddr: listenAddr,
		Peers:      make(map[string]*Peer),
		quit:       make(chan struct{}),
	}
}

// Start 启动 P2P 服务器，开始监听 TCP 连接
func (s *P2PServer) Start() error {
	listener, err := net.Listen("tcp", s.ListenAddr)
	if err != nil {
		return fmt.Errorf("P2P 监听失败 (%s): %v", s.ListenAddr, err)
	}
	s.listener = listener
	fmt.Printf("🌐 P2P 服务器启动: %s (protobuf 协议)\n", s.ListenAddr)

	go s.acceptLoop()
	go s.heartbeatLoop()

	return nil
}

// Stop 停止 P2P 服务器
func (s *P2PServer) Stop() {
	close(s.quit)
	if s.listener != nil {
		s.listener.Close()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, peer := range s.Peers {
		peer.Conn.Close()
	}
	fmt.Println("🌐 P2P 服务器已停止")
}

// acceptLoop 接受新的 TCP 连接
func (s *P2PServer) acceptLoop() {
	for {
		select {
		case <-s.quit:
			return
		default:
		}

		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.quit:
				return
			default:
				continue
			}
		}

		go s.handleConnection(conn)
	}
}

// ConnectToPeer 主动连接到一个远程节点
func (s *P2PServer) ConnectToPeer(addr string) error {
	s.mu.RLock()
	_, exists := s.Peers[addr]
	s.mu.RUnlock()
	if exists {
		return fmt.Errorf("已连接到 %s", addr)
	}

	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("连接 %s 失败: %v", addr, err)
	}

	peer := &Peer{
		Addr: addr,
		Conn: conn,
	}

	s.mu.Lock()
	s.Peers[addr] = peer
	s.mu.Unlock()

	fmt.Printf("🔗 已连接到节点: %s\n", addr)

	go s.readLoop(peer)

	// 连接后请求对方的区块链数据
	s.sendEnvelope(peer, pb.MessageType_MSG_REQUEST_CHAIN, nil)

	return nil
}

// handleConnection 处理一个新的入站连接
func (s *P2PServer) handleConnection(conn net.Conn) {
	addr := conn.RemoteAddr().String()
	peer := &Peer{
		Addr: addr,
		Conn: conn,
	}

	s.mu.Lock()
	s.Peers[addr] = peer
	s.mu.Unlock()

	fmt.Printf("🔗 新节点接入: %s\n", addr)

	s.readLoop(peer)
}

// ────────── 帧协议：长度前缀读写 ──────────

// writeFrame 写入一帧数据：[4字节大端长度][数据]
func writeFrame(peer *Peer, data []byte) error {
	peer.mu.Lock()
	defer peer.mu.Unlock()

	// 写入 4 字节长度头
	lenBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBuf, uint32(len(data)))
	if _, err := peer.Conn.Write(lenBuf); err != nil {
		return err
	}
	// 写入数据
	if _, err := peer.Conn.Write(data); err != nil {
		return err
	}
	return nil
}

// readFrame 读取一帧数据
// 返回读取到的完整帧数据
func readFrame(conn net.Conn) ([]byte, error) {
	// 读取 4 字节长度头
	lenBuf := make([]byte, 4)
	if _, err := io.ReadFull(conn, lenBuf); err != nil {
		return nil, err
	}
	msgLen := binary.BigEndian.Uint32(lenBuf)

	// 安全检查：最大 10MB
	if msgLen > 10*1024*1024 {
		return nil, fmt.Errorf("消息过大: %d 字节", msgLen)
	}

	// 读取完整消息体
	data := make([]byte, msgLen)
	if _, err := io.ReadFull(conn, data); err != nil {
		return nil, err
	}

	return data, nil
}

// ────────── 消息收发 ──────────

// readLoop 持续读取节点发来的 protobuf 消息
func (s *P2PServer) readLoop(peer *Peer) {
	defer func() {
		s.removePeer(peer.Addr)
		peer.Conn.Close()
	}()

	for {
		select {
		case <-s.quit:
			return
		default:
		}

		// 读取一帧
		data, err := readFrame(peer.Conn)
		if err != nil {
			return // 连接断开
		}

		// 反序列化 Envelope
		var envelope pb.Envelope
		if err := proto.Unmarshal(data, &envelope); err != nil {
			fmt.Printf("⚠️ 反序列化消息失败 from %s: %v\n", peer.Addr, err)
			continue
		}

		s.handleEnvelope(peer, &envelope)
	}
}

// handleEnvelope 处理收到的 protobuf Envelope 消息
func (s *P2PServer) handleEnvelope(peer *Peer, env *pb.Envelope) {
	switch env.Type {
	case pb.MessageType_MSG_NEW_BLOCK:
		var payload pb.NewBlockPayload
		if err := proto.Unmarshal(env.Payload, &payload); err == nil && payload.Block != nil {
			block := ProtoToBlock(payload.Block)
			fmt.Printf("📡 [protobuf] 收到区块 #%d from %s\n", block.Index, peer.Addr)
			if s.OnNewBlock != nil {
				s.OnNewBlock(block)
			}
		}

	case pb.MessageType_MSG_NEW_TX:
		var payload pb.NewTxPayload
		if err := proto.Unmarshal(env.Payload, &payload); err == nil && payload.Transaction != nil {
			tx := ProtoToTx(payload.Transaction)
			fmt.Printf("📡 [protobuf] 收到交易 %s from %s\n", tx.TxHash[:16]+"...", peer.Addr)
			if s.OnNewTx != nil {
				s.OnNewTx(tx)
			}
		}

	case pb.MessageType_MSG_REQUEST_CHAIN:
		fmt.Printf("📡 [protobuf] %s 请求区块链同步\n", peer.Addr)
		if s.OnRequestChain != nil {
			s.OnRequestChain(peer.Addr)
		}

	case pb.MessageType_MSG_RESPONSE_CHAIN:
		var payload pb.ResponseChainPayload
		if err := proto.Unmarshal(env.Payload, &payload); err == nil && len(payload.Blocks) > 0 {
			blocks := ProtoToBlocks(payload.Blocks)
			fmt.Printf("📡 [protobuf] 收到完整链 (%d 个区块) from %s\n", len(blocks), peer.Addr)
			if s.OnChainSync != nil {
				s.OnChainSync(blocks)
			}
		}

	case pb.MessageType_MSG_PING:
		s.sendEnvelope(peer, pb.MessageType_MSG_PONG, nil)

	case pb.MessageType_MSG_PONG:
		// 心跳响应，节点仍在线

	case pb.MessageType_MSG_PEER_LIST:
		var payload pb.PeerListPayload
		if err := proto.Unmarshal(env.Payload, &payload); err == nil {
			for _, peerAddr := range payload.Peers {
				if peerAddr != s.ListenAddr {
					go s.ConnectToPeer(peerAddr)
				}
			}
		}
	}
}

// sendEnvelope 向指定节点发送 protobuf Envelope 消息
// payload 为具体消息类型的 protobuf 消息对象（可为 nil）
func (s *P2PServer) sendEnvelope(peer *Peer, msgType pb.MessageType, payload proto.Message) {
	env := &pb.Envelope{
		Type:      msgType,
		From:      s.ListenAddr,
		Timestamp: time.Now().Unix(),
	}

	// 序列化载荷
	if payload != nil {
		payloadBytes, err := proto.Marshal(payload)
		if err != nil {
			return
		}
		env.Payload = payloadBytes
	}

	// 序列化 Envelope
	envBytes, err := proto.Marshal(env)
	if err != nil {
		return
	}

	// 通过长度前缀帧协议发送
	if err := writeFrame(peer, envBytes); err != nil {
		s.removePeer(peer.Addr)
	}
}

// ────────── 广播 API ──────────

// BroadcastBlock 向所有连接的节点广播新区块
func (s *P2PServer) BroadcastBlock(block *core.Block) {
	payload := &pb.NewBlockPayload{
		Block: BlockToProto(block),
	}
	s.broadcast(pb.MessageType_MSG_NEW_BLOCK, payload)
}

// BroadcastTx 向所有连接的节点广播新交易
func (s *P2PServer) BroadcastTx(tx *core.Transaction) {
	payload := &pb.NewTxPayload{
		Transaction: TxToProto(tx),
	}
	s.broadcast(pb.MessageType_MSG_NEW_TX, payload)
}

// SendChain 向指定节点发送完整链数据
func (s *P2PServer) SendChain(peerAddr string, blocks []*core.Block) {
	s.mu.RLock()
	peer, exists := s.Peers[peerAddr]
	s.mu.RUnlock()
	if !exists {
		return
	}

	payload := &pb.ResponseChainPayload{
		Blocks: BlocksToProto(blocks),
	}
	s.sendEnvelope(peer, pb.MessageType_MSG_RESPONSE_CHAIN, payload)
}

// SendPeerList 向指定节点发送已知的节点列表
func (s *P2PServer) SendPeerList(peerAddr string) {
	s.mu.RLock()
	peer, exists := s.Peers[peerAddr]
	peers := make([]string, 0, len(s.Peers))
	for addr := range s.Peers {
		peers = append(peers, addr)
	}
	s.mu.RUnlock()

	if !exists {
		return
	}

	payload := &pb.PeerListPayload{
		Peers: peers,
	}
	s.sendEnvelope(peer, pb.MessageType_MSG_PEER_LIST, payload)
}

// broadcast 向所有对端广播消息
func (s *P2PServer) broadcast(msgType pb.MessageType, payload proto.Message) {
	s.mu.RLock()
	peers := make([]*Peer, 0, len(s.Peers))
	for _, p := range s.Peers {
		peers = append(peers, p)
	}
	s.mu.RUnlock()

	for _, peer := range peers {
		s.sendEnvelope(peer, msgType, payload)
	}
}

// ────────── 内部辅助 ──────────

// removePeer 移除断开的节点
func (s *P2PServer) removePeer(addr string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.Peers[addr]; exists {
		delete(s.Peers, addr)
		fmt.Printf("❌ 节点断开: %s\n", addr)
	}
}

// heartbeatLoop 定期向所有节点发送心跳
func (s *P2PServer) heartbeatLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.quit:
			return
		case <-ticker.C:
			s.broadcast(pb.MessageType_MSG_PING, nil)
		}
	}
}

// GetPeerCount 返回当前连接的节点数
func (s *P2PServer) GetPeerCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.Peers)
}

// GetPeerAddrs 返回所有已连接节点的地址
func (s *P2PServer) GetPeerAddrs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	addrs := make([]string, 0, len(s.Peers))
	for addr := range s.Peers {
		addrs = append(addrs, addr)
	}
	return addrs
}
