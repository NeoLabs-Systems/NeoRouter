import 'package:material_ui/material_ui.dart';

import '../l10n/gen/app_localizations.dart';
import '../main_controller.dart';
import '../src/models.dart';
import 'benchmarks_extension.dart';
import 'mail_extension.dart';
import 'privacy_filter_extension.dart';
import 'processing_extensions.dart';
import 'sandbox_extension.dart';
import 'subnautica_voice_extension.dart';
import 'weather_extension.dart';

/// What the app shows for one extension. The server decides whether an
/// extension exists for this person and whether it is on
/// ([ExtensionInfo]); this side only knows how to draw it.
///
/// An extension reaches the rest of the app only through these hooks, so a
/// new one is a new subclass in [appExtensions] and nothing else: no sidebar
/// entry, no page of its own, no field in the key editor written by hand.
abstract class AppExtension {
  const AppExtension();

  /// The server's extension id.
  String get id;

  /// The group it is listed under on the Extensions page.
  ExtensionCategory get category;

  /// The glyph and color of its tile, as the same integration has in NeoAgent.
  IconData get icon;
  Color get tint;
  String title(AppL10n t);

  /// One sentence on what it does, for the card and the top of its panel.
  String summary(AppL10n t);

  /// Short status on the card while it is on ("2 mailboxes").
  String? status(AppL10n t, ExtensionInfo info) => null;

  /// What the person sets up while it is on, inside its panel ("For you").
  Widget? panel(BuildContext context, NeoRouterController controller, ExtensionInfo info) => null;

  /// Settings that hold for everyone on the server, shown to admins under
  /// "For everyone on this server" (server extensions).
  Widget? serverPanel(BuildContext context, NeoRouterController controller, ExtensionInfo info) => null;

  /// The team rights the extension brings, as (right, label) rows.
  List<(String, String)> teamPermissions(AppL10n t) => const <(String, String)>[];

  /// The key editor section title, when keys can hold rights on it.
  String? keySectionTitle(AppL10n t) => null;

  /// The key editor section. It reports the access to save through
  /// [KeyAccessScope.onChanged], and only once it knows enough to say (so a
  /// member who cannot see the extension's data keeps the key's choice).
  Widget? keyAccess(KeyAccessScope scope) => null;
}

/// The groups on the Extensions page, in the order they are listed. A
/// category with nothing in it for this person is not shown.
enum ExtensionCategory {
  /// What happens to a request before it leaves the server.
  requests,

  /// Things to use besides models, such as email and weather.
  services,

  /// Models that run on this server, set up once for everyone.
  localModels;

  String label(AppL10n t) => switch (this) {
    ExtensionCategory.requests => t.extensionCategoryRequests,
    ExtensionCategory.services => t.extensionCategoryServices,
    ExtensionCategory.localModels => t.extensionCategoryLocalModels,
  };
}

/// What a key editor section gets.
class KeyAccessScope {
  const KeyAccessScope({required this.controller, required this.initial, required this.onChanged, required this.openSetup});

  final NeoRouterController controller;

  /// The access the key holds now (the extension's own JSON), or null.
  final Object? initial;

  /// The access to save; null removes it.
  final ValueChanged<Object?> onChanged;

  /// Closes the editor and opens the extension's panel, for "set it up first".
  final VoidCallback openSetup;
}

/// Every extension the app can draw, in the order the page lists them.
const List<AppExtension> appExtensions = <AppExtension>[
  ShieldExtension(),
  CompressionExtension(),
  MailExtension(),
  WeatherExtension(),
  SandboxExtension(),
  BenchmarksExtension(),
  PrivacyFilterExtension(),
  SubnauticaVoiceExtension(),
];

AppExtension? appExtension(String id) => appExtensions.where((item) => item.id == id).firstOrNull;

/// The extensions that are on for the space that is shown, with their UI.
List<(AppExtension, ExtensionInfo)> activeExtensions(NeoRouterController controller) => <(AppExtension, ExtensionInfo)>[
  for (final info in controller.extensions.items)
    if (info.active && appExtension(info.id) != null) (appExtension(info.id)!, info),
];

/// The ids of the extensions that are on for the space that is shown.
Set<String> activeExtensionIds(NeoRouterController controller) => <String>{for (final (extension, _) in activeExtensions(controller)) extension.id};
