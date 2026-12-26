import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:neorouter/l10n/gen/app_localizations.dart';
import 'package:neorouter/l10n/gen/app_localizations_en.dart';
import 'package:neorouter/main_controller.dart';
import 'package:neorouter/main_keys_access.dart';
import 'package:neorouter/main_sandboxes.dart';
import 'package:neorouter/main_theme.dart';
import 'package:neorouter/src/backend_client.dart';
import 'package:neorouter/src/models.dart';

class _SandboxClient extends BackendClient {
  String? deletedPath;
  Map<String, Object?>? patchedBody;
  bool stopped = false;
  int maxConcurrent = 3;
  int idleTimeoutSec = 600;

  @override
  Future<Map<String, dynamic>> get(String path) async {
    if (path.endsWith('/sandboxes/overview')) {
      final now = DateTime.now().millisecondsSinceEpoch;
      return <String, dynamic>{
        'next': <String, dynamic>{
          'accountId': 'acc-free',
          'slug': 'freestyle',
          'label': 'Freestyle',
          'providerLabel': 'Freestyle',
          'isFree': true,
          'period': 'monthly',
          'reason': 'renewing monthly free allowance',
        },
        'providers': <Map<String, dynamic>>[
          <String, dynamic>{
            'accountId': 'acc-free',
            'definitionId': 'freestyle',
            'slug': 'freestyle',
            'label': 'Freestyle',
            'providerLabel': 'Freestyle',
            'billingMode': 'free_tier',
            'isFree': true,
            'enabled': true,
            'status': 'healthy',
            'activeCount': stopped ? 0 : 1,
            'maxConcurrent': 10,
            'eligible': true,
            'allowance': <String, dynamic>{
              'metric': 'vcpu_hours',
              'period': 'monthly',
              'total': 200,
              'used': 15.5,
              'remaining': 184.5,
              'remainingRatio': 0.9225,
              'estimatedHours': 92.25,
              'hardStop': true,
              'exhausted': false,
              'note': '200 vCPU-hours free every month.',
            },
          },
          <String, dynamic>{
            'accountId': 'acc-daytona',
            'definitionId': 'daytona',
            'slug': 'daytona',
            'label': 'Daytona',
            'providerLabel': 'Daytona',
            'billingMode': 'free_tier',
            'isFree': true,
            'enabled': true,
            'status': 'healthy',
            'activeCount': 0,
            'maxConcurrent': 10,
            'eligible': true,
            'allowance': <String, dynamic>{
              'metric': 'credit_usd',
              'period': 'one_time',
              'total': 200,
              'used': 150,
              'remaining': 50,
              'remainingRatio': 0.25,
              'source': 'provider',
              'checkedAt': now,
              'estimatedHours': 1500,
              'hardStop': false,
              'exhausted': false,
              'note': 'Includes \$200 one-time free credit.',
            },
          },
        ],
        'running': stopped
            ? <Map<String, dynamic>>[]
            : <Map<String, dynamic>>[
                <String, dynamic>{
                  'id': 'sbx_abc123',
                  'status': 'running',
                  'provider': 'freestyle',
                  'provider_label': 'Freestyle',
                  'key_name': 'Agent key',
                  'vcpus': 2,
                  'memory_mib': 2048,
                  'idle_timeout_seconds': idleTimeoutSec,
                  'created_at': now - 60000,
                  'last_activity_at': now - 60000,
                  'idle_expires_at': now + 540000,
                  'is_free': true,
                  'accrued_vcpu_hours': 0.03,
                  'accrued_cost_usd': 0.0,
                },
              ],
        'rules': <String, dynamic>{
          'maxConcurrent': maxConcurrent,
          'idleTimeoutSec': idleTimeoutSec,
          'maxLifetimeSec': 7200,
        },
      };
    }
    return <String, dynamic>{};
  }

  @override
  Future<void> delete(String path, [Object? body]) async {
    deletedPath = path;
    stopped = true;
  }

