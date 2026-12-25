import 'package:material_ui/material_ui.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'main_theme.dart';
import 'src/capabilities.dart';
import 'src/models.dart';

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
    _ => t.navModels,
  };

  String hint(AppL10n t) => switch (id) {
    'search' => t.serviceSearchHint,
    'weather' => t.serviceWeatherHint,
    _ => t.serviceModelsHint,
  };
}

const ServiceInfo kModelsService = ServiceInfo('models', Icons.chat_bubble_outline_rounded, AppPage.models);

const List<ServiceInfo> kServices = <ServiceInfo>[
  kModelsService,
  ServiceInfo('search', Icons.travel_explore_outlined, AppPage.search),
  ServiceInfo('weather', Icons.wb_sunny_outlined, AppPage.weather),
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

/// Every service at a glance: who provides it and whether it works.
class ServicesScreen extends StatefulWidget {
  const ServicesScreen({super.key, required this.controller});

  final NeoRouterController controller;

  @override
  State<ServicesScreen> createState() => _ServicesScreenState();
}

class _ServicesScreenState extends State<ServicesScreen> {
  List<CapabilitySummary> _kinds = <CapabilitySummary>[];
  List<ProviderAccount> _accounts = <ProviderAccount>[];
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    if (!mounted) return;
    setState(() => _error = null);
    try {
      final api = widget.controller.api;
      final results = await Future.wait(<Future<Object>>[api.capabilities(), api.accounts()]);
      if (!mounted) return;
      setState(() {
        _kinds = results[0] as List<CapabilitySummary>;
        _accounts = results[1] as List<ProviderAccount>;
      });
    } catch (error) {
      if (mounted) setState(() => _error = '$error');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final controller = widget.controller;
    return PageScaffold(
      header: ScreenHeader(
        title: t.navServices,
        description: t.servicesDescription,
        trailing: controller.can('providers.manage')
            ? FilledButton.icon(onPressed: () => controller.go(AppPage.providers), icon: const Icon(Icons.add_rounded, size: 18), label: Text(t.addProvider))
            : null,
      ),
      children: <Widget>[
        AsyncBody(
          loading: _loading,
          error: _error,
          onRetry: _load,
          child: SettingsCardList(
            children: <Widget>[
              for (final service in kServices)
                if (controller.canOpen(service.page))
                  _ServiceRow(
                    service: service,
                    accounts: _accounts.where((account) => account.enabled && serviceOf(account.category) == service).toList(),
                    kinds: _kinds.where((kind) => serviceOf(kind.id) == service).toList(),
                    onTap: () => controller.go(service.page),
                  ),
            ],
          ),
        ),
      ],
    );
  }
}

class _ServiceRow extends StatelessWidget {
  const _ServiceRow({required this.service, required this.accounts, required this.kinds, required this.onTap});

  final ServiceInfo service;

  /// The connections that are on and provide this service.
  final List<ProviderAccount> accounts;
  final List<CapabilitySummary> kinds;
  final VoidCallback onTap;

  String _providers(AppL10n t) {
    final names = <String>{for (final account in accounts) account.providerName}.toList();
    return switch (names) {
      [] => t.serviceNoProvider,
      [final only] => only,
      [final first, final second] => t.serviceTwoProviders(first, second),
      [final first, final second, ...final more] => t.serviceMoreProviders(first, second, '${more.length}'),
    };
  }

  String _state(AppL10n t) {
    if (service != kModelsService) return t.serviceReady;
    final total = kinds.fold<int>(0, (sum, kind) => sum + kind.total);
    final free = kinds.fold<int>(0, (sum, kind) => sum + kind.free);
    return t.serviceModelsCount('$total', '$free');
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final problems = accounts.where((account) => account.status == 'invalid' || account.status == 'error').length;
    final name = Row(
      children: <Widget>[
        Icon(service.icon, size: 22, color: palette.textSoft),
        const SizedBox(width: 14),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(service.label(t), style: sectionTitleStyle(palette)),
              const SizedBox(height: 2),
              Text(service.hint(t), style: TextStyle(color: palette.textMuted, fontSize: 12.5)),
            ],
          ),
        ),
      ],
    );
    final providers = Text(_providers(t), style: TextStyle(color: palette.textSoft, fontSize: 13));
    final state = problems > 0
        ? StatusLabel(label: t.serviceProblems('$problems'), tone: PillTone.warning)
        : accounts.isEmpty
        ? const SizedBox.shrink()
        : Text(_state(t), style: TextStyle(color: palette.text, fontSize: 13));
    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 18),
        child: LayoutBuilder(
          builder: (context, constraints) => constraints.maxWidth >= 640
              ? Row(
                  children: <Widget>[
                    Expanded(flex: 5, child: name),
                    const SizedBox(width: 20),
                    Expanded(flex: 4, child: providers),
                    const SizedBox(width: 20),
                    Expanded(flex: 3, child: Align(alignment: Alignment.centerLeft, child: state)),
                  ],
                )
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    name,
                    Padding(
                      padding: const EdgeInsets.only(left: 36, top: 8),
                      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: <Widget>[providers, const SizedBox(height: 4), state]),
                    ),
                  ],
                ),
        ),
      ),
    );
  }
}
