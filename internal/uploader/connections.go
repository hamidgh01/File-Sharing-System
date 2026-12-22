package uploader

import (
	"net"
	"sync"
	"sync/atomic"
	"time"
)

type Client struct {
	ID uint64

	Conn        *net.TCPConn
	ConnectedAt time.Time
	Address     string
}

type ConnectionManager struct {
	connections map[uint64]*Client
	mu          sync.RWMutex

	nextID atomic.Uint64
}

func NewConnectionManager() *ConnectionManager {
	return &ConnectionManager{connections: make(map[uint64]*Client)}
}

func (mgr *ConnectionManager) Register(conn *net.TCPConn) *Client {
	id := mgr.nextID.Add(1)

	client := &Client{
		ID:          id,
		Conn:        conn,
		ConnectedAt: time.Now(),
		Address:     conn.RemoteAddr().String(),
	}

	mgr.mu.Lock()
	mgr.connections[id] = client
	mgr.mu.Unlock()

	return client
}

func (mgr *ConnectionManager) Unregister(id uint64) {
	mgr.mu.Lock()
	delete(mgr.connections, id)
	mgr.mu.Unlock()
}

func (mgr *ConnectionManager) GetClient(id uint64) (*Client, bool) {
	mgr.mu.RLock()
	c, ok := mgr.connections[id]
	mgr.mu.Unlock()

	return c, ok
}

func (mgr *ConnectionManager) Snapshot() []*Client {
	mgr.mu.RLock()
	defer mgr.mu.RUnlock()

	clients := make([]*Client, 0, len(mgr.connections))

	for _, c := range mgr.connections {
		clients = append(clients, c)
	}

	return clients
}
