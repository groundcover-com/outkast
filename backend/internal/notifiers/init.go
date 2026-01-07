package notifiers

import (
	"github.com/groundcovercom/outkast/internal/notifiers/generic"
	"github.com/groundcovercom/outkast/internal/notifiers/slack"
)

// Initialize registers all available notifiers
func Initialize() {
	// Register built-in notifiers
	Register(generic.New().GetType(), generic.New())
	Register(slack.New().GetType(), slack.New())
}
