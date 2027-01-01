package p2p

import (
	"context"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
)

func TestCreateLibp2pHostNodisc(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	priv, _, err := crypto.GenerateKeyPair(crypto.Ed25519, -1)
	if err != nil {
		t.Fatal(err)
	}

	h, err := CreateLibp2pHost(ctx, priv, 0, 16, true, "/p2ptunnel/0.1")
	if err != nil {
		t.Fatalf("创建 host 失败: %v", err)
	}
	defer h.Close()

	if h.ID() == "" {
		t.Fatal("host ID 为空")
	}
	if len(h.Addrs()) == 0 {
		t.Fatal("host 应至少监听一个地址")
	}
}

func TestCreateLibp2pHostConnectsPeers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	serverKey, _, err := crypto.GenerateKeyPair(crypto.Ed25519, -1)
	if err != nil {
		t.Fatal(err)
	}
	clientKey, _, err := crypto.GenerateKeyPair(crypto.Ed25519, -1)
	if err != nil {
		t.Fatal(err)
	}

	server, err := CreateLibp2pHost(ctx, serverKey, 0, 16, true, "/p2ptunnel/0.1")
	if err != nil {
		t.Fatalf("创建服务端失败: %v", err)
	}
	defer server.Close()

	client, err := CreateLibp2pHost(ctx, clientKey, 0, 16, true, "/p2ptunnel/0.1")
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}
	defer client.Close()

	info := peer.AddrInfo{ID: server.ID(), Addrs: server.Addrs()}
	if err := client.Connect(ctx, info); err != nil {
		t.Fatalf("节点互联失败: %v", err)
	}
	if len(client.Network().ConnsToPeer(server.ID())) == 0 {
		t.Fatal("客户端未与服务端建立连接")
	}
}
