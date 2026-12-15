import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:google_fonts/google_fonts.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_pool.dart';
import 'main_live_traffic.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/models.dart';

/// Home: is everything working, what happened this week, what to do next.
class DashboardScreen extends StatefulWidget {
  const DashboardScreen({super.key, required this.controller});

  final NeoRouterController controller;

  @override
  State<DashboardScreen> createState() => _DashboardScreenState();
}

class _DashboardScreenState extends State<DashboardScreen> {
  List<ProviderAccount> _accounts = <ProviderAccount>[];
  List<RouterKey> _keys = <RouterKey>[];
  List<RequestLog> _logs = <RequestLog>[];
  Map<String, dynamic> _totals = <String, dynamic>{};
  Map<String, dynamic>? _capacity;
  Map<String, dynamic>? _health;
  bool _spreading = false;
  bool _loading = true;
  String? _error;
  final ScrollController _scroll = ScrollController();
  final GlobalKey _detailsKey = GlobalKey();

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  // The hero's "More" button: down to the details under it.
  void _showDetails() {
    final target = _detailsKey.currentContext;
    if (target != null) Scrollable.ensureVisible(target, duration: const Duration(milliseconds: 450), curve: Curves.easeOutCubic);
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  // The essentials (connections, keys, latest requests) show the page; the
  // week's totals, capacity and health fill in as they arrive, so a slow one
  // never holds the rest back.
  Future<void> _load() async {
    setState(() => _error = null);
    final api = widget.controller.api;
    void later<T>(Future<T> request, void Function(T value) apply) {
      request.then((value) {
        if (mounted) setState(() => apply(value));
      }).catchError((Object _) {});
    }

    later(api.summary('7d', onlyTotals: true), (value) => _totals = Map<String, dynamic>.from(value['totals'] as Map? ?? const <String, dynamic>{}));
    later(api.capacity(), (value) => _capacity = value);
    later(api.usageHealth(), (value) => _health = value);
    later(api.smoothing(), (value) => _spreading = value['active'] == true);
    try {
      final results = await Future.wait(<Future<Object>>[api.accounts(), api.keys(), api.logs(limit: 5)]);
      if (!mounted) return;
      setState(() {
        _accounts = results[0] as List<ProviderAccount>;
        _keys = (results[1] as List<RouterKey>).where((key) => !key.revoked).toList();
        _logs = results[2] as List<RequestLog>;
      });
    } catch (error) {
      if (mounted) setState(() => _error = '$error');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  // What needs attention: connections whose key is refused or that keep
  // failing, and too little capacity. Shown under the live view and in the
  // dialog the status line opens.
  // onFix gets the connection to open, or null for the Connections page as a whole.
  List<Widget> _notices(AppL10n t, List<ProviderAccount> problems, List<Map> failing, {required void Function(String? accountId) onFix}) => <Widget>[
        for (final account in problems) ...<Widget>[_ProblemNotice(account: account, onFix: () => onFix(account.id)), const SizedBox(height: AppSpacing.sm)],
        if (_health?['shortOfCapacity'] == true) ...<Widget>[
          _TrafficNotice(title: t.problemCapacityTitle, message: t.problemCapacity(formatCount(_health!['failed'] as num), formatCount(_health!['requests'] as num))),
          const SizedBox(height: AppSpacing.sm),
        ],
        for (final item in failing) ...<Widget>[
          _TrafficNotice(
            title: t.problemFailingTitle('${item['label']}'),
            message: <String>[t.problemFailing(formatCount(item['successes'] as num), formatCount(item['attempts'] as num)), if (item['lastProblem'] != null) '${item['lastProblem']}'].join(' '),
            onFix: () => onFix(item['accountId'] as String?),
          ),
          const SizedBox(height: AppSpacing.sm),
        ],
      ];

  void _openConnection(String? accountId) =>
      accountId == null ? widget.controller.go(AppPage.providers) : widget.controller.openConnection(accountId);

  void _showAttention(List<ProviderAccount> problems, List<Map> failing) {
    showDialog<void>(
      context: context,
      builder: (dialogContext) {
        final t = AppL10n.of(dialogContext);
        void fix([String? accountId]) {
          Navigator.of(dialogContext).pop();
          _openConnection(accountId);
        }

        return DialogFrame(
          title: t.homeAttentionTitle,
          subtitle: Text(t.homeAttentionHint, style: TextStyle(color: neoRouterPaletteOf(dialogContext).textSoft, height: 1.4)),
          body: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: _notices(t, problems, failing, onFix: fix)),
          actions: <Widget>[
            TextButton(onPressed: () => Navigator.of(dialogContext).pop(), child: Text(t.close)),
            FilledButton(onPressed: () => fix(), child: Text(t.homeAttentionOpen)),
          ],
        );
      },
    );
  }

  String _greeting(AppL10n t) {
    final name = widget.controller.user?.displayName ?? '';
    final hour = DateTime.now().hour;
    if (hour < 12) return t.greetMorning(name);
    if (hour < 18) return t.greetAfternoon(name);
    return t.greetEvening(name);
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final controller = widget.controller;
    final active = _accounts.where((account) => account.enabled).toList();
    final problems = active.where((account) => account.status == 'invalid' || account.status == 'error').toList();
    final failing = ((_health?['failing'] as List?) ?? const <Object>[]).cast<Map>();
    final working = active.where((account) => account.status == 'healthy').length;
    final setupDone = _accounts.isNotEmpty && _keys.isNotEmpty && _logs.isNotEmpty;
    final status = _loading
        ? ''
        : active.isEmpty
        ? t.homeStatusEmpty
        : _health?['shortOfCapacity'] == true
        ? t.problemCapacityTitle
        : problems.isEmpty && failing.isEmpty
        ? t.homeStatusOk('$working')
        : problems.length + failing.length == 1
        ? t.homeStatusIssue
        : t.homeStatusIssues('${problems.length + failing.length}');
    final padding = pagePadding(context);
    return LayoutBuilder(
      builder: (context, viewport) {
        // The live view fills the visible viewport; everything else waits below it.
        final heroHeight = (viewport.maxHeight - padding.top - 16).clamp(440.0, 1100.0);
        return ListView(
          controller: _scroll,
          padding: padding,
          children: <Widget>[
            SizedBox(
              height: heroHeight,
              child: LiveTrafficHero(
            controller: controller,
            accounts: _accounts,
            keys: _keys,
            ready: !_loading,
            title: _greeting(t),
            status: status,
            note: _spreading ? t.smoothHomeNote : null,
            // "2 connections need your attention": opens which ones and why.
            onStatusTap: problems.isEmpty && failing.isEmpty ? null : () => _showAttention(problems, failing),
            action: setupDone ? FilledButton(onPressed: () => controller.go(AppPage.playground), child: Text(t.homeOpenPlayground)) : null,
            onMore: _showDetails,
          ),
        ),
        const SizedBox(height: 32),
        Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: kContentMaxWidth),
            child: KeyedSubtree(
              key: _detailsKey,
              child: AsyncBody(
                loading: _loading,
                error: _error,
                onRetry: _load,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: <Widget>[
                    ..._notices(t, problems, failing, onFix: _openConnection),
                    if (problems.isNotEmpty) const SizedBox(height: AppSpacing.sm),
                    if (!setupDone) ...<Widget>[_SetupChecklist(controller: controller, providers: _accounts.length, keys: _keys.length, requests: _logs.length), const SizedBox(height: 28)],
                    if (_logs.isNotEmpty) ...<Widget>[SettingsHeading(title: t.homeLast7Days), _WeekStrip(totals: _totals), const SizedBox(height: 28)],
                    if (active.isNotEmpty && _capacity != null) ...<Widget>[_CapacityCard(capacity: _capacity!), const SizedBox(height: 28)],
                    // Each pool's quick switch, only while in a pool.
                    ListenableBuilder(
                      listenable: controller,
                      builder: (context, _) {
                        final pools = controller.pools?.pools ?? const <PoolInfo>[];
                        if (pools.isEmpty) return const SizedBox.shrink();
                        return Padding(
                          padding: const EdgeInsets.only(bottom: 28),
                          child: SettingsGroup(
                            title: t.homePoolsTitle,
                            children: <Widget>[
                              for (final pool in pools)
                                ListRow(
                                  onTap: () => controller.go(AppPage.team),
                                  leading: Icon(Icons.hub_outlined, size: 18, color: pool.paused ? neoRouterPaletteOf(context).textMuted : neoRouterPaletteOf(context).accent),
                                  title: pool.name,
                                  subtitle: poolSubtitle(t, pool),
                                  trailing: PoolSwitch(controller: controller, pool: pool),
                                ),
                            ],
                          ),
                        );
                      },
                    ),
                    LayoutBuilder(
                      builder: (context, constraints) {
                        final connections = _ConnectionsList(accounts: active, onAll: () => controller.go(AppPage.providers));
                        final recent = _RecentList(logs: _logs, onAll: () => controller.go(AppPage.activity));
                        if (constraints.maxWidth < 860) {
                          return Column(children: <Widget>[recent, const SizedBox(height: 28), connections]);
                        }
                        return Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: <Widget>[
                            Expanded(flex: 6, child: recent),
                            const SizedBox(width: AppSpacing.lg),
                            Expanded(flex: 4, child: connections),
                          ],
                        );
                      },
                    ),
                    const SizedBox(height: 28),
                    _UseInApps(endpoint: controller.endpoint, onKeys: () => controller.go(AppPage.keys)),
                  ],
                ),
              ),
            ),
          ),
        ),
        ],
      );
      },
    );
  }
}

