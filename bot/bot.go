// Package bot is a player that enters a server and stays in it.
package bot

import (
	"context"
	"net"

	"github.com/lrnxzz/golem/core/conn"
	"github.com/lrnxzz/golem/core/errs"
	"github.com/lrnxzz/golem/core/protocol"
	"github.com/lrnxzz/golem/packets/v765"
)

// A Bot is a player in a server. It answers the server on its own, in one
// goroutine that ends when the bot is out.
type Bot struct {
	name string
	conn *conn.Conn

	// joined is closed when the server lets the bot into the game.
	joined chan struct{}

	// left is closed when the bot is out of the server, and reason is why.
	left   chan struct{}
	reason error

	// leave ends the stay of the bot.
	leave context.CancelCauseFunc
}

// Join enters a server under a name, and returns once the bot is in the game.
// The context is only for joining. Whoever joins leaves, with Leave. The
// server has to speak protocol 765 and to be in offline mode.
func Join(
	ctx context.Context,
	address string,
	name string,
) (*Bot, error) {
	c, err := conn.Dial(ctx, address, v765.Packets())
	if err != nil {
		return nil, err
	}

	return join(ctx, c, name)
}

// join enters under a name, on a connection that was just opened.
func join(
	ctx context.Context,
	c *conn.Conn,
	name string,
) (*Bot, error) {
	stay, leave := context.WithCancelCause(context.Background())

	b := &Bot{
		name: name,
		conn: c,

		joined: make(chan struct{}),
		left:   make(chan struct{}),

		leave: leave,
	}
	go b.run(stay)

	select {
	case <-b.joined:
		return b, nil
	case <-b.left:
		return nil, b.reason
	case <-ctx.Done():
		b.leave(context.Cause(ctx))
		return nil, b.Wait()
	}
}

// Wait returns when the bot is out of the server, with the reason.
func (b *Bot) Wait() error {
	<-b.left
	return b.reason
}

// Leave takes the bot out of the server, and returns when it is out.
func (b *Bot) Leave() {
	b.leave(nil)
	<-b.left
}

// run enters the server and answers it, until the stay ends or the
// connection does. The connection is closed when it returns.
func (b *Bot) run(stay context.Context) {
	defer close(b.left)
	defer b.leave(nil)

	if err := b.enter(); err != nil {
		b.conn.Close()
		b.reason = err
		return
	}

	b.reason = b.conn.Run(stay, b.listeners())
}

// enter sends what opens a connection: the handshake, and then the login.
func (b *Bot) enter() error {
	if err := b.handshake(); err != nil {
		return err
	}
	return b.login()
}

// handshake tells the server the version of the bot and asks for the login
// state.
func (b *Bot) handshake() error {
	host, service, err := net.SplitHostPort(b.conn.Address())
	if err != nil {
		return errs.Network.Newf("%s is not a host and a port", b.conn.Address()).Because(err)
	}

	port, err := net.LookupPort("tcp", service)
	if err != nil {
		return errs.Network.Newf("%s is not a port", service).Because(err)
	}

	err = b.conn.Send(&v765.Handshake{
		Version: v765.Version.Number,

		Address: host,
		Port:    uint16(port),

		Intent: v765.IntentLogin,
	})
	if err != nil {
		return err
	}

	b.conn.State(protocol.Login)
	return nil
}

// login asks to enter under the name of the bot.
func (b *Bot) login() error {
	return b.conn.Send(&v765.LoginStart{
		Name: b.name,
		UUID: offlineUUID(b.name),
	})
}
