import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;
import 'package:neolabs_flutter/neolabs_flutter.dart' show NeoDownload;

class ApiException implements Exception {
  ApiException(this.message, {this.code, this.status});

  final String message;
  final String? code;
  final int? status;

  @override
  String toString() => message;
}

class BackendClient {
  BackendClient({String? baseUrl, http.Client? httpClient})
    : _baseUrl = _normalize(baseUrl ?? defaultBaseUrl),
      _http = httpClient ?? http.Client();

  final http.Client _http;

  static const String configuredBaseUrl = String.fromEnvironment('NEOROUTER_API_BASE');

  static String get defaultBaseUrl {
    final configured = configuredBaseUrl.trim();
    if (kIsWeb) {
      if (configured.isEmpty) return '';
      final configuredHost = Uri.tryParse(configured)?.host ?? '';
      if (_isLoopback(configuredHost) && !_isLoopback(Uri.base.host)) return '';
      return _normalize(configured);
    }
    return configured.isEmpty ? '' : _normalize(configured);
  }

  String _baseUrl;
  String? _token;
  String? _space;

  String get baseUrl => _baseUrl;
  String? get token => _token;

  /// Origin used for HTTP and WebSocket. Empty on web means same-origin / relative.
  String get resolvedOrigin {
    if (_baseUrl.isNotEmpty) return _baseUrl;
    if (kIsWeb && Uri.base.host.isNotEmpty) {
      return Uri(
        scheme: Uri.base.scheme.isEmpty ? 'http' : Uri.base.scheme,
        host: Uri.base.host,
        port: Uri.base.hasPort ? Uri.base.port : null,
      ).toString().replaceFirst(RegExp(r'/$'), '');
    }
    return '';
  }

  static String _normalize(String value) => value.replaceAll(RegExp(r'/$'), '');

  static bool _isLoopback(String host) {
    final normalized = host.trim().toLowerCase();
    return normalized.isEmpty ||
        normalized == 'localhost' ||
        normalized == '127.0.0.1' ||
        normalized == '::1';
  }

  void setBaseUrl(String value) {
    _baseUrl = _normalize(value);
  }

  void setToken(String? token) {
    _token = token;
  }

  /// The team owner whose space requests act on; null is the user's own.
  void setSpace(String? ownerId) {
    _space = ownerId;
  }

  Uri _uri(String path) {
    if (_baseUrl.isEmpty) return Uri.parse(path);
    return Uri.parse('$_baseUrl$path');
  }

  Map<String, String> _headers({bool json = true}) {
    return <String, String>{
      if (json) 'Content-Type': 'application/json',
      if (_token != null) 'Authorization': 'Bearer $_token',
      if (_space != null) 'X-NeoRouter-Space': _space!,
      // Lets the server's statistics tell the web app from the native apps.
      'X-NeoLabs-Client': kIsWeb ? 'web' : 'native',
    };
  }

  Future<dynamic> _send(
    String method,
    String path, {
    Object? body,
    bool decode = true,
    Duration? timeout,
  }) async {
    final response = await _request(method, path, body: body, timeout: timeout);
    if (!decode || response.body.isEmpty || response.statusCode == 204) {
      return response.bodyBytes;
    }
    return jsonDecode(utf8.decode(response.bodyBytes));
  }

  /// Sends a request and throws [ApiException] for an error answer.
  Future<http.Response> _request(String method, String path, {Object? body, Duration? timeout}) async {
    final uri = _uri(path);
    final encoded = body == null || body is List<int> ? null : jsonEncode(body);
    final headers = _headers(json: encoded != null);
    late final http.Response response;
    switch (method) {
      case 'GET':
        response = await _http.get(uri, headers: headers);
      case 'POST':
        final request = body is List<int>
            ? _http.post(uri, headers: _headers(json: false)..['Content-Type'] = 'application/octet-stream', body: body)
            : _http.post(uri, headers: headers, body: encoded);
        response = await (timeout == null ? request : request.timeout(timeout));
      case 'PUT':
        response = body is List<int>
            ? await _http.put(uri, headers: _headers(json: false)..['Content-Type'] = 'application/octet-stream', body: body)
            : await _http.put(uri, headers: headers, body: encoded);
      case 'PATCH':
        response = await _http.patch(uri, headers: headers, body: encoded);
      case 'DELETE':
        response = await _http.delete(uri, headers: headers, body: encoded);
      default:
        throw ArgumentError.value(method, 'method');
    }
    if (response.statusCode >= 400) {
      throw _responseError(response.statusCode, response.bodyBytes);
    }
    return response;
  }

  // A load balancer or reverse proxy need not speak the NeoRouter error
  // envelope. Preserve the status and typed error even for malformed bodies.
  static ApiException _responseError(int status, List<int> bytes) {
    Object? payload;
    try {
      payload = jsonDecode(utf8.decode(bytes));
    } on FormatException {
      // Fall back to the status for non-JSON or invalid UTF-8 responses.
    }
    final error = payload is Map ? payload['error'] : null;
    final message = error is Map ? error['message'] : null;
    final code = error is Map ? error['code'] : null;
    return ApiException(
      message is String ? message : 'Request failed ($status).',
      code: code is String ? code : null,
      status: status,
    );
  }

  /// A file the server answers with, named by its Content-Disposition.
  Future<NeoDownload> download(String method, String path, {Object? body, required String fallbackName}) async {
    final response = await _request(method, path, body: body);
    return NeoDownload(
      bytes: response.bodyBytes,
      filename: NeoDownload.filenameFrom(response.headers['content-disposition'], fallbackName),
      mimeType: response.headers['content-type']?.split(';').first.trim() ?? 'application/octet-stream',
    );
  }

  Future<Map<String, dynamic>> post(String path, [Object? body]) async => _object(await _send('POST', path, body: body));

  /// A POST the server may hold open, given up after [timeout].
  Future<Map<String, dynamic>> postHeld(String path, Object body, Duration timeout) async =>
      _object(await _send('POST', path, body: body, timeout: timeout));

  static Map<String, dynamic> _object(dynamic result) {
    // A 204 answer carries no body.
    return result is Map ? Map<String, dynamic>.from(result) : <String, dynamic>{};
  }

  Future<Map<String, dynamic>> get(String path) async {
    return Map<String, dynamic>.from(await _send('GET', path) as Map);
  }

  Future<Map<String, dynamic>> patch(String path, Object body) async {
    return Map<String, dynamic>.from(await _send('PATCH', path, body: body) as Map);
  }

  Future<void> delete(String path, [Object? body]) async {
    await _send('DELETE', path, body: body, decode: false);
  }

  Future<void> put(String path, Object body) async {
    await _send('PUT', path, body: body, decode: false);
  }

  Future<Map<String, dynamic>> putJson(String path, Object body) async {
    return Map<String, dynamic>.from(await _send('PUT', path, body: body) as Map);
  }

  Future<Map<String, dynamic>> deleteJson(String path) async {
    return Map<String, dynamic>.from(await _send('DELETE', path) as Map);
  }
}
