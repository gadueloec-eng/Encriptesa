import 'dart:convert';
import 'dart:io';
import 'package:http/http.dart' as http;

class ApiService {
  final String baseUrl;
  
  // Cambia esta URL por la de tu backend Go en producción
  ApiService({this.baseUrl = 'http://localhost:8080/api'});

  /// Sube un archivo PDF al backend para cifrado y firma
  Future<Map<String, dynamic>> uploadDocument(File file) async {
    try {
      var request = http.MultipartRequest('POST', Uri.parse('$baseUrl/upload'));
      
      // Adjuntar archivo
      request.files.add(await http.MultipartFile.fromPath(
        'archivo',
        file.path,
      ));

      var streamedResponse = await request.send();
      var response = await http.Response.fromStream(streamedResponse);

      if (response.statusCode == 200) {
        return json.decode(response.body);
      } else {
        throw Exception('Error al subir documento: ${response.statusCode}');
      }
    } catch (e) {
      throw Exception('Error de conexión: $e');
    }
  }

  /// Descarga el código QR como imagen
  Future<Uint8List> downloadQR(String uuid) async {
    try {
      final response = await http.get(Uri.parse('$baseUrl/qr/$uuid'));
      
      if (response.statusCode == 200) {
        return response.bodyBytes;
      } else {
        throw Exception('Error al descargar QR: ${response.statusCode}');
      }
    } catch (e) {
      throw Exception('Error de conexión: $e');
    }
  }

  /// Verifica la integridad de un documento
  Future<Map<String, dynamic>> verifyDocument({
    required String qrData,
    required File file,
  }) async {
    try {
      // Convertir archivo a base64
      List<int> fileBytes = await file.readAsBytes();
      String fileBase64 = base64Encode(fileBytes);

      final response = await http.post(
        Uri.parse('$baseUrl/verify'),
        headers: {'Content-Type': 'application/json'},
        body: json.encode({
          'qr_data': qrData,
          'archivo_base64': fileBase64,
        }),
      );

      if (response.statusCode == 200) {
        return json.decode(response.body);
      } else {
        return json.decode(response.body);
      }
    } catch (e) {
      throw Exception('Error de verificación: $e');
    }
  }

  /// Health check del servidor
  Future<bool> healthCheck() async {
    try {
      final response = await http.get(Uri.parse('$baseUrl/../health'));
      return response.statusCode == 200;
    } catch (e) {
      return false;
    }
  }
}
