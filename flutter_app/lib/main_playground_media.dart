import 'dart:async';
import 'dart:convert';
import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:url_launcher/url_launcher.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/backend_client.dart';
import 'src/capabilities.dart';
import 'src/web_media.dart';

/// The playground's non-chat modes. One state serves every kind, so audio
/// read aloud in Speech can be transcribed again in Transcription.
class MediaPlayground extends StatefulWidget {
  const MediaPlayground({
    super.key,
    required this.controller,
    required this.kind,
    required this.routing,
    required this.controls,
    required this.summary,
    required this.model,
    required this.freeOnly,
    required this.onAllowPaid,
    required this.onUseAuto,
    required this.onConnected,
  });

  final NeoRouterController controller;
  final String kind;

  /// keyId, model and freeOnly for the next request.
  final Map<String, Object?> Function() routing;
  final Widget controls;

  /// How many models (and free ones) the user has for this kind.
  final CapabilitySummary? summary;
  final String model;
  final bool freeOnly;

  /// Turns Free only off; null while the key only allows free models.
  final VoidCallback? onAllowPaid;
  final VoidCallback onUseAuto;

  /// A provider was connected from here: reload the modes.
  final VoidCallback onConnected;

  @override
  State<MediaPlayground> createState() => _MediaPlaygroundState();
}

class _MediaPlaygroundState extends State<MediaPlayground> {
  final Map<String, TextEditingController> _inputs = <String, TextEditingController>{};
  // Speech: the voices of the chosen model, which one, and how fast.
  List<Map<String, dynamic>>? _voices;
  String? _voicesFor;
  String? _voiceId;
  double _speed = 1;
  String _spokenText = '';
  String? _spokenVoice;
  bool _connecting = false;
  // System One: the rules for a topic check, or a question and its options.
  final TextEditingController _policy = TextEditingController();
  final TextEditingController _question = TextEditingController();
  final TextEditingController _choices = TextEditingController();
  final Map<String, Map<String, dynamic>> _results = <String, Map<String, dynamic>>{};
  final Map<String, ApiException> _errors = <String, ApiException>{};
  final Map<String, int> _latency = <String, int>{};
  String _size = '1024x1024';
  int _seconds = 4;
  bool _translate = false;
  String _check = 'safety';
  String _units = 'metric';
  bool _hourly = false;
  bool _running = false;
  PickedFile? _file;
  ({Uint8List bytes, String mime})? _spoken;
  AudioHandle? _playing;
  Timer? _poll;

  TextEditingController _input(String kind) => _inputs.putIfAbsent(kind, TextEditingController.new);

  @override
  void dispose() {
    for (final controller in _inputs.values) {
      controller.dispose();
    }
    _policy.dispose();
    _question.dispose();
    _choices.dispose();
    _playing?.stop();
    _poll?.cancel();
    super.dispose();
  }

  Future<void> _run() async {
    // The button and the keyboard shortcut share this path. A second action
    // while the first request is in flight must not send another provider call.
    if (_running) return;
    final kind = widget.kind;
    final text = _input(kind).text.trim();
    final api = widget.controller.api;
    final body = <String, Object?>{...widget.routing()};
    switch (kind) {
      case 'embedding':
        final lines = text.split('\n').map((line) => line.trim()).where((line) => line.isNotEmpty).toList();
        if (lines.isEmpty) return;
        body['input'] = lines;
      case 'image':
        if (text.isEmpty) return;
        body.addAll(<String, Object?>{'prompt': text, 'size': _size});
      case 'speech':
        if (text.isEmpty) return;
        body.addAll(<String, Object?>{'input': text, 'voice': _voiceId, if (_speed != 1) 'speed': _speed});
        _spokenText = text;
        _spokenVoice = _voiceName(_voiceId);
      case 'transcription':
        final audio = _file?.bytes ?? _spoken?.bytes;
        if (audio == null) return;
        body.addAll(<String, Object?>{
          'audio': base64Encode(audio),
          'filename': _file?.name ?? 'speech.wav',
          'mime': _file?.mime ?? _spoken?.mime,
          'translate': _translate,
        });
      case 'moderation' when _check == 'decide':
        final question = _question.text.trim();
        if (text.isEmpty || question.isEmpty) return;
        final options = _choices.text.split('\n').map((line) => line.trim()).where((line) => line.isNotEmpty).toSet().toList();
        // Two or more options make a choice; none asks a yes-or-no question.
        body.addAll(<String, Object?>{
          'state': <String, Object?>{'text': text},
          'questions': <String, Object?>{
            'answer': options.length >= 2
                ? <String, Object?>{'type': 'choice', 'instructions': question, 'criteria': <String, String>{for (final option in options) option: option}}
                : <String, Object?>{'type': 'noul', 'instructions': question},
          },
        });
      case 'moderation':
        if (text.isEmpty) return;
        final policy = _policy.text.trim();
        if (_check == 'topic' && policy.isEmpty) return;
        body.addAll(<String, Object?>{'input': text, 'check': _check, if (_check == 'topic') 'policy': policy});
      case 'video':
        if (text.isEmpty) return;
        body.addAll(<String, Object?>{'prompt': text, 'seconds': _seconds});
      case 'search':
        if (text.isEmpty) return;
        body.addAll(<String, Object?>{'query': text, 'max_results': 8});
      case 'weather':
        if (text.isEmpty) return;
        // "52.52, 13.41" is read as coordinates, anything else as a place name.
        final match = RegExp(r'^\s*(-?\d+(?:\.\d+)?)\s*,\s*(-?\d+(?:\.\d+)?)\s*$').firstMatch(text);
        body.addAll(<String, Object?>{
          'location': match == null ? text : <String, Object?>{'latitude': double.parse(match.group(1)!), 'longitude': double.parse(match.group(2)!)},
          'current': true,
          'daily': true,
          'hourly': _hourly,
          'days': 5,
          'units': _units,
        });
    }
    setState(() {
      _running = true;
      _errors.remove(kind);
    });
    final started = DateTime.now();
    try {
      final result = await api.playgroundMedia(kind == 'moderation' && _check == 'decide' ? 'decision' : kind, body);
      if (!mounted) return;
      setState(() {
        _results[kind] = result;
        _latency[kind] = DateTime.now().difference(started).inMilliseconds;
        if (kind == 'speech') _spoken = (bytes: base64Decode(result['audio'] as String), mime: '${result['mime']}');
      });
      if (kind == 'video') _watchVideo('${result['id']}');
    } on ApiException catch (error) {
      if (mounted) setState(() => _errors[kind] = error);
    } finally {
      if (mounted) setState(() => _running = false);
    }
  }

