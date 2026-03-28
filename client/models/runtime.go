package models

import (
	"io"
	"log"

	"tailscale.com/tsnet"
)

type ClientOptions struct {
	NodeName string
	AuthKey  string
}

type TailscaleClient struct {
	Server *tsnet.Server
	Dir    string
}

type TailscaleLogger struct {
	*log.Logger
	Closer io.Closer
}

func (l *TailscaleLogger) Logf(format string, args ...any) {
	l.Printf(format, args...)
}

func (l *TailscaleLogger) Close() error {
	if l.Closer != nil {
		return l.Closer.Close()
	}
	return nil
}

type LogLevel int

const (
	Debug LogLevel = iota
	Info
	Warning
	Error
)

func (ll LogLevel) String() string {
	return [...]string{"DEBUG", "INFO", "WARNING", "ERROR"}[ll]
}
