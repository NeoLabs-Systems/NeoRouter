import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_settings_smoothing.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';

class _SmoothingClient extends BackendClient {
  final requests = <Completer<Map<String, dynamic>>>[];

  @override
  Future<Map<String, dynamic>> get(String path) {
    if (path != '/api/v1/routing/smoothing') throw StateError(path);
    final response = Completer<Map<String, dynamic>>();
    requests.add(response);
    return response.future;
  }
}

void main() {
  testWidgets('usage settings can retry after a transport failure', (
    tester,
  ) async {
    final client = _SmoothingClient();
    final controller = NeoRouterController(client: client);
    addTearDown(controller.dispose);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNeoRouterTheme(Brightness.dark),
        locale: const Locale('en'),
        localizationsDelegates: AppL10n.localizationsDelegates,
        supportedLocales: AppL10n.supportedLocales,
        home: Scaffold(
          body: SingleChildScrollView(
            child: SmoothingSection(controller: controller),
          ),
        ),
      ),
    );
    final t = AppL10n.of(tester.element(find.byType(SmoothingSection)));
    client.requests.single.completeError(
      http.ClientException('test connection dropped'),
    );
    await tester.pumpAndSettle();
    expect(find.text(t.serverUnreachable), findsOneWidget);
    expect(find.byType(CircularProgressIndicator), findsNothing);

    await tester.tap(find.text(t.retry));
    await tester.pump();
    expect(client.requests, hasLength(2));
    expect(find.text(t.serverUnreachable), findsNothing);
    expect(find.byType(CircularProgressIndicator), findsOneWidget);

    client.requests.last.complete(<String, dynamic>{
      'enabled': false,
      'active': false,
      'readiness': <String, dynamic>{'ready': true},
    });
    await tester.pumpAndSettle();
    expect(find.text(t.smoothTitle), findsOneWidget);
    expect(find.text(t.retry), findsNothing);
    expect(tester.takeException(), isNull);
  });
}
