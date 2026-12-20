import 'dart:convert';

import 'package:cupertino_ui/cupertino_ui.dart' show GlobalCupertinoLocalizations;
import 'package:flutter_localizations/flutter_localizations.dart' show GlobalWidgetsLocalizations;
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_connect.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';
import 'package:neorouter/src/key_money_limits.dart';

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  test('only blank text makes a monetary cap absent', () {
    final limits = KeyMoneyLimits.parse(paid: true, budget: '  ', maxPrice: '0');
    expect(limits.budget, isNull);
    expect(limits.maxPrice, 0);
    final amounts = KeyMoneyLimits.parse(paid: true, budget: ' 5,50 ', maxPrice: '0.25');
    expect(amounts.budget, 5.50);
    expect(amounts.maxPrice, 0.25);
  });

  test('invalid paid amounts identify the correct field instead of clearing it', () {
    for (final text in ['5..50', '-1', '5 USD', 'NaN', 'Infinity', '1e309', '1,234', '1.234', '1,234.56', '1.234,56']) {
      expect(
        () => KeyMoneyLimits.parse(paid: true, budget: text, maxPrice: ''),
        throwsA(isA<InvalidKeyMoneyLimit>().having((error) => error.field, 'field', KeyMoneyField.budget)),
      );
      expect(
        () => KeyMoneyLimits.parse(paid: true, budget: '', maxPrice: text),
        throwsA(isA<InvalidKeyMoneyLimit>().having((error) => error.field, 'field', KeyMoneyField.maxPrice)),
      );
    }
    final disabled = KeyMoneyLimits.parse(paid: false, budget: 'oops', maxPrice: 'also oops');
    expect(disabled.budget, isNull);
    expect(disabled.maxPrice, isNull);
  });

  test('known decimals are displayed without ambiguity when editing an existing cap', () {
    expect(KeyMoneyLimits.inputText(1.234), '1.2340');
    expect(KeyMoneyLimits.parse(paid: true, budget: KeyMoneyLimits.inputText(1.234), maxPrice: '0,001').budget, 1.234);
    expect(KeyMoneyLimits.parse(paid: true, budget: '1234', maxPrice: '1.2340').maxPrice, 1.234);
    expect(KeyMoneyLimits.inputText(null), '');
  });

  testWidgets('app approval waits for a valid spending limit and sends the corrected amount', (tester) async {
    await tester.binding.setSurfaceSize(const Size(900, 1000));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    final approvals = <Map<String, dynamic>>[];
    final controller = NeoRouterController(
      client: BackendClient(
        baseUrl: 'https://router.example.test',
        httpClient: MockClient((request) async {
          if (request.method == 'GET' && request.url.path.endsWith('/sample')) {
            return http.Response('{"request":{"id":"sample","name":"Demo","kind":"device"}}', 200);
          }
          if (request.method == 'POST' && request.url.path.endsWith('/sample/approve')) {
            approvals.add(jsonDecode(request.body) as Map<String, dynamic>);
            return http.Response('{}', 200);
          }
          throw StateError('Unexpected request: ${request.method} ${request.url.path}');
        }),
      ),
    )..pendingConnect = 'sample';
    addTearDown(controller.dispose);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNeoRouterTheme(Brightness.dark),
        locale: const Locale('en'),
        localizationsDelegates: const <LocalizationsDelegate<Object>>[
          AppL10n.delegate,
          GlobalMaterialLocalizations.delegate,
          GlobalWidgetsLocalizations.delegate,
          GlobalCupertinoLocalizations.delegate,
        ],
        supportedLocales: AppL10n.supportedLocales,
        home: ConnectAppScreen(controller: controller),
      ),
    );
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.text('Paid models'));
    await tester.tap(find.text('Paid models'));
    await tester.pumpAndSettle();

    final budget = find.byWidgetPredicate((widget) => widget is TextField && widget.decoration?.prefixText == r'$ ');
    final connect = find.widgetWithText(FilledButton, 'Connect');
    await tester.ensureVisible(budget);
    await tester.enterText(budget, '10..50');
    await tester.ensureVisible(connect);
    await tester.tap(connect);
    await tester.pumpAndSettle();
    expect(approvals, isEmpty);
    expect(find.textContaining('Spending limit: Enter a number'), findsOneWidget);

    await tester.ensureVisible(budget);
    await tester.enterText(budget, '10,50');
    await tester.ensureVisible(connect);
    await tester.tap(connect);
    await tester.pumpAndSettle();
    expect(approvals.single['budgetUsd'], 10.50);
    expect(tester.takeException(), isNull);
  });
}
