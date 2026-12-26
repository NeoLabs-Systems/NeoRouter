import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:neorouter/extensions/app_extension.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_extensions.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';
import 'package:neorouter/src/models.dart';

/// Answers the extensions API from one mutable state, like the server does.
class _ExtensionsClient extends BackendClient {
  _ExtensionsClient({required this.admin, this.enabled = false});

  final bool admin;
  bool enabled;
  String availability = 'everyone';
  final List<String> patched = <String>[];

  Map<String, dynamic> _state() => <String, dynamic>{
    'isAdmin': admin,
    'extensions': <Map<String, dynamic>>[
      <String, dynamic>{
        'id': 'mail',
        'scope': 'personal',
        'available': availability == 'everyone' || (availability == 'admins' && admin),
        'enabled': enabled,
        'active': enabled && availability != 'off',
        if (admin) 'availability': availability,
        'keyAccess': true,
        'canSwitch': true,
        if (enabled) 'status': <String, dynamic>{'mailboxes': 0},
        'teamPermissions': <String>['mail.view', 'mail.manage', 'mail.delete'],
      },
    ],
  };

  @override
  Future<Map<String, dynamic>> get(String path) async {
    if (path.endsWith('/extensions')) return _state();
    if (path.endsWith('/mail/mailboxes')) return <String, dynamic>{'mailboxes': <Object>[]};
    if (path.endsWith('/mail/presets')) return <String, dynamic>{'presets': <Object>[]};
    return <String, dynamic>{};
  }

  @override
  Future<Map<String, dynamic>> patch(String path, Object body) async {
    patched.add(path);
    final map = body as Map;
    if (map.containsKey('enabled')) enabled = map['enabled'] == true;
    if (map.containsKey('availability')) availability = '${map['availability']}';
    return _state();
  }
}

Widget _app(NeoRouterController controller) => MaterialApp(
  theme: buildNeoRouterTheme(Brightness.dark),
  locale: const Locale('en'),
  localizationsDelegates: AppL10n.localizationsDelegates,
  supportedLocales: AppL10n.supportedLocales,
  home: Scaffold(body: ExtensionsScreen(controller: controller)),
);

