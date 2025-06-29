package flow

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/webitel/ai_bots/gen/workflow"
	"github.com/webitel/ai_bots/infra/resolver"
	"google.golang.org/grpc"
)

// mockFlowServiceClient є простою заглушкою для workflow.FlowServiceClient
type mockFlowServiceClient struct {
	workflow.FlowServiceClient
}

// mockClientConn є заглушкою для gRPC з'єднання, щоб перевірити виклик Close()
type mockClientConn struct {
	grpc.ClientConnInterface
	closeCalled bool
}

func (m *mockClientConn) Close() error {
	m.closeCalled = true
	return nil
}

// TestMain-подібна функція для скидання нашої мок-функції після кожного тесту
func setup(t *testing.T) {
	originalNewClient := newClient
	t.Cleanup(func() {
		newClient = originalNewClient
	})
}

func TestManager_Start(t *testing.T) {
	setup(t)
	consulAddr := "dummy-consul:8500"

	t.Run("Successful start", func(t *testing.T) {
		// Arrange
		manager := New(consulAddr)
		mockAPI := &mockFlowServiceClient{}
		mockFmClient := &Client[workflow.FlowServiceClient]{
			conn: &mockClientConn{},
			Api:  mockAPI,
		}

		// Мокуємо функцію NewClient
		newClient = func(cTarget string, service string, api func(conn grpc.ClientConnInterface) workflow.FlowServiceClient) (*Client[workflow.FlowServiceClient], error) {
			assert.Equal(t, consulAddr, cTarget)
			assert.Equal(t, serviceName, service)
			return mockFmClient, nil
		}

		// Act
		err := manager.Start()

		// Assert
		require.NoError(t, err)
		assert.NotNil(t, manager.cli, "Client should be initialized")
		assert.Same(t, mockFmClient, manager.cli, "Manager should hold the mocked client")
		assert.NotNil(t, manager.Api(), "Api() should return the client's API")
	})

	t.Run("Start fails on client creation", func(t *testing.T) {
		// Arrange
		manager := New(consulAddr)
		expectedErr := errors.New("failed to create client")

		// Мокуємо NewClient, щоб він повертав помилку
		newClient = func(cTarget string, service string, api func(conn grpc.ClientConnInterface) workflow.FlowServiceClient) (*Client[workflow.FlowServiceClient], error) {
			return nil, expectedErr
		}

		// Act
		err := manager.Start()

		// Assert
		require.Error(t, err)
		assert.Equal(t, expectedErr, err)
		assert.Nil(t, manager.cli, "Client should be nil on failure")
	})

	t.Run("Start is called only once", func(t *testing.T) {
		// Arrange
		manager := New(consulAddr)
		mockFmClient := &Client[workflow.FlowServiceClient]{
			conn: &mockClientConn{},
			Api:  &mockFlowServiceClient{},
		}
		callCount := 0

		// Мокуємо NewClient, щоб рахувати виклики
		newClient = func(cTarget string, service string, api func(conn grpc.ClientConnInterface) workflow.FlowServiceClient) (*Client[workflow.FlowServiceClient], error) {
			callCount++
			return mockFmClient, nil
		}

		// Act: викликаємо Start() багато разів у різних горутинах
		var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				err := manager.Start()
				require.NoError(t, err)
			}()
		}
		wg.Wait()

		// Assert
		assert.Equal(t, 1, callCount, "NewClient should be called only once due to sync.Once")
		assert.NotNil(t, manager.cli)
	})
}

func TestManager_Stop(t *testing.T) {
	setup(t)
	consulAddr := "dummy-consul:8500"

	t.Run("Stop closes the client connection", func(t *testing.T) {
		// Arrange
		manager := New(consulAddr)
		mockConn := &mockClientConn{}
		mockFmClient := &Client[workflow.FlowServiceClient]{
			conn: mockConn,
			Api:  &mockFlowServiceClient{},
		}

		// Встановлюємо клієнт напряму, щоб ізолювати тест від Start()
		manager.cli = mockFmClient

		// Act
		manager.Stop()

		// Assert
		assert.True(t, mockConn.closeCalled, "Client's Close method should have been called")
	})

	t.Run("Stop does not panic if client is nil", func(t *testing.T) {
		// Arrange
		manager := New(consulAddr) // manager.cli is nil

		// Act & Assert
		assert.NotPanics(t, func() {
			manager.Stop()
		}, "Stop should not panic if the client was never started")
	})
}

func TestManager_WithConnection(t *testing.T) {
	setup(t)
	// Arrange
	manager := New("dummy-consul:8500")
	manager.cli = &Client[workflow.FlowServiceClient]{} // Встановлюємо пустий клієнт

	connectionName := "test-connection-123"
	ctx := context.Background()

	// Act
	newCtx := manager.WithConnection(ctx, connectionName)

	// Assert
	require.NotNil(t, newCtx)
	val := newCtx.Value(resolver.StaticHostKey)
	require.NotNil(t, val)
	staticHost, ok := val.(resolver.StaticHost)
	require.True(t, ok)
	assert.Equal(t, connectionName, staticHost.Name)
}
