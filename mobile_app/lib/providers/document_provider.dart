import 'dart:io';
import 'package:flutter/material.dart';
import '../models/document_model.dart';
import '../services/api_service.dart';

class DocumentProvider extends ChangeNotifier {
  final ApiService _apiService;
  
  DocumentModel? _currentDocument;
  bool _isLoading = false;
  String? _error;
  VerificationResult? _lastVerification;
  Uint8List? _qrImage;

  DocumentProvider(this._apiService);

  // Getters
  DocumentModel? get currentDocument => _currentDocument;
  bool get isLoading => _isLoading;
  String? get error => _error;
  VerificationResult? get lastVerification => _lastVerification;
  Uint8List? get qrImage => _qrImage;
  bool get isVerified => _lastVerification?.valido ?? false;

  /// Sube un documento al backend
  Future<bool> uploadDocument(File file) async {
    _isLoading = true;
    _error = null;
    notifyListeners();

    try {
      final result = await _apiService.uploadDocument(file);
      _currentDocument = DocumentModel.fromJson(result);
      
      // Descargar QR automáticamente
      await downloadQR(_currentDocument!.uuid);
      
      _isLoading = false;
      notifyListeners();
      return true;
    } catch (e) {
      _error = e.toString();
      _isLoading = false;
      notifyListeners();
      return false;
    }
  }

  /// Descarga la imagen del QR
  Future<void> downloadQR(String uuid) async {
    try {
      _qrImage = await _apiService.downloadQR(uuid);
      notifyListeners();
    } catch (e) {
      _error = 'Error al descargar QR: $e';
      notifyListeners();
    }
  }

  /// Verifica un documento
  Future<bool> verifyDocument(File file, String qrData) async {
    _isLoading = true;
    _error = null;
    notifyListeners();

    try {
      final result = await _apiService.verifyDocument(
        qrData: qrData,
        file: file,
      );
      
      _lastVerification = VerificationResult.fromJson(result);
      _isLoading = false;
      notifyListeners();
      return _lastVerification!.valido;
    } catch (e) {
      _error = e.toString();
      _isLoading = false;
      notifyListeners();
      return false;
    }
  }

  /// Limpia el estado actual
  void clear() {
    _currentDocument = null;
    _error = null;
    _lastVerification = null;
    _qrImage = null;
    notifyListeners();
  }

  /// Verifica conectividad con el servidor
  Future<bool> checkServerHealth() async {
    return await _apiService.healthCheck();
  }
}
