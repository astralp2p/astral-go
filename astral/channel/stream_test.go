package channel

import (
	"net"
	"testing"
	"time"

	"github.com/astralp2p/astral-go/astral"
)

const streamTestWait = 5 * time.Second

func streamTestDone(t *testing.T, done <-chan struct{}, what string) {
	t.Helper()

	select {
	case <-done:
	case <-time.After(streamTestWait):
		t.Fatalf("%v did not return", what)
	}
}

func TestDrainReturnsWhenThePeerCloses(t *testing.T) {
	near, far := net.Pipe()
	defer near.Close()
	peer := New(far)

	done := make(chan struct{})
	go func() {
		defer close(done)
		New(near).Drain()
	}()

	for range 2 {
		if err := peer.Send(&astral.Ack{}); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case <-done:
		t.Fatal("Drain returned while the peer was open")
	default:
	}

	peer.Close()
	streamTestDone(t, done, "Drain")
}

func TestSendTimeoutClosesAStalledChannel(t *testing.T) {
	near, far := net.Pipe()
	defer far.Close()
	ch := New(near)

	// a Receive that waits ends with the channel
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		ch.Drain()
	}()

	sent := make(chan struct{})
	var err error
	go func() {
		defer close(sent)
		err = ch.SendTimeout(&astral.Ack{}, 20*time.Millisecond)
	}()

	streamTestDone(t, sent, "SendTimeout")
	if err == nil {
		t.Fatal("a send that nobody read succeeded")
	}
	streamTestDone(t, drained, "Drain")
}

func TestSendTimeoutLeavesTheChannelOpenAfterASend(t *testing.T) {
	const timeout = 50 * time.Millisecond

	near, far := net.Pipe()
	defer near.Close()
	defer far.Close()
	ch, peer := New(near), New(far)

	go peer.Drain()

	if err := ch.SendTimeout(&astral.Ack{}, timeout); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * timeout)
	if err := ch.Send(&astral.Ack{}); err != nil {
		t.Fatalf("the channel closed after a finished send: %v", err)
	}
}