  void _watchVideo(String id) {
    _poll?.cancel();
    _poll = Timer.periodic(const Duration(seconds: 5), (timer) async {
      try {
        final job = await widget.controller.api.playgroundVideo(id);
        if (!mounted) return timer.cancel();
        setState(() => _results['video'] = job);
        if (job['status'] == 'completed' || job['status'] == 'failed') timer.cancel();
      } on ApiException {
        timer.cancel();
      }
    });
  }

  Future<void> _downloadVideo(String id) async {
    final content = await widget.controller.api.playgroundVideoContent(id);
    downloadBytes(base64Decode(content['video'] as String), '${content['mime']}', '$id.mp4');
  }

  void _togglePlay() {
    final spoken = _spoken;
    if (_playing != null) {
      _playing!.stop();
      setState(() => _playing = null);
      return;
    }
    if (spoken == null) return;
    final handle = playAudio(spoken.bytes, spoken.mime);
    setState(() => _playing = handle);
    handle.done.future.then((_) {
      if (mounted && identical(_playing, handle)) setState(() => _playing = null);
    });
  }

  @override
  void initState() {
    super.initState();
    _loadVoices();
  }

  @override
  void didUpdateWidget(MediaPlayground oldWidget) {
    super.didUpdateWidget(oldWidget);
    _loadVoices();
  }

  // The voice list follows the chosen model: each provider has its own voices.
  Future<void> _loadVoices() async {
    if (widget.kind != 'speech' || _voicesFor == widget.model || (widget.summary?.total ?? 0) == 0) return;
    final model = widget.model;
    _voicesFor = model;
    try {
      final voices = await widget.controller.api.playgroundVoices(model);
      if (!mounted || model != widget.model) return;
      setState(() {
        _voices = voices;
        if (!voices.any((voice) => voice['id'] == _voiceId)) _voiceId = null;
      });
    } on ApiException {
      if (mounted) setState(() => _voices = const <Map<String, dynamic>>[]);
    }
  }

  String? _voiceName(String? id) => id == null ? null : '${_voices?.firstWhere((voice) => voice['id'] == id, orElse: () => <String, dynamic>{'name': id})['name']}';

