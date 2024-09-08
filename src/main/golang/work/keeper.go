package work

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/net/proxy"

	"github.com/starter-go/application"
	"github.com/starter-go/vlog"
)

// Keeper ...
type Keeper struct {

	//starter:component

	Socks5host string //starter:inject("${proxy.socks5.host}")
	Socks5port int    //starter:inject("${proxy.socks5.port}")
	Socks5user string //starter:inject("${proxy.socks5.username}")
	Socks5pass string //starter:inject("${proxy.socks5.password}")

	KeepWebURL      string //starter:inject("${keep.web.url}")
	KeepWebInterval int    //starter:inject("${keep.web.interval.ms}")

	dialer   proxy.Dialer
	stopping bool
	stopped  bool
}

// Life ...
func (inst *Keeper) Life() *application.Life {
	return &application.Life{
		OnStart: inst.onStart,
		OnStop:  inst.onStop,
	}
}

func (inst *Keeper) getAddress() string {
	const defaultPort = 666
	host := inst.Socks5host
	port := inst.Socks5port
	if port < 1 {
		port = defaultPort
	}
	return host + ":" + strconv.Itoa(port)
}

func (inst *Keeper) getInterval() time.Duration {
	min := time.Second
	ms := inst.KeepWebInterval
	value := time.Millisecond * time.Duration(ms)
	if value < min {
		value = min
	}
	return value
}

func (inst *Keeper) handleError(err error) {
	if err == nil {
		return
	}
	vlog.Error(err.Error())
}

func (inst *Keeper) onStart() error {
	vlog.Info("onStart")

	addr := inst.getAddress()
	dialer, err := proxy.SOCKS5("tcp", addr, nil, proxy.Direct)
	if err != nil {
		return err
	}

	inst.dialer = dialer
	go func() {
		err := inst.run()
		inst.handleError(err)
	}()
	return nil
}

func (inst *Keeper) run() error {
	defer func() {
		inst.stopped = true
	}()
	vlog.Info("run")
	interval := inst.getInterval()
	for {
		err := inst.sendRequest()
		inst.handleError(err)
		if inst.stopping {
			break
		}
		time.Sleep(interval)
	}
	return nil
}

func (inst *Keeper) onStop() error {
	vlog.Info("onStop")
	inst.stopping = true
	inst.dialer = nil
	return nil
}

func (inst *Keeper) sendRequest() error {

	trans := &http.Transport{}
	trans.Dial = inst.dialer.Dial
	client := &http.Client{Transport: trans}
	url := inst.KeepWebURL

	resp, err := client.Get(url)
	if err != nil {
		return err
	}

	return inst.handleResponse(resp)
}

func (inst *Keeper) handleResponse(resp *http.Response) error {

	code := resp.StatusCode
	if code != http.StatusOK {
		return fmt.Errorf("HTTP %s", resp.Status)
	}

	size1 := resp.ContentLength
	size2 := int64(0)
	body := resp.Body

	if body != nil {
		defer body.Close()
		data, err := io.ReadAll(body)
		if err != nil {
			return err
		}
		n := len(data)
		size2 = int64(n)
	}

	size := size1
	if size < size2 {
		size = size2
	}

	ct := resp.Header.Get("content-type")
	vlog.Info("[HTTP.response status:%d length:%d type:%s]", code, size, ct)
	return nil
}
