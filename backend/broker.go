package main

import (
	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
)

// Mosquitto kurulamazsa yedek: EMBED_BROKER=1 ile backend kendi içinde MQTT broker açar.
func startBroker(addr string) (*mochi.Server, error) {
	s := mochi.New(&mochi.Options{InlineClient: false})
	if err := s.AddHook(new(auth.AllowHook), nil); err != nil {
		return nil, err
	}
	tcp := listeners.NewTCP(listeners.Config{ID: "tcp", Address: addr})
	if err := s.AddListener(tcp); err != nil {
		return nil, err
	}
	go func() { _ = s.Serve() }()
	return s, nil
}
