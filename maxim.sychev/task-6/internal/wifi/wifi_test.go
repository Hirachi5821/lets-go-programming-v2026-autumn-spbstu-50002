package wifi_test

import (
	"errors"
	"net"
	"testing"

	myWifi "github.com/Hirachi5821/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	handle := NewWiFiHandle(t)
	require.Same(t, handle, myWifi.New(handle).WiFi)
}

func TestGetAddresses(t *testing.T) {
	first := net.HardwareAddr{0, 17, 34, 51, 68, 85}
	second := net.HardwareAddr{170, 187, 204, 221, 238, 255}
	failure := errors.New("interface failure")
	cases := []struct {
		name       string
		interfaces []*wifi.Interface
		want       []net.HardwareAddr
		err        error
	}{
		{name: "one", interfaces: []*wifi.Interface{{Name: "wlan0", HardwareAddr: first}}, want: []net.HardwareAddr{first}},
		{name: "multiple", interfaces: []*wifi.Interface{{Name: "wlan0", HardwareAddr: first}, {Name: "wlan1", HardwareAddr: second}}, want: []net.HardwareAddr{first, second}},
		{name: "empty", interfaces: []*wifi.Interface{}, want: []net.HardwareAddr{}},
		{name: "error", err: failure},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.err).Once()
			got, err := myWifi.New(handle).GetAddresses()
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				require.ErrorContains(t, err, "getting interfaces: ")
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
			handle.AssertExpectations(t)
		})
	}
}

func TestGetNames(t *testing.T) {
	failure := errors.New("interface failure")
	cases := []struct {
		name       string
		interfaces []*wifi.Interface
		want       []string
		err        error
	}{
		{name: "one", interfaces: []*wifi.Interface{{Name: "wlan0"}}, want: []string{"wlan0"}},
		{name: "multiple", interfaces: []*wifi.Interface{{Name: "wlan0"}, {Name: "wlan1"}}, want: []string{"wlan0", "wlan1"}},
		{name: "empty", interfaces: []*wifi.Interface{}, want: []string{}},
		{name: "error", err: failure},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.err).Once()
			got, err := myWifi.New(handle).GetNames()
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				require.ErrorContains(t, err, "getting interfaces: ")
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
			handle.AssertExpectations(t)
		})
	}
}
