package core

import (
	"errors"
	panelAnytls "github.com/Sownix21/xS-UI/core/protocol/anytls"
	"github.com/Sownix21/xS-UI/core/protocol/forward"
	panelHysteria "github.com/Sownix21/xS-UI/core/protocol/hysteria"
	panelHysteria2 "github.com/Sownix21/xS-UI/core/protocol/hysteria2"
	panelShadowsocks "github.com/Sownix21/xS-UI/core/protocol/shadowsocks"
	panelSnell "github.com/Sownix21/xS-UI/core/protocol/snell"
	panelTrojan "github.com/Sownix21/xS-UI/core/protocol/trojan"
	panelTuic "github.com/Sownix21/xS-UI/core/protocol/tuic"
	panelVless "github.com/Sownix21/xS-UI/core/protocol/vless"
	panelVmess "github.com/Sownix21/xS-UI/core/protocol/vmess"

	"github.com/Sownix21/xS-UI/core/usersession"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
)

func (c *Core) UpdateInboundUsers(config []byte) (bool, error) {
	box, err := c.running()
	if err != nil {
		return false, err
	}
	var inboundConfig option.Inbound
	if err = inboundConfig.UnmarshalJSONContext(box.scope.Context(), config); err != nil {
		return false, err
	}
	inb, found := box.inbound.Get(inboundConfig.Tag)
	if !found {
		return false, nil
	}
	// The new users are recorded ahead of the swap. A removed user's
	// connection that arrives in between authenticated with a credential that
	// is still valid, and is turned away all the same.
	hashes := loginHashes(inboundConfig.Options)
	names, listed := inboundUserNames(inboundConfig.Type, hashes)
	previous, hadPrevious := box.sessionTracker.setInboundUsers(inboundConfig.Tag, names, listed)
	handled, err := updateInboundUsers(box, inb, &inboundConfig)
	if !handled || err != nil {
		box.sessionTracker.setInboundUsers(inboundConfig.Tag, previous, hadPrevious)
	} else {
		box.sessionTracker.applyLogins(inboundConfig.Tag, inboundConfig.Type, hashes, 0)
	}
	return handled, err
}

func updateInboundUsers(box *Box, inb adapter.Inbound, inboundConfig *option.Inbound) (bool, error) {
	// The inbound itself cuts the sessions that were opened with a credential
	// this update replaced, and names their users. The connections those
	// users have open through the router rest on the same credential and can
	// outlive a session the inbound had no handle on, so they are closed here.
	updated := func(replaced []string, err error) (bool, error) {
		for _, user := range replaced {
			box.sessionTracker.CloseByInboundUser(inboundConfig.Tag, user)
		}
		return true, err
	}
	switch options := baseInboundOptions(inboundConfig.Options).(type) {
	case *forward.SSHOptions:
		if in, ok := inb.(*forward.Inbound); ok {
			return updated(in.UpdateUsers(options.Users))
		}
	case *forward.MTOptions:
		if in, ok := inb.(*forward.Inbound); ok {
			return updated(in.UpdateUsers(options.Users))
		}
	case *option.VLESSInboundOptions:
		if wrapped, ok := inboundConfig.Options.(*panelVless.InboundOptions); ok && wrapped.Transport != nil && wrapped.Transport.XHTTP != nil {
			for _, u := range options.Users {
				if u.Flow != "" {
					return true, errors.New("XHTTP requires empty VLESS flow")
				}
			}
		}
		if in, ok := inb.(*panelVless.Inbound); ok {
			return updated(in.UpdateUsers(options.Users))
		}
	case *option.VMessInboundOptions:
		if in, ok := inb.(*panelVmess.Inbound); ok {
			return updated(in.UpdateUsers(options.Users))
		}
	case *option.TrojanInboundOptions:
		if in, ok := inb.(*panelTrojan.Inbound); ok {
			return updated(in.UpdateUsers(options.Users))
		}
	case *option.TUICInboundOptions:
		if in, ok := inb.(*panelTuic.Inbound); ok {
			return updated(in.UpdateUsers(options.Users))
		}
	case *option.HysteriaInboundOptions:
		if in, ok := inb.(*panelHysteria.Inbound); ok {
			return updated(in.UpdateUsers(options.Users))
		}
	case *option.Hysteria2InboundOptions:
		if in, ok := inb.(*panelHysteria2.Inbound); ok {
			return updated(in.UpdateUsers(options.Users))
		}
	case *option.AnyTLSInboundOptions:
		if in, ok := inb.(*panelAnytls.Inbound); ok {
			return updated(in.UpdateUsers(options.Users))
		}
	case *option.SnellInboundOptions:
		if len(options.Users) == 0 {
			return false, nil
		}
		// One running without users has no user list to swap; it gets its
		// first users by being rebuilt, like the one that loses its last.
		if in, ok := inb.(*panelSnell.Inbound); ok && in.IsMultiUser() {
			return true, in.UpdateUsers(options.Users)
		}
	case *option.ShadowsocksInboundOptions:
		if options.Managed || len(options.Users) == 0 {
			return false, nil
		}
		if in, ok := inb.(*panelShadowsocks.MultiInbound); ok {
			return updated(in.SetUsers(options.Users))
		}
	}
	return false, nil
}

// CloseInboundUserSessions cuts the sessions of users that are no longer
// enabled on the inbound. Protocols that authenticate once per session keep
// serving a removed user until the session itself is cut, so closing the routed
// connections is not enough for them.
func (c *Core) CloseInboundUserSessions(tag string, keep map[string]struct{}) int {
	box, err := c.running()
	if err != nil {
		return 0
	}
	var closed int
	for _, old := range box.sessionTracker.retiredClosers(tag) {
		closed += old.CloseUserSessions(keep)
	}
	inb, found := box.inbound.Get(tag)
	if !found {
		return closed
	}
	closer, ok := inb.(usersession.Closer)
	if !ok {
		return closed
	}
	return closed + closer.CloseUserSessions(keep)
}

// KickUserSessions cuts the protocol-level sessions of one user across every
// inbound that has them, for a disconnect asked for from the panel. Unlike a
// removal, nothing is blocked afterwards: the client may connect again.
func (c *Core) KickUserSessions(user string) int {
	box, err := c.running()
	if err != nil {
		return 0
	}
	kicked := 0
	for _, inb := range box.inbound.Inbounds() {
		if closer, ok := inb.(usersession.Closer); ok {
			kicked += closer.KickUserSessions(user)
		}
	}
	for _, old := range box.sessionTracker.retiredClosers("") {
		kicked += old.KickUserSessions(user)
	}
	return kicked
}