  @override
  Future<Map<String, dynamic>> patch(String path, [Object? body]) async {
    patchedBody = Map<String, Object?>.from(body as Map);
    if (patchedBody!['maxConcurrent'] is int) maxConcurrent = patchedBody!['maxConcurrent'] as int;
    if (patchedBody!['idleTimeoutSec'] is int) idleTimeoutSec = patchedBody!['idleTimeoutSec'] as int;
    return <String, dynamic>{
      'rules': <String, dynamic>{
        'maxConcurrent': maxConcurrent,
        'idleTimeoutSec': idleTimeoutSec,
        'maxLifetimeSec': 7200,
      },
    };
  }
}

Widget _app(Widget home) => MaterialApp(
      theme: buildNeoRouterTheme(Brightness.dark),
      locale: const Locale('en'),
      localizationsDelegates: AppL10n.localizationsDelegates,
      supportedLocales: AppL10n.supportedLocales,
      home: home,
    );

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  test('RouterKey defaults allowSandboxes to false and ProviderAccount reads poolShareable', () {
    final legacyKey = RouterKey(<String, dynamic>{'id': 'k1', 'name': 'old', 'prefix': 'nrt_1', 'mode': 'both'});
    expect(legacyKey.allowSandboxes, isFalse);

    final enabledKey = RouterKey(<String, dynamic>{'id': 'k2', 'name': 'new', 'prefix': 'nrt_2', 'mode': 'both', 'allowSandboxes': true});
    expect(enabledKey.allowSandboxes, isTrue);

    final sandboxAccount = ProviderAccount(<String, dynamic>{
      'id': 'a1', 'definitionId': 'freestyle', 'slug': 'freestyle', 'label': 'Freestyle', 'billingMode': 'free_tier', 'poolShareable': false,
    });
    expect(sandboxAccount.poolShareable, isFalse);
  });

  test('buildKeyServices and presets omit disabled services such as weather when off', () {
    final t = AppL10nEn();
    final off = buildKeyServices(t, hasMedia: false, hasSearch: false, hasWeather: false);
    expect(off.map((s) => s.id).toList(), <String>['llm', 'sandbox']);

    final withSearchOnly = buildKeyServices(t, hasMedia: false, hasSearch: true, hasWeather: false);
    expect(withSearchOnly.map((s) => s.id).toList(), <String>['llm', 'search', 'sandbox']);

    final preset = presetServiceAccess(KeyAccessPreset.assistant, hasMedia: false, hasSearch: true, hasWeather: false);
    expect(preset.containsKey('weather'), isFalse);
    expect(preset.containsKey('media'), isFalse);
    expect(preset['search']?.enabled, isTrue);
    expect(preset['sandbox']?.enabled, isFalse);
  });

  testWidgets('SandboxesScreen shows allowances, one-time note, stop action and rules', (tester) async {
    tester.view.physicalSize = const Size(1100, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final client = _SandboxClient();
    final controller = NeoRouterController(client: client);
    await tester.pumpWidget(_app(Scaffold(body: SandboxesScreen(controller: controller))));
    await tester.pumpAndSettle();

    expect(find.text('Freestyle'), findsWidgets);
    expect(find.text('Daytona'), findsOneWidget);
    expect(find.text('Resets monthly'), findsWidgets);
    expect(find.text('One-time credit'), findsOneWidget);
    expect(find.text('Includes \$200 one-time free credit.'), findsOneWidget);
    expect(find.text('sbx_abc123'), findsOneWidget);

    // Figures say whether the provider reported them or they are estimates.
    expect(find.text('Reported by Daytona, just now'), findsOneWidget);
    expect(find.text('\$50.00 / \$200.00 left'), findsOneWidget);
    expect(find.text('Estimated from the sandboxes started here'), findsOneWidget);

    // Stop the running sandbox.
    await tester.tap(find.widgetWithText(OutlinedButton, 'Stop'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Stop'));
    await tester.pumpAndSettle();
    expect(client.deletedPath, '/api/v1/sandboxes/sbx_abc123');
    expect(find.text('No sandboxes are running right now.'), findsOneWidget);

    // Update idle timeout rule.
    await tester.tap(find.text('15 min'));
    await tester.pumpAndSettle();
    expect(client.patchedBody?['idleTimeoutSec'], 900);

    await tester.runAsync(() => GoogleFonts.pendingFonts());
    await tester.pump();
  });
}
