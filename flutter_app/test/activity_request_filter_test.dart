import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_activity.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';

class _ActivityClient extends BackendClient {
  final Map<String?, Completer<Map<String, dynamic>>> pending = {};

  @override
  Future<Map<String, dynamic>> get(String path) async {
    final uri = Uri.parse(path);
    if (uri.path == '/api/v1/keys') return {'keys': []};
    if (uri.path != '/api/v1/usage/logs') throw StateError(path);
    final reply = Completer<Map<String, dynamic>>();
    pending[uri.queryParameters['status']] = reply;
    return reply.future;
  }

  void finish(String? filter, String id, {String status = 'success'}) {
    pending.remove(filter)!.complete({
      'logs': [
        {
          'id': id,
          'createdAt': 1764550000000,
          'requestedModel': id,
          'status': status,
          if (status == 'error') 'errorCode': id,
        },
      ],
    });
  }
}

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  Future<AppL10n> mount(WidgetTester tester, _ActivityClient client) async {
    final controller = NeoRouterController(client: client)
      ..rememberChoice('activity', 'requests');
    addTearDown(controller.dispose);
    await tester.pumpWidget(
      MaterialApp(
        locale: const Locale('en'),
        supportedLocales: AppL10n.supportedLocales,
        localizationsDelegates: AppL10n.localizationsDelegates,
        theme: buildNeoRouterTheme(Brightness.dark),
        home: Scaffold(body: ActivityScreen(controller: controller)),
      ),
    );
    await tester.pump();
    return AppL10n.of(tester.element(find.byType(ActivityScreen)));
  }

  testWidgets('a late old result cannot replace the selected filter', (
    tester,
  ) async {
    final client = _ActivityClient();
    final t = await mount(tester, client);
    await tester.tap(find.widgetWithText(ChoiceChip, t.filterFailed));
    await tester.pump();
    client.finish('error', 'current-result', status: 'error');
    await tester.pumpAndSettle();
    expect(find.text(t.requestFailed('current-result')), findsOneWidget);

    client.finish(null, 'outdated-model');
    await tester.pumpAndSettle();
    expect(find.text(t.requestFailed('current-result')), findsOneWidget);
    expect(find.text('outdated-model'), findsNothing);
  });

  testWidgets('only the current request can finish loading or show an error', (
    tester,
  ) async {
    final client = _ActivityClient();
    final t = await mount(tester, client);
    await tester.tap(find.widgetWithText(ChoiceChip, t.filterAnswered));
    await tester.pump();
    client.pending.remove(null)!.completeError(StateError('outdated failure'));
    await tester.pump();
    expect(find.byType(CircularProgressIndicator), findsOneWidget);
    expect(find.textContaining('outdated failure'), findsNothing);

    client.finish('success', 'current-model');
    await tester.pumpAndSettle();
    expect(find.text('current-model'), findsOneWidget);
  });

  testWidgets('leaving the request list discards its pending result', (
    tester,
  ) async {
    final client = _ActivityClient();
    await mount(tester, client);
    await tester.pumpWidget(const SizedBox.shrink());
    client.finish(null, 'late-model');
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
  });
}
