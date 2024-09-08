package main

import (
	"os"

	"gitee.com/xu-shi-fu/socks5keepalive/modules/socks5keepalive"

	"github.com/starter-go/starter"
)

func main() {
	m := socks5keepalive.Module()
	i := starter.Init(os.Args)
	i.MainModule(m)
	i.WithPanic(true).Run()
}