  // Open-Meteo needs no key, so weather can start with one click.
  Future<void> _connectOpenMeteo() async {
    setState(() => _connecting = true);
    try {
      await widget.controller.api.createAccount(<String, Object?>{'definitionId': 'open_meteo', 'slug': 'open-meteo'});
      widget.onConnected();
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _connecting = false);
    }
  }

  Future<void> _chooseFile() async {
    final picked = await pickFile(accept: 'audio/*,video/mp4,video/webm');
    if (picked != null) setState(() => _file = picked);
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final kind = widget.kind;
    final summary = widget.summary;
    if (summary == null || summary.total == 0) return _notSetUp(t, palette);
    return Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 780),
        child: ListView(
          padding: const EdgeInsets.only(bottom: 24),
          children: <Widget>[
            Text(_hint(t), style: TextStyle(color: palette.textSoft, height: 1.45)),
            const SizedBox(height: AppSpacing.md),
            if (widget.freeOnly && summary.free == 0) ...<Widget>[
              FreeOnlyNotice(onAllowPaid: widget.onAllowPaid),
              const SizedBox(height: AppSpacing.md),
            ],
            AppCard(
              padding: const EdgeInsets.fromLTRB(16, 8, 12, 12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: <Widget>[
                  if (kind == 'transcription') _audioSource(t, palette) else _textInput(t),
                  const SizedBox(height: AppSpacing.sm),
                  _options(t),
                  const SizedBox(height: AppSpacing.sm),
                  Row(
                    children: <Widget>[
                      Expanded(child: widget.controls),
                      const SizedBox(width: 10),
                      FilledButton(
                        onPressed: _running ? null : _run,
                        child: _running ? const SizedBox.square(dimension: 16, child: CircularProgressIndicator(strokeWidth: 2)) : Text(_runLabel(t)),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            if (_errors[kind] != null) ...<Widget>[
              const SizedBox(height: AppSpacing.md),
              PlaygroundProblem(
                error: _errors[kind]!,
                controller: widget.controller,
                freeOnly: widget.freeOnly,
                onAllowPaid: widget.onAllowPaid,
                onUseAuto: widget.onUseAuto,
                onRetry: _run,
              ),
            ],
            if (_results[kind] != null) ...<Widget>[const SizedBox(height: AppSpacing.lg), _result(context, kind, _results[kind]!)],
          ],
        ),
      ),
    );
  }

  // Nothing connected for this kind yet: say so, and offer the way in.
  Widget _notSetUp(AppL10n t, NeoRouterPalette palette) {
    final info = capabilityInfo(widget.kind);
    return Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 440),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            Container(
              width: 52,
              height: 52,
              decoration: BoxDecoration(color: palette.accentSoft, borderRadius: BorderRadius.circular(16)),
              child: Icon(info.icon, color: palette.accent),
            ),
            const SizedBox(height: 16),
            Text(t.pgNotSetUpTitle(info.label(t)), textAlign: TextAlign.center, style: displayTitleStyle(palette, size: 20)),
            const SizedBox(height: 8),
            Text(info.description(t), textAlign: TextAlign.center, style: TextStyle(color: palette.textSoft, height: 1.45)),
            const SizedBox(height: 20),
            if (widget.kind == 'weather') ...<Widget>[
              FilledButton.icon(
                onPressed: _connecting ? null : _connectOpenMeteo,
                icon: _connecting ? const SizedBox.square(dimension: 16, child: CircularProgressIndicator(strokeWidth: 2)) : const Icon(Icons.wb_sunny_outlined, size: 18),
                label: Text(t.pgConnectOpenMeteo),
              ),
              const SizedBox(height: 6),
              Text(t.pgConnectOpenMeteoHint, style: TextStyle(color: palette.textMuted, fontSize: 12.5)),
              const SizedBox(height: 12),
              TextButton(onPressed: () => widget.controller.go(AppPage.providers), child: Text(t.pgOtherProviders)),
            ] else
              FilledButton(onPressed: () => widget.controller.go(AppPage.providers), child: Text(t.pgAddProvider)),
          ],
        ),
      ),
    );
  }

  String _hint(AppL10n t) => switch (widget.kind) {
    'embedding' => t.pgEmbedHint,
    'image' => t.pgImageHint,
    'speech' => t.pgSpeechHint,
    'transcription' => t.pgTranscribeHint,
    'moderation' => _check == 'decide' ? t.pgDecideHint : t.pgCheckHint,
    'search' => t.pgSearchHint,
    'weather' => t.pgWeatherHint,
    _ => t.pgVideoHint,
  };

  String _runLabel(AppL10n t) => switch (widget.kind) {
    'embedding' => t.pgEmbedRun,
    'image' => t.pgImageRun,
    'speech' => t.pgSpeechRun,
    'transcription' => t.pgTranscribeRun,
    'moderation' => _check == 'decide' ? t.pgDecideRun : t.pgCheckRun,
    'search' => t.pgSearchRun,
    'weather' => t.pgWeatherRun,
    _ => t.pgVideoRun,
  };

  Widget _textInput(AppL10n t) => CallbackShortcuts(
    bindings: <ShortcutActivator, VoidCallback>{const SingleActivator(LogicalKeyboardKey.enter, meta: true): _run},
    child: TextField(
      controller: _input(widget.kind),
      minLines: widget.kind == 'embedding'
          ? 3
          : widget.kind == 'search' || widget.kind == 'weather'
          ? 1
          : 2,
      maxLines: 10,
      style: const TextStyle(fontSize: 14.5, height: 1.45),
      decoration: const InputDecoration(filled: false, border: InputBorder.none, enabledBorder: InputBorder.none, focusedBorder: InputBorder.none),
    ),
  );

  Widget _audioSource(AppL10n t, NeoRouterPalette palette) => Padding(
    padding: const EdgeInsets.only(top: 8),
    child: Wrap(
      spacing: 8,
      runSpacing: 8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: <Widget>[
        OutlinedButton.icon(onPressed: _chooseFile, icon: const Icon(Icons.upload_file_outlined, size: 17), label: Text(t.pgChooseFile)),
        if (_spoken != null) ChoiceChip(label: Text(t.pgUseSpeech), selected: _file == null, onSelected: (_) => setState(() => _file = null)),
        if (_file != null)
          Text('${_file!.name} · ${(_file!.bytes.length / 1024).toStringAsFixed(0)} KB', style: TextStyle(color: palette.textSoft, fontSize: 13)),
      ],
    ),
  );

  Widget _options(AppL10n t) {
    switch (widget.kind) {
      case 'image':
        return Wrap(
          spacing: 6,
          children: <Widget>[
            for (final size in const <String>['1024x1024', '1536x1024', '1024x1536'])
              ChoiceChip(label: Text(size.replaceAll('x', ' × ')), selected: _size == size, onSelected: (_) => setState(() => _size = size)),
          ],
        );
      case 'speech':
        final palette = neoRouterPaletteOf(context);
        return Wrap(
          spacing: 6,
          runSpacing: 6,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: <Widget>[
            PopupMenuButton<String>(
              tooltip: t.pgVoice,
              enabled: _voices != null,
              onSelected: (value) => setState(() => _voiceId = value.isEmpty ? null : value),
              constraints: const BoxConstraints(maxHeight: 420, minWidth: 220),
              itemBuilder: (_) => <PopupMenuEntry<String>>[
                PopupMenuItem<String>(value: '', child: Text(t.pgVoiceDefault)),
                const PopupMenuDivider(),
                for (final voice in _voices ?? const <Map<String, dynamic>>[])
                  PopupMenuItem<String>(
                    value: '${voice['id']}',
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisSize: MainAxisSize.min,
                      children: <Widget>[
                        Text('${voice['name']}', style: TextStyle(fontWeight: voice['id'] == _voiceId ? FontWeight.w600 : null)),
                        if (voice['description'] != null) Text('${voice['description']}', style: TextStyle(fontSize: 12, color: palette.textMuted)),
                      ],
                    ),
                  ),
              ],
              child: Container(
                padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 7),
                decoration: BoxDecoration(border: Border.all(color: palette.borderStrong), borderRadius: BorderRadius.circular(AppRadius.pill)),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: <Widget>[
                    Icon(Icons.record_voice_over_outlined, size: 16, color: palette.accent),
                    const SizedBox(width: 8),
                    Text(_voices == null ? t.pgVoiceLoading : (_voiceName(_voiceId) ?? t.pgVoiceDefault), style: TextStyle(fontSize: 13, color: palette.text)),
                    const SizedBox(width: 4),
                    Icon(Icons.expand_more_rounded, size: 16, color: palette.textMuted),
                  ],
                ),
              ),
            ),
            const SizedBox(width: 6),
            for (final speed in const <double>[0.75, 1, 1.25, 1.5])
              ChoiceChip(label: Text('$speed×'.replaceAll('.0×', '×')), selected: _speed == speed, onSelected: (_) => setState(() => _speed = speed), visualDensity: VisualDensity.compact),
          ],
        );
      case 'transcription':
        return Align(
          alignment: Alignment.centerLeft,
          child: FilterChip(label: Text(t.pgTranslate), selected: _translate, onSelected: (value) => setState(() => _translate = value)),
        );
      case 'moderation':
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: <Widget>[
                for (final (value, label) in <(String, String)>[
                  ('safety', t.pgCheckSafety),
                  ('prompt_injection', t.pgCheckInjection),
                  ('topic', t.pgCheckTopic),
                  ('decide', t.pgDecide),
                ])
                  ChoiceChip(label: Text(label), selected: _check == value, onSelected: (_) => setState(() => _check = value)),
              ],
            ),
            if (_check == 'topic') ...<Widget>[
              const SizedBox(height: AppSpacing.sm),
              TextField(controller: _policy, minLines: 2, maxLines: 6, decoration: InputDecoration(isDense: true, labelText: t.pgTopicPolicy, hintText: t.pgTopicPolicyHint)),
            ],
            if (_check == 'decide') ...<Widget>[
              const SizedBox(height: AppSpacing.sm),
              TextField(controller: _question, decoration: InputDecoration(isDense: true, labelText: t.pgDecideQuestion, hintText: t.pgDecideQuestionHint)),
              const SizedBox(height: AppSpacing.sm),
              TextField(controller: _choices, minLines: 2, maxLines: 8, decoration: InputDecoration(isDense: true, labelText: t.pgDecideOptions, hintText: t.pgDecideOptionsHint)),
            ],
          ],
        );
      case 'video':
        return Wrap(
          spacing: 6,
          children: <Widget>[
            for (final seconds in const <int>[4, 8, 12])
              ChoiceChip(label: Text(t.pgSeconds('$seconds')), selected: _seconds == seconds, onSelected: (_) => setState(() => _seconds = seconds)),
          ],
        );
      case 'weather':
        return Wrap(
          spacing: 6,
          runSpacing: 6,
          children: <Widget>[
            for (final (value, label) in <(String, String)>[('metric', t.pgWeatherMetric), ('imperial', t.pgWeatherImperial)])
              ChoiceChip(label: Text(label), selected: _units == value, onSelected: (_) => setState(() => _units = value)),
            FilterChip(label: Text(t.pgWeatherHourly), selected: _hourly, onSelected: (value) => setState(() => _hourly = value)),
          ],
        );
      default:
        return const SizedBox.shrink();
    }
  }

  // Weather: now, the next days and, when asked for, the next hours.
  Widget _weather(AppL10n t, NeoRouterPalette palette, Map<String, dynamic> result, String? model) {
    final imperial = result['units'] == 'imperial';
    final degrees = imperial ? '°F' : '°C';
    final speed = imperial ? 'mph' : 'km/h';
    String number(Object? value) => value is num ? (value == value.roundToDouble() ? value.toInt().toString() : value.toStringAsFixed(1)) : '–';
    final location = Map<String, dynamic>.from(result['location'] as Map? ?? const <String, dynamic>{});
    final current = result['current'] is Map ? Map<String, dynamic>.from(result['current'] as Map) : null;
    final daily = ((result['daily'] as List?) ?? const <Object>[]).cast<Map>();
    final hourly = ((result['hourly'] as List?) ?? const <Object>[]).cast<Map>().take(24).toList();
    final place = '${location['name'] ?? ''}'.isNotEmpty ? '${location['name']}' : '${number(location['latitude'])}, ${number(location['longitude'])}';
    final soft = TextStyle(color: palette.textSoft, fontSize: 13);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        AppCard(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(place, style: TextStyle(color: palette.textMuted, fontSize: 12)),
              if (current != null) ...<Widget>[
                const SizedBox(height: 6),
                Text('${number(current['temperature'])}$degrees', style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 28)),
                if (current['condition'] != null) Text('${current['condition']}', style: const TextStyle(fontSize: 14.5)),
                const SizedBox(height: 6),
                Text(
                  t.pgWeatherNow(number(current['feels_like']) + degrees, number(current['humidity']), '${number(current['wind_speed'])} $speed'),
                  style: soft,
                ),
              ],
            ],
          ),
        ),
        if (daily.isNotEmpty) ...<Widget>[
          const SizedBox(height: 10),
          AppCard(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
            child: Column(
              children: <Widget>[
                for (final day in daily)
                  Padding(
                    padding: const EdgeInsets.symmetric(vertical: 6),
                    child: Row(
                      children: <Widget>[
                        SizedBox(width: 96, child: Text('${day['date']}', style: const TextStyle(fontSize: 13.5))),
                        Expanded(child: Text('${day['condition'] ?? ''}', style: soft, overflow: TextOverflow.ellipsis)),
                        if (day['precipitation_probability'] is num) Text('${number(day['precipitation_probability'])}%  ', style: soft),
                        Text('${number(day['temperature_min'])}° / ${number(day['temperature_max'])}°', style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 13.5)),
                      ],
                    ),
                  ),
              ],
            ),
          ),
        ],
        if (hourly.isNotEmpty) ...<Widget>[
          const SizedBox(height: 10),
          Text(t.pgWeatherHourly, style: TextStyle(color: palette.textMuted, fontSize: 12)),
          const SizedBox(height: 6),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: <Widget>[
              for (final hour in hourly)
                MetaPill(label: '${'${hour['time']}'.split('T').last.substring(0, 5)} · ${number(hour['temperature'])}°'),
            ],
          ),
        ],
        _meta(model),
      ],
    );
  }

  // A decision: the picked option (or yes / no) and how likely each one was.
  Widget _decision(AppL10n t, NeoRouterPalette palette, Map<String, dynamic> answer, String? model) {
    final yes = (answer['noul'] as num?)?.toDouble();
    final probabilities = <String, double>{
      if (yes != null) ...<String, double>{t.pgYes: yes, t.pgNo: 1 - yes},
      for (final entry in Map<String, dynamic>.from(answer['probabilities'] as Map? ?? const <String, dynamic>{}).entries)
        if (entry.value is num) entry.key: (entry.value as num).toDouble(),
    };
    final picked = answer['choice']?.toString() ?? (yes == null ? null : (yes >= 0.5 ? t.pgYes : t.pgNo));
    final ranked = probabilities.entries.toList()..sort((a, b) => b.value.compareTo(a.value));
    return AppCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(picked ?? '—', style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 16)),
          for (final entry in ranked) ...<Widget>[
            const SizedBox(height: 10),
            Row(
              children: <Widget>[
                Expanded(child: Text(entry.key, style: TextStyle(color: palette.textSoft, fontSize: 13))),
                Text('${(entry.value * 100).round()} %', style: TextStyle(color: palette.textMuted, fontSize: 12.5)),
              ],
            ),
            const SizedBox(height: 4),
            ClipRRect(
              borderRadius: BorderRadius.circular(4),
              child: LinearProgressIndicator(value: entry.value.clamp(0, 1), minHeight: 6, color: entry.key == picked ? palette.accent : palette.textMuted, backgroundColor: palette.surfaceRaised),
            ),
          ],
          _meta(model),
        ],
      ),
    );
  }

  Widget _meta(String? model) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    if (model == null) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Text(t.routedTo(shortModelName(model), formatMs(_latency[widget.kind])), style: TextStyle(color: palette.textMuted, fontSize: 12)),
    );
  }

  Widget _result(BuildContext context, String kind, Map<String, dynamic> result) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final model = result['model'] as String?;
    switch (kind) {
      case 'embedding':
        final vectors = (result['data'] as List).map((item) => ((item as Map)['embedding'] as List).cast<num>()).toList();
        final labels = _input('embedding').text.split('\n').map((line) => line.trim()).where((line) => line.isNotEmpty).toList();
        return AppCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(t.pgEmbedResult('${vectors.length}', '${vectors.first.length}'), style: const TextStyle(fontWeight: FontWeight.w600)),
              const SizedBox(height: 6),
              SelectableText(
                '[${vectors.first.take(6).map((value) => value.toStringAsFixed(4)).join(', ')}, …]',
                style: TextStyle(fontFamily: 'monospace', fontSize: 12.5, color: palette.textSoft),
              ),
              if (vectors.length > 1) ...<Widget>[
                const SizedBox(height: AppSpacing.md),
                Text(t.pgSimilarity, style: const TextStyle(fontWeight: FontWeight.w600)),
                const SizedBox(height: 6),
                for (var i = 0; i < vectors.length && i < 6; i++)
                  for (var j = i + 1; j < vectors.length && j < 6; j++)
                    _SimilarityRow(
                      a: labels.elementAtOrNull(i) ?? '#${i + 1}',
                      b: labels.elementAtOrNull(j) ?? '#${j + 1}',
                      value: _cosine(vectors[i], vectors[j]),
                    ),
              ],
              if (model != null) ...<Widget>[
                const SizedBox(height: AppSpacing.sm),
                InlineHint(message: t.pgPinned(shortModelName(model)), icon: Icons.push_pin_outlined),
              ],
              _meta(model),
            ],
          ),
        );
      case 'image':
        final images = (result['data'] as List).map((item) => base64Decode((item as Map)['b64_json'] as String)).toList();
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            for (final (index, bytes) in images.indexed)
              Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: Stack(
                  children: <Widget>[
                    ClipRRect(
                      borderRadius: BorderRadius.circular(AppRadius.card),
                      child: Image.memory(bytes, fit: BoxFit.contain),
                    ),
                    Positioned(
                      right: 8,
                      top: 8,
                      child: IconButton.filledTonal(
                        tooltip: t.pgDownload,
                        onPressed: () => downloadBytes(bytes, 'image/png', 'neorouter-${index + 1}.png'),
                        icon: const Icon(Icons.download_rounded, size: 18),
                      ),
                    ),
                  ],
                ),
              ),
            _meta(model),
          ],
        );
      case 'speech':
        return AppCard(
          child: Row(
            children: <Widget>[
              IconButton.filled(
                iconSize: 26,
                style: IconButton.styleFrom(backgroundColor: palette.accent, foregroundColor: palette.onAccent, fixedSize: const Size(52, 52)),
                tooltip: _playing == null ? t.pgPlay : t.pgStop,
                onPressed: _togglePlay,
                icon: Icon(_playing == null ? Icons.play_arrow_rounded : Icons.stop_rounded),
              ),
              const SizedBox(width: 16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(_spokenVoice ?? t.pgVoiceDefault, style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 15)),
                    const SizedBox(height: 2),
                    Text(_spokenText, maxLines: 2, overflow: TextOverflow.ellipsis, style: TextStyle(color: palette.textSoft, fontSize: 13, height: 1.4)),
                    _meta(model),
                  ],
                ),
              ),
              IconButton(
                tooltip: t.pgDownload,
                onPressed: _spoken == null ? null : () => downloadBytes(_spoken!.bytes, _spoken!.mime, 'speech.${result['format'] ?? 'audio'}'),
                icon: const Icon(Icons.download_rounded, size: 20),
              ),
            ],
          ),
        );
      case 'transcription':
        final text = '${result['text'] ?? ''}';
        return AppCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Row(
                children: <Widget>[
                  Expanded(child: SelectableText(text, style: const TextStyle(fontSize: 14.5, height: 1.55))),
                  IconButton(
                    tooltip: t.copy,
                    onPressed: () => Clipboard.setData(ClipboardData(text: text)),
                    icon: const Icon(Icons.copy_rounded, size: 17),
                  ),
                ],
              ),
              _meta(model),
            ],
          ),
        );
      case 'moderation' when result['answers'] is Map:
        return _decision(t, palette, Map<String, dynamic>.from((result['answers'] as Map)['answer'] as Map? ?? const <String, dynamic>{}), model);
      case 'moderation':
        final verdict = Map<String, dynamic>.from((result['results'] as List).first as Map);
        final flagged = verdict['flagged'] == true;
        final categories = Map<String, dynamic>.from(verdict['categories'] as Map? ?? const <String, dynamic>{});
        final hits = categories.entries.where((entry) => entry.value == true).map((entry) => entry.key).toList();
        return AppCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Row(
                children: <Widget>[
                  Icon(flagged ? Icons.gpp_maybe_outlined : Icons.verified_user_outlined, color: flagged ? palette.error : palette.success, size: 20),
                  const SizedBox(width: 8),
                  Text(flagged ? t.pgFlagged : t.pgSafe, style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 15)),
                ],
              ),
              if (hits.isNotEmpty) ...<Widget>[
                const SizedBox(height: 10),
                Wrap(spacing: 6, runSpacing: 6, children: <Widget>[for (final hit in hits) MetaPill(label: hit.replaceAll('_', ' '))]),
              ],
              if (verdict['rationale'] != null) ...<Widget>[
                const SizedBox(height: 10),
                Text('${verdict['rationale']}', style: TextStyle(color: palette.textSoft, height: 1.45)),
              ],
              _meta(model),
            ],
          ),
        );
      case 'search':
        final results = ((result['results'] as List?) ?? const <Object>[]).cast<Map>();
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            if (results.isEmpty) Text(t.pgNoResults, style: TextStyle(color: palette.textSoft)),
            for (final item in results)
              Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: AppCard(
                  padding: const EdgeInsets.all(16),
                  onTap: () => launchUrl(Uri.parse('${item['url']}')),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text('${item['title']}', style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 14.5)),
                      const SizedBox(height: 2),
                      Text(
                        '${item['url']}',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(color: palette.textMuted, fontSize: 12),
                      ),
                      if ('${item['snippet'] ?? ''}'.isNotEmpty) ...<Widget>[
                        const SizedBox(height: 6),
                        Text(
                          '${item['snippet']}',
                          maxLines: 3,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(color: palette.textSoft, height: 1.45, fontSize: 13),
                        ),
                      ],
                    ],
                  ),
                ),
              ),
            _meta(model),
          ],
        );
      case 'weather':
        return _weather(t, palette, result, model);
      default:
        final status = '${result['status']}';
        final done = status == 'completed';
        return AppCard(
          child: Row(
            children: <Widget>[
              if (!done && status != 'failed') ...<Widget>[
                const SizedBox.square(dimension: 16, child: CircularProgressIndicator(strokeWidth: 2)),
                const SizedBox(width: 12),
              ],
              Expanded(
                child: Text(t.pgVideoStatus(status.replaceAll('_', ' ')), style: TextStyle(color: status == 'failed' ? palette.error : palette.text)),
              ),
              if (done)
                FilledButton.tonalIcon(
                  onPressed: () => _downloadVideo('${result['id']}'),
                  icon: const Icon(Icons.download_rounded, size: 17),
                  label: Text(t.pgDownload),
                ),
            ],
          ),
        );
    }
  }

  static double _cosine(List<num> a, List<num> b) {
    var dot = 0.0;
    var na = 0.0;
    var nb = 0.0;
    for (var i = 0; i < a.length && i < b.length; i++) {
      dot += a[i] * b[i];
      na += a[i] * a[i];
      nb += b[i] * b[i];
    }
    return na == 0 || nb == 0 ? 0 : dot / (math.sqrt(na) * math.sqrt(nb));
  }
}

