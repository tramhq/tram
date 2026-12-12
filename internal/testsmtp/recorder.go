// Package testsmtp accepts plaintext SMTP on a temporary loopback port for
// repository checks. It never forwards messages or advertises extensions.
package testsmtp

import (
	"context"
	"net"
	"net/textproto"
	"strings"
	"sync"
	"time"
)

type Delivery struct {
	From string
	To   []string
	Data []byte // Unstuffed message with LF line endings.
}

type Recorder struct {
	listener net.Listener
	messages chan Delivery
	cancel   context.CancelFunc
	done     sync.WaitGroup
}

func Listen() (*Recorder, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &Recorder{listener: l, messages: make(chan Delivery, 2), cancel: cancel}
	r.done.Go(func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			r.done.Go(func() { r.receive(ctx, conn) })
		}
	})
	return r, nil
}

func (r *Recorder) Addr() string { return r.listener.Addr().String() }

func (r *Recorder) Close() error {
	r.cancel()
	err := r.listener.Close()
	r.done.Wait()
	close(r.messages)
	return err
}

func (r *Recorder) Next(ctx context.Context) (Delivery, error) {
	select {
	case d, ok := <-r.messages:
		if !ok {
			return Delivery{}, net.ErrClosed
		}
		return d, nil
	case <-ctx.Done():
		return Delivery{}, ctx.Err()
	}
}

func (r *Recorder) receive(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if conn.SetDeadline(time.Now().Add(10*time.Second)) != nil {
		return
	}
	c := textproto.NewConn(conn)
	var d Delivery
	reply := "220 localhost"
	for c.PrintfLine("%s", reply) == nil {
		line, err := c.ReadLine()
		if err != nil {
			return
		}
		reply = "250 OK"
		switch verb, arg, _ := strings.Cut(line, " "); strings.ToUpper(verb) {
		case "EHLO", "HELO", "RSET":
			d = Delivery{}
		case "MAIL", "RCPT":
			_, address, ok := strings.Cut(arg, "<")
			address, _, closed := strings.Cut(address, ">")
			if !ok || !closed {
				return
			}
			if strings.EqualFold(verb, "MAIL") {
				d = Delivery{From: address}
			} else {
				d.To = append(d.To, address)
			}
		case "DATA":
			if len(d.To) == 0 || c.PrintfLine("354 Send message") != nil {
				return
			}
			d.Data, err = c.ReadDotBytes()
			if err != nil {
				return
			}
			select {
			case r.messages <- d:
			case <-ctx.Done():
				return
			}
			d = Delivery{}
		case "QUIT":
			c.PrintfLine("221 Goodbye")
			return
		default:
			reply = "502 Unsupported command"
		}
	}
}
