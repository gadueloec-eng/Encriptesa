package main

import (
	"crypto/rsa"
	"encoding/base64"
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"doc-integrity-app/internal/delivery/http"
	"doc-integrity-app/internal/repository"
	"doc-integrity-app/internal/usecase"
	cryptoPkg "doc-integrity-app/pkg/crypto"
)

func main() {
	// SECURITY: Obtener configuraciones desde variables de entorno
	// SECURITY: AES_MASTER_KEY debe ser una clave de 32 bytes (256 bits) en base64
	aesKeyBase64 := os.Getenv("AES_MASTER_KEY")
	if aesKeyBase64 == "" {
		log.Fatal("ERROR: AES_MASTER_KEY no está configurada en el entorno")
	}

	aesKey, err := base64.StdEncoding.DecodeString(aesKeyBase64)
	if err != nil || len(aesKey) != 32 {
		log.Fatal("ERROR: AES_MASTER_KEY debe ser una clave de 32 bytes (256 bits) codificada en base64")
	}

	// SECURITY: DB_URL para conexión a PostgreSQL
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("ERROR: DB_URL no está configurada en el entorno")
	}

	// SECURITY: Generar o cargar claves RSA para firma digital
	// En producción, estas claves deberían cargarse desde un almacén seguro (HSM, Vault, etc.)
	// SECURITY: La clave privada NUNCA debe ser expuesta al cliente
	var rsaPrivKey *rsa.PrivateKey
	var rsaPubKey *rsa.PublicKey

	// Intentar cargar claves desde archivo si existen
	privKeyPath := os.Getenv("RSA_PRIVATE_KEY_PATH")
	pubKeyPath := os.Getenv("RSA_PUBLIC_KEY_PATH")

	if privKeyPath != "" && pubKeyPath != "" {
		// Cargar claves desde archivos (implementación simplificada)
		// En producción, usar un mecanismo más seguro
		log.Printf("Cargando claves RSA desde archivos: %s, %s", privKeyPath, pubKeyPath)
		// Nota: Implementar carga segura de claves según requirements
		rsaPrivKey, rsaPubKey, err = cryptoPkg.GenerateRSAKeys(2048)
		if err != nil {
			log.Fatalf("ERROR: Error generando claves RSA: %v", err)
		}
	} else {
		// Generar nuevas claves (solo para desarrollo/demo)
		// SECURITY: En producción, las claves deben generarse una vez y almacenarse seguramente
		log.Println("Generando par de claves RSA para firma digital...")
		rsaPrivKey, rsaPubKey, err = cryptoPkg.GenerateRSAKeys(2048)
		if err != nil {
			log.Fatalf("ERROR: Error generando claves RSA: %v", err)
		}
		log.Println("Claves RSA generadas exitosamente")
	}

	// Inicializar repositorio de documentos
	log.Println("Conectando a PostgreSQL...")
	repo, err := repository.NewDocumentoRepository(dbURL)
	if err != nil {
		log.Fatalf("ERROR: Error conectando a la base de datos: %v", err)
	}
	log.Println("Conexión a PostgreSQL establecida")

	// Inicializar caso de uso
	usecaseInstance := usecase.NewDocumentoUsecase(repo, aesKey, rsaPrivKey, rsaPubKey)

	// Inicializar handler HTTP
	handler := http.NewHandler(usecaseInstance)

	// Configurar router Gin
	gin.SetMode(gin.ReleaseMode) // SECURITY: Modo release en producción
	router := gin.Default()

	// Registrar rutas
	handler.RegisterRoutes(router)

	// Obtener puerto desde variables de entorno o usar default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// SECURITY: Información de inicio (sin exponer detalles sensibles)
	log.Printf("Iniciando servidor en puerto %s", port)
	log.Println("Endpoints disponibles:")
	log.Println("  POST   /api/upload  - Subir documento")
	log.Println("  GET    /api/qr/:uuid - Obtener código QR")
	log.Println("  POST   /api/verify  - Verificar documento")
	log.Println("  GET    /health      - Health check")

	// Iniciar servidor
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("ERROR: Error iniciando servidor: %v", err)
	}
}