class _SimilarityRow extends StatelessWidget {
  const _SimilarityRow({required this.a, required this.b, required this.value});

  final String a;
  final String b;
  final double value;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Row(
        children: <Widget>[
          Expanded(
            child: Text(
              '$a ↔ $b',
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(color: palette.textSoft, fontSize: 13),
            ),
          ),
          const SizedBox(width: 12),
          SizedBox(
            width: 120,
            child: ClipRRect(
              borderRadius: BorderRadius.circular(AppRadius.pill),
              child: LinearProgressIndicator(value: value.clamp(0, 1), minHeight: 6, backgroundColor: palette.surfaceRaised, color: palette.accent),
            ),
          ),
          const SizedBox(width: 10),
          SizedBox(
            width: 44,
            child: Text(
              value.toStringAsFixed(2),
              textAlign: TextAlign.end,
              style: const TextStyle(fontSize: 13, fontFeatures: <FontFeature>[FontFeature.tabularFigures()]),
            ),
          ),
        ],
      ),
    );
  }
}

/// Free only is on, but none of the user's models of this kind is free.
class FreeOnlyNotice extends StatelessWidget {
  const FreeOnlyNotice({super.key, required this.onAllowPaid});

  final VoidCallback? onAllowPaid;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return Container(
      padding: const EdgeInsets.fromLTRB(14, 10, 8, 10),
      decoration: BoxDecoration(color: palette.accentSoft, borderRadius: BorderRadius.circular(AppRadius.control)),
      child: Row(
        children: <Widget>[
          Icon(Icons.savings_outlined, size: 18, color: palette.accent),
          const SizedBox(width: 10),
          Expanded(child: Text(onAllowPaid == null ? t.pgNoFreeModelsLocked : t.pgNoFreeModels, style: TextStyle(color: palette.text, fontSize: 13.5, height: 1.4))),
          if (onAllowPaid != null) TextButton(onPressed: onAllowPaid, child: Text(t.pgAllowPaid)),
        ],
      ),
    );
  }
}

