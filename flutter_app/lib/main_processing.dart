import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'package:google_fonts/google_fonts.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/backend_client.dart';

// A pretty-printed JSON list: compression minifies it and turns it into a table.
const String _compressionSample = '{\n    "orders": [\n        { "id": 1, "status": "shipped", "total": 19.9 },\n        { "id": 2, "status": "shipped", "total": 5.5 },\n'
    '        { "id": 3, "status": "open", "total": 42.0 },\n        { "id": 4, "status": "open", "total": 7.25 }\n    ]\n}';

/// The privacy shield's settings, inside its extension panel.
class ShieldPanel extends StatelessWidget {
  const ShieldPanel({super.key, required this.controller});

  final NeoRouterController controller;

  @override
  Widget build(BuildContext context) => _ProcessingPanel(controller: controller, compression: false);
}

/// The compression settings, inside its extension panel.
class CompressionPanel extends StatelessWidget {
  const CompressionPanel({super.key, required this.controller});

  final NeoRouterController controller;

  @override
  Widget build(BuildContext context) => _ProcessingPanel(controller: controller, compression: true);
}

/// Both halves are one settings object on the server; each panel shows and
/// changes its own half and saves the whole object back.
class _ProcessingPanel extends StatefulWidget {
  const _ProcessingPanel({required this.controller, required this.compression});

  final NeoRouterController controller;
  final bool compression;

  @override
  State<_ProcessingPanel> createState() => _ProcessingPanelState();
}

