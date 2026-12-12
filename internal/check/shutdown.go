package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func replyDuringShutdown(ctx context.Context, s *server, binary, database, path string) (err error) {
	reply := rand.Text()
	if err := finishReply(s, path, reply); err != nil {
		return fmt.Errorf("reply during SIGTERM: %w", err)
	}

	next, err := start(ctx, filepath.Dir(binary), binary, database)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, next.stop(), next.verifyStopped()) }()
	page, err := next.page(ctx, path)
	if err != nil {
		return err
	}
	if n := strings.Count(page, reply); n != 1 {
		return fmt.Errorf("found %d copies of the reply after restart, want one", n)
	}
	fmt.Println("Verified a reply in progress during SIGTERM survived restart")
	return nil
}

func finishReply(s *server, path, reply string) (err error) {
	deadline := time.Now().Add(10 * time.Second)
	addr := strings.TrimPrefix(s.url, "http://")
	dialer := net.Dialer{Deadline: deadline}
	// A browser may open a spare connection without sending a request.
	// Dial it first so the listener accepts it before the form below.
	spare, err := dialer.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer spare.Close()

	conn, err := dialer.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}

	// A 100 response proves the app started reading the form. Hold back
	// its last byte until the old listener has closed.
	body := "body=" + reply
	_, err = fmt.Fprintf(conn, "POST %s/comments HTTP/1.1\r\nHost: %s\r\n"+
		"Content-Type: application/x-www-form-urlencoded\r\nContent-Length: %d\r\n"+
		"Expect: 100-continue\r\n\r\n%s", path, addr, len(body), body[:len(body)-1])
	if err != nil {
		return err
	}
	reader := bufio.NewReader(conn)
	ack, err := http.ReadResponse(reader, nil)
	if err != nil {
		return err
	}
	ack.Body.Close()
	if ack.StatusCode != http.StatusContinue {
		return fmt.Errorf("expected 100 Continue, got %s", ack.Status)
	}
	if err := s.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		return err
	}
	// Unlike normal cleanup, a signal exit or a forced kill must fail.
	defer s.cancel()
	timer := time.AfterFunc(time.Until(deadline), s.cancel)
	defer timer.Stop()
	defer func() { err = errors.Join(err, s.cmd.Wait()) }()

	for err := s.verifyStopped(); err != nil; err = s.verifyStopped() {
		if time.Now().After(deadline) {
			return err
		}
		time.Sleep(time.Millisecond)
	}
	if _, err := io.WriteString(conn, body[len(body)-1:]); err != nil {
		return err
	}
	res, err := http.ReadResponse(reader, nil)
	if err != nil {
		return fmt.Errorf("waiting for redirect: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != path {
		return fmt.Errorf("expected 303 to %s, got %s to %q", path, res.Status, res.Header.Get("Location"))
	}
	return nil
}
