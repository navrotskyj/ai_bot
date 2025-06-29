package flow

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/webitel/ai_bots/infra/resolver"
	"google.golang.org/grpc"
)

// mockBaseClientConn є заглушкою для gRPC з'єднання для тестів базового клієнта
type mockBaseClientConn struct {
	grpc.ClientConnInterface
	closeCalled bool
}

func (m *mockBaseClientConn) Close() error {
	m.closeCalled = true
	return nil
}

func TestClient_StaticHost(t *testing.T) {
	// Arrange
	client := &Client[any]{} // Тип клієнта не має значення для цього тесту
	hostName := "specific-host-1"
	ctx := context.Background()

	// Act
	newCtx := client.StaticHost(ctx, hostName)

	// Assert
	val := newCtx.Value(resolver.StaticHostKey)
	require.NotNil(t, val)
	staticHost, ok := val.(resolver.StaticHost)
	require.True(t, ok)
	assert.Equal(t, hostName, staticHost.Name)
}

func TestClient_Close(t *testing.T) {
	// Arrange
	mockConn := &mockBaseClientConn{}
	client := &Client[any]{
		conn: mockConn,
	}

	// Act
	err := client.Close()

	// Assert
	require.NoError(t, err)
	assert.True(t, mockConn.closeCalled, "Close should be called on the underlying connection")
}
