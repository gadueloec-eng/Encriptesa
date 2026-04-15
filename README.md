# Sistema de Integridad Documental - Guía de Pruebas

Backend en Go para cifrado, firma digital y generación de QR para validación documental.

## 📋 Requisitos Previos

1. **Variables de entorno configuradas:**
```bash
export AES_MASTER_KEY="tu-clave-aes-256-base64-aqui"
export DB_URL="postgres://user:pass@localhost:5432/docdb?sslmode=disable"
export PORT="8080"
```

2. **Servidor ejecutándose:**
```bash
go run ./cmd/api
```

3. **Archivo PDF de prueba** (puedes crear uno simple o usar cualquier PDF)

---

## 🧪 Flujo Completo de Pruebas

### Paso 1: Subir Archivo y Obtener QR

**Comando curl:**
```bash
curl -X POST http://localhost:8080/api/upload \
  -F "archivo=@documento.pdf" \
  -H "Accept: application/json"
```

**Respuesta esperada (200 OK):**
```json
{
  "uuid": "550e8400-e29b-41d4-a716-446655440000",
  "nombre_archivo": "documento.pdf",
  "hash_original": "a1b2c3d4e5f6...",
  "firma_digital": "MEUCIQDxKz...",
  "qr_data": "eyJ1dWlkIjoiNTUwZTg0MDAtZTI5Yi00MWQ0LWE3MTYtNDQ2NjU1NDQwMDAwIiwiZmlybWEiOiJNRVVD..."}
}
```

**⚠️ Guarda estos valores:**
- `uuid`: Lo necesitarás para consultar el QR
- `qr_data`: Lo necesitarás para la verificación
- `hash_original`: Para comparar posteriormente

---

### Paso 2: Descargar el Código QR

**Opción A - Guardar como archivo PNG:**
```bash
curl http://localhost:8080/api/qr/550e8400-e29b-41d4-a716-446655440000 \
  -o qr_documento.png
```

**Opción B - Ver información del QR:**
```bash
curl -v http://localhost:8080/api/qr/550e8400-e29b-41d4-a716-446655440000
```

**Respuesta esperada:**
- Status: `200 OK`
- Content-Type: `image/png`
- El archivo `qr_documento.png` se habrá descargado

**📱 Verificar el QR:**
Puedes escanear el QR con tu celular para ver que contiene el UUID y la firma digital codificados en JSON.

---

### Paso 3: Verificar Integridad del Documento (Caso Exitoso)

**Preparar los datos:**

Primero, convierte tu archivo PDF a base64:
```bash
# Linux/Mac
BASE64_FILE=$(base64 -w 0 documento.pdf)

# O si tienes jq instalado, puedes hacer todo en un paso
```

**Comando curl completo:**
```bash
curl -X POST http://localhost:8080/api/verify \
  -H "Content-Type: application/json" \
  -d '{
    "qr_data": "eyJ1dWlkIjoiNTUwZTg0MDAtZTI5Yi00MWQ0LWE3MTYtNDQ2NjU1NDQwMDAwIiwiZmlybWEiOiJNRVVD..."}",
    "archivo_base64": "'$(base64 -w 0 documento.pdf)'"
  }'
```

**Respuesta esperada (200 OK):**
```json
{
  "valido": true,
  "mensaje": "Documento válido - Integridad y autenticidad verificadas correctamente",
  "detalles": {
    "uuid": "550e8400-e29b-41d4-a716-446655440000",
    "hash_verificado": "a1b2c3d4e5f6...",
    "firma_valida": true
  }
}
```

✅ **¡Éxito!** El documento no ha sido alterado y la firma es auténtica.

---

### Paso 4: Verificar Integridad con Archivo Modificado (Caso de Fallo)

**Propósito:** Validar que el sistema detecta modificaciones en el documento.

**1. Modifica el archivo original:**
```bash
# Crea una copia modificada
cp documento.pdf documento_modificado.pdf

# Agrega algún contenido (ejemplo: un espacio al final)
echo "" >> documento_modificado.pdf
```

**2. Intenta verificar con el archivo modificado:**
```bash
curl -X POST http://localhost:8080/api/verify \
  -H "Content-Type: application/json" \
  -d '{
    "qr_data": "eyJ1dWlkIjoiNTUwZTg0MDAtZTI5Yi00MWQ0LWE3MTYtNDQ2NjU1NDQwMDAwIiwiZmlybWEiOiJNRVVD..."}",
    "archivo_base64": "'$(base64 -w 0 documento_modificado.pdf)'"
  }'
```

**Respuesta esperada (400 Bad Request):**
```json
{
  "valido": false,
  "mensaje": "SECURITY_ERROR: Integridad comprometida - el hash del archivo no coincide",
  "detalles": {
    "hash_esperado": "a1b2c3d4e5f6...",
    "hash_obtenido": "f6e5d4c3b2a1...",
    "coincidencia": false
  }
}
```

🔒 **¡Correcto!** El sistema detectó que el archivo fue alterado.

---

## 🛠️ Cliente API Alternativo: Postman/Insomnia

### Configuración en Postman

#### 1. POST /api/upload
- **Method:** POST
- **URL:** `http://localhost:8080/api/upload`
- **Headers:** 
  - `Accept: application/json`
- **Body:** form-data
  - Key: `archivo`, Type: File, Value: [selecciona tu PDF]

