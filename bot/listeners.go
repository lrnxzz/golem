package bot

import (
	"github.com/lrnxzz/golem/core/errs"
	"github.com/lrnxzz/golem/core/packet"
	"github.com/lrnxzz/golem/core/protocol"
	"github.com/lrnxzz/golem/packets/v765"
)

// listeners is what the bot does with each packet the server sends.
func (b *Bot) listeners() *packet.Listeners {
	listeners := packet.Listen(v765.Packets())

	listeners.State(protocol.Login).
		On(func(p *v765.SetCompression) error {
			b.conn.Compress(p.Threshold)
			return nil
		}).
		On(func(p *v765.LoginDisconnect) error {
			return errs.Disconnected.New(p.Reason)
		}).
		On(func(*v765.LoginSuccess) error {
			return b.advance(new(v765.LoginAcknowledged), protocol.Configuration)
		})

	listeners.State(protocol.Configuration).
		On(func(p *v765.ConfigurationKeepAlive) error {
			return b.conn.Send(&v765.ConfigurationKeepAliveReply{
				Token: p.Token,
			})
		}).
		On(func(p *v765.ConfigurationPing) error {
			return b.conn.Send(&v765.ConfigurationPong{
				Token: p.Token,
			})
		}).
		On(func(*v765.FinishConfiguration) error {
			if err := b.advance(new(v765.AcknowledgeConfiguration), protocol.Play); err != nil {
				return err
			}

			close(b.joined)
			return nil
		})

	listeners.State(protocol.Play).
		On(func(p *v765.KeepAlive) error {
			return b.conn.Send(&v765.KeepAliveReply{
				Token: p.Token,
			})
		}).
		On(func(p *v765.SyncPosition) error {
			return b.conn.Send(&v765.ConfirmTeleport{
				Teleport: p.Teleport,
			})
		})

	return listeners
}

// advance sends the packet that ends a state and moves the bot to the next.
func (b *Bot) advance(answer packet.Packet, next protocol.State) error {
	if err := b.conn.Send(answer); err != nil {
		return err
	}

	b.conn.State(next)
	return nil
}
