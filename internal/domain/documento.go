package domain

import (
	"time"
)

// Documento representa un documento en el sistema de integridad documental
type Documento struct {
	ID             string    `json:"id"`
	NombreArchivo  string    `json:"nombre_archivo"`
	ContenidoCifrado []byte  `json:"-"`
	HashOriginal   string    `json:"hash_original"`
	FirmaDigital   string    `json:"firma_digital"`
	IV             []byte    `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
}

// Firma representa una firma digital RSA-PSS
type Firma struct {
	PrivateKey []byte
	PublicKey  []byte
}

// VerifyRequest representa la solicitud de verificación
type VerifyRequest struct {
	UUID         string `json:"uuid"`
	FirmaDigital string `json:"firma_digital"`
	Archivo      []byte `json:"archivo"`
}

// VerifyResponse representa la respuesta de verificación
type VerifyResponse struct {
	Valido  bool   `json:"valido"`
	Mensaje string `json:"mensaje"`
}
