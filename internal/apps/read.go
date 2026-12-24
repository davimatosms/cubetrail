package apps

import (
	"context"
	"errors"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// CheckReadable refuses a trigger that could change something in the app: nobody is there
// to approve the checks.
func (m *Manager) CheckReadable(ctx context.Context, agentID string, trigger domain.Trigger) error {
	_, err := m.readable(ctx, agentID, trigger)
	return err
}

// Read returns the answer that a trigger watches.
func (m *Manager) Read(ctx context.Context, agentID string, trigger domain.Trigger) (string, error) {
	tool, err := m.readable(ctx, agentID, trigger)
	if err != nil {
		return "", err
	}
	return tool.run(ctx, trigger.Arguments)
}

func (m *Manager) readable(ctx context.Context, agentID string, trigger domain.Trigger) (appTool, error) {
	connections, err := m.store.AgentConnections(ctx, agentID)
	if err != nil {
		return appTool{}, err
	}
	for _, connection := range connections {
		if connection.ID != trigger.ConnectionID {
			continue
		}
		if !connection.TrustsReadOnly {
			return appTool{}, errors.New("let " + connection.Name + " read without asking, in Plugins")
		}
		for _, offered := range connection.Tools {
			if offered.Name == trigger.Tool && offered.ReadOnly {
				return appTool{manager: m, connection: connection, tool: offered}, nil
			}
		}
		return appTool{}, errors.New(connection.Name + " has no reading tool named " + trigger.Tool)
	}
	return appTool{}, errors.New("the agent cannot use this app")
}
