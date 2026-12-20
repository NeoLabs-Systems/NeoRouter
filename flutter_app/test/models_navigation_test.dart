import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_models.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';

class _CatalogClient extends BackendClient {
  final _pending = <String, Completer<Map<String, dynamic>>>{};

  @override
  Future<Map<String, dynamic>> get(String path) async {
    final url = Uri.parse(path);
    if (url.path == '/api/v1/models/capabilities') {
      return <String, dynamic>{
        'capabilities': [
          for (final id in ['chat', 'embedding', 'image'])
            <String, dynamic>{'id': id, 'total': 1, 'routable': true},
        ],
      };
    }
    if (url.path == '/api/v1/models') {
      final kind = url.queryParameters['capability']!;
      final response = Completer<Map<String, dynamic>>();
      _pending[kind] = response;
      return response.future;
    }
    throw StateError('Unexpected fake catalog request: $path');
  }

  void complete(String kind) {
    final row = <String, dynamic>{
      'name': 'Fixture model: $kind',
      'id': 'fixture-account/$kind',
      'modelId': kind,
      'capability': kind,
      'providerSlug': 'fixture',
      'definitionId': 'fixture',
      'enabled': true,
    };
    _pending.remove(kind)!.complete(<String, dynamic>{
      'models': [row],
    });
  }

  void fail(String kind) {
    _pending
        .remove(kind)!
        .completeError(ApiException('Catalog fixture failed'));
  }
}

Future<void> _pumpModels(WidgetTester tester, _CatalogClient client) async {
  final controller = NeoRouterController(client: client);
  addTearDown(controller.dispose);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNeoRouterTheme(Brightness.dark),
      locale: const Locale('en'),
      localizationsDelegates: AppL10n.localizationsDelegates,
      supportedLocales: AppL10n.supportedLocales,
      home: Scaffold(body: ModelsScreen(controller: controller)),
    ),
  );
}

void main() {
  testWidgets('a slow capability response cannot replace newer model rows', (
    tester,
  ) async {
    final client = _CatalogClient();
    await _pumpModels(tester, client);
    client.complete('chat');
    await tester.pumpAndSettle();
    final labels = AppL10n.of(tester.element(find.byType(ModelsScreen)));

    await tester.tap(find.text(labels.capEmbedding));
    await tester.pump();
    await tester.tap(find.text(labels.capImage));
    await tester.pump();

    client.complete('image');
    await tester.pumpAndSettle();
    expect(find.text('Fixture model: image'), findsOneWidget);

    client.complete('embedding');
    await tester.pumpAndSettle();
    expect(find.text('Fixture model: image'), findsOneWidget);
    expect(find.text('Fixture model: embedding'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  for (final succeeds in [true, false]) {
    testWidgets(
      'a catalog ${succeeds ? 'response' : 'error'} is ignored after leaving the page',
      (tester) async {
        final client = _CatalogClient();
        await _pumpModels(tester, client);
        await tester.pumpWidget(const SizedBox.shrink());
        if (succeeds) {
          client.complete('chat');
        } else {
          client.fail('chat');
        }
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
      },
    );
  }
}
