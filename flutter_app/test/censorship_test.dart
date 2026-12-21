import 'package:material_ui/material_ui.dart';
import 'package:cupertino_ui/cupertino_ui.dart' show GlobalCupertinoLocalizations;
import 'package:flutter_localizations/flutter_localizations.dart' show GlobalWidgetsLocalizations;
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_censorship.dart';
import 'package:neorouter/main_privacy.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/models.dart';

Widget wrap(Widget child) => MaterialApp(
  theme: buildNeoRouterTheme(Brightness.dark),
  locale: const Locale('en'),
  supportedLocales: AppL10n.supportedLocales,
  localizationsDelegates: const [
    AppL10n.delegate,
    GlobalMaterialLocalizations.delegate,
    GlobalWidgetsLocalizations.delegate,
    GlobalCupertinoLocalizations.delegate,
  ],
  home: Scaffold(
    body: Padding(padding: const EdgeInsets.all(16), child: child),
  ),
);

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  test('a model says its censorship level and where it came from', () {
    final t = lookupAppL10n(const Locale('en'));
    final named = CatalogModel(<String, dynamic>{
      'censorship': <String, dynamic>{'level': 'uncensored', 'source': 'name'},
    });
    expect(censorshipSummaryLine(t, named), 'Uncensored (from the model name)');
    final unrated = CatalogModel(<String, dynamic>{});
    expect(unrated.censorshipLevel, 'standard');
    expect(censorshipSummaryLine(t, unrated), startsWith('Standard (a guess'));
  });

  testWidgets('the key range offers only levels at or above the lowest', (tester) async {
    String? min = 'relaxed';
    String? max;
    await tester.pumpWidget(
      wrap(
        StatefulBuilder(
          builder: (context, setState) => CensorshipRangeFields(
            min: min,
            max: max,
            onMin: (value) => setState(() => min = value),
            onMax: (value) => setState(() => max = value),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Censorship at least'), findsOneWidget);
    expect(find.text('Censorship at most'), findsOneWidget);
    await tester.tap(find.byType(DropdownButtonFormField<String?>).last);
    await tester.pumpAndSettle();
    expect(find.text('Strict'), findsNothing);
    await tester.tap(find.text('Uncensored').last);
    await tester.pumpAndSettle();
    expect(max, 'uncensored');
  });

  testWidgets('the privacy pill shows the censorship level after a divider', (tester) async {
    final privacy = PrivacyScoreInfo.from(<String, dynamic>{'score': 8, 'source': 'provider_policy', 'gates': <String, dynamic>{}});
    await tester.pumpWidget(wrap(Column(children: <Widget>[
      PrivacyScoreBadge(privacy: privacy, compact: true, censorship: 'relaxed', censorshipSource: 'name'),
      PrivacyScoreBadge(privacy: privacy, compact: true),
    ])));
    await tester.pumpAndSettle();
    expect(find.text('8/10'), findsNWidgets(2));
    expect(find.text('  |  '), findsOneWidget);
    expect(find.text('Relaxed'), findsOneWidget);
  });
}
