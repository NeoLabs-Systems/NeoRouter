import 'dart:async';

import 'package:material_ui/material_ui.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_providers.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/backend_client.dart';
import 'src/models.dart';

/// Sandboxes: which provider runs the next sandbox, remaining allowances
/// (monthly free and one-time credit), running instances with stop buttons,
/// and self-learning auto-stop / concurrency safety rules.
class SandboxesScreen extends StatefulWidget {
  const SandboxesScreen({super.key, required this.controller});

  final NeoRouterController controller;

  @override
  State<SandboxesScreen> createState() => _SandboxesScreenState();
}

const List<int> _idlePresets = <int>[300, 600, 900, 1800, 3600];

class _SandboxesScreenState extends State<SandboxesScreen> {
  SandboxOverview? _overview;
  bool _loading = true;
  bool _savingRules = false;
  final Set<String> _stopping = <String>{};
  String? _error;
  Timer? _refreshTimer;

  @override
  void initState() {
    super.initState();
    _load();
    _refreshTimer = Timer.periodic(const Duration(seconds: 15), (_) {
      if (mounted && !_loading) _load(silent: true);
    });
  }

  @override
  void dispose() {
    _refreshTimer?.cancel();
    super.dispose();
  }

  Future<void> _load({bool silent = false}) async {
    if (!silent) setState(() => _error = null);
    try {
      final overview = await widget.controller.api.sandboxOverview();
      if (!mounted) return;
      setState(() => _overview = overview);
    } catch (error) {
      if (!silent && mounted) setState(() => _error = '$error');
    } finally {
      if (!silent && mounted) setState(() => _loading = false);
    }
  }

  Future<void> _connectProvider() async {
    final added = await showAddProviderDialog(context, widget.controller, initialSandboxes: true);
    if (added != null && mounted) {
      showSnack(context, added);
      await _load(silent: true);
    }
  }

  Future<void> _stop(SandboxInstanceInfo instance) async {
    final t = AppL10n.of(context);
    final confirmed = await confirmAction(
      context,
      title: t.sandboxesStopConfirmTitle,
      message: t.sandboxesStopConfirmBody(instance.providerLabel),
      confirmLabel: t.sandboxesStop,
      cancelLabel: t.cancel,
    );
    if (!confirmed || !mounted) return;
    setState(() => _stopping.add(instance.id));
    try {
      await widget.controller.api.stopSandbox(instance.id);
      if (mounted) showSnack(context, t.sandboxesStopped);
      await _load(silent: true);
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _stopping.remove(instance.id));
    }
  }

  Future<void> _updateRules({String? autoStopMode, int? maxConcurrent, int? idleTimeoutSec}) async {
    final t = AppL10n.of(context);
    setState(() => _savingRules = true);
    try {
      await widget.controller.api.updateSandboxRules(<String, Object?>{
        if (autoStopMode != null) 'autoStopMode': autoStopMode,
        if (maxConcurrent != null) 'maxConcurrent': maxConcurrent,
        if (idleTimeoutSec != null) 'idleTimeoutSec': idleTimeoutSec,
      });
      await _load(silent: true);
      if (mounted) showSnack(context, t.sandboxesRulesSaved);
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _savingRules = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final controller = widget.controller;
    final canManage = controller.can('sandboxes.manage');
    final canAddProvider = controller.can('providers.manage');
    final connectButton = canAddProvider
        ? FilledButton.icon(
            onPressed: _connectProvider,
            icon: const Icon(Icons.add_rounded, size: 18),
            label: Text(t.sandboxesConnectProvider),
          )
        : null;
    final overview = _overview;
    final hasProviders = overview != null && overview.providers.isNotEmpty;

    return PageScaffold(
      header: ScreenHeader(
        title: t.sandboxesTitle,
        description: t.sandboxesDescription,
        trailing: Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            IconButton(
              tooltip: t.refresh,
              onPressed: _loading ? null : () => _load(),
              icon: const Icon(Icons.refresh_rounded, size: 20),
            ),
            if (connectButton != null) ...<Widget>[const SizedBox(width: AppSpacing.xs), connectButton],
          ],
        ),
      ),
      children: <Widget>[
        AsyncBody(
          loading: _loading,
          error: _error,
          onRetry: _load,
          child: overview == null || !hasProviders
              ? AppCard(
                  child: EmptyState(
                    icon: Icons.terminal_rounded,
                    title: t.sandboxesEmptyTitle,
                    message: t.sandboxesEmptyMessage,
                    action: connectButton,
                  ),
                )
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: <Widget>[
                    _NextSandboxCard(overview: overview),
                    const SizedBox(height: AppSpacing.lg),
                    _SectionHeading(title: t.sandboxesProvidersTitle, count: overview.providers.length),
                    const SizedBox(height: AppSpacing.sm),
                    SettingsCardList(
                      children: <Widget>[
                        for (final provider in overview.providers) _ProviderAllowanceRow(provider: provider),
                      ],
                    ),
                    const SizedBox(height: AppSpacing.lg),
                    _SectionHeading(
                      title: t.sandboxesRunningTitle,
                      count: overview.running.length,
                      trailing: '${overview.running.length} / ${overview.rules.maxConcurrent}',
                    ),
                    const SizedBox(height: AppSpacing.sm),
                    if (overview.running.isEmpty)
                      AppCard(
                        child: Padding(
                          padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
                          child: Row(
                            children: <Widget>[
                              Icon(Icons.check_circle_outline_rounded, size: 18, color: neoRouterPaletteOf(context).textMuted),
                              const SizedBox(width: AppSpacing.sm),
                              Expanded(
                                child: Text(
                                  t.sandboxesNoneRunning,
                                  style: TextStyle(color: neoRouterPaletteOf(context).textMuted, fontSize: 13.5),
                                ),
                              ),
                            ],
                          ),
                        ),
                      )
                    else
                      SettingsCardList(
                        children: <Widget>[
                          for (final instance in overview.running)
                            _RunningSandboxRow(
                              instance: instance,
                              canManage: canManage,
                              stopping: _stopping.contains(instance.id),
                              onStop: () => _stop(instance),
                            ),
                        ],
                      ),
                    const SizedBox(height: AppSpacing.lg),
                    _SectionHeading(title: t.sandboxesRulesTitle),
                    const SizedBox(height: AppSpacing.sm),
                    _RulesCard(
                      rules: overview.rules,
                      learning: overview.learning,
                      canManage: canManage,
                      saving: _savingRules,
                      onChangeMode: (mode) => _updateRules(autoStopMode: mode),
                      onChangeIdle: (seconds) => _updateRules(idleTimeoutSec: seconds),
                      onChangeMaxConcurrent: (limit) => _updateRules(maxConcurrent: limit),
                    ),
                  ],
                ),
        ),
      ],
    );
  }
}

