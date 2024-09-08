package main4socks5keepalive
import (
    p5ef6924cc "gitee.com/xu-shi-fu/socks5keepalive/src/main/golang/work"
     "github.com/starter-go/application"
)

// type p5ef6924cc.Keeper in package:gitee.com/xu-shi-fu/socks5keepalive/src/main/golang/work
//
// id:com-5ef6924ccf71dc27-work-Keeper
// class:
// alias:
// scope:singleton
//
type p5ef6924ccf_work_Keeper struct {
}

func (inst* p5ef6924ccf_work_Keeper) register(cr application.ComponentRegistry) error {
	r := cr.NewRegistration()
	r.ID = "com-5ef6924ccf71dc27-work-Keeper"
	r.Classes = ""
	r.Aliases = ""
	r.Scope = "singleton"
	r.NewFunc = inst.new
	r.InjectFunc = inst.inject
	return r.Commit()
}

func (inst* p5ef6924ccf_work_Keeper) new() any {
    return &p5ef6924cc.Keeper{}
}

func (inst* p5ef6924ccf_work_Keeper) inject(injext application.InjectionExt, instance any) error {
	ie := injext
	com := instance.(*p5ef6924cc.Keeper)
	nop(ie, com)

	
    com.Socks5host = inst.getSocks5host(ie)
    com.Socks5port = inst.getSocks5port(ie)
    com.Socks5user = inst.getSocks5user(ie)
    com.Socks5pass = inst.getSocks5pass(ie)
    com.KeepWebURL = inst.getKeepWebURL(ie)
    com.KeepWebInterval = inst.getKeepWebInterval(ie)


    return nil
}


func (inst*p5ef6924ccf_work_Keeper) getSocks5host(ie application.InjectionExt)string{
    return ie.GetString("${proxy.socks5.host}")
}


func (inst*p5ef6924ccf_work_Keeper) getSocks5port(ie application.InjectionExt)int{
    return ie.GetInt("${proxy.socks5.port}")
}


func (inst*p5ef6924ccf_work_Keeper) getSocks5user(ie application.InjectionExt)string{
    return ie.GetString("${proxy.socks5.username}")
}


func (inst*p5ef6924ccf_work_Keeper) getSocks5pass(ie application.InjectionExt)string{
    return ie.GetString("${proxy.socks5.password}")
}


func (inst*p5ef6924ccf_work_Keeper) getKeepWebURL(ie application.InjectionExt)string{
    return ie.GetString("${keep.web.url}")
}


func (inst*p5ef6924ccf_work_Keeper) getKeepWebInterval(ie application.InjectionExt)int{
    return ie.GetInt("${keep.web.interval.ms}")
}


