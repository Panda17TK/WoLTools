package main

import (
	"log"
	"net/http"

	"github.com/Panda17TK/WoLTools/internal/config"
	"github.com/Panda17TK/WoLTools/internal/remote"
	"github.com/Panda17TK/WoLTools/internal/server"
	"github.com/Panda17TK/WoLTools/internal/wol"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	mac, err := wol.ParseMAC(cfg.TargetMAC)
	if err != nil {
		log.Fatalf("parse mac: %v", err)
	}

	wake := func() error {
		return wol.Send(wol.BuildMagicPacket(mac), cfg.BroadcastAddr, cfg.WolPort)
	}

	sd := remote.SSHShutdowner{
		Host:     cfg.SSHHost,
		User:     cfg.SSHUser,
		KeyPath:  cfg.SSHKeyPath,
		DelaySec: cfg.ShutdownDelay,
	}

	h := server.New(server.Deps{Wake: wake, Shutdowner: sd})

	log.Printf("wol-relay listening on %s (target %s via %s:%d)",
		cfg.ListenAddr, cfg.TargetMAC, cfg.BroadcastAddr, cfg.WolPort)
	if err := http.ListenAndServe(cfg.ListenAddr, h); err != nil {
		log.Fatal(err)
	}
}
