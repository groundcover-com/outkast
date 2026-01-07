package scrapers

import (
	"fmt"
	"sync"
)

var (
	registry = make(map[string]Scraper)
	mu       sync.RWMutex
)

// Register adds a scraper to the registry
func Register(vendorID string, scraper Scraper) {
	mu.Lock()
	defer mu.Unlock()
	registry[vendorID] = scraper
}

// Get retrieves a scraper by vendor ID
func Get(vendorID string) (Scraper, error) {
	mu.RLock()
	defer mu.RUnlock()
	
	scraper, exists := registry[vendorID]
	if !exists {
		return nil, fmt.Errorf("scraper not found for vendor: %s", vendorID)
	}
	
	return scraper, nil
}

// GetAll returns all registered scrapers
func GetAll() []Scraper {
	mu.RLock()
	defer mu.RUnlock()
	
	scrapers := make([]Scraper, 0, len(registry))
	for _, scraper := range registry {
		scrapers = append(scrapers, scraper)
	}
	
	return scrapers
}

// Init registers all available scrapers
func Init() {
	// Scrapers will register themselves in their init() functions
	// This ensures they're loaded when the package is imported
}

