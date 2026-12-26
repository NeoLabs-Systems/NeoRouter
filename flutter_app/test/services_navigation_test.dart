import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_keys.dart';
import 'package:neorouter/main_model_selection.dart';
import 'package:neorouter/main_models.dart';
import 'package:neorouter/main_navigation.dart';
import 'package:neorouter/main_providers.dart';
import 'package:neorouter/main_services.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';
import 'package:neorouter/src/models.dart';

class _Client extends BackendClient {
  final List<Map<String, dynamic>> savedKeys = <Map<String, dynamic>>[];
  List<String> allowed = <String>[];

  static Map<String, dynamic> _account(String id, String name, String category) => <String, dynamic>{
    'id': id,
    'slug': id,
    'label': name,
    'definitionId': id,
    'providerName': name,
    'category': category,
    'enabled': true,
    'status': 'healthy',
    'billingMode': 'free_tier',
  };

  static Map<String, dynamic> _definition(String id, String name, String category) => <String, dynamic>{
    'id': id,
    'label': name,
    'category': category,
    'description': 'About $name',
    'billing': <String, dynamic>{'freeTierAvailable': category == 'free'},
  };

  @override
  Future<Map<String, dynamic>> get(String path) async {
    final url = Uri.parse(path);
    return switch (url.path) {
      '/api/v1/models/capabilities' => <String, dynamic>{
        'capabilities': <Map<String, dynamic>>[
          <String, dynamic>{'id': 'chat', 'total': 30, 'free': 10, 'routable': true},
          <String, dynamic>{'id': 'image', 'total': 5, 'free': 1, 'routable': true},
          <String, dynamic>{'id': 'search', 'total': 1, 'free': 1, 'routable': true},
        ],
      },
      '/api/v1/providers/accounts' => <String, dynamic>{
        'accounts': <Map<String, dynamic>>[_account('groq', 'Groq', 'free'), _account('mistral', 'Mistral', 'paid'), _account('tavily', 'Tavily', 'search')],
      },
      '/api/v1/providers/definitions' => <String, dynamic>{
        'definitions': <Map<String, dynamic>>[
          _definition('groq', 'Groq', 'free'),
          _definition('zeta', 'Zeta', 'paid'),
          _definition('cerebras', 'Cerebras', 'free'),
          _definition('tavily', 'Tavily', 'search'),
          _definition('exa', 'Exa', 'search'),
          <String, dynamic>{
            ..._definition('modal_sandbox', 'Modal Sandboxes', 'sandbox'),
            'keyLabel': 'Token secret',
            'fields': <Map<String, dynamic>>[
              <String, dynamic>{'key': 'tokenId', 'label': 'Token ID'},
            ],
          },
        ],
      },
      '/api/v1/models' => <String, dynamic>{'models': <Object>[]},
      '/api/v1/keys' => <String, dynamic>{
        'keys': <Map<String, dynamic>>[
          <String, dynamic>{'id': 'k1', 'name': 'Laptop', 'prefix': 'nr_abc', 'mode': 'free_only', 'allowFree': true, 'allowPlan': true, 'allowPaid': false, 'allowedModels': allowed},
        ],
      },
      _ => <String, dynamic>{'profiles': <Object>[], 'groups': <Object>[], 'presets': <Object>[]},
    };
  }

  @override
  Future<Map<String, dynamic>> patch(String path, Object body) async {
    savedKeys.add(Map<String, dynamic>.from(body as Map));
    return <String, dynamic>{
      'key': <String, dynamic>{'id': 'k1', 'name': 'Laptop', 'prefix': 'nr_abc', 'mode': 'free_only'},
    };
  }
}

ExtensionsState _extensions(List<String> active) => ExtensionsState(<String, dynamic>{
  'loaded': true,
  'extensions': <Map<String, dynamic>>[
    for (final id in active) <String, dynamic>{'id': id, 'scope': 'personal', 'available': true, 'enabled': true, 'active': true},
  ],
});

