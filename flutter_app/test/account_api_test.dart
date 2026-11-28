import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/src/account_api.dart';
import 'package:neorouter/src/backend_client.dart';
import 'package:neorouter/src/router_api.dart';

/// A RouterApi whose server records each request and answers from [reply].
(RouterApi, List<http.Request>) _api(http.Response Function(http.Request request) reply) {
  final seen = <http.Request>[];
  final client = BackendClient(
    baseUrl: 'https://router.example.test',
    httpClient: MockClient((request) async {
      seen.add(request);
      return reply(request);
    }),
  )..setToken('nrs_token');
  return (RouterApi(client), seen);
}

Map<String, dynamic> _body(http.Request request) => request.body.isEmpty ? <String, dynamic>{} : jsonDecode(request.body) as Map<String, dynamic>;

void main() {
  const identity = NeoIdentity(password: 'secret password', code: ' 123456 ');

  test('the export is a POST with the password and code, saved under the server name', () async {
    final (api, seen) = _api(
      (_) => http.Response('{"format":1}', 200, headers: <String, String>{
        'content-type': 'application/json; charset=utf-8',
        'content-disposition': 'attachment; filename="neorouter-account-ada-2026-11-28.json"',
      }),
    );
    final file = await api.account.exportData(identity);
    expect(seen.single.method, 'POST');
    expect(seen.single.url.path, '/api/v1/auth/account/export');
    expect(seen.single.headers['Authorization'], 'Bearer nrs_token');
    expect(_body(seen.single), <String, dynamic>{'currentPassword': 'secret password', 'code': '123456'});
    expect(file.filename, 'neorouter-account-ada-2026-11-28.json');
    expect(file.mimeType, 'application/json');
    expect(utf8.decode(file.bytes), '{"format":1}');
  });

  test('deleting the account posts the confirmation and takes the empty 204', () async {
    final (api, seen) = _api((_) => http.Response('', 204));
    await api.account.deleteAccount(const NeoIdentity(password: 'secret password', confirmation: 'ada'));
    expect(seen.single.method, 'POST');
    expect(seen.single.url.path, '/api/v1/auth/account/delete');
    expect(_body(seen.single)['currentPassword'], 'secret password');
  });

  test('the email change is a PUT with the new address and the identity', () async {
    final (api, seen) = _api((_) => http.Response('{"user":{"id":"u1","username":"ada","email":"ada@example.test"},"pendingEmail":"new@example.test"}', 200));
    final result = await api.account.changeEmail(' new@example.test ', identity);
    expect(seen.single.method, 'PUT');
    expect(seen.single.url.path, '/api/v1/auth/email');
    expect(_body(seen.single), <String, dynamic>{'email': 'new@example.test', 'currentPassword': 'secret password', 'code': '123456'});
    expect(result['pendingEmail'], 'new@example.test');

    await api.resendEmailConfirmation();
    expect(seen.last.method, 'POST');
    expect(seen.last.url.path, '/api/v1/auth/email/resend');
  });

  test('sessions are listed, revoked one by one and ended everywhere', () async {
    const list = '{"sessions":[{"id":"aa11","current":true,"userAgent":"Firefox","createdAt":"2026-11-28T10:00:00.000Z"},{"id":"bb22","current":false}]}';
    final (api, seen) = _api((request) => request.url.path.endsWith('logout-all') ? http.Response('', 204) : http.Response(list, 200));
    final sessions = await api.account.sessions();
    expect(seen.last.method, 'GET');
    expect(seen.last.url.path, '/api/v1/auth/sessions');
    expect(sessions.map((s) => s.id), <String>['aa11', 'bb22']);
    expect(sessions.first.current, isTrue);
    expect(sessions.first.createdAt, DateTime.utc(2026, 11, 28, 10));

    await api.account.revokeSession('bb22');
    expect(seen.last.method, 'DELETE');
    expect(seen.last.url.path, '/api/v1/auth/sessions/bb22');

    expect(await api.account.signOutEverywhere(), isNull);
    expect(seen.last.method, 'POST');
    expect(seen.last.url.path, '/api/v1/auth/logout-all');
  });

  test('refusals carry the nested error code and read in the person\'s language', () async {
    final (api, _) = _api((_) => http.Response('{"error":{"code":"INVALID_PASSWORD","message":"The current password is incorrect."}}', 401));
    final t = lookupAppL10n(const Locale('en'));
    try {
      await api.account.exportData(identity);
      fail('a refused export must throw');
    } on ApiException catch (error) {
      expect(error.code, 'INVALID_PASSWORD');
      expect(describeAccountError(t, error), t.accountWrongPassword);
    }
    expect(describeAccountError(t, ApiException('Nope.', code: 'SOMETHING_ELSE')), 'Nope.');
  });
}