/// What the traffic shows, as opposed to what the connection's key check says.
class _TrafficNotice extends StatelessWidget {
  const _TrafficNotice({required this.title, required this.message, this.onFix});

  final String title;
  final String message;
  final VoidCallback? onFix;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return AppCard(
      padding: const EdgeInsets.fromLTRB(18, 14, 14, 14),
      child: Row(
        children: <Widget>[
          const ToneDot(tone: PillTone.error, size: 8),
          const SizedBox(width: 14),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(title, style: TextStyle(fontWeight: FontWeight.w600, color: palette.text)),
                const SizedBox(height: 2),
                Text(message, maxLines: 3, overflow: TextOverflow.ellipsis, style: TextStyle(fontSize: 13, color: palette.textSoft)),
              ],
            ),
          ),
          if (onFix != null) ...<Widget>[
            const SizedBox(width: AppSpacing.sm),
            OutlinedButton(onPressed: onFix, child: Text(t.homeFix)),
          ],
        ],
      ),
    );
  }
}

class _ProblemNotice extends StatelessWidget {
  const _ProblemNotice({required this.account, required this.onFix});

  final ProviderAccount account;
  final VoidCallback onFix;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return AppCard(
      padding: const EdgeInsets.fromLTRB(18, 14, 14, 14),
      child: Row(
        children: <Widget>[
          const ToneDot(tone: PillTone.error, size: 8),
          const SizedBox(width: 14),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  t.problemTitle(account.label),
                  style: TextStyle(fontWeight: FontWeight.w600, color: palette.text),
                ),
                const SizedBox(height: 2),
                Text(
                  account.status == 'invalid' ? t.problemKeyRejected : t.homeProblemHint,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(fontSize: 13, color: palette.textSoft),
                ),
              ],
            ),
          ),
          const SizedBox(width: AppSpacing.sm),
          OutlinedButton(onPressed: onFix, child: Text(t.homeFix)),
        ],
      ),
    );
  }
}