class _SectionHeading extends StatelessWidget {
  const _SectionHeading({required this.title, this.count, this.trailing});

  final String title;
  final int? count;
  final String? trailing;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    return Row(
      children: <Widget>[
        Text(title, style: sectionTitleStyle(palette).copyWith(fontSize: 14.5)),
        if (count != null) ...<Widget>[
          const SizedBox(width: 8),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
            decoration: BoxDecoration(color: palette.surfaceRaised, borderRadius: BorderRadius.circular(999), border: Border.all(color: palette.border)),
            child: Text('$count', style: TextStyle(fontSize: 11.5, fontWeight: FontWeight.w600, color: palette.textMuted)),
          ),
        ],
        const Spacer(),
        if (trailing != null) Text(trailing!, style: TextStyle(fontSize: 12.5, color: palette.textMuted, fontWeight: FontWeight.w500)),
      ],
    );
  }
}

class _NextSandboxCard extends StatelessWidget {
  const _NextSandboxCard({required this.overview});

  final SandboxOverview overview;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final next = overview.next;
    final hasNext = next != null;
    final activeText = '${overview.running.length} / ${overview.rules.maxConcurrent}';
    return AppCard(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.center,
        children: <Widget>[
          Container(
            width: 40,
            height: 40,
            decoration: BoxDecoration(
              color: (hasNext ? palette.accent : palette.warning).withValues(alpha: 0.14),
              borderRadius: BorderRadius.circular(10),
            ),
            child: Icon(
              hasNext ? Icons.terminal_rounded : Icons.pause_circle_outline_rounded,
              size: 20,
              color: hasNext ? palette.accent : palette.warning,
            ),
          ),
          const SizedBox(width: AppSpacing.md),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  t.sandboxesNextLabel,
                  style: TextStyle(fontSize: 12, fontWeight: FontWeight.w600, color: palette.textMuted),
                ),
                const SizedBox(height: 2),
                Text(
                  hasNext ? next.label : t.sandboxesNoReadyProvider,
                  style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700, color: palette.text),
                ),
                const SizedBox(height: 2),
                Text(
                  hasNext ? _reasonLabel(t, next) : t.sandboxesNoReadyProviderHint,
                  style: TextStyle(fontSize: 12.5, color: palette.textMuted),
                ),
              ],
            ),
          ),
          const SizedBox(width: AppSpacing.md),
          Column(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: <Widget>[
              Text(t.sandboxesActiveSlots, style: TextStyle(fontSize: 11.5, color: palette.textMuted)),
              const SizedBox(height: 2),
              Text(activeText, style: TextStyle(fontSize: 15, fontWeight: FontWeight.w700, color: palette.text)),
            ],
          ),
        ],
      ),
    );
  }

  String _reasonLabel(AppL10n t, SandboxNextProvider next) {
    if (next.period == 'monthly') return t.sandboxesPeriodMonthly;
    if (next.period == 'one_time') return t.sandboxesPeriodOneTime;
    return next.isFree ? t.free : t.kindPaidShort;
  }
}

