package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"iot_hub/internal/engine"
	"iot_hub/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许跨域连接
	},
}

type WSHub struct {
	mu         sync.Mutex
	clients    map[*websocket.Conn]bool
	broadcast  chan []byte
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	fsm        *engine.FSMEngine
}

var GlobalWSHub *WSHub

func InitWSHub(fsm *engine.FSMEngine) *WSHub {
	hub := &WSHub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
		fsm:        fsm,
	}

	go hub.run()

	// 注册状态监听钩子，每当传感器状态变化时广播给前端
	fsm.RegisterStateHook(func(status *model.ToiletRealtimeStatus) {
		msg := map[string]interface{}{
			"type": "toilet_realtime_status",
			"data": status,
			"time": time.Now().Unix(),
		}
		bytes, _ := json.Marshal(msg)
		hub.Broadcast(bytes)
	})

	// 注册新记录生成钩子
	fsm.RegisterEventHook(func(record *model.ToiletRecord) {
		msg := map[string]interface{}{
			"type": "toilet_record_created",
			"data": record,
			"time": time.Now().Unix(),
		}
		bytes, _ := json.Marshal(msg)
		hub.Broadcast(bytes)
	})

	GlobalWSHub = hub
	return hub
}

func (h *WSHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("[WS] New client connected. Total clients: %d", len(h.clients))

			// 连接建立时立即推送一次当前实时状态
			status := h.fsm.GetRealtimeStatus("toilet_sensor_01")
			initMsg := map[string]interface{}{
				"type": "toilet_realtime_status",
				"data": status,
				"time": time.Now().Unix(),
			}
			bytes, _ := json.Marshal(initMsg)
			client.WriteMessage(websocket.TextMessage, bytes)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}
			h.mu.Unlock()
			log.Printf("[WS] Client disconnected. Total clients: %d", len(h.clients))

		case message := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				err := client.WriteMessage(websocket.TextMessage, message)
				if err != nil {
					log.Printf("[WS] Error sending to client: %v", err)
					client.Close()
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *WSHub) Broadcast(msg []byte) {
	select {
	case h.broadcast <- msg:
	default:
	}
}

// HandleWS 处理 WebSocket 路由连接
func (h *WSHub) HandleWS(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("[WS] Upgrade error: %v", err)
		return
	}

	h.register <- conn

	go func() {
		defer func() {
			h.unregister <- conn
		}()
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}()
}
