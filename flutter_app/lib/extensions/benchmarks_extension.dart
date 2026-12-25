import 'package:material_ui/material_ui.dart';

import '../l10n/gen/app_localizations.dart';
import '../main_controller.dart';
import '../src/models.dart';
import 'app_extension.dart';

/// The Benchmarks page: measured model performance, side by side.
class BenchmarksExtension extends AppExtension {
  const BenchmarksExtension();

  @override
  String get id => 'benchmarks';

  @override
  ExtensionCategory get category => ExtensionCategory.services;

  @override
  IconData get icon => Icons.query_stats_outlined;

  @override
  Color get tint => const Color(0xFF9B6BC4);

  @override
  String title(AppL10n t) => t.discoveryBenchmarks;

  @override
  String summary(AppL10n t) => t.extBenchmarksSummary;

  @override
  Widget? panel(BuildContext context, NeoRouterController controller, ExtensionInfo info) {
    if (!controller.canOpen(AppPage.benchmarks)) return null;
    return Align(
      alignment: Alignment.centerLeft,
      child: FilledButton.icon(
        onPressed: () {
          Navigator.of(context).pop();
          controller.go(AppPage.benchmarks);
        },
        icon: const Icon(Icons.query_stats_outlined, size: 18),
        label: Text(AppL10n.of(context).extBenchmarksOpen),
      ),
    );
  }
}