Future<void> _pump(WidgetTester tester, Widget child) async {
  tester.view.physicalSize = const Size(1280, 1800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNeoRouterTheme(Brightness.dark),
      locale: const Locale('en'),
      localizationsDelegates: AppL10n.localizationsDelegates,
      supportedLocales: AppL10n.supportedLocales,
      home: Scaffold(body: child),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  Future<List<NavGroup>> groups(WidgetTester tester, NeoRouterController controller) async {
    late List<NavGroup> found;
    await _pump(tester, Builder(builder: (context) {
      found = navigationGroups(context, controller);
      return const SizedBox.shrink();
    }));
    return found;
  }

  testWidgets('every page can be reached from the menu', (tester) async {
    final controller = NeoRouterController(client: _Client())..user = AppUser(<String, dynamic>{'id': 'u', 'username': 'ada', 'role': 'admin'});
    addTearDown(controller.dispose);
    final menu = await groups(tester, controller);
    expect(menu.map((group) => group.label), <String>['Overview', 'Services', 'Connections', 'Access', 'Extensions', 'Admin']);
    for (final page in AppPage.values.where((page) => page != AppPage.settings)) {
      expect(menu.where((group) => group.contains(page)), hasLength(1), reason: page.name);
    }
  });

  testWidgets('Weather, Benchmarks and Sandboxes follow their extensions', (tester) async {
    final controller = NeoRouterController(client: _Client())..extensions = _extensions(<String>[]);
    addTearDown(controller.dispose);
    expect(controller.canOpen(AppPage.weather), isFalse);
    expect(controller.canOpen(AppPage.benchmarks), isFalse);
    expect(controller.canOpen(AppPage.sandboxes), isFalse);
    final menuOff = await groups(tester, controller);
    expect(menuOff[1].items.map((item) => item.label), <String>['Models', 'Web search']);
    expect(menuOff[2].items, hasLength(1));
    controller.extensions = _extensions(<String>['weather', 'benchmarks', 'sandboxes']);
    expect(controller.canOpen(AppPage.sandboxes), isTrue);
    expect((await groups(tester, controller))[1].items.map((item) => item.label), <String>['Models', 'Web search', 'Weather', 'Sandboxes']);
  });

  testWidgets('a member who may only see routing still reaches it', (tester) async {
    final controller = NeoRouterController(client: _Client())
      ..spaceOwnerId = 'owner'
      ..team = TeamSummary(<String, dynamic>{
        'memberOf': <String, dynamic>{
          'owner': <String, dynamic>{'id': 'owner', 'username': 'bo'},
          'permissions': <String>['routing.view'],
        },
      });
    addTearDown(controller.dispose);
    final menu = await groups(tester, controller);
    expect(menu, hasLength(1));
    expect(menu.single.items.single.page, AppPage.routing);
    expect(menu.single.contains(AppPage.groups), isTrue);
  });

  testWidgets('search engines have their own page, apart from the models', (tester) async {
    final controller = NeoRouterController(client: _Client());
    addTearDown(controller.dispose);
    await _pump(tester, ModelsScreen(controller: controller));
    expect(find.text('Images'), findsOneWidget);
    expect(find.text('Web search'), findsNothing);
    await tester.tap(find.text('Smart routing'));
    expect(controller.page, AppPage.routing);

    await _pump(tester, ModelsScreen(key: UniqueKey(), controller: controller, service: serviceOf('search')));
    expect(find.text('Web search'), findsOneWidget);
    expect(find.text("Web search isn't set up yet"), findsOneWidget);
    expect(find.text('Smart routing'), findsNothing);
  });

  testWidgets('Connections filters by service and suggests what is missing', (tester) async {
    final controller = NeoRouterController(client: _Client());
    addTearDown(controller.dispose);
    await _pump(tester, ProvidersScreen(controller: controller));
    expect(find.text('Groq'), findsOneWidget);
    expect(tester.getTopLeft(find.text('Cerebras')).dy, lessThan(tester.getTopLeft(find.text('Zeta')).dy));
    await tester.tap(find.widgetWithText(ChoiceChip, 'Web search'));
    await tester.pumpAndSettle();
    expect(find.text('Groq'), findsNothing);
    expect(find.text('Cerebras'), findsNothing);
    expect(find.text('Tavily'), findsOneWidget);
    expect(find.text('Exa'), findsOneWidget);
  });

  testWidgets('a provider with an ID and a secret asks for both, ID first', (tester) async {
    final client = _Client();
    final controller = NeoRouterController(client: client);
    addTearDown(controller.dispose);
    await _pump(tester, Builder(builder: (context) => TextButton(onPressed: () => showAddProviderDialog(context, controller, initialSandboxes: true), child: const Text('Open'))));
    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Modal Sandboxes'));
    await tester.pumpAndSettle();
    final id = find.widgetWithText(TextField, 'Token ID');
    final secret = find.widgetWithText(TextField, 'Token secret');
    expect(tester.getTopLeft(id).dy, lessThan(tester.getTopLeft(secret).dy));
    expect(tester.widget<TextField>(id).obscureText, isFalse);
    expect(tester.widget<TextField>(secret).obscureText, isTrue);
    expect(find.text('API key'), findsNothing);
  });

  testWidgets('switching a service off for a key saves the other kinds only', (tester) async {
    final client = _Client();
    final controller = NeoRouterController(client: client);
    addTearDown(controller.dispose);
    await _pump(tester, KeysScreen(controller: controller));
    await tester.tap(find.byType(PopupMenuButton<String>).last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Edit').last);
    await tester.pumpAndSettle();
    expect(find.text('Services & billing'), findsOneWidget);
    await tester.tap(find.text('Web search'));
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.text('Save'));
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(client.savedKeys.single['allowedModels'], <String>['kind:chat', 'kind:image']);
    expect(find.text('Services & billing'), findsNothing);
  });

  testWidgets('a key without models can still be limited to single search engines', (tester) async {
    final client = _Client()..allowed = <String>['kind:search', 'tavily/search'];
    final controller = NeoRouterController(client: client);
    addTearDown(controller.dispose);
    await _pump(tester, KeysScreen(controller: controller));
    await tester.tap(find.byType(PopupMenuButton<String>).last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Edit').last);
    await tester.pumpAndSettle();
    expect(find.byType(ModelSelectionField), findsOneWidget);
    await tester.tap(find.text('LLM models'));
    await tester.pumpAndSettle();
    expect(find.byType(ModelSelectionField), findsOneWidget);
  });

  testWidgets('saving a key unchanged leaves its rights as they were', (tester) async {
    final client = _Client()..allowed = <String>['kind:chat', 'kind:video', 'auto:fast'];
    final controller = NeoRouterController(client: client);
    addTearDown(controller.dispose);
    await _pump(tester, KeysScreen(controller: controller));
    await tester.tap(find.byType(PopupMenuButton<String>).last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Edit').last);
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.text('Save'));
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(client.savedKeys.single['allowedModels'], unorderedEquals(<String>['kind:chat', 'kind:video', 'auto:fast']));
  });
}
