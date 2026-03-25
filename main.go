package main

import (
  "encoding/json"
  "log"
  "net"
  "net/http"
  "os"
  "sync"
  "time"

  "github.com/pion/stun"
)

type Caller struct {
  IP        string    `json:"ip"`
  Port      int       `json:"port"`
  Timestamp time.Time `json:"timestamp"`
}

var (
  callers []Caller
  mu      sync.Mutex
)

// Add caller and prune list
func addCaller(ip string, port int) {
  mu.Lock()
  defer mu.Unlock()

  now := time.Now()

  callers = append(callers, Caller{
    IP:        ip,
    Port:      port,
    Timestamp: now,
  })

  // Remove older than 5 hours
  cutoff := now.Add(-5 * time.Hour)
  filtered := callers[:0]

  for _, c := range callers {
    if c.Timestamp.After(cutoff) {
      filtered = append(filtered, c)
    }
  }
  callers = filtered

  // Keep only last 20
  if len(callers) > 20 {
    callers = callers[len(callers)-20:]
  }
}

// HTTP endpoint
func recentCallersHandler(w http.ResponseWriter, r *http.Request) {
  mu.Lock()
  defer mu.Unlock()

  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(callers)
}

// STUN server
func startSTUNServer(port string) {
  addr := ":" + port

  conn, err := net.ListenPacket("udp4", addr)
  if err != nil {
    log.Fatalf("Failed to start STUN server: %v", err)
  }
  log.Println("STUN server listening on", addr)

  buf := make([]byte, 1500)

  for {
    n, clientAddr, err := conn.ReadFrom(buf)
    if err != nil {
      log.Println("Read error:", err)
      continue
    }
    log.Println("Received packet from", clientAddr)

    go func(data []byte, addr net.Addr) {
      msg := new(stun.Message)
      msg.Raw = make([]byte, len(data))
      copy(msg.Raw, data)

      if err := msg.Decode(); err != nil {
        log.Println("Failed to decode STUN:", err)
        return
      }

      udpAddr, ok := addr.(*net.UDPAddr)
      if !ok {
        return
      }

      // Track caller
      addCaller(udpAddr.IP.String(), udpAddr.Port)

      // Build STUN response
      res := stun.MustBuild(
        stun.TransactionID,
        stun.BindingSuccess,
        &stun.XORMappedAddress{
          IP:   udpAddr.IP,
          Port: udpAddr.Port,
        },
      )

      if _, err := conn.WriteTo(res.Raw, addr); err != nil {
        log.Println("Write error:", err)
      }

    }(buf[:n], clientAddr)
  }
}

func main() {
  // Render sets PORT for HTTP
  httpPort := os.Getenv("PORT")
  if httpPort == "" {
    httpPort = "8080"
  }

  // STUN runs on fixed UDP port
  stunPort := os.Getenv("STUN_PORT")
  if stunPort == "" {
    stunPort = "3478"
  }

  // Start STUN server
  go startSTUNServer(stunPort)

  // HTTP routes
  http.HandleFunc("/recent-callers", recentCallersHandler)

  log.Println("HTTP server running on :" + httpPort)
  log.Fatal(http.ListenAndServe(":"+httpPort, nil))
}