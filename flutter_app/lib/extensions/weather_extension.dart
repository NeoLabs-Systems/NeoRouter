import 'package:material_ui/material_ui.dart';

import '../l10n/gen/app_localizations.dart';
import '../main_controller.dart';
import '../main_shared.dart';
import '../src/models.dart';
import 'app_extension.dart';

/// Weather for keys and the Playground, from the weather services a person
/// connects under Providers.
class WeatherExtension extends AppExtension {
  const WeatherExtension();

  @override
  String get id => 'weather';

  @override
  ExtensionCategory get category => ExtensionCategory.services;

  @override
  IconData get icon => Icons.wb_sunny_outlined;

  @override
  Color get tint => const Color(0xFFD99A2B);

  @override
  String title(AppL10n t) => t.capWeather;

  @override
  String summary(AppL10n t) => t.extWeatherSummary;

  @override
  Widget? panel(BuildContext context, NeoRouterController controller, ExtensionInfo info) {
    if (!controller.canOpen(AppPage.providers)) return null;
    final t = AppL10n.of(context);
    return SettingsCardList(
      children: <Widget>[
        SettingsRow(
          label: t.extWeatherConnect,
          description: t.extWeatherConnectHint,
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
