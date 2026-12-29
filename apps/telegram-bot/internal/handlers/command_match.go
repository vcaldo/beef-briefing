package handlers

import (
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// MatchCommand matches messages that start with /command addressed to this bot.
//
// In groups the command must carry this bot's username (/ranking@this_bot):
// bare commands and commands addressed to other bots are ignored, since several
// bots may share the same command names. In private chats the bare command is
// also accepted, as there is no other bot it could be meant for.
func MatchCommand(command, botUsername string) bot.MatchFunc {
	return func(update *models.Update) bool {
		if update.Message == nil {
			return false
		}

		text := update.Message.Text
		if !strings.HasPrefix(text, "/") {
			return false
		}

		name, target, addressed := strings.Cut(strings.Fields(text)[0][1:], "@")
		if name != command {
			return false
		}
		if !addressed {
			return update.Message.Chat.Type == models.ChatTypePrivate
		}
		return botUsername != "" && strings.EqualFold(target, botUsername)
	}
}