class _ProcessingPanelState extends State<_ProcessingPanel> {
  Map<String, dynamic>? _settings;
  String _saved = '';
  List<String> _categories = <String>[];
  List<String> _aiOnly = <String>[];
  Map<String, dynamic> _engines = <String, dynamic>{};
  Map<String, dynamic> _stats = <String, dynamic>{};
  bool _loading = true;
  bool _saving = false;
  String? _error;
  late final TextEditingController _terms = TextEditingController();
  late final TextEditingController _allow = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _terms.dispose();
    _allow.dispose();
    super.dispose();
  }

  // Whether the server offers this person the privacy filter.
  bool _modelAvailable = false;

  Map<String, dynamic> get _privacy => _settings!['privacy'] as Map<String, dynamic>;
  Map<String, dynamic> get _compression => _settings!['compression'] as Map<String, dynamic>;
  bool get _dirty => _settings != null && jsonEncode(_body()) != _saved;

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final api = widget.controller.api;
      final results = await Future.wait(<Future<Map<String, dynamic>>>[api.processingSettings(), api.processingStats()]);
      final data = results[0];
      if (!mounted) return;
      setState(() {
        _settings = jsonDecode(jsonEncode(data['settings'])) as Map<String, dynamic>;
        _categories = (data['categories'] as List).cast<String>();
        _aiOnly = ((data['aiOnlyCategories'] as List?) ?? const <Object>[]).cast<String>();
        _modelAvailable = (data['privacyModel'] as Map?)?['enabled'] == true;
        _engines = Map<String, dynamic>.from(data['engines'] as Map);
        _stats = results[1];
        _terms.text = ((_privacy['customTerms'] as List?) ?? const <Object>[]).join('\n');
        _allow.text = ((_privacy['allowTerms'] as List?) ?? const <Object>[]).join('\n');
        _saved = jsonEncode(_body());
      });
    } catch (error) {
      if (mounted) setState(() => _error = '$error');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Map<String, Object?> _body() {
    final privacy = Map<String, dynamic>.from(_privacy);
    privacy['customTerms'] = _lines(_terms);
    privacy['allowTerms'] = _lines(_allow);
    return <String, Object?>{'privacy': privacy, 'compression': _compression};
  }

  static List<String> _lines(TextEditingController controller) => controller.text.split('\n').map((line) => line.trim()).where((line) => line.length >= 2).toList();

  Future<void> _save() async {
    final t = AppL10n.of(context);
    setState(() => _saving = true);
    try {
      final body = _body();
      await widget.controller.api.saveProcessingSettings(body);
      if (!mounted) return;
      setState(() => _saved = jsonEncode(body));
      if (mounted) showSnack(context, t.saved);
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  void _update(VoidCallback change) => setState(change);

  @override
  Widget build(BuildContext context) {
    return AsyncBody(
      loading: _loading,
      error: _error,
      onRetry: _load,
      child: _settings == null ? const SizedBox.shrink() : (widget.compression ? _compressionView(context) : _privacyView(context)),
    );
  }

  /// Saving is offered where the settings end, to whoever may change them.
  Widget _saveRow(AppL10n t) {
    if (!widget.controller.can('processing.edit')) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(bottom: 20),
      child: Align(
        alignment: Alignment.centerRight,
        child: FilledButton(
          onPressed: _dirty && !_saving ? _save : null,
          child: _saving ? const SizedBox.square(dimension: 16, child: CircularProgressIndicator(strokeWidth: 2)) : Text(t.save),
        ),
      ),
    );
  }

  // ---- privacy shield ------------------------------------------------------

  Widget _privacyView(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final modes = _privacy['modes'] as Map<String, dynamic>;
    final ai = _privacy['ai'] as Map<String, dynamic>;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        MetricStrip(
          metrics: <({String label, String value, String? caption})>[
            (label: t.privacyHiddenValues, value: formatCount((_stats['redacted'] as num?) ?? 0), caption: t.last30Days),
            (label: t.privacyProtectedRequests, value: formatCount((_stats['protectedRequests'] as num?) ?? 0), caption: t.ofRequests(formatCount((_stats['requests'] as num?) ?? 0))),
          ],
        ),
        const SizedBox(height: 28),
        Text(t.privacyHowItWorks, style: TextStyle(color: palette.textSoft, height: 1.45)),
        const SizedBox(height: 20),
        SettingsGroup(
          title: t.privacyWhatToHide,
          description: t.privacyModesHint,
          children: <Widget>[
            for (final category in _categories)
              if (!_aiOnly.contains(category)) _modeRow(context, category, modes),
          ],
        ),
        SettingsGroup(
          title: t.privacyTermsTitle,
          description: t.privacyTermsHint,
          children: <Widget>[
            Padding(
              padding: const EdgeInsets.all(16),
              child: TextField(
                controller: _terms,
                minLines: 3,
                maxLines: 8,
                onChanged: (_) => setState(() {}),
                decoration: InputDecoration(hintText: t.privacyTermsPlaceholder),
              ),
            ),
          ],
        ),
        SettingsGroup(
          title: t.privacyAllowTitle,
          description: t.privacyAllowHint,
          children: <Widget>[
            Padding(
              padding: const EdgeInsets.all(16),
              child: TextField(
                controller: _allow,
                minLines: 2,
                maxLines: 6,
                onChanged: (_) => setState(() {}),
                decoration: InputDecoration(hintText: t.privacyAllowPlaceholder),
              ),
            ),
          ],
        ),
        // Only there once an admin turned the privacy filter on.
        if (_modelAvailable)
        SettingsGroup(
          title: t.privacyAiTitle,
          description: t.privacyAiHint,
          children: <Widget>[
            SettingsRow(
              label: t.privacyAiEnable,
              description: t.privacyAiEnableHint,
              control: Switch(value: ai['enabled'] == true, onChanged: (value) => _update(() => ai['enabled'] = value)),
            ),
            if (ai['enabled'] == true) for (final category in _aiOnly) _modeRow(context, category, modes),
          ],
        ),
        _saveRow(t),
        _TryIt(
          key: const ValueKey<String>('privacy'),
          controller: widget.controller,
          settings: _body,
          hint: t.privacyTryHint,
          sample: t.privacyTrySample,
          describe: (result) {
            final stats = Map<String, dynamic>.from(result['stats'] as Map);
            final language = Localizations.localeOf(context).languageCode == 'de' ? 'de' : 'en';
            final found = <String>[
              for (final finding in (result['findings'] as List?) ?? const <Object>[])
                if (finding is Map) '${finding['token']} ${(finding['label'] as Map?)?[language] ?? _categoryLabel(t, '${finding['category']}')}',
            ];
            final count = t.privacyTryResult('${stats['redacted'] ?? 0}');
            return found.isEmpty ? count : '$count · ${t.privacyTryFoundBy(found.join(', '))}';
          },
        ),
        const SizedBox(height: 8),
        Text(t.privacyFootnote, style: TextStyle(color: palette.textMuted, fontSize: 12.5, height: 1.45)),
      ],
    );
  }

  Widget _modeRow(BuildContext context, String category, Map<String, dynamic> modes) {
    final t = AppL10n.of(context);
    return SettingsRow(
      label: _categoryLabel(t, category),
      description: _categoryHint(t, category),
      control: SegmentedButton<String>(
        showSelectedIcon: false,
        segments: <ButtonSegment<String>>[
          ButtonSegment<String>(value: 'off', label: Text(t.modeOff)),
          ButtonSegment<String>(value: 'restore', label: Text(t.modeRestore)),
          ButtonSegment<String>(value: 'hide', label: Text(t.modeHide)),
        ],
        selected: <String>{'${modes[category] ?? 'off'}'},
        onSelectionChanged: (value) => _update(() => modes[category] = value.first),
      ),
    );
  }

  static String _categoryLabel(AppL10n t, String category) => switch (category) {
        'email' => t.catEmail,
        'phone' => t.catPhone,
        'iban' => t.catIban,
        'card' => t.catCard,
        'ip' => t.catIp,
        'secret' => t.catSecret,
        'custom' => t.catCustom,
        'person' => t.catPerson,
        'address' => t.catAddress,
        'organization' => t.catOrganization,
        'id' => t.catId,
        'birthdate' => t.catBirthdate,
        'crypto' => t.catCrypto,
        'location' => t.catLocation,
        'vehicle' => t.catVehicle,
        _ => category,
      };

  static String _categoryHint(AppL10n t, String category) => switch (category) {
        'email' => t.catEmailHint,
        'phone' => t.catPhoneHint,
        'iban' => t.catIbanHint,
        'card' => t.catCardHint,
        'ip' => t.catIpHint,
        'secret' => t.catSecretHint,
        'custom' => t.catCustomHint,
        'person' => t.catPersonHint,
        'address' => t.catAddressHint,
        'organization' => t.catOrganizationHint,
        'id' => t.catIdHint,
        'birthdate' => t.catBirthdateHint,
        'crypto' => t.catCryptoHint,
        'location' => t.catLocationHint,
        'vehicle' => t.catVehicleHint,
        _ => '',
      };

  // ---- compression ---------------------------------------------------------

  Widget _compressionView(BuildContext context) {
    final t = AppL10n.of(context);
    final level = '${_compression['level'] ?? 'off'}';
    final engines = _compression['engines'] as Map<String, dynamic>;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        MetricStrip(
          metrics: <({String label, String value, String? caption})>[
            (label: t.compressionSaved, value: formatCount((_stats['savedTokens'] as num?) ?? 0), caption: t.last30Days),
            (label: t.compressionRequests, value: formatCount((_stats['compressedRequests'] as num?) ?? 0), caption: t.ofRequests(formatCount((_stats['requests'] as num?) ?? 0))),
          ],
        ),
        const SizedBox(height: 28),
        SettingsHeading(title: t.compressionLevel, description: t.compressionLevelHint),
        for (final option in <String>['lossless', 'balanced', 'aggressive'])
          _LevelCard(
            title: _levelLabel(t, option),
            description: _levelHint(t, option),
            selected: level == option,
            onTap: () => _update(() => _compression['level'] = option),
          ),
        const SizedBox(height: 20),
        if (level != 'off')
          _Expandable(
            title: t.advancedOptions,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                SettingsGroup(
                  title: t.compressionEngines,
                  description: t.compressionEnginesHint,
                  children: <Widget>[
                    for (final entry in _engines.entries)
                      if (_levelRank('${entry.value}') <= _levelRank(level))
                        SettingsRow(
                          label: _engineLabel(t, entry.key),
                          description: _engineHint(t, entry.key),
                          control: Switch(value: engines[entry.key] != false, onChanged: (value) => _update(() => engines[entry.key] = value)),
                        ),
                  ],
                ),
                SettingsGroup(
                  title: t.compressionLimits,
                  children: <Widget>[
                    _numberRow(t.compressionMinTokens, t.compressionMinTokensHint, 'minTokens'),
                    _numberRow(t.compressionKeepRecent, t.compressionKeepRecentHint, 'keepRecent'),
                    if (level == 'aggressive') _numberRow(t.compressionTarget, t.compressionTargetHint, 'targetTokens', nullable: true),
                  ],
                ),
              ],
            ),
          ),
        _saveRow(t),
        _TryIt(
          key: const ValueKey<String>('compression'),
          controller: widget.controller,
          settings: _body,
          role: 'tool',
          hint: t.compressionTryHint,
          sample: _compressionSample,
          describe: (result) {
            final stats = Map<String, dynamic>.from((result['stats'] as Map)['compression'] as Map);
            return t.compressionTryResult('${stats['beforeTokens']}', '${stats['afterTokens']}');
          },
        ),
      ],
    );
  }

  Widget _numberRow(String label, String hint, String field, {bool nullable = false}) {
    return SettingsRow(
      label: label,
      description: hint,
      control: SizedBox(
        width: 120,
        child: TextFormField(
          initialValue: _compression[field] == null ? '' : '${_compression[field]}',
          keyboardType: TextInputType.number,
          onChanged: (value) {
            final number = int.tryParse(value.trim());
            if (number == null && !nullable) return;
            _update(() => _compression[field] = number);
          },
        ),
      ),
    );
  }

  static int _levelRank(String level) => <String>['off', 'lossless', 'balanced', 'aggressive'].indexOf(level);

  static String _levelLabel(AppL10n t, String level) => switch (level) {
        'lossless' => t.levelLossless,
        'balanced' => t.levelBalanced,
        _ => t.levelAggressive,
      };

  static String _levelHint(AppL10n t, String level) => switch (level) {
        'lossless' => t.levelLosslessHint,
        'balanced' => t.levelBalancedHint,
        _ => t.levelAggressiveHint,
      };

  static String _engineLabel(AppL10n t, String engine) => switch (engine) {
        'whitespace' => t.engWhitespace,
        'jsonMinify' => t.engJsonMinify,
        'dedupe' => t.engDedupe,
        'repeatedLines' => t.engRepeatedLines,
        'jsonTables' => t.engJsonTables,
        'trimToolOutput' => t.engTrimToolOutput,
        'maskOldToolOutput' => t.engMaskOldToolOutput,
        'condenseHistory' => t.engCondenseHistory,
        'tokenTarget' => t.engTokenTarget,
        _ => engine,
      };

  static String _engineHint(AppL10n t, String engine) => switch (engine) {
        'whitespace' => t.engWhitespaceHint,
        'jsonMinify' => t.engJsonMinifyHint,
        'dedupe' => t.engDedupeHint,
        'repeatedLines' => t.engRepeatedLinesHint,
        'jsonTables' => t.engJsonTablesHint,
        'trimToolOutput' => t.engTrimToolOutputHint,
        'maskOldToolOutput' => t.engMaskOldToolOutputHint,
        'condenseHistory' => t.engCondenseHistoryHint,
        'tokenTarget' => t.engTokenTargetHint,
        _ => '',
      };
}

