package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestQueueWithInts перевіряє базову роботу черги з типом int.
func TestQueueWithInts(t *testing.T) {
	t.Run("New queue should be empty", func(t *testing.T) {
		q := NewSliceQueue[int]()
		require.NotNil(t, q, "NewSliceQueue should not return nil")
		assert.Equal(t, 0, q.Len(), "A new queue should have a length of 0")

		_, err := q.Dequeue()
		assert.ErrorIs(t, err, ErrQueueEmpty, "Dequeue on an empty queue should return ErrQueueEmpty")
	})

	t.Run("Enqueue and Dequeue a single item", func(t *testing.T) {
		q := NewSliceQueue[int]()
		q.Enqueue(42)

		assert.Equal(t, 1, q.Len(), "Length should be 1 after one enqueue")

		val, err := q.Dequeue()
		require.NoError(t, err, "Dequeue should not return an error for a non-empty queue")
		assert.Equal(t, 42, val, "Dequeued value should match the enqueued value")
		assert.Equal(t, 0, q.Len(), "Length should be 0 after dequeuing the only item")

		_, err = q.Dequeue()
		assert.ErrorIs(t, err, ErrQueueEmpty, "Dequeue should fail after the queue becomes empty again")
	})

	t.Run("FIFO order should be maintained", func(t *testing.T) {
		q := NewSliceQueue[int]()
		items := []int{10, 20, 30, 40, 50}

		for _, item := range items {
			q.Enqueue(item)
		}

		require.Equal(t, len(items), q.Len(), "Queue length should match the number of enqueued items")

		for i := 0; i < len(items); i++ {
			val, err := q.Dequeue()
			require.NoError(t, err)
			assert.Equal(t, items[i], val, "Dequeued items should be in First-In-First-Out order")
		}

		assert.Equal(t, 0, q.Len(), "Queue should be empty after all items are dequeued")
	})
}

// TestQueueWithStructs перевіряє роботу черги з більш складним типом (структурою).
func TestQueueWithStructs(t *testing.T) {
	type testStruct struct {
		ID   int
		Name string
	}

	item1 := testStruct{ID: 1, Name: "A"}
	item2 := testStruct{ID: 2, Name: "B"}

	t.Run("Enqueue and Dequeue with structs", func(t *testing.T) {
		q := NewSliceQueue[testStruct]()
		q.Enqueue(item1)
		q.Enqueue(item2)

		assert.Equal(t, 2, q.Len())

		dequeuedItem1, err := q.Dequeue()
		require.NoError(t, err)
		assert.Equal(t, item1, dequeuedItem1)

		dequeuedItem2, err := q.Dequeue()
		require.NoError(t, err)
		assert.Equal(t, item2, dequeuedItem2)

		assert.Equal(t, 0, q.Len())
	})
}

// TestQueueWithPointers перевіряє роботу черги з вказівниками.
func TestQueueWithPointers(t *testing.T) {
	type testStruct struct {
		Value int
	}

	item1 := &testStruct{Value: 100}
	item2 := &testStruct{Value: 200}

	t.Run("Enqueue and Dequeue with pointers", func(t *testing.T) {
		q := NewSliceQueue[*testStruct]()
		q.Enqueue(item1)
		q.Enqueue(item2)

		assert.Equal(t, 2, q.Len())

		// Перевіряємо, що ми отримуємо той самий вказівник
		dequeuedItem1, err := q.Dequeue()
		require.NoError(t, err)
		assert.Same(t, item1, dequeuedItem1, "Should get the exact same pointer back")
		assert.Equal(t, 100, dequeuedItem1.Value)

		// Змінюємо значення через оригінальний вказівник, щоб переконатися, що це той самий об'єкт
		item2.Value = 250
		dequeuedItem2, err := q.Dequeue()
		require.NoError(t, err)
		assert.Same(t, item2, dequeuedItem2)
		assert.Equal(t, 250, dequeuedItem2.Value)
	})
}
