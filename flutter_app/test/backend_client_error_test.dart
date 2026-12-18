import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:neorouter/src/backend_client.dart';

void main() {
  BackendClient responding(http.Response response) => BackendClient(
    baseUrl: 'https://router.example.test',
    httpClient: MockClient((_) async => response),
  );

  Matcher failure(int status, String message, [String? code]) =>
      isA<ApiException>()
          .having((error) => error.status, 'status', status)
          .having((error) => error.message, 'message', message)
          .having((error) => error.code, 'code', code);

  test('keeps the status, message and code from a NeoRouter refusal', () async {
    final client = responding(
      http.Response(
        '{"error":{"message":"Please sign in.","code":"AUTHENTICATION_REQUIRED"}}',
        401,
      ),
    );
    await expectLater(
      client.get('/settings'),
      throwsA(failure(401, 'Please sign in.', 'AUTHENTICATION_REQUIRED')),
    );
  });

  final otherResponses = <String, http.Response>{
    'a different error envelope': http.Response('{"error":"Unavailable"}', 503),
    'untyped error fields': http.Response(
      '{"error":{"message":123,"code":["busy"]}}',
      503,
    ),
    'an HTML proxy page': http.Response(
      '<html>Temporarily offline</html>',
      503,
    ),
    'an empty response': http.Response('', 503),
    'a non-object JSON response': http.Response('[]', 503),
    'invalid UTF-8': http.Response.bytes([0xff], 503),
  };
  for (final entry in otherResponses.entries) {
    test('uses a typed status-only failure for ${entry.key}', () async {
      await expectLater(
        responding(entry.value).get('/settings'),
        throwsA(failure(503, 'Request failed (503).')),
      );
    });
  }

  test(
    'retains valid fields when just one nested field is malformed',
    () async {
      final client = responding(
        http.Response('{"error":{"message":"Try again.","code":123}}', 502),
      );
      await expectLater(
        client.get('/settings'),
        throwsA(failure(502, 'Try again.')),
      );
    },
  );
}