class _ProviderAllowanceRow extends StatelessWidget {
  const _ProviderAllowanceRow({required this.provider});

  final SandboxProviderStatus provider;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final al = provider.allowance;
    final ratio = al.remainingRatio;
    final barColor = !provider.eligible
        ? palette.textMuted
        : ratio < 0.15
            ? palette.warning
            : palette.accent;
    final periodBadge = al.period == 'one_time'
        ? t.sandboxesPeriodOneTime
        : al.period == 'monthly'
            ? t.sandboxesPeriodMonthly
            : null;
    final allowanceText = _formatAllowance(t, al);
    final sourceText = al.reported
        ? t.sandboxesReportedBy(provider.providerLabel, formatAgo(t, DateTime.fromMillisecondsSinceEpoch(al.checkedAt ?? 0)))
        : al.total > 0
            ? t.sandboxesEstimated
            : null;

    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: AppSpacing.md, vertical: AppSpacing.md),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              Container(
                width: 8,
                height: 8,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: provider.eligible ? palette.success : palette.textMuted,
                ),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Wrap(
                  spacing: 8,
                  runSpacing: 4,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: <Widget>[
                    Text(provider.label, style: TextStyle(fontSize: 14, fontWeight: FontWeight.w600, color: palette.text)),
                    _Pill(label: provider.isFree ? t.free : t.kindPaidShort, tone: provider.isFree ? palette.success : palette.textMuted),
                    if (periodBadge != null) _Pill(label: periodBadge, tone: al.period == 'one_time' ? palette.warning : palette.accent),
                  ],
                ),
              ),
              if (allowanceText.isNotEmpty)
                Text(allowanceText, style: TextStyle(fontSize: 13, fontWeight: FontWeight.w600, color: palette.textSoft)),
            ],
          ),
          if (al.total > 0) ...<Widget>[
            const SizedBox(height: 10),
            ClipRRect(
              borderRadius: BorderRadius.circular(999),
              child: LinearProgressIndicator(
                value: ratio,
                minHeight: 6,
                backgroundColor: palette.border,
                valueColor: AlwaysStoppedAnimation<Color>(barColor),
              ),
            ),
          ],
          if (sourceText != null) ...<Widget>[
            const SizedBox(height: 8),
            Text(sourceText, style: TextStyle(fontSize: 12, color: palette.textMuted)),
          ],
          if (al.note != null && al.note!.isNotEmpty) ...<Widget>[
            SizedBox(height: sourceText == null ? 8 : 2),
            Text(al.note!, style: TextStyle(fontSize: 12, color: palette.textMuted, height: 1.35)),
          ],
        ],
      ),
    );
  }

  String _formatAllowance(AppL10n t, SandboxAllowanceInfo al) {
    if (al.total <= 0) return al.reported ? t.sandboxesLeftBalance(formatUsd(al.remaining)) : '';
    if (al.metric == 'vcpu_hours') {
      return t.sandboxesLeftVcpuHours(al.remaining.toStringAsFixed(1), al.total.toStringAsFixed(0));
    }
    if (al.metric == 'credit_usd') {
      return t.sandboxesLeftCreditUsd(formatUsd(al.remaining), formatUsd(al.total));
    }
    return '';
  }
}