class _SetupChecklist extends StatelessWidget {
  const _SetupChecklist({required this.controller, required this.providers, required this.keys, required this.requests});

  final NeoRouterController controller;
  final int providers;
  final int keys;
  final int requests;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final steps = <({String title, String body, bool done, AppPage page})>[
      (title: t.setupStep1Title, body: t.setupStep1Body, done: providers > 0, page: AppPage.providers),
      (title: t.setupStep2Title, body: t.setupStep2Body, done: keys > 0, page: AppPage.keys),
      (title: t.setupStep3Title, body: t.setupStep3Body, done: requests > 0, page: AppPage.playground),
    ];
    final current = steps.indexWhere((step) => !step.done);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SettingsHeading(title: t.setupTitle, description: t.setupProgress('${steps.where((step) => step.done).length}', '${steps.length}')),
        SettingsCardList(
          children: <Widget>[
            for (var i = 0; i < steps.length; i++)
              _SetupStep(number: i + 1, title: steps[i].title, body: steps[i].body, done: steps[i].done, current: i == current, onStart: () => controller.go(steps[i].page)),
          ],
        ),
      ],
    );
  }
}

class _SetupStep extends StatelessWidget {
  const _SetupStep({required this.number, required this.title, required this.body, required this.done, required this.current, required this.onStart});

