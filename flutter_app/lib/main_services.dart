import 'package:material_ui/material_ui.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';

/// Something NeoRouter routes between providers, as the menu, the connections
/// and the key form group it. The id is also the provider category and the kind
/// it stands for; every other kind belongs to [kModelsService].
class ServiceInfo {
  const ServiceInfo(this.id, this.icon, this.page);

  final String id;
  final IconData icon;
  final AppPage page;

  String label(AppL10n t) => switch (id) {
    'search' => t.capSearch,
    'weather' => t.capWeather,
    'sandbox' => t.navSandboxes,
    _ => t.navModels,
  };

  String hint(AppL10n t) => switch (id) {
    'search' => t.serviceSearchHint,
    'weather' => t.serviceWeatherHint,
    'sandbox' => t.sandboxesDescription,
    _ => t.serviceModelsHint,
  };
}

const ServiceInfo kModelsService = ServiceInfo('models', Icons.chat_bubble_outline_rounded, AppPage.models);

const List<ServiceInfo> kServices = <ServiceInfo>[
  kModelsService,
  ServiceInfo('search', Icons.travel_explore_outlined, AppPage.search),
  ServiceInfo('weather', Icons.wb_sunny_outlined, AppPage.weather),
  ServiceInfo('sandbox', Icons.terminal_rounded, AppPage.sandboxes),
];

/// The service a kind of model or a provider category belongs to.
ServiceInfo serviceOf(String? kindOrCategory) => kServices.firstWhere((item) => item.id == kindOrCategory, orElse: () => kModelsService);

ServiceInfo servicePage(AppPage page) => kServices.firstWhere((item) => item.page == page, orElse: () => kModelsService);

/// The pages behind "Models", in tab order.
const List<AppPage> kModelPages = <AppPage>[AppPage.models, AppPage.routing, AppPage.groups, AppPage.benchmarks];

/// The tabs that join the pages behind "Models", or null when the person may
/// open only one of them.
Widget? modelPageTabs(BuildContext context, NeoRouterController controller, AppPage page) {
  final t = AppL10n.of(context);
  final open = kModelPages.where(controller.canOpen).toList();
  if (open.length < 2) return null;
  return PageTabs<AppPage>(
    tabs: <({AppPage value, String label, int? count})>[
      for (final item in open)
        (
          value: item,
          label: switch (item) {
            AppPage.routing => t.navRouting,
            AppPage.groups => t.navGroups,
            AppPage.benchmarks => t.discoveryBenchmarks,
            _ => t.modelsTabAll,
          },
          count: null,
        ),
    ],
    selected: page,
    onChanged: controller.go,
  );
}
