import 'package:neolabs_flutter/neolabs_flutter.dart';

import '../l10n/gen/app_localizations.dart';
import 'backend_client.dart';

/// Where NeoRouter serves the shared account routes.
const NeoAccountRoutes routerAccountRoutes = NeoAccountRoutes(
  export: NeoAccountRoute('POST', '/api/v1/auth/account/export'),
  delete: NeoAccountRoute('POST', '/api/v1/auth/account/delete'),
  email: NeoAccountRoute('PUT', '/api/v1/auth/email'),
  sessions: NeoAccountRoute('GET', '/api/v1/auth/sessions'),
  revokeSession: NeoAccountRoute('DELETE', '/api/v1/auth/sessions/{id}'),
  signOutEverywhere: NeoAccountRoute('POST', '/api/v1/auth/logout-all'),
);

/// The shared account client over NeoRouter's bearer session; refusals are
/// [ApiException]s with the server's code.
class RouterAccountTransport implements NeoAccountTransport {
  RouterAccountTransport(this.client);

  final BackendClient client;

  @override
  Future<Map<String, dynamic>> json(String method, String path, {Map<String, dynamic>? body}) async => switch (method) {
    'GET' => client.get(path),
    'POST' => client.post(path, body),
    'PUT' => client.putJson(path, body ?? const <String, dynamic>{}),
    'PATCH' => client.patch(path, body ?? const <String, dynamic>{}),
    'DELETE' => client.deleteJson(path),
    _ => throw ArgumentError.value(method, 'method'),
  };

  @override
  Future<NeoDownload> download(String method, String path, {Map<String, dynamic>? body}) =>
      client.download(method, path, body: body, fallbackName: 'neorouter-account.json');
}

/// The account refusals people can act on, in their language; anything else
/// shows the server's message.
String describeAccountError(AppL10n t, Object error) {
  if (error is! ApiException) return '$error';
  return switch (error.code) {
    'INVALID_PASSWORD' => t.accountWrongPassword,
    'INVALID_TWO_FACTOR' => t.accountWrongCode,
    'CONFIRM_LOCKED' => t.accountTooManyTries,
    'LAST_ADMIN' => t.accountLastAdmin,
    'TWO_FACTOR_REQUIRED' => t.accountKeysNeedTwoFactor,
    _ => error.message,
  };
}