class _LevelCard extends StatelessWidget {
  const _LevelCard({required this.title, required this.description, required this.selected, required this.onTap});

  final String title;
  final String description;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    final radius = BorderRadius.circular(AppRadius.card);
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Material(
        color: selected ? palette.accentSoft : palette.surface,
        shape: RoundedRectangleBorder(borderRadius: radius, side: BorderSide(color: selected ? palette.accent.withValues(alpha: 0.5) : palette.border)),
        child: InkWell(
          borderRadius: radius,
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Icon(selected ? Icons.radio_button_checked_rounded : Icons.radio_button_off_rounded, size: 18, color: selected ? palette.accent : palette.textMuted),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(title, style: TextStyle(fontWeight: FontWeight.w600, color: palette.text)),
                      const SizedBox(height: 3),
                      Text(description, style: TextStyle(fontSize: 13, color: palette.textSoft, height: 1.45)),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _Expandable extends StatefulWidget {
  const _Expandable({required this.title, required this.child});

  final String title;
  final Widget child;

  @override
  State<_Expandable> createState() => _ExpandableState();
}

class _ExpandableState extends State<_Expandable> {
  bool _open = false;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            onPressed: () => setState(() => _open = !_open),
            icon: Icon(_open ? Icons.expand_less_rounded : Icons.expand_more_rounded, size: 18),
            label: Text(widget.title),
          ),
        ),
        if (_open) ...<Widget>[const SizedBox(height: 8), widget.child],
        const SizedBox(height: 12),
      ],
    );
  }
}

