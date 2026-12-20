import 'dart:async';

import 'package:cupertino_ui/cupertino_ui.dart'
    show GlobalCupertinoLocalizations;
import 'package:flutter_localizations/flutter_localizations.dart'
    show GlobalWidgetsLocalizations;
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_providers.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';

class _ConnectionsClient extends BackendClient {
  final accounts = Completer<Map<String, dynamic>>();
  final quotas = Completer<Map<String, dynamic>>();

  @override
  Future<Map<String, dynamic>> get(String path) async => switch (path) {
    '/api/v1/providers/accounts' => accounts.future,
    '/api/v1/providers/definitions' => {'definitions': <Object>[]},
    '/api/v1/usage/quotas' => quotas.future,
    _ => throw StateError('Unexpected request: $path'),
  };
}

Widget _app(NeoRouterController controller) => MaterialApp(
  theme: buildNeoRouterTheme(Brightness.dark),
  locale: const Locale('en'),
  localizationsDelegates: const [
    AppL10n.delegate,
    GlobalMaterialLocalizations.delegate,
    GlobalWidgetsLocalizations.delegate,
    GlobalCupertinoLocalizations.delegate,
  ],
  supportedLocales: AppL10n.supportedLocales,
  home: Scaffold(body: ProvidersScreen(controller: controller)),
);

void main() {
  for (final fails in [false, true]) {
    testWidgets(
      'leaving Connections ignores a late ${fails ? 'failure' : 'response'}',
      (tester) async {
        final client = _ConnectionsClient();
        final controller = NeoRouterController(client: client);
        addTearDown(controller.dispose);
        await tester.pumpWidget(_app(controller));
        expect(find.byType(CircularProgressIndicator), findsOneWidget);

        await tester.pumpWidget(const SizedBox.shrink());
        if (fails) {
          client.accounts.completeError(
            ApiException('Not available', status: 503),
          );
        } else {
          client.accounts.complete({'accounts': <Object>[]});
        }
        await tester.pump();
        expect(tester.takeException(), isNull);
      },
    );
  }

  testWidgets('leaving Quotas for Connected ignores its late response', (
    tester,
  ) async {
    final client = _ConnectionsClient();
    client.accounts.complete({
      'accounts': [
        {
          'id': 'test-account',
          'slug': 'fixture',
          'label': 'Fixture connection',
          'definitionId': 'openai',
          'enabled': true,
          'billingMode': 'paid',
        },
      ],
    });
    final controller = NeoRouterController(client: client);
    addTearDown(controller.dispose);
    await tester.pumpWidget(_app(controller));
    await tester.pumpAndSettle();

    final t = lookupAppL10n(const Locale('en'));
    await tester.tap(find.text(t.tabLimits));
    await tester.pump();
    expect(find.byType(CircularProgressIndicator), findsOneWidget);
    await tester.tap(find.text(t.tabConnected));
    await tester.pumpAndSettle();
    expect(find.text('Fixture connection'), findsOneWidget);

    client.quotas.complete({'accounts': <Object>[]});
    await tester.pump();
    expect(tester.takeException(), isNull);
  });
}
