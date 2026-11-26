package database

import (
	"fmt"
	"strings"
	"sync"

	"github.com/ShivpujanKr-NITJsr/internal/config"
	"github.com/ShivpujanKr-NITJsr/internal/repository"
)

type Connection interface {
	repository.CatRepository
	Close() error
}

type Connector func(config.DatabaseConfig) (Connection, error)

var (
	connectorsMu sync.RWMutex
	connectors   = make(map[string]Connector)
)

func Register(driver string, connector Connector) {
	driver = strings.ToLower(strings.TrimSpace(driver))
	if driver == "" || connector == nil {
		panic("database driver name and connector are required")
	}

	connectorsMu.Lock()
	defer connectorsMu.Unlock()

	if _, exists := connectors[driver]; exists {
		panic("database driver already registered: " + driver)
	}
	connectors[driver] = connector
}

func Connect(cfg config.DatabaseConfig) (Connection, error) {
	driver := strings.ToLower(strings.TrimSpace(cfg.Driver))

	connectorsMu.RLock()
	connector, ok := connectors[driver]
	connectorsMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unsupported database driver %q", driver)
	}

	return connector(cfg)
}
