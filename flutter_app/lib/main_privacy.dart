import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_censorship.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/models.dart';

/// Color for a 0–10 privacy score (null = unknown / treated as 0).
Color privacyScoreColor(NeoRouterPalette palette, int? score) {
  if (score == null) return palette.textMuted;
  if (score >= 8) return palette.success;
  if (score >= 5) return palette.accent;
  if (score >= 1) return palette.warning;
  return palette.error;
}

/// Distinct icon per privacy tier so meaning is clear even without color.
IconData privacyScoreIcon(int? score) {
  if (score == null) return Icons.shield_outlined;
  if (score >= 10) return Icons.lock_outline_rounded;
  if (score >= 8) return Icons.verified_user_outlined;
  if (score >= 5) return Icons.shield_outlined;
  if (score >= 1) return Icons.gpp_maybe_outlined;
  return Icons.gpp_bad_outlined;
}

String privacySourceLabel(AppL10n t, String source) => switch (source) {
  'local' => t.privacySourceLocal,
  'manual' => t.privacySourceManual,
  'account_override' => t.privacySourceAccountOverride,
  'provider_api' => t.privacySourceProviderApi,
  'openrouter_zdr' => t.privacySourceOpenRouterZdr,
  'provider_policy' => t.privacySourceProviderPolicy,
  'per_model' => t.privacySourcePerModel,
  'pool' => t.privacySourcePool,
  _ => t.privacySourceUnknown,
};

String privacyRetentionLabel(AppL10n t, PrivacyScoreInfo info) => switch (info.retention) {
  'zero' => t.privacyRetentionZero,
  'safety' => t.privacyRetentionSafety,
  'bounded' => info.retentionDays != null ? t.privacyRetentionDays('${info.retentionDays}') : t.privacyRetentionBounded,
  _ => t.privacyRetentionUnknown,
};

String privacyModelLabel(AppL10n t, String value) => switch (value) {
  'local' => t.privacyModelLocal,
  'zdr' => t.privacyModelZdr,
  'bounded' => t.privacyModelBounded,
  'no_training' => t.privacyModelNoTraining,
  'trains' => t.privacyModelTrains,
  'unknown' => t.privacyModelUnknown,
  _ => t.privacyModelAuto,
};

int? _presetPreviewScore(String preset) => switch (preset) {
  'local' => 10,
  'zdr' => 9,
  'bounded' => 6,
  'no_training' => 4,
  'trains' => 0,
  _ => null,
};

const List<String> kPrivacyModelPresets = <String>['', 'local', 'zdr', 'bounded', 'no_training', 'trains', 'unknown'];

/// Compact one-line summary for tooltips and model detail fact rows.
String privacySummaryLine(AppL10n t, PrivacyScoreInfo info) {
  if (info.perModel && info.score == null) {
    return t.privacySourcePerModel;
  }
  final parts = <String>[
    info.score != null ? '${info.score}/10' : t.privacyUnknown,
    if (info.local) t.privacyGateLocal
    else ...<String>[
      if (info.noTraining == true) t.privacyGateNoTraining else if (info.noTraining == false) t.privacyGateMayTrain,
      if (info.retention != 'unknown') privacyRetentionLabel(t, info),
    ],
  ];
  return parts.join(' · ');
}

/// Compact shield badge showing "8/10", "Per model" (neutral, no downvote),
/// or "—" when unknown. Tapping opens the full logic-gate breakdown dialog when
/// [title] is provided. For a model, [censorship] adds its censorship level
/// after a divider: "8/10 | Relaxed".
class PrivacyScoreBadge extends StatelessWidget {
  const PrivacyScoreBadge({super.key, required this.privacy, this.title, this.compact = false, this.censorship, this.censorshipSource = 'guess'});

