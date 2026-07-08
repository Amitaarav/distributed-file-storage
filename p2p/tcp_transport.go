package p2p

import (
	"net"
	"sync"
)

type TCPTransport struct{
	listenAddress string
	iistener net.Listener

	mu sync.RWMutex 
	peer map[net.Addr]Peer
}