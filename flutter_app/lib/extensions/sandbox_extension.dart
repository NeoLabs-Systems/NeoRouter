import 'package:material_ui/material_ui.dart';

import '../l10n/gen/app_localizations.dart';
import '../main_controller.dart';
import '../main_shared.dart';
import '../src/models.dart';
import 'app_extension.dart';

/// Optional Cloud Sandboxes extension: routes isolated remote sandboxes over
/// HTTP and MCP across connected sandbox providers with Smart Auto-Stop.
class SandboxExtension extends AppExtension {
  const SandboxExtension();

  @override
  String get id => 'sandboxes';

  @override
  ExtensionCategory get category => ExtensionCategory.services;

  @override
  IconData get icon => Icons.terminal_rounded;

  @override
  Color get tint => const Color(0xFF3E8E6E);

  @override
  String title(AppL10n t) => t.navSandboxes;

  @override
  String summary(AppL10n t) => t.extSandboxesSummary;

  @override
  String? status(AppL10n t, ExtensionInfo info) {
    final running = (info.status['running'] as num?)?.toInt() ?? 0;
    return running > 0 ? t.extSandboxesRunning('$running') : null;
  }

  @override
  List<(String, String)> teamPermissions(AppL10n t) => <(String, String)>[
    ('sandboxes.view', t.permView),
    ('sandboxes.manage', t.permSandboxesManage),
  ];

  @override
  Widget? panel(BuildContext context, NeoRouterController controller, ExtensionInfo info) {
    if (!controller.canOpen(AppPage.sandboxes) && !controller.canOpen(AppPage.providers)) return null;
    final t = AppL10n.of(context);
    return SettingsCardList(
      children: <Widget>[
        if (controller.canOpen(AppPage.sandboxes))
          SettingsRow(
            label: t.navSandboxes,
            description: t.sandboxesDescription,
            control: TextButton(
              onPressed: () {
                Navigator.of(context).pop();
                controller.go(AppPage.sandboxes);
              },
              child: Text(t.extSandboxesOpen),
            ),
          ),
        if (controller.canOpen(AppPage.providers))
          SettingsRow(
            label: t.sandboxesProvidersTitle,
            description: t.sandboxesEmptyMessage,
            control: TextButton(
              onPressed: () {
                Navigator.of(context).pop();
                controller.go(AppPage.providers);
              },
              child: Text(t.navProviders),
            ),
          ),
      ],
    );
  }
}
