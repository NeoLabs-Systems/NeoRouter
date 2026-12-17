@TestOn('browser')
library;

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_model_picker.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);
  testWidgets('browse, pin, select and reopen a canonical model', (tester) async {
    var showAll = false;
    var pins = <String>[];
    final controller = NeoRouterController(client: BackendClient(
      baseUrl: 'http://fixture',
      httpClient: MockClient((req) async {
        if (req.url.path == '/api/v1/model-picker/preferences') {
          if (req.method == 'PUT') {
            final body = jsonDecode(req.body) as Map<String, dynamic>;
            showAll = body['showAll'] as bool;
            pins = (body['pinned'] as List).cast<String>();
          }
          return http.Response(jsonEncode({'showAll': showAll, 'pinned': pins}), 200);
        }
        expect(req.url.queryParameters['view'], 'picker');
        return http.Response(jsonEncode({'models': [
          if (showAll || pins.contains('shared'))
            {'id': 'peer/shared', 'canonicalId': 'shared', 'modelId': 'shared',
             'providerSlug': 'peer', 'name': 'Shared example', 'enabled': true, 'isFree': true},
        ]}), 200);
      }),
    ));
    var picked = '';
    await tester.pumpWidget(MaterialApp(
      theme: buildNeoRouterTheme(Brightness.dark),
      localizationsDelegates: AppL10n.localizationsDelegates,
      supportedLocales: AppL10n.supportedLocales,
      home: Scaffold(body: Builder(builder: (context) => TextButton(
        onPressed: () async {
          final result = await showModelPicker(context, controller: controller);
          picked = result?.first ?? '';
        },
        child: const Text('Open picker'),
      ))),
    ));
    Future<void> tapText(String label) async {
      await tester.tap(find.text(label));
      await tester.pumpAndSettle();
    }
    await tapText('Open picker');
    expect(find.text('Shared example'), findsNothing);
    await tapText('Show full catalog');
    expect(find.text('Shared example'), findsOneWidget);
    await tester.tap(find.byTooltip('Pin to short list'));
    await tester.pumpAndSettle();
    expect(pins, ['shared']);
    await tapText('Show full catalog');
    await tapText('Shared example');
    expect(picked, 'peer/shared');
    await tapText('Open picker');
    expect(find.byTooltip('Unpin from short list'), findsOneWidget);
  });
}
