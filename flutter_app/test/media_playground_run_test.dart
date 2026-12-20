@TestOn('browser')
library;

import 'dart:async';

import 'package:cupertino_ui/cupertino_ui.dart'
    show GlobalCupertinoLocalizations;
import 'package:flutter/services.dart';
import 'package:flutter_localizations/flutter_localizations.dart'
    show GlobalWidgetsLocalizations;
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_playground_media.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';
import 'package:neorouter/src/capabilities.dart';

class _MediaClient extends BackendClient {
  final submissions = <Completer<Map<String, dynamic>>>[];

  @override
  Future<Map<String, dynamic>> post(String path, [Object? body]) {
    expect(path, '/api/v1/playground/media/search');
    submissions.add(Completer<Map<String, dynamic>>());
    return submissions.last.future;
  }
}

Future<void> _runShortcut(WidgetTester tester) async {
  await tester.sendKeyDownEvent(LogicalKeyboardKey.metaLeft);
  await tester.sendKeyEvent(LogicalKeyboardKey.enter);
  await tester.sendKeyUpEvent(LogicalKeyboardKey.metaLeft);
  await tester.pump();
}

void main() {
  testWidgets('the media shortcut cannot submit a second in-flight run', (
    tester,
  ) async {
    final client = _MediaClient();
    final controller = NeoRouterController(client: client);
    addTearDown(controller.dispose);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNeoRouterTheme(Brightness.dark),
        locale: const Locale('en'),
        localizationsDelegates: const [
          AppL10n.delegate,
          GlobalMaterialLocalizations.delegate,
          GlobalWidgetsLocalizations.delegate,
          GlobalCupertinoLocalizations.delegate,
        ],
        supportedLocales: AppL10n.supportedLocales,
        home: Scaffold(
          body: MediaPlayground(
            controller: controller,
            kind: 'search',
            routing: () => {'model': 'auto', 'freeOnly': true},
            controls: const SizedBox.shrink(),
            summary: CapabilitySummary({'id': 'search', 'total': 1, 'free': 1}),
            model: 'auto',
            freeOnly: true,
            onAllowPaid: null,
            onUseAuto: () {},
            onConnected: () {},
          ),
        ),
      ),
    );
    await tester.enterText(find.byType(TextField), 'Synthetic test query');
    await _runShortcut(tester);
    expect(client.submissions, hasLength(1));

    await _runShortcut(tester);
    expect(client.submissions, hasLength(1));
    client.submissions.first.complete({'results': <Object>[]});
    await tester.pumpAndSettle();

    // A deliberate follow-up after completion still starts normally.
    await _runShortcut(tester);
    expect(client.submissions, hasLength(2));
    client.submissions.last.complete({'results': <Object>[]});
    await tester.pumpAndSettle();
  });
}
