package main

import (
  "fmt"
  "net"

  "github.com/pion/stun"
)

func main() {
  conn, err := net.Dial("udp", "127.0.0.1:3478")
  if err != nil {
    panic(err)
  }

  message := stun.MustBuild(stun.TransactionID, stun.BindingRequest)

  if _, err := conn.Write(message.Raw); err != nil {
    panic(err)
  }

  buf := make([]byte, 1500)
  n, err := conn.Read(buf)
  if err != nil {
    panic(err)
  }

  var res stun.Message
  res.Raw = buf[:n]
  if err := res.Decode(); err != nil {
    panic(err)
  }

  var xorAddr stun.XORMappedAddress
  if err := xorAddr.GetFrom(&res); err != nil {
    panic(err)
  }

  fmt.Println("Your public address:", xorAddr.IP, xorAddr.Port)
}