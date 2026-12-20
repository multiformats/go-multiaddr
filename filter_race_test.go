package multiaddr

import (
	"net"
	"testing"
)

func TestFilterActionForFilterConcurrent(t *testing.T) {
	f := NewFilters()
	_, ipnet, _ := net.ParseCIDR("1.2.3.0/24")

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 1000; i++ {
			f.AddFilter(*ipnet, ActionDeny)
			f.RemoveLiteral(*ipnet)
		}
	}()

	for i := 0; i < 1000; i++ {
		_, _ = f.ActionForFilter(*ipnet)
	}
	<-done
}
