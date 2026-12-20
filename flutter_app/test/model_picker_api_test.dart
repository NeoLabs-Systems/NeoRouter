import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:neorouter/src/backend_client.dart';
import 'package:neorouter/src/router_api.dart';

void main() {
  test('picker opts into projected models without filtering policy editors', () async {
    final requests = <http.Request>[];
    final api = RouterApi(BackendClient(
      baseUrl: 'https://router.example.test',
      httpClient: MockClient((req) async {
        requests.add(req);
        return http.Response('{"models":[]}', 200);
      }),
    ));
    await api.pickerModels(capability: 'live');
    await api.models(capability: 'live');
    await api.savePickerPreferences(true, {'stable-model'});
    expect(requests[0].url.queryParameters, {'capability': 'live', 'view': 'picker'});
    expect(requests[1].url.queryParameters, {'capability': 'live'});
    expect(requests[2].method, 'PUT');
    expect(requests[2].url.path, '/api/v1/model-picker/preferences');
    expect(jsonDecode(requests[2].body), {'showAll': true, 'pinned': ['stable-model']});
  });
}