Future<void> _bigScreen(WidgetTester tester) async {
  tester.view.physicalSize = const Size(1200, 1400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  testWidgets('a person turns Email on from its card and sees no admin settings', (tester) async {
    await _bigScreen(tester);
    final client = _ExtensionsClient(admin: false);
    final controller = NeoRouterController(client: client);
    await tester.pumpWidget(_app(controller));
    await tester.pumpAndSettle();

    // Listed under its category; a category with nothing in it stays hidden.
    expect(find.text('Features'), findsOneWidget);
    expect(find.text('Local models'), findsNothing);
    expect(find.text('For you'), findsOneWidget);
    await tester.tap(find.byKey(const ValueKey<String>('extension-card-mail')));
    await tester.pumpAndSettle();

    expect(find.text('For everyone on this server'), findsNothing);
    await tester.tap(find.byKey(const ValueKey<String>('extension-turn-on')));
    await tester.pumpAndSettle();

    expect(client.patched, <String>['/api/v1/extensions/mail']);
    expect(controller.extensionActive('mail'), isTrue);
    // On: its own settings show, and turning it off is one switch away.
    expect(find.text('No mailboxes yet'), findsOneWidget);
    expect(find.byKey(const ValueKey<String>('extension-switch')), findsOneWidget);
  });

  testWidgets('an admin decides who may use it inside the same panel', (tester) async {
    await _bigScreen(tester);
    final client = _ExtensionsClient(admin: true, enabled: true);
    final controller = NeoRouterController(client: client);
    await tester.pumpWidget(_app(controller));
    await tester.pumpAndSettle();

    expect(find.text('Features'), findsOneWidget);
    expect(find.text('On · No mailbox yet'), findsOneWidget);
    await tester.tap(find.byKey(const ValueKey<String>('extension-card-mail')));
    await tester.pumpAndSettle();

    expect(find.text('For everyone on this server'), findsWidgets);
    expect(find.text('Only admins see this'), findsOneWidget);
    await tester.tap(find.text('Nobody'));
    await tester.pumpAndSettle();
    // Turning it off for everyone asks first.
    expect(find.text('Turn off Email for everyone?'), findsOneWidget);
    await tester.tap(find.text('Turn off for everyone'));
    await tester.pumpAndSettle();

    expect(client.patched, <String>['/api/v1/admin/extensions/mail']);
    expect(client.availability, 'off');
    expect(controller.extensionActive('mail'), isFalse);
  });

  test('the app can draw every extension the server has', () {
    expect(appExtensions.map((item) => item.id).toSet(), <String>{
      'privacy_shield',
      'compression',
      'mail',
      'weather',
      'sandboxes',
      'benchmarks',
      'privacy_filter',
      'subnautica_voice',
    });
  });

  test('the former processing page opens the privacy shield', () {
    expect(pageNamed('processing'), AppPage.extensions);
    expect(movedPages['processing'], 'privacy_shield');
    expect(pageNamed('keys'), AppPage.keys);
  });

  test('extensions register their team rights and key sections', () {
    final mail = appExtension('mail')!;
    expect(mail.category, ExtensionCategory.services);
    expect(mail.keyAccess(KeyAccessScope(controller: NeoRouterController(), initial: null, onChanged: (_) {}, openSetup: () {})), isNotNull);

    final voice = appExtension('subnautica_voice')!;
    expect(voice.category, ExtensionCategory.localModels);

    final state = ExtensionsState(<String, dynamic>{
      'extensions': <Map<String, dynamic>>[
        <String, dynamic>{'id': 'mail', 'scope': 'personal', 'available': true, 'enabled': true, 'active': true},
        <String, dynamic>{'id': 'subnautica_voice', 'scope': 'server', 'available': true, 'enabled': true, 'active': true},
      ],
    });
    expect(state.isActive('mail'), isTrue);
    expect(state.isActive('subnautica_voice'), isTrue);
    expect(state.isActive('other'), isFalse);
  });

  testWidgets('admin sees Subnautica PDA Voice under Local models and can install a voice', (tester) async {
    await _bigScreen(tester);
    final client = _PdaVoiceExtensionsClient();
    final controller = NeoRouterController(client: client);
    await tester.pumpWidget(_app(controller));
    await tester.pumpAndSettle();

    expect(find.text('Local models'), findsOneWidget);
    expect(find.text('Subnautica PDA Voice'), findsOneWidget);
    await tester.tap(find.byKey(const ValueKey<String>('extension-card-subnautica_voice')));
    await tester.pumpAndSettle();

    expect(find.text('Subnautica PDA (English)'), findsOneWidget);
    expect(find.text('Subnautica PDA (German)'), findsOneWidget);

    await tester.tap(find.byKey(const ValueKey<String>('pdavoice-install-en')));
    await tester.pumpAndSettle();

    expect(client.installedLangs, contains('en'));
    expect(find.byKey(const ValueKey<String>('pdavoice-remove-en')), findsOneWidget);
  });
}

class _PdaVoiceExtensionsClient extends BackendClient {
  final Set<String> installedLangs = <String>{};

  Map<String, dynamic> _extState() => <String, dynamic>{
    'isAdmin': true,
    'extensions': <Map<String, dynamic>>[
      <String, dynamic>{
        'id': 'subnautica_voice',
        'scope': 'server',
        'available': true,
        'enabled': true,
        'active': true,
        'availability': 'everyone',
        'keyAccess': false,
        'canSwitch': true,
        'status': <String, dynamic>{'installed': installedLangs.length, 'voices': installedLangs.toList(), 'downloading': false},
        'teamPermissions': <String>[],
      },
    ],
  };

  Map<String, dynamic> _voiceState() => <String, dynamic>{
    'runtimeReady': installedLangs.isNotEmpty,
    'voices': <Map<String, dynamic>>[
      <String, dynamic>{
        'lang': 'en',
        'modelId': 'pda-en',
        'modelRef': 'subnautica-voice/pda-en',
        'label': 'Subnautica PDA (English)',
        'sizeMb': 63,
        'sampleText': 'Welcome aboard, captain.',
        'state': installedLangs.contains('en') ? 'ready' : 'not_installed',
        'installed': installedLangs.contains('en'),
        'loaded': false,
      },
      <String, dynamic>{
        'lang': 'de',
        'modelId': 'pda-de',
        'modelRef': 'subnautica-voice/pda-de',
        'label': 'Subnautica PDA (German)',
        'sizeMb': 64,
        'sampleText': 'Willkommen an Bord, Captain.',
        'state': installedLangs.contains('de') ? 'ready' : 'not_installed',
        'installed': installedLangs.contains('de'),
        'loaded': false,
      },
    ],
  };

  @override
  Future<Map<String, dynamic>> get(String path) async {
    if (path.endsWith('/extensions')) return _extState();
    if (path.endsWith('/extensions/subnautica_voice/status')) return _voiceState();
    return <String, dynamic>{};
  }

  @override
  Future<Map<String, dynamic>> post(String path, [Object? body]) async {
    if (path.endsWith('/voices/en/install')) installedLangs.add('en');
    if (path.endsWith('/voices/de/install')) installedLangs.add('de');
    return _voiceState();
  }

  @override
  Future<void> delete(String path, [Object? body]) async {
    if (path.endsWith('/voices/en')) installedLangs.remove('en');
    if (path.endsWith('/voices/de')) installedLangs.remove('de');
  }
}
