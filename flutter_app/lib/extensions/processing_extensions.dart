import 'package:material_ui/material_ui.dart';

import '../l10n/gen/app_localizations.dart';
import '../main_controller.dart';
import '../main_processing.dart';
import '../src/models.dart';
import 'app_extension.dart';

/// The privacy shield: private values are hidden before a request leaves.
class ShieldExtension extends AppExtension {
  const ShieldExtension();

  @override
  String get id => 'privacy_shield';

  @override
  ExtensionCategory get category => ExtensionCategory.requests;

  @override
  IconData get icon => Icons.shield_outlined;

  @override
  Color get tint => const Color(0xFF4F9D5D);

  @override
  String title(AppL10n t) => t.privacyShield;

  @override
  String summary(AppL10n t) => t.extShieldSummary;

  @override
  Widget? panel(BuildContext context, NeoRouterController controller, ExtensionInfo info) => ShieldPanel(controller: controller);
}

/// Prompt compression: requests get smaller before they are sent.
class CompressionExtension extends AppExtension {
  const CompressionExtension();

  @override
  String get id => 'compression';

  @override
  ExtensionCategory get category => ExtensionCategory.requests;

  @override
  IconData get icon => Icons.compress_rounded;

  @override
  Color get tint => const Color(0xFF6C7BD1);

  @override
  String title(AppL10n t) => t.compressionTitle;

  @override
  String summary(AppL10n t) => t.extCompressionSummary;

  @override
  Widget? panel(BuildContext context, NeoRouterController controller, ExtensionInfo info) => CompressionPanel(controller: controller);
}
