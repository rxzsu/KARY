package core

import (
	"fmt"
	"net"
	"time"
)

func dialTCP(host string, port int) (net.Conn, error) {
	return net.DialTimeout("tcp", fmt.Sprintf("%s:%d", host, port), 2*time.Second)
}
