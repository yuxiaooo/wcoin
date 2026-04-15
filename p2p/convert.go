package p2p

import (
	"wcoin/core"
	pb "wcoin/proto/pb"
)

// ────────── core -> protobuf 转换 ──────────

// TxToProto 将 core.Transaction 转换为 protobuf 消息
func TxToProto(tx *core.Transaction) *pb.PbTransaction {
	if tx == nil {
		return nil
	}
	return &pb.PbTransaction{
		Sender:    tx.Sender,
		Recipient: tx.Recipient,
		Amount:    tx.Amount,
		Timestamp: tx.Timestamp,
		TxHash:    tx.TxHash,
		Signature: tx.Signature,
		PubKey:    tx.PubKey,
	}
}

// BlockToProto 将 core.Block 转换为 protobuf 消息
func BlockToProto(block *core.Block) *pb.PbBlock {
	if block == nil {
		return nil
	}
	txs := make([]*pb.PbTransaction, len(block.Transactions))
	for i, tx := range block.Transactions {
		txs[i] = TxToProto(tx)
	}
	return &pb.PbBlock{
		Index:        block.Index,
		Timestamp:    block.Timestamp,
		Transactions: txs,
		PrevHash:     block.PrevHash,
		Hash:         block.Hash,
		Nonce:        block.Nonce,
		MerkleRoot:   block.MerkleRoot,
		Validator:    block.Validator,
		Signature:    block.Signature,
		Difficulty:   int32(block.Difficulty),
	}
}

// BlocksToProto 批量转换区块
func BlocksToProto(blocks []*core.Block) []*pb.PbBlock {
	result := make([]*pb.PbBlock, len(blocks))
	for i, b := range blocks {
		result[i] = BlockToProto(b)
	}
	return result
}

// ────────── protobuf -> core 转换 ──────────

// ProtoToTx 将 protobuf 消息转换为 core.Transaction
func ProtoToTx(ptx *pb.PbTransaction) *core.Transaction {
	if ptx == nil {
		return nil
	}
	return &core.Transaction{
		Sender:    ptx.Sender,
		Recipient: ptx.Recipient,
		Amount:    ptx.Amount,
		Timestamp: ptx.Timestamp,
		TxHash:    ptx.TxHash,
		Signature: ptx.Signature,
		PubKey:    ptx.PubKey,
	}
}

// ProtoToBlock 将 protobuf 消息转换为 core.Block
func ProtoToBlock(pblock *pb.PbBlock) *core.Block {
	if pblock == nil {
		return nil
	}
	txs := make([]*core.Transaction, len(pblock.Transactions))
	for i, ptx := range pblock.Transactions {
		txs[i] = ProtoToTx(ptx)
	}
	return &core.Block{
		Index:        pblock.Index,
		Timestamp:    pblock.Timestamp,
		Transactions: txs,
		PrevHash:     pblock.PrevHash,
		Hash:         pblock.Hash,
		Nonce:        pblock.Nonce,
		MerkleRoot:   pblock.MerkleRoot,
		Validator:    pblock.Validator,
		Signature:    pblock.Signature,
		Difficulty:   int(pblock.Difficulty),
	}
}

// ProtoToBlocks 批量转换区块
func ProtoToBlocks(pblocks []*pb.PbBlock) []*core.Block {
	result := make([]*core.Block, len(pblocks))
	for i, pb := range pblocks {
		result[i] = ProtoToBlock(pb)
	}
	return result
}