  final int number;
  final String title;
  final String body;
  final bool done;
  final bool current;
  final VoidCallback onStart;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 16),
      child: Row(
        children: <Widget>[
          Container(
            width: 28,
            height: 28,
            alignment: Alignment.center,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              color: done ? palette.surfaceRaised : Colors.transparent,
              border: Border.all(color: done ? Colors.transparent : (current ? palette.text : palette.borderStrong)),
            ),
            child: done
                ? Icon(Icons.check_rounded, size: 16, color: palette.textSoft)
                : Text(
                    '$number',
                    style: TextStyle(fontSize: 12.5, fontWeight: FontWeight.w600, color: current ? palette.text : palette.textMuted),
                  ),
          ),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  title,
                  style: TextStyle(
                    fontWeight: FontWeight.w600,
                    color: done ? palette.textMuted : palette.text,
                    decoration: done ? TextDecoration.lineThrough : null,
                    decorationColor: palette.textMuted,
                  ),
                ),
                if (!done) ...<Widget>[const SizedBox(height: 2), Text(body, style: TextStyle(fontSize: 13, color: palette.textSoft, height: 1.4))],
              ],
            ),
          ),
          if (current) ...<Widget>[const SizedBox(width: 12), FilledButton(onPressed: onStart, child: Text(t.setupStart))],
        ],
      ),
    );
  }
}

class _WeekStrip extends StatelessWidget {
  const _WeekStrip({required this.totals});

  final Map<String, dynamic> totals;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final requests = (totals['requests'] as num?)?.toInt() ?? 0;
    final tokens = ((totals['inputTokens'] as num?)?.toInt() ?? 0) + ((totals['outputTokens'] as num?)?.toInt() ?? 0);
    final rate = (totals['successRate'] as num?)?.toDouble();
    final cost = (totals['costUsd'] as num?)?.toDouble() ?? 0;
    final free = (totals['freeRequests'] as num?)?.toInt() ?? 0;
    final latency = (totals['avgLatencyMs'] as num?)?.toDouble();
    final saved = (totals['savedUsd'] as num?)?.toDouble() ?? 0;
    return MetricStrip(
      metrics: <({String label, String value, String? caption})>[
        (label: t.homeTokens, value: formatCount(tokens), caption: t.homeTokensCaption(formatCount(requests))),
        (label: t.metricAnswered, value: rate == null ? '—' : '${(rate * 100).round()} %', caption: null),
        (label: t.metricSaved, value: formatUsd(saved), caption: t.metricSavedCaption(formatUsd(cost), '${requests == 0 ? 0 : (free * 100 / requests).round()}')),
        (label: t.metricResponse, value: formatMs(latency), caption: null),
      ],
    );
  }
}

/// How many tokens the free models could take a day, used non-stop.
class _CapacityCard extends StatelessWidget {
  const _CapacityCard({required this.capacity});

  final Map<String, dynamic> capacity;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final perDay = (capacity['tokensPerDay'] as num?)?.toInt() ?? 0;
    final perHour = (capacity['tokensPerHour'] as num?)?.toInt() ?? 0;
    final providers = (capacity['providersCounted'] as num?)?.toInt() ?? 0;
    final uncounted = (capacity['modelsWithoutLimit'] as num?)?.toInt() ?? 0;
    final perMinute = (capacity['tokensPerMinuteOnly'] as num?)?.toInt() ?? 0;
    final observed = capacity['observed'] as Map? ?? const {};
    final bestDay = (observed['bestDay'] as num?)?.toInt() ?? 0;
    final averageDay = (observed['averageDay'] as num?)?.toInt() ?? 0;
    return AppCard(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Container(
            width: 40,
            height: 40,
            decoration: BoxDecoration(color: palette.accentSoft, borderRadius: BorderRadius.circular(12)),
            child: Icon(Icons.all_inclusive_rounded, size: 20, color: palette.accent),
          ),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(t.homeCapacityTitle.toUpperCase(), style: sectionEyebrowStyle(palette)),
                const SizedBox(height: 6),
                if (perDay == 0)
                  Text(t.homeCapacityNone, style: TextStyle(color: palette.textSoft, height: 1.45))
                else ...<Widget>[
                  Text(t.homeCapacityValue(formatCount(perDay)), style: displayTitleStyle(palette, size: 24)),
                  const SizedBox(height: 6),
                  Text(t.homeCapacityCaption(formatCount(perHour), '$providers'), style: TextStyle(color: palette.textSoft, height: 1.45)),
                ],
                if (perMinute > 0) ...<Widget>[const SizedBox(height: 4), Text(t.homeCapacityPerMinute(formatCount(perMinute)), style: TextStyle(color: palette.textSoft, fontSize: 13, height: 1.4))],
                if (bestDay > 0) ...<Widget>[const SizedBox(height: 8), Text(t.homeCapacityObserved(formatCount(bestDay), formatCount(averageDay)), style: TextStyle(color: palette.text, fontSize: 13, height: 1.4))],
                if (uncounted > 0) ...<Widget>[const SizedBox(height: 4), Text(t.homeCapacityUnknown('$uncounted'), style: TextStyle(color: palette.textMuted, fontSize: 12.5))],
              ],
            ),
          ),
        ],
      ),
    );
  }
}

