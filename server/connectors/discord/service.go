package discord

import "area/server/catalogue"

// Service is what the catalogue says about Discord. Its channel list is the
// connector's Lookup.
func (c *Connector) Service() catalogue.Service {
	return catalogue.Service{
		ID:          "discord",
		Name:        catalogue.Verbatim("Discord"),
		Description: catalogue.Localized{English: "Chat servers and their channels.", French: "Serveurs de discussion et leurs salons."},
		Provider:    Provider,
		REActions: []catalogue.REAction{{
			ID:   PostMessageID,
			Name: catalogue.Localized{English: "Post a channel message", French: "Publier un message dans un salon"},
			Description: catalogue.Localized{
				English: "AREA's bot posts a message in a channel and mentions you. The channel must be one where both of you can write.",
				French:  "Le bot d'AREA publie un message dans un salon et vous mentionne. Le salon doit être un où vous deux pouvez écrire.",
			},
			Check: c.Check,
			Params: []catalogue.Param{
				{
					ID:          "channel",
					Label:       catalogue.Localized{English: "Channel", French: "Salon"},
					Kind:        catalogue.Choice,
					Required:    true,
					Destination: true, // where AREA posts is never chosen by what an event says
					Lookup:      c.Lookup,
				},
				{
					ID:       "message",
					Label:    catalogue.Localized{English: "Message", French: "Message"},
					Kind:     catalogue.LongText,
					Required: true,
					KeyPaths: true,
				},
			},
		}},
	}
}