  final PrivacyScoreInfo? privacy;
  final String? title;
  final bool compact;
  /// The model's censorship level (strict, standard, relaxed, uncensored);
  /// null leaves it out.
  final String? censorship;
  /// Where the level came from; a guess is drawn quieter.
  final String censorshipSource;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final isPerModel = privacy != null && privacy!.perModel && privacy!.score == null;
    final score = privacy?.score;
    final color = isPerModel ? palette.textSoft : privacyScoreColor(palette, score);
    final bgColor = isPerModel ? palette.surfaceRaised : color.withValues(alpha: 0.11);
    final borderColor = isPerModel ? palette.borderStrong : color.withValues(alpha: 0.32);
    final icon = isPerModel ? Icons.layers_outlined : privacyScoreIcon(score);
    final text = isPerModel
        ? t.privacyPerModel
        : score != null
        ? '$score/10'
        : '—';
    final privacyTooltip = privacy == null
        ? '${t.privacyScore}: ${t.privacyUnknown}'
        : '${t.privacyScore}: ${privacySummaryLine(t, privacy!)}${title != null ? ' (${t.privacyTapForDetails})' : ''}';
    final tooltip = censorship == null ? privacyTooltip : '$privacyTooltip\n${t.censorshipTitle}: ${censorshipLine(t, censorship!, censorshipSource)}';
    final fontSize = compact ? 11.5 : 12.0;
    final pill = Container(
      padding: EdgeInsets.symmetric(horizontal: compact ? 7 : 9, vertical: compact ? 3 : 4),
      decoration: BoxDecoration(
        color: bgColor,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: borderColor),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Icon(icon, size: compact ? 12 : 13, color: color),
          const SizedBox(width: 4),
          Text(
            text,
            style: TextStyle(
              fontSize: fontSize,
              fontWeight: FontWeight.w600,
              color: color,
              fontFeatures: const <FontFeature>[FontFeature.tabularFigures()],
            ),
          ),
          if (censorship != null) ...<Widget>[
            Text('  |  ', style: TextStyle(fontSize: fontSize, color: borderColor)),
            Text(
              censorshipLevelLabel(t, censorship!),
              style: TextStyle(
                fontSize: fontSize,
                fontWeight: censorshipSource == 'guess' ? FontWeight.w500 : FontWeight.w600,
                color: censorshipSource == 'guess' ? palette.textMuted : palette.textSoft,
              ),
            ),
          ],
        ],
      ),
    );
    if (title == null || privacy == null) {
      return Tooltip(message: tooltip, child: pill);
    }
    return Tooltip(
      message: tooltip,
      child: InkWell(
        borderRadius: BorderRadius.circular(999),
        onTap: () => showPrivacyBreakdownDialog(context, title: title!, privacy: privacy!),
        child: pill,
      ),
    );
  }
}

/// Column widget aligned beside ScoreMeter (Intelligence / Speed / Reliability)
/// on wide model rows.
class PrivacyMeter extends StatelessWidget {
  const PrivacyMeter({super.key, required this.privacy, required this.title, this.censorship, this.censorshipSource = 'guess'});

  final PrivacyScoreInfo privacy;
  final String title;
  final String? censorship;
  final String censorshipSource;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Text(censorship == null ? t.privacyLabelShort : t.privacyCensorshipLabelShort, style: TextStyle(color: palette.textMuted, fontSize: 12)),
        const SizedBox(height: 3),
        PrivacyScoreBadge(privacy: privacy, title: title, compact: true, censorship: censorship, censorshipSource: censorshipSource),
      ],
    );
  }
}

/// Tinted shield pill shown on API key cards when minPrivacyScore is active.
class KeyMinPrivacyPill extends StatelessWidget {
  const KeyMinPrivacyPill({super.key, required this.score});

  final int score;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final color = privacyScoreColor(palette, score);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.11),
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: color.withValues(alpha: 0.32)),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Icon(privacyScoreIcon(score), size: 12, color: color),
          const SizedBox(width: 4),
          Text(
            t.keyMinPrivacyBadge('$score'),
            style: TextStyle(fontSize: 11, fontWeight: FontWeight.w600, color: color),
          ),
        ],
      ),
    );
  }
}

enum _GateState { pass, warn, fail, unknown }

