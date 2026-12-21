import 'package:material_ui/material_ui.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/models.dart';

/// The censorship levels, from most guarded to least.
const List<String> kCensorshipLevels = <String>['strict', 'standard', 'relaxed', 'uncensored'];

/// A censorship level in words.
String censorshipLevelLabel(AppL10n t, String level) => switch (level) {
  'strict' => t.censorshipStrict,
  'relaxed' => t.censorshipRelaxed,
  'uncensored' => t.censorshipUncensored,
  _ => t.censorshipStandard,
};

/// A model's censorship level with where it came from, for its details.
String censorshipSummaryLine(AppL10n t, CatalogModel model) => censorshipLine(t, model.censorshipLevel, model.censorshipSource);

/// A censorship level with where it came from (manual, provider_listing,
/// name or guess).
String censorshipLine(AppL10n t, String levelValue, String source) {
  final level = censorshipLevelLabel(t, levelValue);
  return switch (source) {
    'manual' => t.censorshipFromManual(level),
    'provider_listing' => t.censorshipFromListing(level),
    'name' => t.censorshipFromName(level),
    _ => t.censorshipGuess(level),
  };
}

/// The key's allowed censorship range: a lowest and a highest level, each
/// open by default.
class CensorshipRangeFields extends StatelessWidget {
  const CensorshipRangeFields({super.key, required this.min, required this.max, required this.onMin, required this.onMax});

  final String? min;
  final String? max;
  final ValueChanged<String?> onMin;
  final ValueChanged<String?> onMax;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final minRank = min == null ? 0 : kCensorshipLevels.indexOf(min!);
    final maxRank = max == null ? kCensorshipLevels.length - 1 : kCensorshipLevels.indexOf(max!);
    Widget dropdown(String label, String? value, ValueChanged<String?> onChanged, bool Function(int rank) allowed) {
      return DropdownButtonFormField<String?>(
        initialValue: value,
        isExpanded: true,
        decoration: InputDecoration(labelText: label),
        items: <DropdownMenuItem<String?>>[
          DropdownMenuItem<String?>(value: null, child: Text(t.keyCensorshipAny)),
          for (final (rank, level) in kCensorshipLevels.indexed)
            if (allowed(rank) || level == value) DropdownMenuItem<String?>(value: level, child: Text(censorshipLevelLabel(t, level), overflow: TextOverflow.ellipsis)),
        ],
        onChanged: onChanged,
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Row(
          children: <Widget>[
            Expanded(child: dropdown(t.keyCensorshipMin, min, onMin, (rank) => rank <= maxRank)),
            const SizedBox(width: AppSpacing.sm),
            Expanded(child: dropdown(t.keyCensorshipMax, max, onMax, (rank) => rank >= minRank)),
          ],
        ),
        const SizedBox(height: 5),
        Text(t.keyCensorshipHint, style: TextStyle(fontSize: 12, color: palette.textMuted, height: 1.4)),
      ],
    );
  }
}
