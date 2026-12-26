import 'package:material_ui/material_ui.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_services.dart';

/// One entry of a sidebar group. [also] are further pages behind it: they
/// open from tabs on the page and keep the entry marked.
class NavItem {
  const NavItem(this.page, this.label, {this.also = const <AppPage>[]});

  final AppPage page;
  final String label;
  final List<AppPage> also;

  bool contains(AppPage target) => page == target || also.contains(target);

  /// This entry with only the pages the person may open, or null.
  NavItem? openIn(NeoRouterController controller) {
    final open = <AppPage>[page, ...also].where(controller.canOpen).toList();
    return open.isEmpty ? null : NavItem(open.first, label, also: open.sublist(1));
  }
}

/// A sidebar group: one button with an icon; groups with several pages
/// expand into a sub-navigation.
class NavGroup {
  const NavGroup(this.label, this.icon, this.items);

  final String label;
  final IconData icon;
  final List<NavItem> items;

  bool contains(AppPage page) => items.any((item) => item.contains(page));
}

/// The sidebar's groups, in order, without the pages the person may not open.
List<NavGroup> navigationGroups(BuildContext context, NeoRouterController controller) {
  final t = AppL10n.of(context);
  final groups = <NavGroup>[
    NavGroup(t.groupOverview, Icons.space_dashboard_outlined, <NavItem>[
      NavItem(AppPage.home, t.navHome),
      NavItem(AppPage.activity, t.navActivity),
      NavItem(AppPage.playground, t.navPlayground),
    ]),
    NavGroup(t.navServices, Icons.widgets_outlined, <NavItem>[
      for (final service in kServices) NavItem(service.page, service.label(t), also: service == kModelsService ? kModelPages.sublist(1) : const <AppPage>[]),
    ]),
    NavGroup(t.navProviders, Icons.power_outlined, <NavItem>[
      NavItem(AppPage.providers, t.navProviders),
      NavItem(AppPage.sandboxes, t.navSandboxes),
    ]),
    NavGroup(t.groupAccess, Icons.key_outlined, <NavItem>[
      NavItem(AppPage.keys, t.navKeys),
      NavItem(AppPage.team, t.navTeam),
    ]),
    NavGroup(t.navExtensions, Icons.extension_outlined, <NavItem>[NavItem(AppPage.extensions, t.navExtensions)]),
    if (controller.user?.isAdmin == true) NavGroup(t.navAdmin, Icons.admin_panel_settings_outlined, <NavItem>[NavItem(AppPage.admin, t.navAdmin)]),
  ];
  // In someone else's space only the pages the owner shared stay visible.
  return <NavGroup>[
    for (final group in groups)
      if (group.items.map((item) => item.openIn(controller)).nonNulls.toList() case final items when items.isNotEmpty) NavGroup(group.label, group.icon, items),
  ];
}
