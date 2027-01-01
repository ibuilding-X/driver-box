package mqtt

import (
	"testing"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/ibuilding-x/driver-box/v2/driverbox/export"
)

type stubMQTTClient struct {
	mqtt.Client
	connected        bool
	disconnectCalls  int
	lastQuiesceMs    uint
}

func (s *stubMQTTClient) IsConnected() bool {
	return s.connected
}

func (s *stubMQTTClient) Disconnect(quiesce uint) {
	s.disconnectCalls++
	s.lastQuiesceMs = quiesce
	s.connected = false
}

func TestMqttExportImplementsExportInterface(t *testing.T) {
	var exp export.Export = &MqttExport{}
	if exp.IsReady() {
		t.Fatal("expected new MqttExport to not be ready")
	}
}

func TestMqttExportDestroy(t *testing.T) {
	t.Run("nil client is safe and resets readiness", func(t *testing.T) {
		e := &MqttExport{init: true}
		if err := e.Destroy(); err != nil {
			t.Fatalf("Destroy() returned unexpected error: %v", err)
		}
		if e.IsReady() {
			t.Fatal("expected IsReady() to be false after Destroy()")
		}
	})

	t.Run("connected client is disconnected and readiness reset", func(t *testing.T) {
		stub := &stubMQTTClient{connected: true}
		e := &MqttExport{
			init:   true,
			client: stub,
		}
		if err := e.Destroy(); err != nil {
			t.Fatalf("Destroy() returned unexpected error: %v", err)
		}
		if stub.disconnectCalls != 1 {
			t.Fatalf("expected Disconnect to be called once, got %d", stub.disconnectCalls)
		}
		if e.IsReady() {
			t.Fatal("expected IsReady() to be false after Destroy()")
		}
		if e.client != nil {
			t.Fatal("expected client to be nil after Destroy()")
		}
	})
}
