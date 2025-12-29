// SPDX-FileCopyrightText: 2023 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//go:build tinygo
// +build tinygo

// Package vnet provides a virtual network layer for testing
// This is a TinyGo stub - vnet is not supported.
package vnet

import (
	"errors"
	"net"
	"time"

	"github.com/pion/logging"
	"github.com/pion/transport/v3"
)

var errNotSupported = errors.New("vnet not supported in TinyGo")

// Net is a virtual network
type Net struct{}

// NetConfig is configuration for a virtual network
type NetConfig struct {
	StaticIPs []string
	StaticIP  string
}

// NewNet creates a new virtual network (stub for TinyGo)
func NewNet(config *NetConfig) (*Net, error) {
	return nil, errNotSupported
}

func (n *Net) Interfaces() ([]*transport.Interface, error) {
	return nil, errNotSupported
}

func (n *Net) InterfaceByIndex(index int) (*transport.Interface, error) {
	return nil, errNotSupported
}

func (n *Net) InterfaceByName(name string) (*transport.Interface, error) {
	return nil, errNotSupported
}

func (n *Net) ListenPacket(network string, address string) (net.PacketConn, error) {
	return nil, errNotSupported
}

func (n *Net) ListenUDP(network string, locAddr *net.UDPAddr) (transport.UDPConn, error) {
	return nil, errNotSupported
}

func (n *Net) Dial(network, address string) (net.Conn, error) {
	return nil, errNotSupported
}

func (n *Net) DialUDP(network string, laddr, raddr *net.UDPAddr) (transport.UDPConn, error) {
	return nil, errNotSupported
}

func (n *Net) ResolveIPAddr(network, address string) (*net.IPAddr, error) {
	return nil, errNotSupported
}

func (n *Net) ResolveUDPAddr(network, address string) (*net.UDPAddr, error) {
	return nil, errNotSupported
}

func (n *Net) ResolveTCPAddr(network, address string) (*net.TCPAddr, error) {
	return nil, errNotSupported
}

func (n *Net) DialTCP(network string, laddr, raddr *net.TCPAddr) (transport.TCPConn, error) {
	return nil, errNotSupported
}

func (n *Net) ListenTCP(network string, laddr *net.TCPAddr) (transport.TCPListener, error) {
	return nil, errNotSupported
}

func (n *Net) CreateDialer(d *net.Dialer) transport.Dialer {
	return nil
}

// Router represents a virtual router
type Router struct{}

// RouterConfig is configuration for a router
type RouterConfig struct {
	Name          string
	CIDR          string
	StaticIPs     []string
	StaticIP      string
	LoggerFactory logging.LoggerFactory
	QueueSize     int
	Queue         interface{}
	NATType       interface{}
	MinDelay      time.Duration
	MaxJitter     time.Duration
}

// NewRouter creates a new virtual router (stub for TinyGo)
func NewRouter(config *RouterConfig) (*Router, error) {
	return nil, errNotSupported
}

// NATType represents the type of NAT
type NATType struct {
	Mode             int
	MappingBehavior  int
	FilteringBehavior int
	Hairpinning      bool
	MappingLifeTime  time.Duration
}