/// Runs the current (unsaved) settings on a sample text; nothing is sent to
/// any model except the optional AI detection.
class _TryIt extends StatefulWidget {
  const _TryIt({super.key, required this.controller, required this.settings, required this.hint, required this.sample, required this.describe, this.role = 'user'});

  final NeoRouterController controller;
  final Map<String, Object?> Function() settings;
  final String hint;
  final String sample;
  final String Function(Map<String, dynamic>) describe;
  final String role;

  @override
  State<_TryIt> createState() => _TryItState();
}

class _TryItState extends State<_TryIt> {
  late final TextEditingController _input = TextEditingController(text: widget.sample);
  Map<String, dynamic>? _result;
  bool _running = false;
  String? _error;

  @override
  void dispose() {
    _input.dispose();
    super.dispose();
  }

  Future<void> _run() async {
    setState(() {
      _running = true;
      _error = null;
    });
    try {
      final result = await widget.controller.api.processingPreview(_input.text, widget.settings(), role: widget.role);
      setState(() => _result = result);
    } on ApiException catch (error) {
      setState(() => _error = error.message);
    } finally {
      if (mounted) setState(() => _running = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final messages = ((_result?['messages'] as List?) ?? const <Object>[]).cast<Map>();
    final output = messages.isEmpty ? '' : '${messages.last['content']}';
    return SettingsGroup(
      title: t.tryItTitle,
      description: widget.hint,
      children: <Widget>[
        Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              TextField(controller: _input, minLines: 4, maxLines: 12, style: const TextStyle(fontSize: 13.5, height: 1.45)),
              const SizedBox(height: 12),
              Row(
                children: <Widget>[
                  OutlinedButton.icon(
                    onPressed: _running ? null : _run,
                    icon: _running ? const SizedBox.square(dimension: 14, child: CircularProgressIndicator(strokeWidth: 2)) : const Icon(Icons.play_arrow_rounded, size: 18),
                    label: Text(t.tryItRun),
                  ),
                  const SizedBox(width: 12),
                  if (_result != null) Expanded(child: Text(widget.describe(_result!), style: TextStyle(color: palette.textSoft, fontSize: 13))),
                ],
              ),
              if (_error != null) ...<Widget>[const SizedBox(height: 12), InlineError(message: _error!)],
              if (_result != null) ...<Widget>[
                const SizedBox(height: 12),
                Text(t.tryItSent, style: TextStyle(color: palette.textMuted, fontSize: 12.5)),
                const SizedBox(height: 6),
                Container(
                  padding: const EdgeInsets.all(14),
                  decoration: BoxDecoration(color: palette.surfaceRaised, borderRadius: BorderRadius.circular(AppRadius.control)),
                  child: SelectableText(output, style: GoogleFonts.geistMono(fontSize: 12.5, height: 1.55, color: palette.text)),
                ),
              ],
            ],
          ),
        ),
      ],
    );
  }
}