/// A failed playground request, explained in plain words with the next step.
class PlaygroundProblem extends StatelessWidget {
  const PlaygroundProblem({
    super.key,
    required this.error,
    required this.controller,
    required this.freeOnly,
    required this.onAllowPaid,
    required this.onUseAuto,
    required this.onRetry,
  });

  final ApiException error;
  final NeoRouterController controller;
  final bool freeOnly;
  final VoidCallback? onAllowPaid;
  final VoidCallback onUseAuto;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final retry = TextButton(onPressed: onRetry, child: Text(t.retry));
    final (IconData icon, String title, String body, List<Widget> actions) = switch (error.code) {
      'NO_MODEL_AVAILABLE' when freeOnly => (
        Icons.savings_outlined,
        t.pgProblemNoFreeTitle,
        onAllowPaid == null ? t.pgProblemNoFreeBodyLocked : t.pgProblemNoFreeBody,
        <Widget>[if (onAllowPaid != null) FilledButton(onPressed: onAllowPaid, child: Text(t.pgAllowPaid)), retry],
      ),
      'NO_MODEL_AVAILABLE' => (
        Icons.hourglass_empty_rounded,
        t.pgProblemNoModelTitle,
        error.message,
        <Widget>[retry, TextButton(onPressed: () => controller.go(AppPage.providers), child: Text(t.pgAddProvider))],
      ),
      'ALL_ATTEMPTS_FAILED' => (
        Icons.sync_problem_rounded,
        t.pgProblemFailedTitle,
        error.message,
        <Widget>[FilledButton(onPressed: onRetry, child: Text(t.retry)), TextButton(onPressed: () => controller.go(AppPage.activity), child: Text(t.navLogs))],
      ),
      'MODEL_NOT_ALLOWED' => (
        Icons.block_rounded,
        t.pgProblemNotAllowedTitle,
        error.message,
        <Widget>[FilledButton(onPressed: onUseAuto, child: Text(t.pgUseAuto)), TextButton(onPressed: () => controller.go(AppPage.keys), child: Text(t.navKeys))],
      ),
      'TOKEN_LIMIT_REACHED' || 'BUDGET_EXHAUSTED' || 'KEY_RATE_LIMITED' => (
        Icons.speed_rounded,
        t.pgProblemLimitTitle,
        error.message,
        <Widget>[retry, TextButton(onPressed: () => controller.go(AppPage.keys), child: Text(t.navKeys))],
      ),
      _ => (Icons.error_outline_rounded, t.pgProblemTitle, error.message, <Widget>[retry]),
    };
    return Container(
      padding: const EdgeInsets.fromLTRB(16, 14, 16, 8),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(AppRadius.control),
        border: Border.all(color: palette.borderStrong),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Icon(icon, size: 20, color: palette.warning),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(title, style: TextStyle(fontWeight: FontWeight.w600, color: palette.text, fontSize: 14.5)),
                    const SizedBox(height: 4),
                    Text(body, style: TextStyle(color: palette.textSoft, height: 1.45, fontSize: 13.5)),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Align(alignment: Alignment.centerRight, child: Wrap(spacing: 6, children: actions)),
        ],
      ),
    );
  }
}
