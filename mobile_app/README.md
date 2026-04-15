name: document_integrity_app
description: Aplicación móvil Flutter para validación de integridad documental con QR y firma digital.

## Características

- 📤 **Subida de documentos**: Selecciona archivos PDF y súbelos al backend para cifrado, firma digital y generación de QR
- 📱 **Escáner QR integrado**: Escanea códigos QR directamente con la cámara del dispositivo
- 🔐 **Verificación de integridad**: Valida matemáticamente que un documento no ha sido alterado
- ✅ **Verificación de autenticidad**: Confirma que la firma digital es auténtica usando RSA-PSS
- 📊 **Visualización de detalles**: Muestra UUID, hash original y firma digital de cada documento

## Requisitos Previos

1. **Flutter SDK** (versión 3.0 o superior)
   ```bash
   flutter --version
   ```

2. **Backend Go ejecutándose** en `http://localhost:8080` (o configura la URL en `api_service.dart`)

3. **Dispositivo o emulador**:
   - Android Emulator / iOS Simulator
   - Dispositivo físico con USB debugging habilitado

## Instalación

### 1. Clonar y navegar al directorio

```bash
cd mobile_app
```

### 2. Instalar dependencias

```bash
flutter pub get
```

### 3. Configurar la URL del backend

Edita `lib/services/api_service.dart` si tu backend no está en `localhost:8080`:

```dart
ApiService({this.baseUrl = 'http://TU_IP:8080/api'});
```

**Nota para Android Emulator**: Usa `10.0.2.2` en lugar de `localhost` para conectar con tu máquina host.

**Nota para dispositivo físico**: Usa la IP local de tu computadora (ej. `192.168.1.XX`).

### 4. Ejecutar la aplicación

```bash
# Ver dispositivos disponibles
flutter devices

# Ejecutar en el primer dispositivo disponible
flutter run

# O especificar un dispositivo
flutter run -d <device_id>
```

## Estructura del Proyecto

```
lib/
├── main.dart                    # Punto de entrada de la app
├── models/
│   └── document_model.dart      # Modelos de datos (Documento, VerificationResult)
├── providers/
│   └── document_provider.dart   # State management con Provider
├── screens/
│   ├── home_screen.dart         # Pantalla principal con navegación
│   └── verification_screen.dart # Pantalla de verificación de documentos
└── services/
    └── api_service.dart         # Cliente HTTP para el backend Go
```

## Flujo de Uso

### 1. Subir un Documento

1. Abre la aplicación
2. Ve a la pestaña **"Subir"**
3. Toca **"Seleccionar PDF"** y elige un archivo
4. Toca **"Subir y Procesar"**
5. Espera a que el backend procese el documento
6. Visualiza los detalles: UUID, hash, firma digital y código QR

### 2. Verificar un Documento

#### Opción A: Escaneando QR

1. Ve a la pestaña **"Verificar"**
2. Toca **"Escanear QR"**
3. Apunta la cámara al código QR del documento
4. La app navega automáticamente a la pantalla de verificación
5. Selecciona el archivo PDF a verificar
6. Toca **"Verificar Integridad"**

#### Opción B: Manualmente

1. Ve a la pestaña **"Verificar"**
2. Toca **"Verificar archivo manualmente"**
3. Pega los datos del QR (obtenidos previamente)
4. Selecciona el archivo PDF
5. Toca **"Verificar"**

### 3. Interpretar Resultados

✅ **Documento Válido**: 
- El hash coincide (integridad preservada)
- La firma es auténtica (autenticidad verificada)

❌ **Documento Inválido**:
- El hash NO coincide (archivo modificado)
- O la firma NO es válida (documento no auténtico)

## Configuración para Producción

### 1. Cambiar URL del Backend

En `lib/services/api_service.dart`:

```dart
ApiService({this.baseUrl = 'https://api.tudominio.com/api'});
```

### 2. Habilitar HTTPS

Asegúrate de que tu backend use HTTPS en producción.

### 3. Configurar Permisos

#### Android (`android/app/src/main/AndroidManifest.xml`):

```xml
<uses-permission android:name="android.permission.INTERNET"/>
<uses-permission android:name="android.permission.CAMERA"/>
<uses-permission android:name="android.permission.READ_EXTERNAL_STORAGE"/>
<uses-permission android:name="android.permission.WRITE_EXTERNAL_STORAGE"/>
```

#### iOS (`ios/Runner/Info.plist`):

```xml
<key>NSCameraUsageDescription</key>
<string>Necesitamos acceso a la cámara para escanear códigos QR</string>
<key>NSPhotoLibraryUsageDescription</key>
<string>Necesitamos acceso a la galería para seleccionar documentos PDF</string>
```

### 4. Construir APK de Release

```bash
# Para Android
flutter build apk --release

# Para iOS
flutter build ios --release
```

El APK se generará en: `build/app/outputs/flutter-apk/app-release.apk`

## Dependencias Principales

| Paquete | Versión | Propósito |
|---------|---------|-----------|
| `http` | ^1.1.0 | Cliente HTTP para API |
| `file_picker` | ^6.1.1 | Selección de archivos PDF |
| `mobile_scanner` | ^3.5.0 | Escáner de códigos QR |
| `provider` | ^6.1.1 | Gestión de estado |
| `qr_flutter` | ^4.1.0 | Generación de QR (opcional) |
| `permission_handler` | ^11.1.0 | Manejo de permisos |

## Solución de Problemas

### Error: "Unable to connect to server"

- Verifica que el backend esté corriendo: `curl http://localhost:8080/health`
- En emulador Android, usa `10.0.2.2` en lugar de `localhost`
- En dispositivo físico, usa la IP local de tu computadora

### Error: "Camera permission denied"

- Android: Ve a Configuración → Aplicaciones → [Tu App] → Permisos → Cámara → Permitir
- iOS: Ve a Configuración → [Tu App] → Cámara → Activar

### Error: "File picker not working"

- Verifica permisos de almacenamiento
- En Android 11+, puede requerir configuración adicional de scoped storage

### Build falla en Android

```bash
cd android
./gradlew clean
cd ..
flutter clean
flutter pub get
flutter run
```

## Testing

### Pruebas Unitarias

```bash
flutter test
```

### Pruebas en Dispositivo Real

1. Conecta tu dispositivo vía USB
2. Habilita "Developer Options" y "USB Debugging"
3. Ejecuta: `flutter run`

## Seguridad

⚠️ **Consideraciones importantes**:

1. **Nunca hardcodees credenciales** en el código fuente
2. **Usa HTTPS** en producción para todas las comunicaciones
3. **Valida certificados SSL** en el cliente HTTP
4. **Almacena datos sensibles** en secure storage (SharedPreferences encriptados)
5. **Implementa timeout** en las peticiones HTTP

## Contribución

1. Fork el repositorio
2. Crea una rama feature (`git checkout -b feature/nueva-funcionalidad`)
3. Commit tus cambios (`git commit -m 'Añadir nueva funcionalidad'`)
4. Push a la rama (`git push origin feature/nueva-funcionalidad`)
5. Abre un Pull Request

## Licencia

MIT License - Ver archivo LICENSE para más detalles.

## Soporte

Para issues relacionados con:
- **Backend Go**: Revisa el repositorio del backend
- **App Móvil**: Abre un issue en este repositorio
- **Documentación**: Mejoras son bienvenidas vía PR

---

**Desarrollado con ❤️ usando Flutter y Go**
