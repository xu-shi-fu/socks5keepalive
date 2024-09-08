package socks5keepalive

import (
	socks5keepalive1 "gitee.com/xu-shi-fu/socks5keepalive"
	"gitee.com/xu-shi-fu/socks5keepalive/gen/main4socks5keepalive"
	"gitee.com/xu-shi-fu/socks5keepalive/gen/test4socks5keepalive"
	"github.com/starter-go/application"
	"github.com/starter-go/starter"
	"github.com/starter-go/stopper/modules/stopper"
)

// Module  ...
func Module() application.Module {
	mb := socks5keepalive1.NewMainModule()
	mb.Components(main4socks5keepalive.ExportComponents)

	mb.Depend(starter.Module())
	mb.Depend(stopper.Module())

	return mb.Create()
}

// ModuleForTest ...
func ModuleForTest() application.Module {
	mb := socks5keepalive1.NewTestModule()
	mb.Components(test4socks5keepalive.ExportComponents)
	return mb.Create()
}
