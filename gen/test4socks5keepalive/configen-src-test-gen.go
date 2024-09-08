package test4socks5keepalive
import (
    p8ee6f7490 "gitee.com/xu-shi-fu/socks5keepalive/src/test/golang/unit"
     "github.com/starter-go/application"
)

// type p8ee6f7490.DemoUnit in package:gitee.com/xu-shi-fu/socks5keepalive/src/test/golang/unit
//
// id:com-8ee6f749026314ab-unit-DemoUnit
// class:class-0dc072ed44b3563882bff4e657a52e62-Units
// alias:
// scope:singleton
//
type p8ee6f74902_unit_DemoUnit struct {
}

func (inst* p8ee6f74902_unit_DemoUnit) register(cr application.ComponentRegistry) error {
	r := cr.NewRegistration()
	r.ID = "com-8ee6f749026314ab-unit-DemoUnit"
	r.Classes = "class-0dc072ed44b3563882bff4e657a52e62-Units"
	r.Aliases = ""
	r.Scope = "singleton"
	r.NewFunc = inst.new
	r.InjectFunc = inst.inject
	return r.Commit()
}

func (inst* p8ee6f74902_unit_DemoUnit) new() any {
    return &p8ee6f7490.DemoUnit{}
}

func (inst* p8ee6f74902_unit_DemoUnit) inject(injext application.InjectionExt, instance any) error {
	ie := injext
	com := instance.(*p8ee6f7490.DemoUnit)
	nop(ie, com)

	


    return nil
}


