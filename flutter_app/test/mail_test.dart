import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_mail.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';
import 'package:neorouter/src/models.dart';

class _MailClient extends BackendClient {
  String? postedPath;
  Map<String, Object?>? postedBody;

  @override
  Future<Map<String, dynamic>> post(String path, [Object? body]) async {
    postedPath = path;
    postedBody = Map<String, Object?>.from(body as Map);
    if (path.endsWith('/mail/test')) {
      return <String, dynamic>{
        'ok': false,
        'imap': <String, dynamic>{'ok': true},
        'smtp': <String, dynamic>{'ok': false, 'error': 'SMTP login failed'},
      };
    }
    return <String, dynamic>{
      'mailbox': <String, dynamic>{'id': 'mb-1', 'emailAddress': postedBody!['emailAddress']},
    };
  }
}

final _presets = <MailPreset>[
  MailPreset(<String, dynamic>{
    'id': 'gmail', 'name': 'Gmail', 'imapHost': 'imap.gmail.com', 'imapPort': 993, 'imapSecurity': 'tls',
    'smtpHost': 'smtp.gmail.com', 'smtpPort': 465, 'smtpSecurity': 'tls', 'domains': <String>['gmail.com'],
    'appPasswordUrl': 'https://example.test/app-passwords',
  }),
  MailPreset(<String, dynamic>{'id': 'custom', 'name': 'Other', 'imapPort': 993, 'smtpPort': 465, 'domains': <String>[]}),
];

Widget _app(Widget home) => MaterialApp(
  theme: buildNeoRouterTheme(Brightness.dark),
  locale: const Locale('en'),
  localizationsDelegates: AppL10n.localizationsDelegates,
  supportedLocales: AppL10n.supportedLocales,
  home: home,
);

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  testWidgets('the address picks the provider and the servers stay under Advanced', (tester) async {
    tester.view.physicalSize = const Size(900, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    final client = _MailClient();
    String? result;
    await tester.pumpWidget(_app(Builder(
      builder: (context) => Scaffold(
        body: TextButton(
          onPressed: () async => result = await showDialog<String>(
            context: context,
            builder: (_) => MailboxForm(controller: NeoRouterController(client: client), presets: _presets),
          ),
          child: const Text('Open'),
        ),
      ),
    )));
    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();

    expect(find.text('Incoming mail (IMAP)'), findsNothing);
    await tester.enterText(find.byKey(const ValueKey<String>('mail-email')), 'ada@gmail.com');
    await tester.pumpAndSettle();
    expect(find.text('Gmail'), findsWidgets);
    expect(find.text('Gmail needs an app password, not your normal one.'), findsOneWidget);
    expect(find.text('Incoming mail (IMAP)'), findsNothing);

    await tester.enterText(find.byKey(const ValueKey<String>('mail-password')), 'abcd efgh');
    await tester.tap(find.text('Test connection'));
    await tester.pumpAndSettle();
    expect(client.postedPath, '/api/v1/mail/test');
    expect(client.postedBody!['imapHost'], 'imap.gmail.com');
    expect(find.text('Receiving works.'), findsOneWidget);
    expect(find.text('Sending failed: SMTP login failed'), findsOneWidget);

    await tester.tap(find.byKey(const ValueKey<String>('mail-advanced')));
    await tester.pumpAndSettle();
    expect(find.text('Incoming mail (IMAP)'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, 'Add mailbox'));
    await tester.pumpAndSettle();
    expect(client.postedPath, '/api/v1/mail/mailboxes');
    expect(client.postedBody!['preset'], 'gmail');
    expect(client.postedBody!['password'], 'abcd efgh');
    expect(client.postedBody!['smtpPort'], 465);
    expect(result, 'ada@gmail.com was added.');
  });

  testWidgets('an unknown domain asks for the servers before saving', (tester) async {
    tester.view.physicalSize = const Size(900, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    final client = _MailClient();
    await tester.pumpWidget(_app(Scaffold(body: MailboxForm(controller: NeoRouterController(client: client), presets: _presets))));
    await tester.enterText(find.byKey(const ValueKey<String>('mail-email')), 'ada@company.example');
    await tester.enterText(find.byKey(const ValueKey<String>('mail-password')), 'secret');
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Add mailbox'));
    await tester.pumpAndSettle();
    expect(client.postedPath, isNull);
    expect(find.text('Enter the incoming and outgoing servers under Advanced.'), findsOneWidget);
    expect(find.text('Incoming mail (IMAP)'), findsOneWidget);
  });

  testWidgets('key email access: only some mailboxes, each with its own permissions', (tester) async {
    final mailboxes = <Mailbox>[
      Mailbox(<String, dynamic>{'id': 'work', 'name': 'Work', 'emailAddress': 'ada@work.example'}),
      Mailbox(<String, dynamic>{'id': 'home', 'name': 'home@example.test', 'emailAddress': 'home@example.test', 'imapHost': 'imap.example.test'}),
    ];
    var mode = 'none';
    var all = <String>{};
    var grants = <String, Set<String>>{};
    await tester.pumpWidget(_app(Scaffold(
      body: StatefulBuilder(
        builder: (context, setState) => SingleChildScrollView(
          child: KeyMailAccessFields(
            mailboxes: mailboxes,
            mode: mode,
            all: all,
            grants: grants,
            onMode: (value) => setState(() => mode = value),
            onAll: (value) => setState(() => all = value),
            onGrant: (id, value) => setState(() => grants = <String, Set<String>>{...grants, id: value}),
          ),
        ),
      ),
    )));
    expect(find.text("This key can't reach any mailbox."), findsOneWidget);

    await tester.tap(find.text('Only some'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Work'));
    await tester.pumpAndSettle();
    expect(grants['work'], <String>{'read'});

    // Send brings read along; clearing read clears the rest.
    await tester.tap(find.byKey(const ValueKey<String>('mail-perm-send')));
    await tester.pumpAndSettle();
    expect(grants['work'], <String>{'read', 'send'});
    await tester.tap(find.byKey(const ValueKey<String>('mail-perm-read')));
    await tester.pumpAndSettle();
    expect(grants['work'], isEmpty);

    final access = MailAccess(mode: 'selected', mailboxes: <String, Set<String>>{'work': <String>{'send', 'read'}, 'home': <String>{}});
    expect(access.toJson(), <String, Object>{
      'mode': 'selected',
      'mailboxes': <Map<String, Object>>[
        <String, Object>{'id': 'work', 'permissions': <String>['read', 'send']},
      ],
    });
  });

  test('a key reads its mail access', () {
    final key = RouterKey(<String, dynamic>{
      'id': 'k', 'name': 'k', 'prefix': 'nrt_x', 'mode': 'both',
      'access': <String, dynamic>{
        'mail': <String, dynamic>{'mode': 'all', 'permissions': <String>['read', 'delete']},
      },
    });
    expect(key.mailAccess?.mode, 'all');
    expect(key.mailAccess?.permissions, <String>{'read', 'delete'});
    expect(RouterKey(<String, dynamic>{'id': 'k', 'name': 'k', 'prefix': 'p', 'mode': 'both', 'access': <String, dynamic>{}}).mailAccess, isNull);
  });
}
