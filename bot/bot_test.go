package bot

import (
	"context"
	"errors"
	"testing"

	"github.com/lrnxzz/golem/core/conn"
	"github.com/lrnxzz/golem/core/errs"
	"github.com/lrnxzz/golem/core/packet"
	"github.com/lrnxzz/golem/core/protocol"
	"github.com/lrnxzz/golem/packets/v765"
)

var errStop = errors.New("stop")

type joining struct {
	bot *Bot
	err error
}

func _join(t *testing.T, ctx context.Context) (*conn.Conn, <-chan joining) {
	t.Helper()

	client, server := conn.Pipe(v765.Packets())
	t.Cleanup(func() {
		server.Close()
	})

	joined := make(chan joining, 1)
	go func() {
		bot, err := join(ctx, client, "tester")

		joined <- joining{
			bot: bot,
			err: err,
		}
	}()

	return server, joined
}

func _expect[P packet.Packet](t *testing.T, server *conn.Conn) P {
	t.Helper()

	received, err := server.Receive(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	expected, isExpected := received.(P)
	if !isExpected {
		t.Fatalf("the bot sent a %T", received)
	}
	return expected
}

func _login(t *testing.T, server *conn.Conn) *v765.LoginStart {
	t.Helper()

	_expect[*v765.Handshake](t, server)
	server.State(protocol.Login)

	return _expect[*v765.LoginStart](t, server)
}

func _play(t *testing.T, server *conn.Conn) {
	t.Helper()

	_login(t, server)

	server.Send(new(v765.LoginSuccess))
	_expect[*v765.LoginAcknowledged](t, server)
	server.State(protocol.Configuration)

	server.Send(new(v765.FinishConfiguration))
	_expect[*v765.AcknowledgeConfiguration](t, server)
	server.State(protocol.Play)
}

func _bot(t *testing.T) (*Bot, *conn.Conn) {
	t.Helper()

	server, joined := _join(t, t.Context())
	_play(t, server)

	in := <-joined
	if in.err != nil {
		t.Fatal(in.err)
	}
	return in.bot, server
}

func TestJoinHandshakesForItsVersion(t *testing.T) {
	server, _ := _join(t, t.Context())

	handshake := _expect[*v765.Handshake](t, server)

	if handshake.Version != v765.Version.Number || handshake.Intent != v765.IntentLogin {
		t.Errorf("handshook for version %d with intent %d", handshake.Version, handshake.Intent)
	}
}

func TestJoinAsksToLogIn(t *testing.T) {
	server, _ := _join(t, t.Context())

	start := _login(t, server)

	if start.Name != "tester" || start.UUID != offlineUUID("tester") {
		t.Errorf("asked to log in as %s with %s", start.Name, start.UUID)
	}
}

func TestJoinWorksAfterCompressionTurnsOn(t *testing.T) {
	server, _ := _join(t, t.Context())
	_login(t, server)

	server.Send(&v765.SetCompression{
		Threshold: 0,
	})
	server.Compress(0)

	server.Send(new(v765.LoginSuccess))

	_expect[*v765.LoginAcknowledged](t, server)
}

func TestJoinFailsWhenTheLoginIsRefused(t *testing.T) {
	server, joined := _join(t, t.Context())
	_login(t, server)

	server.Send(&v765.LoginDisconnect{
		Reason: "not on the list",
	})

	in := <-joined
	refused, isError := errors.AsType[*errs.Error](in.err)

	if !isError || !errors.Is(in.err, errs.Disconnected) || refused.Message() != "not on the list" {
		t.Errorf("joined with %v, want to be disconnected for not being on the list", in.err)
	}
}

func TestJoinEndsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancelCause(t.Context())

	server, joined := _join(t, ctx)
	_login(t, server)

	cancel(errStop)
	in := <-joined

	if !errors.Is(in.err, errs.Closed) || !errors.Is(in.err, errStop) {
		t.Errorf("joined with %v, want closed because of stop", in.err)
	}
}

func TestBotOutlivesTheContextOfItsJoin(t *testing.T) {
	ctx, cancel := context.WithCancelCause(t.Context())

	server, joined := _join(t, ctx)
	_play(t, server)
	<-joined

	cancel(errStop)

	server.Send(&v765.KeepAlive{
		Token: 7,
	})
	_expect[*v765.KeepAliveReply](t, server)
}

func TestBotAnswersAKeepAlive(t *testing.T) {
	_, server := _bot(t)

	server.Send(&v765.KeepAlive{
		Token: 7,
	})
	reply := _expect[*v765.KeepAliveReply](t, server)

	if reply.Token != 7 {
		t.Errorf("answered a keep-alive of 7 with %d", reply.Token)
	}
}

func TestBotConfirmsATeleport(t *testing.T) {
	_, server := _bot(t)

	server.Send(&v765.SyncPosition{
		Teleport: 3,
	})
	confirmed := _expect[*v765.ConfirmTeleport](t, server)

	if confirmed.Teleport != 3 {
		t.Errorf("confirmed teleport %d, want 3", confirmed.Teleport)
	}
}

func TestLeaveTakesTheBotOut(t *testing.T) {
	bot, server := _bot(t)

	bot.Leave()

	if err := bot.Wait(); !errors.Is(err, errs.Closed) {
		t.Errorf("the bot is out with %v, want closed", err)
	}
	if received, err := server.Receive(t.Context()); err == nil {
		t.Errorf("the server received %T from a bot that left", received)
	}
}

func TestWaitTellsWhyTheBotIsOut(t *testing.T) {
	bot, server := _bot(t)

	server.Close()

	if err := bot.Wait(); !errors.Is(err, errs.Network) {
		t.Errorf("the bot is out with %v, want the network to have ended", err)
	}
}
