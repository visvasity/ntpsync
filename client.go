// Copyright (c) 2026 Visvasity LLC

package ntpsync

import (
	"context"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/beevik/ntp"
)

type Client struct {
	lifeCtx    context.Context
	lifeCancel context.CancelFunc

	wg sync.WaitGroup

	server string

	offset atomic.Int64
}

// New creates an NTP client using the given NTP server.
func New(ctx context.Context, server string) (*Client, error) {
	lctx, lcancel := context.WithCancel(context.Background())
	s := &Client{
		lifeCtx:    lctx,
		lifeCancel: lcancel,
		server:     server,
	}
	if err := s.run(ctx); err != nil {
		return nil, err
	}
	s.wg.Add(1)
	go s.goSync(s.lifeCtx)
	return s, nil
}

// Close stops the NTP server.
func (s *Client) Close() {
	s.lifeCancel()
	s.wg.Wait()
}

func (s *Client) goSync(ctx context.Context) {
	defer s.wg.Done()

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute):
			if err := s.run(ctx); err != nil {
				slog.Error("could not sync time with ntp server (ignored)", "server", s.server, "err", err)
			}
		}
	}
}

func (s *Client) run(ctx context.Context) error {
	var dialer net.Dialer
	opts := ntp.QueryOptions{
		Dialer: func(local, remote string) (net.Conn, error) {
			return dialer.DialContext(ctx, "udp", remote)
		},
	}
	resp, err := ntp.QueryWithOptions(s.server, opts)
	if err != nil {
		return err
	}
	s.offset.Store(int64(resp.ClockOffset))
	return nil
}

// Now queries the NTP server and returns the ntp time.
func (s *Client) Now(ctx context.Context) (time.Time, error) {
	if err := s.run(ctx); err != nil {
		return time.Time{}, err
	}
	return time.Now().Add(time.Duration(s.offset.Load())), nil
}

// DefaultClient variable when set by the user to a non-nil value will make Now
// to use time from that particular ntp server.
var DefaultClient *Client

// Now returns ntp time using the DefaultClient or just the localhost time.
func Now() time.Time {
	now := time.Now()
	if DefaultClient != nil {
		return now.Add(time.Duration(DefaultClient.offset.Load()))
	}
	return now
}
