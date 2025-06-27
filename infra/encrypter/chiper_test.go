package encrypter_test

import (
	"bytes"
	"testing"

	"github.com/webitel/ai_bots/infra/encrypter" // Імпортуємо пакет, який тестуємо
)

// generateTestKey генерує тестовий ключ довжиною 32 байти для AES-256.
func generateTestKey() []byte {
	return bytes.Repeat([]byte("a"), 32) // 32 байти для AES-256
}

func TestNewDataEncrypter(t *testing.T) {
	t.Run("Valid key", func(t *testing.T) {
		key := generateTestKey()
		de, err := encrypter.New(key)
		if err != nil {
			t.Fatalf("New() failed with valid key: %v", err)
		}
		if de == nil {
			t.Fatal("New() returned nil DataEncrypter")
		}
		// Примітка: gcm є неекспортованим полем. Доступ до нього можливий, якщо тест знаходиться
		// в тому ж пакеті, або за допомогою reflection. У цьому випадку, оскільки пакет `encrypter_test`
		// є окремим, ми не можемо безпосередньо перевірити `de.gcm`.
		// Однак, ми можемо покладатися на те, що `New` поверне помилку, якщо `gcm` не може бути створений.
	})

	t.Run("Invalid key size", func(t *testing.T) {
		// AES вимагає розміри ключів 16, 24 або 32 байти.
		invalidKey := []byte("short") // Не 16, 24 або 32 байти
		de, err := encrypter.New(invalidKey)
		if err == nil {
			t.Fatal("New() succeeded with invalid key size, expected an error")
		}
		if de != nil {
			t.Fatal("New() returned non-nil DataEncrypter with invalid key size")
		}
		expectedErr := "crypto/aes: invalid key size 5"
		if err.Error() != expectedErr {
			t.Errorf("New() returned unexpected error message: got %q, want %q", err.Error(), expectedErr)
		}
	})
}

func TestDataEncrypter_EncryptDecrypt(t *testing.T) {
	key := generateTestKey()
	de, err := encrypter.New(key)
	if err != nil {
		t.Fatalf("Failed to create DataEncrypter: %v", err)
	}

	// Стандартні розміри для AES-GCM
	const gcmNonceSize = 12
	const gcmOverhead = 16 // GCM tag size

	testCases := []struct {
		name      string
		plaintext []byte
	}{
		{"Empty plaintext", []byte("")},
		{"Short plaintext", []byte("hello world")},
		{"Long plaintext", bytes.Repeat([]byte("This is a longer test string for encryption and decryption."), 10)},
		{"Plaintext with special characters", []byte("!@#$%^&*()_+`-=[]{}\\|;':\",./<>?")},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ciphertext, err := de.Encrypt(tc.plaintext)
			if err != nil {
				t.Fatalf("Encrypt() failed: %v", err)
			}

			// Перевіряємо, що зашифрований текст не порожній
			if len(ciphertext) == 0 {
				t.Error("Encrypt() returned empty ciphertext")
			}

			// Перевіряємо мінімальну довжину: nonce + GCM tag
			expectedMinLen := gcmNonceSize + gcmOverhead
			if len(ciphertext) < expectedMinLen {
				t.Errorf("Encrypt() returned ciphertext too short: got %d, want at least %d", len(ciphertext), expectedMinLen)
			}

			// Перевіряємо, що зашифрований текст відрізняється від відкритого тексту
			if bytes.Equal(ciphertext, tc.plaintext) && len(tc.plaintext) > 0 {
				t.Error("Encrypt() returned ciphertext identical to plaintext")
			}

			// Дешифруємо та перевіряємо
			decryptedText, err := de.Decrypt(ciphertext)
			if err != nil {
				t.Fatalf("Decrypt() failed: %v", err)
			}

			if !bytes.Equal(decryptedText, tc.plaintext) {
				t.Errorf("Decrypted text mismatch:\nGot: %q\nWant: %q", decryptedText, tc.plaintext)
			}
		})
	}
}

func TestDataEncrypter_DecryptInvalidInput(t *testing.T) {
	key := generateTestKey()
	de, err := encrypter.New(key)
	if err != nil {
		t.Fatalf("Failed to create DataEncrypter: %v", err)
	}

	const gcmNonceSize = 12 // Стандартний розмір nonce для GCM

	t.Run("Ciphertext too short (less than nonce size)", func(t *testing.T) {
		shortCiphertext := []byte("too_short") // Коротше, ніж типовий nonce GCM (12 байтів)
		_, err := de.Decrypt(shortCiphertext)
		if err == nil {
			t.Fatal("Decrypt() succeeded with too short ciphertext, expected an error")
		}
		expectedErr := "ciphertext too short: expected at least 12 bytes for nonce, got 9" // Очікуємо конкретне повідомлення
		if err.Error() != expectedErr {
			t.Errorf("Decrypt() returned unexpected error message: got %q, want %q", err.Error(), expectedErr)
		}
	})

	t.Run("Tampered ciphertext", func(t *testing.T) {
		plaintext := []byte("original message")
		ciphertext, err := de.Encrypt(plaintext)
		if err != nil {
			t.Fatalf("Encrypt() failed for tampered test: %v", err)
		}

		// Змінюємо байт у частині зашифрованого тексту (після nonce)
		if len(ciphertext) > gcmNonceSize { // Перевіряємо, чи є частина зашифрованого тексту для зміни
			tamperedCiphertext := make([]byte, len(ciphertext))
			copy(tamperedCiphertext, ciphertext)
			tamperedCiphertext[gcmNonceSize] ^= 0x01 // Перевертаємо біт

			_, err := de.Decrypt(tamperedCiphertext)
			if err == nil {
				t.Fatal("Decrypt() succeeded with tampered ciphertext, expected an error")
			}
			// Повідомлення про помилку від gcm.Open зазвичай "cipher: message authentication failed"
			expectedErr := "decryption failed: cipher: message authentication failed" // Очікуємо конкретне повідомлення
			if err.Error() != expectedErr {
				t.Errorf("Decrypt() returned unexpected error message for tampered data: got %q, want %q", err.Error(), expectedErr)
			}
		} else {
			t.Log("Skipping tampered ciphertext test for very short plaintext as ciphertext part is too small.")
		}
	})
}