List<List<ProviderAccount>> _byProvider(List<ProviderAccount> accounts) {
  final groups = <String, List<ProviderAccount>>{};
  for (final account in accounts) {
    groups.putIfAbsent(account.providerKey, () => <ProviderAccount>[]).add(account);
  }
  return groups.values.toList();
}

class _ConnectionsList extends StatelessWidget {
  const _ConnectionsList({required this.accounts, required this.onAll});

  final List<ProviderAccount> accounts;
  final VoidCallback onAll;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SettingsHeading(
          title: t.navProviders,
          trailing: TextButton(onPressed: onAll, child: Text(t.homeSeeAll)),
        ),
        if (accounts.isEmpty)
          AppCard(
            child: Text(t.noProvidersMessage, style: TextStyle(color: neoRouterPaletteOf(context).textSoft)),
          )
        else
          SettingsCardList(
            children: <Widget>[
              // A provider's accounts together, its healthiest account's status first.
              for (final group in _byProvider(accounts).take(6))
                ListRow(
                  leading: ProviderAvatar(label: group.first.providerName, size: 30),
                  title: group.length > 1 ? group.first.providerName : group.first.label,
                  subtitle: <String>[
                    if (group.length > 1) t.providerAccountsCount('${group.length}'),
                    t.homeModelsLine('${group.map((account) => account.modelCount).reduce(math.max)}', '${group.map((account) => account.freeModelCount).reduce(math.max)}'),
                  ].join(' · '),
                  trailing: accountStatusDot(group.firstWhere((account) => account.status == 'healthy', orElse: () => group.first)),
                  padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 11),
                ),
            ],
          ),
      ],
    );
  }
}

/// A provider's state as one dot with a tooltip.
Widget accountStatusDot(ProviderAccount account) => Builder(
  builder: (context) {
    final t = AppL10n.of(context);
    final (label, tone) = accountStatus(t, account);
    return Tooltip(
      message: label,
      child: ToneDot(tone: tone),
    );
  },
);

(String, PillTone) accountStatus(AppL10n t, ProviderAccount account) {
  if (!account.enabled) return (t.statusDisabled, PillTone.neutral);
  return switch (account.status) {
    'healthy' => (t.statusHealthy, PillTone.success),
    'invalid' => (t.statusInvalid, PillTone.error),
    'error' => (t.statusError, PillTone.warning),
    _ => (t.statusUnknown, PillTone.neutral),
  };
}

class _RecentList extends StatelessWidget {
  const _RecentList({required this.logs, required this.onAll});

  final List<RequestLog> logs;
  final VoidCallback onAll;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SettingsHeading(
          title: t.homeRecentActivity,
          trailing: TextButton(onPressed: onAll, child: Text(t.homeSeeAll)),
        ),
        if (logs.isEmpty)
          AppCard(
            child: Text(t.homeNoRequests, style: TextStyle(color: palette.textSoft)),
          )
        else
          SettingsCardList(children: <Widget>[for (final log in logs) RequestRow(log: log)]),
      ],
    );
  }
}

/// One request in plain words: which model answered, when, from which key.
class RequestRow extends StatelessWidget {
  const RequestRow({super.key, required this.log, this.onTap});

