package crypto

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

// SECURITY: GenerateKey genera una clave AES de 32 bytes (256 bits) para cifrado GCM
// Esta función debe usarse solo una vez para generar la master key inicial
func GenerateKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("error generando clave AES: %w", err)
	}
	return key, nil
}

// SECURITY: GenerateRSAKeys genera un par de claves RSA para firma digital
// SECURITY: La clave privada NUNCA debe ser expuesta al cliente o almacenada en logs
func GenerateRSAKeys(bits int) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, nil, fmt.Errorf("error generando claves RSA: %w", err)
	}
	return privateKey, &privateKey.PublicKey, nil
}

// SECURITY: EncryptAESGCM cifra datos usando AES-256-GCM con IV aleatorio
// SECURITY: El IV se genera aleatoriamente por cada operación para prevenir ataques de repetición
// SECURITY: GCM proporciona autenticidad y confidencialidad (AEAD - Authenticated Encryption with Associated Data)
func EncryptAESGCM(plaintext []byte, key []byte) (ciphertext []byte, iv []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, fmt.Errorf("error creando cipher AES: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, fmt.Errorf("error creando modo GCM: %w", err)
	}

	// SECURITY: Generar IV aleatorio de 12 bytes (tamaño recomendado para GCM)
	iv = make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, nil, fmt.Errorf("error generando IV: %w", err)
	}

	// Cifrar y autenticar los datos
	ciphertext = gcm.Seal(nil, iv, plaintext, nil)
	return ciphertext, iv, nil
}

// SECURITY: DecryptAESGCM descifra datos usando AES-256-GCM
// SECURITY: Valida automáticamente la autenticidad de los datos (tag de autenticación)
func DecryptAESGCM(ciphertext []byte, iv []byte, key []byte) (plaintext []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("error creando cipher AES: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("error creando modo GCM: %w", err)
	}

	// SECURITY: Verificar tamaño del IV
	if len(iv) != gcm.NonceSize() {
		return nil, errors.New("tamaño de IV inválido")
	}

	// Descifrar y verificar autenticidad
	plaintext, err = gcm.Open(nil, iv, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("error descifrando o verificación de autenticidad fallida: %w", err)
	}

	return plaintext, nil
}

// SECURITY: HashSHA256 genera un hash SHA-256 de los datos
// SECURITY: SHA-256 es resistente a colisiones y se usa para integridad documental
func HashSHA256(data []byte) string {
	hash := crypto.SHA256.New()
	hash.Write(data)
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// SECURITY: SignWithRSA-PSS firma un hash usando RSA-PSS (Probabilistic Signature Scheme)
// SECURITY: PSS es más seguro que PKCS#1 v1.5 y es el estándar recomendado actualmente
func SignWithRSAPSS(hashData []byte, privateKey *rsa.PrivateKey) (string, error) {
	// SECURITY: Usar SHA-256 como función hash para PSS
	opts := &rsa.PSSOptions{
		SaltLength: rsa.PSSSaltLengthAuto,
		Hash:       crypto.SHA256,
	}

	signature, err := rsa.SignPSS(rand.Reader, privateKey, crypto.SHA256, hashData, opts)
	if err != nil {
		return "", fmt.Errorf("error firmando con RSA-PSS: %w", err)
	}

	// Codificar en base64 para almacenamiento/transmisión segura
	return base64.StdEncoding.EncodeToString(signature), nil
}

// SECURITY: VerifyRSAPSS verifica una firma RSA-PSS
// SECURITY: Retorna error claro si la firma no coincide (integridad comprometida)
func VerifyRSAPSS(hashData []byte, signatureBase64 string, publicKey *rsa.PublicKey) error {
	// Decodificar la firma desde base64
	signature, err := base64.StdEncoding.DecodeString(signatureBase64)
	if err != nil {
		return fmt.Errorf("error decodificando firma: %w", err)
	}

	// SECURITY: Configurar opciones PSS para verificación
	opts := &rsa.PSSOptions{
		SaltLength: rsa.PSSSaltLengthAuto,
		Hash:       crypto.SHA256,
	}

	// Verificar la firma
	err = rsa.VerifyPSS(publicKey, crypto.SHA256, hashData, signature, opts)
	if err != nil {
		// SECURITY: Error explícito cuando la firma no es válida
		return errors.New("SECURITY_ERROR: Firma digital inválida - integridad comprometida")
	}

	return nil
}

// SECURITY: EncodeBase64 codifica datos a base64 para transmisión segura
func EncodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// SECURITY: DecodeBase64 decodifica datos desde base64
func DecodeBase64(encoded string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(encoded)
}
