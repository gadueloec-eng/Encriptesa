# 🚀 Guía Rápida: Crear tu APK

## Paso 1: Verificar Flutter

```bash
flutter doctor
```

Asegúrate de tener:
- ✅ Flutter SDK instalado
- ✅ Android toolchain (si vas a compilar para Android)
- ✅ Un dispositivo o emulador disponible

## Paso 2: Instalar Dependencias

```bash
cd mobile_app
flutter pub get
```

## Paso 3: Configurar Backend URL

Edita `lib/services/api_service.dart`:

```dart
// Para emulador Android:
ApiService({this.baseUrl = 'http://10.0.2.2:8080/api'});

// Para dispositivo físico (reemplaza con tu IP):
ApiService({this.baseUrl = 'http://192.168.1.XX:8080/api'});

// Para producción:
ApiService({this.baseUrl = 'https://api.tudominio.com/api'});
```

## Paso 4: Probar en Desarrollo

```bash
# Ver dispositivos conectados
flutter devices

# Ejecutar en caliente (hot reload)
flutter run
```

## Paso 5: Generar APK de Release

### Opción A: APK Universal (todos los dispositivos)

```bash
flutter build apk --release
```

**Ubicación del APK:**
```
build/app/outputs/flutter-apk/app-release.apk
```

### Opción B: App Bundle (recomendado para Play Store)

```bash
flutter build appbundle --release
```

**Ubicación del AAB:**
```
build/app/outputs/bundle/release/app-release.aab
```

### Opción C: APK Dividido por arquitectura (más pequeño)

```bash
flutter build apk --split-per-abi --release
```

**Ubicación de los APKs:**
```
build/app/outputs/flutter-apk/
├── app-armeabi-v7a-release.apk    # ARM 32-bit
├── app-arm64-v8a-release.apk      # ARM 64-bit (más común)
└── app-x86_64-release.apk         # x86_64 (emuladores)
```

## Paso 6: Instalar el APK

### En emulador/dispositivo conectado:

```bash
flutter install
```

### Manualmente vía ADB:

```bash
adb install build/app/outputs/flutter-apk/app-release.apk
```

### Transferir y instalar manualmente:

1. Copia el APK a tu dispositivo
2. Abre el archivo desde el administrador de archivos
3. Permite instalación de fuentes desconocidas si es necesario
4. Instala la aplicación

## 🔧 Solución de Problemas Comunes

### Error: "License status not verified"

```bash
flutter doctor --android-licenses
```

### Error: "Gradle build failed"

```bash
cd android
./gradlew clean
cd ..
flutter clean
flutter pub get
flutter build apk --release
```

### Error: "No devices found"

- Para emulador: Inicia Android Emulator desde Android Studio
- Para dispositivo físico: 
  - Habilita "Opciones de desarrollador"
  - Activa "Depuración USB"
  - Conecta vía USB
  - Acepta el permiso en el dispositivo

### APK muy grande (>50MB)

Usa split-per-abi:
```bash
flutter build apk --split-per-abi --release
```

### Error de conexión al backend

Verifica que:
1. El backend esté corriendo
2. La URL sea correcta para tu tipo de dispositivo
3. El firewall no bloquee la conexión

## 📊 Tamaño Esperado del APK

| Tipo | Tamaño Aproximado |
|------|-------------------|
| APK Universal | ~40-60 MB |
| APK por ABI | ~20-30 MB cada uno |
| App Bundle | ~25-35 MB |

## ✅ Checklist Pre-Producción

- [ ] URL del backend configurada para producción (HTTPS)
- [ ] Permisos de cámara y almacenamiento configurados
- [ ] Icono de la aplicación personalizado
- [ ] Nombre de la aplicación configurado
- [ ] Versión actualizada en `pubspec.yaml`
- [ ] Testing realizado en dispositivo real
- [ ] APK firmado (automático en debug, requerir firma para Play Store)

## 🎨 Personalización Adicional

### Cambiar icono de la app

1. Coloca tu icono en `assets/icon.png`
2. Usa el paquete `flutter_launcher_icons`:

```yaml
dev_dependencies:
  flutter_launcher_icons: ^0.13.1

flutter_launcher_icons:
  android: true
  ios: true
  image_path: "assets/icon.png"
```

```bash
flutter pub get
flutter pub run flutter_launcher_icons
```

### Cambiar nombre de la app

Edita `pubspec.yaml`:
```yaml
name: document_integrity_app
description: Tu descripción aquí
```

Edita `android/app/src/main/AndroidManifest.xml`:
```xml
<application
    android:label="Integridad Documental"
    ...>
```

## 📱 Próximos Pasos

1. **Testing**: Prueba en múltiples dispositivos
2. **Firma**: Configura keystore para producción
3. **Store Listing**: Prepara screenshots y descripción
4. **Deploy**: Sube a Google Play Store o distribuye directamente

---

**¡Listo! Tu APK está lista para distribuir.** 🎉