class _RunningSandboxRow extends StatelessWidget {
  const _RunningSandboxRow({
    required this.instance,
    required this.canManage,
    required this.stopping,
    required this.onStop,
  });

  final SandboxInstanceInfo instance;
  final bool canManage;
  final bool stopping;
  final VoidCallback onStop;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final nowMs = DateTime.now().millisecondsSinceEpoch;
    final remSec = ((instance.idleExpiresAt - nowMs) / 1000).ceil().clamp(0, 86400);
    final remMins = (remSec / 60).ceil();
    final memGb = (instance.memoryMib / 1024.0).toStringAsFixed(instance.memoryMib % 1024 == 0 ? 0 : 1);
    final vcpus = instance.vcpus == instance.vcpus.roundToDouble() ? '${instance.vcpus.round()}' : instance.vcpus.toStringAsFixed(1);
    final subtitleParts = <String>[
      if (instance.keyName.isNotEmpty) instance.keyName,
      '$vcpus vCPU · $memGb GB',
      t.sandboxesStopsInMinutes('$remMins'),
      if (instance.autoStopReason.isNotEmpty) instance.autoStopReason,
    ];

    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: AppSpacing.md, vertical: AppSpacing.sm + 2),
      child: Row(
        children: <Widget>[
          Icon(Icons.terminal_rounded, size: 18, color: palette.accent),
          const SizedBox(width: AppSpacing.sm + 2),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Row(
                  children: <Widget>[
                    Text(instance.providerLabel, style: TextStyle(fontSize: 14, fontWeight: FontWeight.w600, color: palette.text)),
                    const SizedBox(width: 8),
                    Flexible(
                      child: Text(
                        instance.id,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(fontSize: 12, color: palette.textMuted, fontFamily: 'monospace'),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 2),
                Text(subtitleParts.join(' · '), style: TextStyle(fontSize: 12.5, color: palette.textMuted)),
              ],
            ),
          ),
          if (canManage) ...<Widget>[
            const SizedBox(width: AppSpacing.sm),
            OutlinedButton.icon(
              onPressed: stopping ? null : onStop,
              icon: stopping
                  ? const SizedBox(width: 14, height: 14, child: CircularProgressIndicator(strokeWidth: 2))
                  : const Icon(Icons.stop_rounded, size: 16),
              label: Text(t.sandboxesStop),
            ),
          ],
        ],
      ),
    );
  }
}

class _RulesCard extends StatelessWidget {
  const _RulesCard({
    required this.rules,
    required this.learning,
    required this.canManage,
    required this.saving,
    required this.onChangeMode,
    required this.onChangeIdle,
    required this.onChangeMaxConcurrent,
  });

  final SandboxRules rules;
  final SandboxLearning learning;
  final bool canManage;
  final bool saving;
  final ValueChanged<String> onChangeMode;
  final ValueChanged<int> onChangeIdle;
  final ValueChanged<int> onChangeMaxConcurrent;

