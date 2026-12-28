package channel

import (
	"time"

	"github.com/astralp2p/astral-go/astral"
)

// Drain receives and discards objects until Receive fails. An op whose caller sends nothing more uses it to learn
// that the caller closed the channel.
func (ch Channel) Drain() {
	for {
		if _, err := ch.Receive(); err != nil {
			return
		}
	}
}

// SendTimeout is Send that closes the channel when the write does not finish within d. The write then fails, and so
// does a Receive that waits on the channel.
//
// why: the transport has no write deadline, so a close is the only way to end a write to a peer that stopped reading.
// note: a transport that is no io.Closer cannot be closed, so there the write keeps waiting.
func (ch Channel) SendTimeout(obj astral.Object, d time.Duration) error {
	timer := time.AfterFunc(d, func() { _ = ch.Close() })
	defer timer.Stop()

	return ch.Send(obj)
}