/// Dialog showing the visual 0–10 score bar and logic-gate checklist behind a
/// provider or model's privacy score.
Future<void> showPrivacyBreakdownDialog(BuildContext context, {required String title, required PrivacyScoreInfo privacy}) {
  return showDialog<void>(
    context: context,
    builder: (context) {
      final t = AppL10n.of(context);
      final palette = neoRouterPaletteOf(context);
      final isPerModel = privacy.perModel && privacy.score == null;
      final score = privacy.score;
      final color = isPerModel ? palette.textSoft : privacyScoreColor(palette, score);
      final effective = privacy.effectiveScore;

      final trainingState = switch (privacy.noTraining) {
        true => _GateState.pass,
        false => _GateState.fail,
        null => _GateState.unknown,
      };
      final retentionState = switch (privacy.retention) {
        'zero' => _GateState.pass,
        'safety' || 'bounded' => _GateState.warn,
        _ => _GateState.unknown,
      };
      final routeState = privacy.directProvider ? _GateState.pass : _GateState.warn;

      final gates = <(_GateState, String, String)>[
        if (!isPerModel) ...<(_GateState, String, String)>[
          if (privacy.local) (_GateState.pass, t.privacyGateLocal, t.privacySourceLocal),
          (
            trainingState,
            t.privacyGateTraining,
            switch (privacy.noTraining) {
              true => t.privacyGateNoTraining,
              false => t.privacyGateMayTrain,
              null => t.privacyUnknown,
            },
          ),
          (retentionState, t.privacyGateRetention, privacyRetentionLabel(t, privacy)),
          (routeState, t.privacyGateRoute, privacy.directProvider ? t.privacyRouteDirect : t.privacyRouteIntermediary),
          if (privacy.compliance.isNotEmpty) (_GateState.pass, t.privacyGateCompliance, privacy.compliance.map((c) => c.toUpperCase()).join(', ')),
        ],
      ];

      (IconData, Color) iconFor(_GateState state) => switch (state) {
        _GateState.pass => (Icons.check_circle_outline_rounded, palette.success),
        _GateState.warn => (Icons.info_outline_rounded, palette.accent),
        _GateState.fail => (Icons.cancel_outlined, palette.error),
        _GateState.unknown => (Icons.help_outline_rounded, palette.textMuted),
      };

      return AlertDialog(
        title: Row(
          children: <Widget>[
            Icon(isPerModel ? Icons.layers_outlined : privacyScoreIcon(score), color: color, size: 22),
            const SizedBox(width: 10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(t.privacyBreakdownTitle),
                  Text(title, style: TextStyle(fontSize: 13, color: palette.textMuted, fontWeight: FontWeight.normal)),
                ],
              ),
            ),
            PrivacyScoreBadge(privacy: privacy),
          ],
        ),
        content: SizedBox(
          width: 460,
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                if (!isPerModel) ...<Widget>[
                  // Visual 0–10 progress meter.
                  Row(
                    children: <Widget>[
                      Expanded(
                        child: ClipRRect(
                          borderRadius: BorderRadius.circular(999),
                          child: LinearProgressIndicator(
                            value: effective / 10,
                            minHeight: 7,
                            backgroundColor: palette.border,
                            valueColor: AlwaysStoppedAnimation<Color>(color),
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Text(
                        privacySourceLabel(t, privacy.source),
                        style: TextStyle(fontSize: 12, color: palette.textMuted),
                      ),
                    ],
                  ),
                  const SizedBox(height: AppSpacing.md),
                ],
                for (final (state, label, value) in gates)
                  Padding(
                    padding: const EdgeInsets.only(bottom: 10),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Padding(
                          padding: const EdgeInsets.only(top: 1),
                          child: Icon(iconFor(state).$1, size: 16, color: iconFor(state).$2),
                        ),
                        const SizedBox(width: 10),
                        SizedBox(
                          width: 135,
                          child: Text(label, style: TextStyle(color: palette.textMuted, fontSize: 13)),
                        ),
                        Expanded(
                          child: Text(value, style: TextStyle(color: palette.text, fontSize: 13, height: 1.4)),
                        ),
                      ],
                    ),
                  ),
                if (privacy.notes != null && privacy.notes!.isNotEmpty) ...<Widget>[
                  const SizedBox(height: AppSpacing.xs),
                  Container(
                    padding: const EdgeInsets.all(10),
                    decoration: BoxDecoration(
                      color: palette.surfaceRaised,
                      borderRadius: BorderRadius.circular(AppRadius.control),
                      border: Border.all(color: palette.border),
                    ),
                    child: Text(privacy.notes!, style: TextStyle(color: palette.textSoft, fontSize: 12.5, height: 1.45)),
                  ),
                ],
                if (privacy.policyUrl != null && privacy.policyUrl!.isNotEmpty) ...<Widget>[
                  const SizedBox(height: AppSpacing.sm),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: TextButton.icon(
                      onPressed: () {
                        final uri = Uri.tryParse(privacy.policyUrl!);
                        if (uri != null) launchUrl(uri, mode: LaunchMode.externalApplication);
                      },
                      icon: const Icon(Icons.open_in_new_rounded, size: 15),
                      label: Text(t.privacyViewPolicy),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
        actions: <Widget>[
          FilledButton(onPressed: () => Navigator.of(context).pop(), child: Text(t.done)),
        ],
      );
    },
  );
}

/// Dropdown for choosing a provider's privacy model preset (custom providers
/// and Advanced options override for all other providers).
class PrivacyModelDropdown extends StatelessWidget {
  const PrivacyModelDropdown({super.key, required this.value, required this.onChanged, this.isCustom = false});

  final String value;
  final ValueChanged<String> onChanged;
  final bool isCustom;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final selected = kPrivacyModelPresets.contains(value) ? value : '';
    return DropdownButtonFormField<String>(
      initialValue: selected,
      isExpanded: true,
      decoration: InputDecoration(
        labelText: t.privacyModelLabel,
        helperText: isCustom ? t.privacyModelCustomHint : null,
        helperMaxLines: 2,
      ),
      items: <DropdownMenuItem<String>>[
        for (final preset in kPrivacyModelPresets)
          if (!(isCustom && preset == 'unknown'))
            DropdownMenuItem<String>(
              value: preset,
              child: Row(
                children: <Widget>[
                  Icon(
                    privacyScoreIcon(_presetPreviewScore(preset)),
                    size: 16,
                    color: privacyScoreColor(palette, _presetPreviewScore(preset)),
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      preset.isEmpty && isCustom ? t.privacyModelUnknown : privacyModelLabel(t, preset),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                ],
              ),
            ),
      ],
      onChanged: (next) => onChanged(next ?? ''),
    );
  }
}

/// Dropdown for choosing a router key's minimum privacy score (null = Any, 1..10)
/// with live contextual explanation of what each threshold enforces.
class MinPrivacyDropdown extends StatelessWidget {
  const MinPrivacyDropdown({super.key, required this.value, required this.onChanged});

  final int? value;
  final ValueChanged<int?> onChanged;

  String _tierLabel(AppL10n t, int score) => switch (score) {
    10 => '10/10 — ${t.privacyGateLocal}',
    8 => '8/10 — ${t.privacyRetentionZero}',
    5 => '5/10 — ${t.privacyRetentionBounded}',
    3 => '3/10 — ${t.privacyGateNoTraining}',
    _ => '$score/10',
  };

  String? _contextHint(AppL10n t, int? score) {
    if (score == null || score <= 0) return null;
    if (score >= 10) return t.keyMinPrivacyHintLocal;
    if (score >= 7) return t.keyMinPrivacyHintZdr;
    if (score >= 3) return t.keyMinPrivacyHintNoTrain;
    return t.keyMinPrivacyHintBasic;
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final hint = _contextHint(t, value);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        DropdownButtonFormField<int?>(
          initialValue: value,
          isExpanded: true,
          decoration: InputDecoration(labelText: t.keyMinPrivacyTitle),
          items: <DropdownMenuItem<int?>>[
            DropdownMenuItem<int?>(
              value: null,
              child: Row(
                children: <Widget>[
                  Icon(Icons.shield_outlined, size: 16, color: palette.textMuted),
                  const SizedBox(width: 8),
                  Expanded(child: Text(t.keyMinPrivacyAny, overflow: TextOverflow.ellipsis)),
                ],
              ),
            ),
            for (var score = 1; score <= 10; score++)
              DropdownMenuItem<int?>(
                value: score,
                child: Row(
                  children: <Widget>[
                    Icon(privacyScoreIcon(score), size: 16, color: privacyScoreColor(palette, score)),
                    const SizedBox(width: 8),
                    Expanded(child: Text(_tierLabel(t, score), overflow: TextOverflow.ellipsis)),
                  ],
                ),
              ),
          ],
          onChanged: onChanged,
        ),
        if (hint != null) ...<Widget>[
          const SizedBox(height: 5),
          Text(hint, style: TextStyle(fontSize: 12, color: palette.textMuted, height: 1.4)),
        ],
      ],
    );
  }
}
