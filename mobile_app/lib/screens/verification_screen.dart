import 'dart:io';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:file_picker/file_picker.dart';
import '../providers/document_provider.dart';

class VerificationScreen extends StatefulWidget {
  final String qrData;
  final File? fileToVerify;

  const VerificationScreen({
    super.key,
    required this.qrData,
    this.fileToVerify,
  });

  @override
  State<VerificationScreen> createState() => _VerificationScreenState();
}

class _VerificationScreenState extends State<VerificationScreen> {
  File? _selectedFile;
  bool _verificationComplete = false;

  @override
  void initState() {
    super.initState();
    _selectedFile = widget.fileToVerify;
  }

  Future<void> _pickFile() async {
    try {
      FilePickerResult? result = await FilePicker.platform.pickFiles(
        type: FileType.custom,
        allowedExtensions: ['pdf'],
      );

      if (result != null) {
        setState(() {
          _selectedFile = File(result.files.single.path!);
          _verificationComplete = false;
        });
      }
    } catch (e) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Error al seleccionar archivo: $e')),
      );
    }
  }

  Future<void> _verifyDocument() async {
    if (_selectedFile == null) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Selecciona un archivo para verificar')),
      );
      return;
    }

    final provider = Provider.of<DocumentProvider>(context, listen: false);
    
    final isValid = await provider.verifyDocument(
      qrData: widget.qrData,
      file: _selectedFile!,
    );

    setState(() {
      _verificationComplete = true;
    });

    if (!mounted) return;

    // Mostrar resultado
    showDialog(
      context: context,
      barrierDismissible: false,
      builder: (context) => AlertDialog(
        icon: Icon(
          isValid ? Icons.check_circle : Icons.error,
          color: isValid ? Colors.green : Colors.red,
          size: 64,
        ),
        title: Text(
          isValid ? '¡Documento Válido!' : 'Documento Inválido',
          style: TextStyle(
            color: isValid ? Colors.green : Colors.red,
            fontWeight: FontWeight.bold,
          ),
        ),
        content: Text(provider.lastVerification?.mensaje ?? ''),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Cerrar'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Verificar Documento'),
        backgroundColor: Theme.of(context).colorScheme.inversePrimary,
      ),
      body: Consumer<DocumentProvider>(
        builder: (context, provider, child) {
          return SingleChildScrollView(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                // Información del QR
                Card(
                  color: Colors.blue[50],
                  child: Padding(
                    padding: const EdgeInsets.all(16),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          children: [
                            Icon(Icons.qr_code, color: Colors.blue[700]),
                            const SizedBox(width: 8),
                            const Text(
                              'Datos del QR Escaneado',
                              style: TextStyle(
                                fontSize: 16,
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                          ],
                        ),
                        const Divider(),
                        const SizedBox(height: 8),
                        SelectableText(
                          widget.qrData.length > 100 
                              ? '${widget.qrData.substring(0, 100)}...' 
                              : widget.qrData,
                          style: const TextStyle(fontFamily: 'monospace', fontSize: 12),
                        ),
                      ],
                    ),
                  ),
                ),
                
                const SizedBox(height: 24),
                
                // Selección de archivo
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(16),
                    child: Column(
                      children: [
                        Icon(
                          Icons.picture_as_pdf,
                          size: 64,
                          color: Colors.red[700],
                        ),
                        const SizedBox(height: 16),
                        const Text(
                          'Selecciona el archivo PDF que deseas verificar',
                          textAlign: TextAlign.center,
                        ),
                        const SizedBox(height: 16),
                        ElevatedButton.icon(
                          onPressed: provider.isLoading ? null : _pickFile,
                          icon: const Icon(Icons.folder_open),
                          label: const Text('Seleccionar PDF'),
                        ),
                        if (_selectedFile != null) ...[
                          const SizedBox(height: 16),
                          Container(
                            padding: const EdgeInsets.all(12),
                            decoration: BoxDecoration(
                              color: Colors.green[50],
                              borderRadius: BorderRadius.circular(8),
                              border: Border.all(color: Colors.green),
                            ),
                            child: Row(
                              children: [
                                Icon(Icons.check_circle, color: Colors.green[700]),
                                const SizedBox(width: 8),
                                Expanded(
                                  child: Text(
                                    _selectedFile!.path.split('/').last,
                                    overflow: TextOverflow.ellipsis,
                                    style: TextStyle(color: Colors.green[700]),
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                ),
                
                const SizedBox(height: 32),
                
                // Botón de verificación
                ElevatedButton(
                  onPressed: (_selectedFile != null && !provider.isLoading)
                      ? _verifyDocument
                      : null,
                  style: ElevatedButton.styleFrom(
                    padding: const EdgeInsets.symmetric(vertical: 16),
                    backgroundColor: Colors.blue,
                    foregroundColor: Colors.white,
                  ),
                  child: provider.isLoading
                      ? const Row(
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            SizedBox(
                              width: 20,
                              height: 20,
                              child: CircularProgressIndicator(
                                strokeWidth: 2,
                                valueColor: AlwaysStoppedAnimation<Color>(Colors.white),
                              ),
                            ),
                            SizedBox(width: 16),
                            Text('Verificando...'),
                          ],
                        )
                      : const Row(
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            Icon(Icons.security),
                            SizedBox(width: 8),
                            Text('Verificar Integridad'),
                          ],
                        ),
                ),
                
                // Resultados
                if (_verificationComplete && provider.lastVerification != null) ...[
                  const SizedBox(height: 24),
                  Card(
                    color: provider.lastVerification!.valido 
                        ? Colors.green[50] 
                        : Colors.red[50],
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: Column(
                        children: [
                          Icon(
                            provider.lastVerification!.valido
                                ? Icons.verified_user
                                : Icons.warning,
                            size: 48,
                            color: provider.lastVerification!.valido
                                ? Colors.green[700]
                                : Colors.red[700],
                          ),
                          const SizedBox(height: 16),
                          Text(
                            provider.lastVerification!.valido
                                ? 'VERIFICACIÓN EXITOSA'
                                : 'VERIFICACIÓN FALLIDA',
                            style: TextStyle(
                              fontSize: 18,
                              fontWeight: FontWeight.bold,
                              color: provider.lastVerification!.valido
                                  ? Colors.green[700]
                                  : Colors.red[700],
                            ),
                          ),
                          const SizedBox(height: 8),
                          Text(
                            provider.lastVerification!.mensaje,
                            textAlign: TextAlign.center,
                            style: const TextStyle(fontSize: 14),
                          ),
                        ],
                      ),
                    ),
                  ),
                ],
                
                // Información de seguridad
                const SizedBox(height: 32),
                Container(
                  padding: const EdgeInsets.all(16),
                  decoration: BoxDecoration(
                    color: Colors.grey[100],
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Icon(Icons.info_outline, size: 20, color: Colors.grey[700]),
                          const SizedBox(width: 8),
                          Text(
                            '¿Cómo funciona la verificación?',
                            style: TextStyle(
                              fontWeight: FontWeight.bold,
                              color: Colors.grey[700],
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 12),
                      Text(
                        'La aplicación verifica dos aspectos críticos:\n\n'
                        '1. ✓ Integridad: Calcula el hash SHA-256 del archivo y lo compara con el original.\n\n'
                        '2. ✓ Autenticidad: Valida la firma digital RSA-PSS usando la clave pública del instituto.\n\n'
                        'Si ambos verifican correctamente, el documento es auténtico e íntegro.',
                        style: TextStyle(
                          fontSize: 13,
                          color: Colors.grey[800],
                          height: 1.5,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          );
        },
      ),
    );
  }
}
