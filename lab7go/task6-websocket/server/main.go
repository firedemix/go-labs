package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Hub — реестр подключённых клиентов
type Hub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]bool
}

func NewHub() *Hub {
	return &Hub{clients: make(map[*websocket.Conn]bool)}
}

func (h *Hub) add(c *websocket.Conn) {
	h.mu.Lock()
	h.clients[c] = true
	h.mu.Unlock()
}

func (h *Hub) remove(c *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

// broadcast рассылает сообщение всем клиентам
func (h *Hub) broadcast(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Printf("broadcast error: %v", err)
			c.Close()
			delete(h.clients, c)
		}
	}
}

func main() {
	hub := NewHub()

	// раздача статики (клиентская страница)
	http.Handle("/", http.FileServer(http.Dir("./client")))

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade error: %v", err)
			return
		}
		hub.add(conn)
		log.Printf("client connected: %s", conn.RemoteAddr())

		// каждое соединение обслуживается в своей горутине
		go func() {
			defer func() {
				hub.remove(conn)
				conn.Close()
				log.Printf("client disconnected: %s", conn.RemoteAddr())
			}()

			for {
				_, msg, err := conn.ReadMessage()
				if err != nil {
					if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
						log.Printf("read error: %v", err)
					}
					return
				}
				log.Printf("message from %s: %s", conn.RemoteAddr(), msg)

				// рассылаем всем клиентам (включая отправителя)
				hub.broadcast(msg)
			}
		}()
	})

	addr := ":8082"
	log.Printf("WebSocket chat server on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}