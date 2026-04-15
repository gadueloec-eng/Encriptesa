import 'package:flutter/material.dart';

class DocumentModel {
  final String uuid;
  final String nombreArchivo;
  final String hashOriginal;
  final String firmaDigital;
  final String qrData;
  final DateTime? createdAt;

  DocumentModel({
    required this.uuid,
    required this.nombreArchivo,
    required this.hashOriginal,
    required this.firmaDigital,
    required this.qrData,
    this.createdAt,
  });

  factory DocumentModel.fromJson(Map<String, dynamic> json) {
    return DocumentModel(
      uuid: json['uuid'] ?? '',
      nombreArchivo: json['nombre_archivo'] ?? '',
      hashOriginal: json['hash_original'] ?? '',
      firmaDigital: json['firma_digital'] ?? '',
      qrData: json['qr_data'] ?? '',
      createdAt: json['created_at'] != null 
          ? DateTime.parse(json['created_at']) 
          : null,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'uuid': uuid,
      'nombre_archivo': nombreArchivo,
      'hash_original': hashOriginal,
      'firma_digital': firmaDigital,
      'qr_data': qrData,
      'created_at': createdAt?.toIso8601String(),
    };
  }
}

class VerificationResult {
  final bool valido;
  final String mensaje;

  VerificationResult({
    required this.valido,
    required this.mensaje,
  });

  factory VerificationResult.fromJson(Map<String, dynamic> json) {
    return VerificationResult(
      valido: json['valido'] ?? false,
      mensaje: json['mensaje'] ?? '',
    );
  }
}
