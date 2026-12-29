package handlers

import (
	"testing"

	"github.com/go-telegram/bot/models"
)

func TestMatchCommand(t *testing.T) {
	const group, private = models.ChatTypeSupergroup, models.ChatTypePrivate

	tests := []struct {
		name     string
		text     string
		chatType models.ChatType
		want     bool
	}{
		{"group addressed to this bot", "/ranking@my_bot", group, true},
		{"group addressed with args", "/ranking@my_bot week", group, true},
		{"group addressed with newline", "/ranking@my_bot\nweek", group, true},
		{"username is case-insensitive", "/ranking@My_Bot", group, true},
		{"group bare command", "/ranking", group, false},
		{"group other bot", "/ranking@other_bot", group, false},
		{"group username with extra suffix", "/ranking@my_bot2", group, false},
		{"group mention outside command", "/ranking @my_bot", group, false},
		{"group empty target", "/ranking@", group, false},
		{"other command with same prefix", "/rankings@my_bot", group, false},
		{"command not at start", "see /ranking@my_bot", group, false},
		{"private bare command", "/ranking", private, true},
		{"private other bot", "/ranking@other_bot", private, false},
		{"slash only", "/", private, false},
		{"slash and space", "/ ranking", private, false},
		{"empty text", "", private, false},
	}

	match := MatchCommand("ranking", "my_bot")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			update := &models.Update{Message: &models.Message{
				Text: tt.text,
				Chat: models.Chat{Type: tt.chatType},
			}}
			if got := match(update); got != tt.want {
				t.Errorf("match(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}

	if match(&models.Update{}) {
		t.Error("update without message should not match")
	}
}