  String _shortDuration(int seconds) {
    if (seconds < 60) return '${seconds}s';
    if (seconds % 60 == 0) return '${seconds ~/ 60}m';
    return '${(seconds / 60).toStringAsFixed(1)}m';
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final isSmart = rules.isSmart;
    return AppCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              Icon(Icons.auto_fix_high_rounded, size: 18, color: isSmart ? palette.accent : palette.textMuted),
              const SizedBox(width: 8),
              Expanded(
                child: Text(t.sandboxesSmartTitle, style: TextStyle(fontSize: 14, fontWeight: FontWeight.w600, color: palette.text)),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(t.sandboxesSmartSubtitle, style: TextStyle(fontSize: 12, color: palette.textMuted, height: 1.35)),
          const SizedBox(height: AppSpacing.sm),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: <Widget>[
              ChoiceChip(
                avatar: Icon(Icons.psychology_alt_outlined, size: 15, color: isSmart ? palette.accent : palette.textMuted),
                label: Text(t.sandboxesModeSmart),
                selected: isSmart,
                showCheckmark: false,
                selectedColor: palette.accentSoft,
                side: BorderSide(color: isSmart ? palette.accent.withValues(alpha: 0.65) : palette.border),
                onSelected: !canManage || saving ? null : (_) => onChangeMode('smart'),
              ),
              ChoiceChip(
                avatar: Icon(Icons.timer_outlined, size: 15, color: !isSmart ? palette.accent : palette.textMuted),
                label: Text(t.sandboxesModeFixed),
                selected: !isSmart,
                showCheckmark: false,
                selectedColor: palette.accentSoft,
                side: BorderSide(color: !isSmart ? palette.accent.withValues(alpha: 0.65) : palette.border),
                onSelected: !canManage || saving ? null : (_) => onChangeMode('fixed'),
              ),
            ],
          ),
          if (isSmart) ...<Widget>[
            const SizedBox(height: AppSpacing.sm),
            Container(
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(
                color: palette.surfaceRaised,
                borderRadius: BorderRadius.circular(AppRadius.control),
                border: Border.all(color: palette.border),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Wrap(
                    spacing: 8,
                    runSpacing: 6,
                    children: <Widget>[
                      _Pill(
                        label: learning.totalSamples > 0
                            ? t.sandboxesLearnedBadge(_shortDuration(learning.learnedIdleSec))
                            : t.sandboxesWarmingBadge,
                        tone: learning.totalSamples > 0 ? palette.success : palette.accent,
                      ),
                      if (learning.totalSamples > 0)
                        _Pill(label: t.sandboxesPausesObserved('${learning.totalSamples}'), tone: palette.textSoft),
                      if (learning.estimatedSavedVcpuHours > 0)
                        _Pill(label: t.sandboxesSavedHours(learning.estimatedSavedVcpuHours.toStringAsFixed(2)), tone: palette.accent),
                    ],
                  ),
                  if (learning.summary.isNotEmpty) ...<Widget>[
                    const SizedBox(height: 6),
                    Text(learning.summary, style: TextStyle(fontSize: 12, color: palette.textMuted, height: 1.35)),
                  ],
                ],
              ),
            ),
          ],
          const SizedBox(height: AppSpacing.md),
          Text(isSmart ? t.sandboxesCeilingLabel : t.sandboxesIdleTimeoutLabel, style: TextStyle(fontSize: 13.5, fontWeight: FontWeight.w600, color: palette.text)),
          const SizedBox(height: 4),
          Text(isSmart ? t.sandboxesCeilingHint : t.sandboxesIdleTimeoutHint, style: TextStyle(fontSize: 12, color: palette.textMuted)),
          const SizedBox(height: AppSpacing.sm),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: <Widget>[
              for (final seconds in _idlePresets)
                ChoiceChip(
                  label: Text(t.sandboxesMinutesShort('${seconds ~/ 60}')),
                  selected: rules.idleTimeoutSec == seconds,
                  onSelected: !canManage || saving ? null : (_) => onChangeIdle(seconds),
                ),
            ],
          ),
          const SizedBox(height: AppSpacing.md),
          Divider(height: 1, color: palette.border),
          const SizedBox(height: AppSpacing.md),
          Row(
            children: <Widget>[
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(t.sandboxesMaxConcurrentLabel, style: TextStyle(fontSize: 13.5, fontWeight: FontWeight.w600, color: palette.text)),
                    const SizedBox(height: 2),
                    Text(t.sandboxesMaxConcurrentHint, style: TextStyle(fontSize: 12, color: palette.textMuted)),
                  ],
                ),
              ),
              const SizedBox(width: AppSpacing.md),
              IconButton(
                tooltip: t.sandboxesDecreaseLimit,
                onPressed: !canManage || saving || rules.maxConcurrent <= 1 ? null : () => onChangeMaxConcurrent(rules.maxConcurrent - 1),
                icon: const Icon(Icons.remove_circle_outline_rounded),
              ),
              SizedBox(
                width: 32,
                child: Text(
                  '${rules.maxConcurrent}',
                  textAlign: TextAlign.center,
                  style: TextStyle(fontSize: 15, fontWeight: FontWeight.w700, color: palette.text),
                ),
              ),
              IconButton(
                tooltip: t.sandboxesIncreaseLimit,
                onPressed: !canManage || saving || rules.maxConcurrent >= 20 ? null : () => onChangeMaxConcurrent(rules.maxConcurrent + 1),
                icon: const Icon(Icons.add_circle_outline_rounded),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _Pill extends StatelessWidget {
  const _Pill({required this.label, required this.tone});

  final String label;
  final Color tone;

  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
        decoration: BoxDecoration(
          color: tone.withValues(alpha: 0.12),
          borderRadius: BorderRadius.circular(999),
        ),
        child: Text(label, style: TextStyle(fontSize: 11.5, fontWeight: FontWeight.w600, color: tone)),
      );
}
