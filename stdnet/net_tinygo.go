// SPDX-FileCopyrightText: 2023 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//go:build tinygo
// +build tinygo

// Package stdnet implements the transport.Net interface
// This is a TinyGo-compatible stub version with minimal functionality.
package stdnet

import (
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/pion/transport/v3"
)

var errNotImplemented = errors.New("not implemented in TinyGo")

// Net is an implementation of the net.Net interface
type Net struct {
	interfaces []*transport.Interface
}

// NewNet creates a new StdNet instance.
func NewNet() (*Net, error) {
	return &Net{}, nil
}

// Compile-time assertion.
var _ transport.Net = &Net{}

// UpdateInterfaces updates the internal list of network interfaces
func (n *Net) UpdateInterfaces() error {
	return nil
}

// Interfaces returns a slice of interfaces
func (n *Net) Interfaces() ([]*transport.Interface, error) {
	return n.interfaces, nil
}

// InterfaceByIndex returns the interface specified by index
func (n *Net) InterfaceByIndex(index int) (*transport.Interface, error) {
	return nil, fmt.Errorf("%w: index=%d", transport.ErrInterfaceNotFound, index)
}

// InterfaceByName returns the interface specified by name
func (n *Net) InterfaceByName(name string) (*transport.Interface, error) {
	return nil, fmt.Errorf("%w: %s", transport.ErrInterfaceNotFound, name)
}

// ListenPacket announces on the local network address
func (n *Net) ListenPacket(network string, address string) (net.PacketConn, error) {
	addr, err := net.ResolveUDPAddr(network, address)
	if err != nil {
		return nil, err
	}
	return net.ListenUDP(network, addr)
}

// tinygoUDPConn wraps net.UDPConn with transport.UDPConn interface
type tinygoUDPConn struct {
	*net.UDPConn
}

func (c *tinygoUDPConn) SetReadBuffer(bytes int) error {
	return nil // No-op for TinyGo
}

func (c *tinygoUDPConn) SetWriteBuffer(bytes int) error {
	return nil // No-op for TinyGo
}

// ListenUDP acts like ListenPacket for UDP networks
func (n *Net) ListenUDP(network string, locAddr *net.UDPAddr) (transport.UDPConn, error) {
	conn, err := net.ListenUDP(network, locAddr)
	if err != nil {
		return nil, err
	}
	return &tinygoUDPConn{conn}, nil
}

// Dial connects to the address on the named network
func (n *Net) Dial(network, address string) (net.Conn, error) {
	return net.Dial(network, address)
}

// DialUDP acts like Dial for UDP networks
func (n *Net) DialUDP(network string, laddr, raddr *net.UDPAddr) (transport.UDPConn, error) {
	conn, err := net.DialUDP(network, laddr, raddr)
	if err != nil {
		return nil, err
	}
	return &tinygoUDPConn{conn}, nil
}

// ResolveIPAddr returns an address of IP end point
func (n *Net) ResolveIPAddr(network, address string) (*net.IPAddr, error) {
	// Simple implementation for TinyGo
	ip := net.ParseIP(address)
	if ip == nil {
		return nil, fmt.Errorf("invalid IP address: %s", address)
	}
	return &net.IPAddr{IP: ip}, nil
}

// ResolveUDPAddr returns an address of UDP end point
func (n *Net) ResolveUDPAddr(network, address string) (*net.UDPAddr, error) {
	return net.ResolveUDPAddr(network, address)
}

// ResolveTCPAddr returns an address of TCP end point
func (n *Net) ResolveTCPAddr(network, address string) (*net.TCPAddr, error) {
	return net.ResolveTCPAddr(network, address)
}

// tinygoTCPConn wraps net.TCPConn with transport.TCPConn interface
type tinygoTCPConn struct {
	*net.TCPConn
}

func (c *tinygoTCPConn) CloseRead() error {
	return errNotImplemented
}

func (c *tinygoTCPConn) CloseWrite() error {
	return errNotImplemented
}

func (c *tinygoTCPConn) ReadFrom(r io.Reader) (int64, error) {
	return 0, errNotImplemented
}

func (c *tinygoTCPConn) SetLinger(sec int) error {
	return nil // No-op for TinyGo
}

func (c *tinygoTCPConn) SetKeepAlive(keepalive bool) error {
	return nil // No-op for TinyGo
}

func (c *tinygoTCPConn) SetKeepAlivePeriod(d time.Duration) error {
	return nil // No-op for TinyGo
}

func (c *tinygoTCPConn) SetNoDelay(noDelay bool) error {
	return nil // No-op for TinyGo
}

func (c *tinygoTCPConn) SetWriteBuffer(bytes int) error {
	return nil // No-op for TinyGo
}

func (c *tinygoTCPConn) SetReadBuffer(bytes int) error {
	return nil // No-op for TinyGo
}

// DialTCP acts like Dial for TCP networks
func (n *Net) DialTCP(network string, laddr, raddr *net.TCPAddr) (transport.TCPConn, error) {
	conn, err := net.DialTCP(network, laddr, raddr)
	if err != nil {
		return nil, err
	}
	return &tinygoTCPConn{conn}, nil
}

// tinygoTCPListener wraps net.TCPListener
type tinygoTCPListener struct {
	*net.TCPListener
}

func (l *tinygoTCPListener) AcceptTCP() (transport.TCPConn, error) {
	conn, err := l.TCPListener.Accept()
	if err != nil {
		return nil, err
	}
	tcpConn, ok := conn.(*net.TCPConn)
	if !ok {
		return nil, errors.New("not a TCP connection")
	}
	return &tinygoTCPConn{tcpConn}, nil
}

func (l *tinygoTCPListener) SetDeadline(t time.Time) error {
	return errNotImplemented // TinyGo TCPListener doesn't have SetDeadline
}

// ListenTCP acts like Listen for TCP networks
// Note: TinyGo doesn't have net.ListenTCP, so we return an error
func (n *Net) ListenTCP(network string, laddr *net.TCPAddr) (transport.TCPListener, error) {
	return nil, errNotImplemented
}

type stdDialer struct {
	*net.Dialer
}

func (d stdDialer) Dial(network, address string) (net.Conn, error) {
	return d.Dialer.Dial(network, address)
}

// CreateDialer creates an instance of vnet.Dialer
func (n *Net) CreateDialer(d *net.Dialer) transport.Dialer {
	return stdDialer{d}
}
