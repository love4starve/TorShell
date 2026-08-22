package torsocket

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/cretz/bine/tor"
)

type SocketWrapper struct {
	Tor     *tor.Tor
	DataDir string
}

func StartTor(ctx context.Context, exePath string) (*SocketWrapper, error) {
	tempDir, err := os.MkdirTemp("", "torshell-data-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create tor data dir: %w", err)
	}

	conf := &tor.StartConf{
		ExePath:         exePath,
		DataDir:         tempDir,
		ExtraArgs:       []string{"--SocksPort", "auto"},
		NoAutoSocksPort: true,
		EnableNetwork:   true,
	}

	log.Println("Starting Tor process... (this might take a minute to bootstrap)")
	t, err := tor.Start(ctx, conf)
	if err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, fmt.Errorf("failed to start tor: %w", err)
	}

	return &SocketWrapper{
		Tor:     t,
		DataDir: tempDir,
	}, nil
}

func (s *SocketWrapper) Close() {
	if s.Tor != nil {
		s.Tor.Close()
	}
	if s.DataDir != "" {
		time.Sleep(500 * time.Millisecond)
		os.RemoveAll(s.DataDir)
	}
}

func (s *SocketWrapper) Listen(ctx context.Context, localPort int) (net.Listener, string, error) {
	listenCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	onion, err := s.Tor.Listen(listenCtx, &tor.ListenConf{
		Version3:    true,
		RemotePorts: []int{80},      // Port advertised on the .onion network
		LocalPort:   localPort,      // Local port we actually bind the listener to
	})
	if err != nil {
		return nil, "", fmt.Errorf("failed to create hidden service: %w", err)
	}

	address := fmt.Sprintf("%v.onion", onion.ID)
	return onion, address, nil
}

func (s *SocketWrapper) Dial(ctx context.Context, onionAddress string) (net.Conn, error) {
	dialer, err := s.Tor.Dialer(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get tor dialer: %w", err)
	}

	conn, err := dialer.DialContext(ctx, "tcp", onionAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", onionAddress, err)
	}

	return conn, nil
}
