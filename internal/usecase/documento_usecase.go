package usecase

import (
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"time"

	"doc-integrity-app/internal/domain"
	"doc-integrity-app/internal/repository"
	cryptoPkg "doc-integrity-app/pkg/crypto"
)

// DocumentoUsecase contiene la lógica de negocio para documentos
type DocumentoUsecase struct {
	repo        *repository.DocumentoRepository
	aesKey      []byte
	rsaPrivKey  *rsa.PrivateKey
	rsaPubKey   *rsa.PublicKey
}

// NewDocumentoUsecase crea una nueva instancia del caso de uso
func NewDocumentoUsecase(
	repo *repository.DocumentoRepository,
	aesKey []byte,
	rsaPrivKey *rsa.PrivateKey,
	rsaPubKey *rsa.PublicKey,
) *DocumentoUsecase {
	return &DocumentoUsecase{
		repo:       repo,
		aesKey:     aesKey,
		rsaPrivKey: rsaPrivKey,
		rsaPubKey:  rsaPubKey,
	}
}

// UploadDocument procesa un archivo: cifra, genera hash, firma y guarda metadata
func (uc *DocumentoUsecase) UploadDocument(nombreArchivo string, contenido []byte) (*domain.Documento, error) {
	// SECURITY: Generar UUID único para el documento
	id := repository.GenerateUUID()

	// SECURITY: Generar hash SHA-256 del archivo original ANTES de cifrar
	hashOriginal := cryptoPkg.HashSHA256(contenido)

	// SECURITY: Cifrar contenido con AES-256-GCM usando IV aleatorio
	contenidoCifrado, iv, err := cryptoPkg.EncryptAESGCM(contenido, uc.aesKey)
	if err != nil {
		return nil, fmt.Errorf("error cifrando documento: %w", err)
	}

	// SECURITY: Firmar el hash con RSA-PSS usando la clave privada
	// SECURITY: La firma se realiza sobre el hash, no sobre el contenido completo
	firmaDigital, err := cryptoPkg.SignWithRSAPSS([]byte(hashOriginal), uc.rsaPrivKey)
	if err != nil {
		return nil, fmt.Errorf("error firmando documento: %w", err)
	}

	// Crear objeto documento
	doc := &domain.Documento{
		ID:               id,
		NombreArchivo:    nombreArchivo,
		ContenidoCifrado: contenidoCifrado,
		HashOriginal:     hashOriginal,
		FirmaDigital:     firmaDigital,
		IV:               iv,
		CreatedAt:        time.Now(),
	}

	// Guardar en base de datos
	if err := uc.repo.Save(doc); err != nil {
		return nil, fmt.Errorf("error guardando documento en DB: %w", err)
	}

	return doc, nil
}

// GetDocumentoByID obtiene un documento por su UUID
func (uc *DocumentoUsecase) GetDocumentoByID(id string) (*domain.Documento, error) {
	return uc.repo.GetByID(id)
}

// VerifyDocument verifica la integridad y autenticidad de un documento
// SECURITY: Valida matemáticamente que la firma es auténtica y el hash no ha variado
func (uc *DocumentoUsecase) VerifyDocument(uuid string, firmaDigital string, archivoActual []byte) (*domain.VerifyResponse, error) {
	// Obtener documento de la base de datos
	doc, err := uc.repo.GetByID(uuid)
	if err != nil {
		return &domain.VerifyResponse{
			Valido:  false,
			Mensaje: fmt.Sprintf("Error: documento no encontrado - %v", err),
		}, nil
	}

	// SECURITY: Calcular hash del archivo actual proporcionado
	hashActual := cryptoPkg.HashSHA256(archivoActual)

	// SECURITY: Verificar que el hash no ha cambiado (integridad)
	if hashActual != doc.HashOriginal {
		return &domain.VerifyResponse{
			Valido:  false,
			Mensaje: "SECURITY_ERROR: Integridad comprometida - el hash del archivo no coincide con el original",
		}, nil
	}

	// SECURITY: Verificar la firma digital con la clave pública
	// SECURITY: Esto valida que el documento fue firmado por el poseedor de la clave privada
	err = cryptoPkg.VerifyRSAPSS([]byte(doc.HashOriginal), firmaDigital, uc.rsaPubKey)
	if err != nil {
		return &domain.VerifyResponse{
			Valido:  false,
			Mensaje: fmt.Sprintf("SECURITY_ERROR: Firma digital inválida - %v", err),
		}, nil
	}

	// Si todas las verificaciones pasan
	return &domain.VerifyResponse{
		Valido:  true,
		Mensaje: "Documento válido - Integridad y autenticidad verificadas correctamente",
	}, nil
}

// DecryptDocument descifra el contenido de un documento (solo para uso interno autorizado)
// SECURITY: Esta función debe estar protegida y solo accesible para usuarios autorizados
func (uc *DocumentoUsecase) DecryptDocument(id string) ([]byte, error) {
	doc, err := uc.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// SECURITY: Descifrar contenido usando AES-GCM con el IV almacenado
	contenidoOriginal, err := cryptoPkg.DecryptAESGCM(doc.ContenidoCifrado, doc.IV, uc.aesKey)
	if err != nil {
		return nil, fmt.Errorf("error descifrando documento: %w", err)
	}

	return contenidoOriginal, nil
}

// GenerateQRData genera los datos para el código QR (UUID + Firma Digital)
func (uc *DocumentoUsecase) GenerateQRData(uuid string, firmaDigital string) string {
	// Formato: UUID|FirmaDigital (separado por pipe para fácil parsing)
	return fmt.Sprintf("%s|%s", uuid, firmaDigital)
}

// ParseQRData parsea los datos del código QR
func (uc *DocumentoUsecase) ParseQRData(qrData string) (uuid string, firmaDigital string, err error) {
	data, err := base64.StdEncoding.DecodeString(qrData)
	if err != nil {
		// Intentar parsear directamente si no está en base64
		data = []byte(qrData)
	}

	// Separar UUID y firma
	// El formato esperado es: UUID|FirmaDigital
	// Buscar el separador
	for i, b := range data {
		if b == '|' {
			uuid = string(data[:i])
			firmaDigital = string(data[i+1:])
			return uuid, firmaDigital, nil
		}
	}

	return "", "", fmt.Errorf("formato de QR inválido")
}
