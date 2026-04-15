package http

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"

	"doc-integrity-app/internal/usecase"
)

// Handler maneja las peticiones HTTP para documentos
type Handler struct {
	usecase *usecase.DocumentoUsecase
}

// NewHandler crea un nuevo handler HTTP
func NewHandler(uc *usecase.DocumentoUsecase) *Handler {
	return &Handler{usecase: uc}
}

// UploadResponse representa la respuesta del endpoint de upload
type UploadResponse struct {
	UUID         string `json:"uuid"`
	NombreArchivo string `json:"nombre_archivo"`
	HashOriginal string `json:"hash_original"`
	FirmaDigital string `json:"firma_digital"`
	QRData       string `json:"qr_data"`
}

// UploadHandler maneja POST /upload
// SECURITY: Recibe archivo, cifra con AES_MASTER_KEY, firma con RSA-PSS y guarda metadata
func (h *Handler) UploadHandler(c *gin.Context) {
	// Obtener el archivo del form-data
	file, err := c.FormFile("archivo")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Error: no se proporcionó ningún archivo",
		})
		return
	}

	// Abrir el archivo
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error abriendo archivo: %v", err),
		})
		return
	}
	defer src.Close()

	// Leer el contenido del archivo
	contenido, err := io.ReadAll(src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error leyendo archivo: %v", err),
		})
		return
	}

	// Procesar documento a través del usecase
	doc, err := h.usecase.UploadDocument(file.Filename, contenido)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error procesando documento: %v", err),
		})
		return
	}

	// Generar datos para QR
	qrData := h.usecase.GenerateQRData(doc.ID, doc.FirmaDigital)
	qrDataBase64 := base64.StdEncoding.EncodeToString([]byte(qrData))

	// Preparar respuesta
	response := UploadResponse{
		UUID:         doc.ID,
		NombreArchivo: doc.NombreArchivo,
		HashOriginal: doc.HashOriginal,
		FirmaDigital: doc.FirmaDigital,
		QRData:       qrDataBase64,
	}

	c.JSON(http.StatusCreated, response)
}

// QRHandler maneja GET /qr/:uuid
// Genera y devuelve una imagen de código QR con UUID y firma digital
func (h *Handler) QRHandler(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "UUID requerido",
		})
		return
	}

	// Obtener documento para obtener la firma
	doc, err := h.usecase.GetDocumentoByID(uuid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("Documento no encontrado: %v", err),
		})
		return
	}

	// Generar datos del QR (UUID + Firma Digital)
	qrData := h.usecase.GenerateQRData(doc.ID, doc.FirmaDigital)

	// Generar código QR como PNG en memoria
	qrImage, err := qrcode.Encode(qrData, qrcode.Medium, 256)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error generando QR: %v", err),
		})
		return
	}

	// Devolver la imagen PNG
	c.Header("Content-Type", "image/png")
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=qr_%s.png", uuid))
	c.Data(http.StatusOK, "image/png", qrImage)
}

// VerifyRequest representa la solicitud de verificación
type VerifyRequest struct {
	QRData       string `json:"qr_data"`
	ArchivoBase64 string `json:"archivo_base64"`
}

// VerifyHandler maneja POST /verify
// SECURITY: Valida matemáticamente que la firma es auténtica y el hash no ha variado
func (h *Handler) VerifyHandler(c *gin.Context) {
	var req VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Error en formato de solicitud: %v", err),
		})
		return
	}

	// Parsear datos del QR
	qrDataDecoded, err := base64.StdEncoding.DecodeString(req.QRData)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Error decodificando datos del QR",
		})
		return
	}

	// Separar UUID y firma digital
	parts := strings.SplitN(string(qrDataDecoded), "|", 2)
	if len(parts) != 2 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Formato de QR inválido",
		})
		return
	}

	uuid := parts[0]
	firmaDigital := parts[1]

	// Decodificar el archivo desde base64
	archivoBytes, err := base64.StdEncoding.DecodeString(req.ArchivoBase64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Error decodificando archivo",
		})
		return
	}

	// Verificar documento a través del usecase
	response, err := h.usecase.VerifyDocument(uuid, firmaDigital, archivoBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Error verificando documento: %v", err),
		})
		return
	}

	// Determinar código HTTP basado en resultado
	statusCode := http.StatusOK
	if !response.Valido {
		statusCode = http.StatusUnauthorized
	}

	c.JSON(statusCode, response)
}

// RegisterRoutes registra todas las rutas de la API
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		api.POST("/upload", h.UploadHandler)
		api.GET("/qr/:uuid", h.QRHandler)
		api.POST("/verify", h.VerifyHandler)
	}

	// Endpoint de health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})
}