#### 2. GET /api/qr/:uuid
- **Method:** GET
- **URL:** `http://localhost:8080/api/qr/{{uuid}}`
- **Headers:** 
  - `Accept: image/png`
- **Save Response:** Click en "Send and Download" para guardar el PNG

#### 3. POST /api/verify
- **Method:** POST
- **URL:** `http://localhost:8080/api/verify`
- **Headers:** 
  - `Content-Type: application/json`
- **Body:** raw → JSON
```json
{
  "qr_data": "eyJ1dWlkIjoiNTUwZTg0MDAtZTI5Yi00MWQ0LWE3MTYtNDQ2NjU1NDQwMDAwIiwiZmlybWEiOiJNRVVD...",
  "archivo_base64": "JVBERi0xLjQKJeLjz9..."
}
```

---

## 📊 Health Check

Verifica que el servidor esté funcionando:

```bash
curl http://localhost:8080/health
```

**Respuesta:**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "version": "1.0.0"
}
```

---

## 🔍 Solución de Problemas Comunes

### Error: "connection refused"
```bash
# Verifica que el servidor esté corriendo
curl http://localhost:8080/health

# Si no responde, inicia el servidor:
go run ./cmd/api
```

### Error: "missing AES_MASTER_KEY"
```bash
# Genera una clave nueva:
export AES_MASTER_KEY=$(openssl rand -base64 32)

# Reinicia el servidor
```

### Error: "database does not exist"
```bash
# Crea la base de datos:
createdb docdb

# O conecta a una existente y actualiza DB_URL
```

### Error: "invalid base64 data"
```bash
# Asegúrate de que el archivo se codificó correctamente:
base64 -w 0 documento.pdf | head -c 100

# Debe retornar una cadena continua sin saltos de línea
```

### Error: "signature verification failed"
- ✅ Es esperado si el archivo fue modificado
- ❌ Si el archivo NO fue modificado, verifica:
  - Que las claves RSA no hayan cambiado
  - Que el qr_data sea el correcto (no lo edites manualmente)

---

## 🎯 Script de Prueba Automatizada

Guarda este script como `test_api.sh`:

```bash
#!/bin/bash

set -e

API_URL="http://localhost:8080"
PDF_FILE="${1:-documento.pdf}"

echo "🔍 Iniciando pruebas del Sistema de Integridad Documental"
echo "=================================================="

# 1. Health Check
echo -e "\n[1/4] Verificando salud del servidor..."
curl -s "$API_URL/health" | jq .

# 2. Upload
echo -e "\n[2/4] Subiendo archivo: $PDF_FILE"
UPLOAD_RESPONSE=$(curl -s -X POST "$API_URL/api/upload" \
  -F "archivo=@$PDF_FILE")

echo "$UPLOAD_RESPONSE" | jq .

UUID=$(echo "$UPLOAD_RESPONSE" | jq -r '.uuid')
QR_DATA=$(echo "$UPLOAD_RESPONSE" | jq -r '.qr_data')

echo -e "\n✅ UUID obtenido: $UUID"

# 3. Download QR
echo -e "\n[3/4] Descargando código QR..."
curl -s "$API_URL/api/qr/$UUID" -o "qr_$UUID.png"
echo "✅ QR guardado como: qr_$UUID.png"

# 4. Verify
echo -e "\n[4/4] Verificando integridad..."
VERIFY_RESPONSE=$(curl -s -X POST "$API_URL/api/verify" \
  -H "Content-Type: application/json" \
  -d "{
    \"qr_data\": \"$QR_DATA\",
    \"archivo_base64\": \"$(base64 -w 0 $PDF_FILE)\"
  }")

echo "$VERIFY_RESPONSE" | jq .

VALIDO=$(echo "$VERIFY_RESPONSE" | jq -r '.valido')

if [ "$VALIDO" = "true" ]; then
  echo -e "\n🎉 ¡Todas las pruebas pasaron exitosamente!"
else
  echo -e "\n❌ La verificación falló. Revisa los logs."
  exit 1
fi
```

**Uso:**
```bash
chmod +x test_api.sh
./test_api.sh documento.pdf
```

---

## 📝 Checklist de Validación

- [ ] El servidor responde al health check
- [ ] La subida de archivos retorna UUID y qr_data
- [ ] El QR se descarga como imagen PNG válida
- [ ] El QR escaneable contiene JSON con uuid y firma
- [ ] La verificación con archivo original retorna `valido: true`
- [ ] La verificación con archivo modificado retorna `valido: false`
- [ ] Los hashes coinciden en la respuesta de verificación
- [ ] No hay errores en los logs del servidor

---

## 🔐 Consideraciones de Seguridad en Producción

1. **HTTPS:** Usa siempre HTTPS en producción
2. **Autenticación:** Implementa JWT o API Keys para proteger los endpoints
3. **Rate Limiting:** Previene ataques de fuerza bruta
4. **Logs:** Registra todos los intentos de verificación fallidos
5. **Claves RSA:** Almacénalas en un HSM o Vault, nunca en el código
6. **Rotación:** Planifica la rotación periódica de claves AES y RSA

---

## 📞 Soporte

Para reportar bugs o sugerencias, abre un issue en el repositorio.

**Versión:** 1.0.0  
**Última actualización:** Enero 2024
