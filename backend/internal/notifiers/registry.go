package notifiers

import (
	"fmt"
	"sync"

	"github.com/groundcovercom/outkast/internal/db/models"
)

var (
	registry = make(map[models.NotifierType]Notifier)
	mu       sync.RWMutex
)

// Register adds a notifier to the registry
func Register(notifierType models.NotifierType, notifier Notifier) {
	mu.Lock()
	defer mu.Unlock()
	registry[notifierType] = notifier
}

// Get retrieves a notifier by type
func Get(notifierType models.NotifierType) (Notifier, error) {
	mu.RLock()
	defer mu.RUnlock()

	notifier, exists := registry[notifierType]
	if !exists {
		return nil, fmt.Errorf("notifier not found for type: %s", notifierType)
	}

	return notifier, nil
}

// GetAll returns all registered notifiers
func GetAll() []Notifier {
	mu.RLock()
	defer mu.RUnlock()

	notifiers := make([]Notifier, 0, len(registry))
	for _, notifier := range registry {
		notifiers = append(notifiers, notifier)
	}

	return notifiers
}

// Init registers all available notifiers
func Init() {
	// Notifiers will register themselves in their init() functions
}