  final RequestLog log;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final model = log.model == null ? log.requestedModel : shortModelName(log.model!);
    final subtitle = <String>[formatAgo(t, log.createdAt), if (log.keyName != null) log.keyName!, if (log.success && !log.isFree) formatUsd(log.costUsd)].join(' · ');
    return ListRow(
      onTap: onTap,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 11),
      leading: Icon(log.success ? Icons.check_circle_outline_rounded : Icons.error_outline_rounded, size: 18, color: log.success ? palette.textMuted : palette.error),
      title: log.success ? model : t.requestFailed(log.errorCode ?? '${log.httpStatus ?? ''}'),
      subtitle: subtitle,
      trailing: Text(formatMs(log.latencyMs), style: TextStyle(fontSize: 12.5, color: palette.textMuted)),
    );
  }
}

class _UseInApps extends StatefulWidget {
  const _UseInApps({required this.endpoint, required this.onKeys});

  final String? endpoint;
  final VoidCallback onKeys;

  @override
  State<_UseInApps> createState() => _UseInAppsState();
}

class _UseInAppsState extends State<_UseInApps> {
  bool _showCode = false;
  int _tab = 0;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final endpoint = widget.endpoint ?? 'http://127.0.0.1:4600/v1';
    final base = endpoint.replaceFirst(RegExp(r'/v1$'), '');
    final snippets = <(String, String)>[
      ('Python', 'from openai import OpenAI\n\nclient = OpenAI(base_url="$endpoint", api_key="nrt_…")\nclient.chat.completions.create(model="auto", messages=[{"role": "user", "content": "Hi"}])'),
      ('curl', 'curl $endpoint/chat/completions \\\n  -H "Authorization: Bearer nrt_…" -H "Content-Type: application/json" \\\n  -d \'{"model":"auto","messages":[{"role":"user","content":"Hi"}]}\''),
      ('Claude Code', 'ANTHROPIC_BASE_URL=$base ANTHROPIC_AUTH_TOKEN=nrt_… claude'),
    ];
    void copy(String value) {
      Clipboard.setData(ClipboardData(text: value));
      showSnack(context, t.copied);
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SettingsHeading(title: t.homeUseTitle, description: t.homeUseBody),
        AppCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              Row(
                children: <Widget>[
                  Expanded(
                    child: Container(
                      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
                      decoration: BoxDecoration(color: palette.surfaceRaised, borderRadius: BorderRadius.circular(AppRadius.control)),
                      child: SelectableText(endpoint, maxLines: 1, style: GoogleFonts.geistMono(fontSize: 13.5, color: palette.text)),
                    ),
                  ),
                  const SizedBox(width: 8),
                  OutlinedButton.icon(onPressed: () => copy(endpoint), icon: const Icon(Icons.copy_rounded, size: 15), label: Text(t.copy)),
                ],
              ),
              const SizedBox(height: 12),
              Wrap(
                spacing: 4,
                children: <Widget>[
                  TextButton(onPressed: widget.onKeys, child: Text(t.homeGetKey)),
                  TextButton.icon(
                    onPressed: () => setState(() => _showCode = !_showCode),
                    icon: Icon(_showCode ? Icons.expand_less_rounded : Icons.code_rounded, size: 16),
                    label: Text(_showCode ? t.homeHideExamples : t.homeShowExamples),
                  ),
                ],
              ),
              if (_showCode) ...<Widget>[
                const SizedBox(height: 8),
                PageTabs<int>(
                  tabs: <({int value, String label, int? count})>[for (var i = 0; i < snippets.length; i++) (value: i, label: snippets[i].$1, count: null)],
                  selected: _tab,
                  onChanged: (value) => setState(() => _tab = value),
                ),
                const SizedBox(height: 12),
                Container(
                  padding: const EdgeInsets.fromLTRB(16, 12, 4, 12),
                  decoration: BoxDecoration(color: palette.surfaceRaised, borderRadius: BorderRadius.circular(AppRadius.control)),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Expanded(
                        child: SelectableText(snippets[_tab].$2, style: GoogleFonts.geistMono(fontSize: 12.5, height: 1.6, color: palette.textSoft)),
                      ),
                      IconButton(tooltip: t.copy, icon: const Icon(Icons.copy_rounded, size: 16), onPressed: () => copy(snippets[_tab].$2)),
                    ],
                  ),
                ),
              ],
            ],
          ),
        ),
      ],
    );
  }
}
