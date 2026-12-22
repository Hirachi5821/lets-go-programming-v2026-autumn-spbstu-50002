package wifi_test

import (
	myWifi "github.com/Hirachi5821/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

var _ myWifi.WiFiHandle = (*WiFiHandle)(nil)

type WiFiHandle struct{ mock.Mock }

func (m *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	args := m.Called()
	var interfaces []*wifi.Interface
	if args.Get(0) != nil {
		interfaces = args.Get(0).([]*wifi.Interface)
	}
	return interfaces, args.Error(1)
}

func NewWiFiHandle(t interface {
	mock.TestingT
	Cleanup(func())
}) *WiFiHandle {
	m := &WiFiHandle{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}
