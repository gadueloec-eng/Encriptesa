package repository

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"doc-integrity-app/internal/domain"
)

// DocumentoRepository maneja la persistencia de documentos en PostgreSQL
type DocumentoRepository struct {
	db *sql.DB
}

// NewDocumentoRepository crea una nueva instancia del repositorio
func NewDocumentoRepository(dbURL string) (*DocumentoRepository, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("error conectando a PostgreSQL: %w", err)
	}

	// Verificar conexión
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error verificando conexión a DB: %w", err)
	}

	// Crear tabla si no existe
	if err := createTable(db); err != nil {
		return nil, fmt.Errorf("error creando tabla: %w", err)
	}

	return &DocumentoRepository{db: db}, nil
}

// createTable crea la tabla de documentos si no existe
func createTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS documentos (
		id UUID PRIMARY KEY,
		nombre_archivo VARCHAR(255) NOT NULL,
		contenido_cifrado BYTEA NOT NULL,
		hash_original VARCHAR(64) NOT NULL,
		firma_digital TEXT NOT NULL,
		iv BYTEA NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS idx_documentos_id ON documentos(id);
	`
	_, err := db.Exec(query)
	return err
}

// Save guarda un documento en la base de datos
func (r *DocumentoRepository) Save(doc *domain.Documento) error {
	query := `
	INSERT INTO documentos (id, nombre_archivo, contenido_cifrado, hash_original, firma_digital, iv, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(query,
		doc.ID,
		doc.NombreArchivo,
		doc.ContenidoCifrado,
		doc.HashOriginal,
		doc.FirmaDigital,
		doc.IV,
		doc.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("error guardando documento: %w", err)
	}
	return nil
}

// GetByID obtiene un documento por su UUID
func (r *DocumentoRepository) GetByID(id string) (*domain.Documento, error) {
	query := `
	SELECT id, nombre_archivo, contenido_cifrado, hash_original, firma_digital, iv, created_at
	FROM documentos WHERE id = $1
	`
	doc := &domain.Documento{}
	err := r.db.QueryRow(query, id).Scan(
		&doc.ID,
		&doc.NombreArchivo,
		&doc.ContenidoCifrado,
		&doc.HashOriginal,
		&doc.FirmaDigital,
		&doc.IV,
		&doc.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("documento no encontrado")
	}
	if err != nil {
		return nil, fmt.Errorf("error obteniendo documento: %w", err)
	}
	return doc, nil
}

// GenerateUUID genera un nuevo UUID para documentos
func GenerateUUID() string {
	return uuid.New().String()
}
