import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';

import '../l10n/gen/app_localizations.dart';
import '../main_controller.dart';
import '../main_shared.dart';
import '../main_spacing.dart';
import '../main_theme.dart';
import '../src/backend_client.dart';
import '../src/models.dart';
import '../src/web_media_stub.dart' if (dart.library.js_interop) '../src/web_media.dart';
import 'app_extension.dart';

/// Offline Subnautica PDA text-to-speech in English and German, running locally
/// on this NeoRouter server via sherpa-onnx.
class SubnauticaVoiceExtension extends AppExtension {
  const SubnauticaVoiceExtension();

  @override
  String get id => 'subnautica_voice';

  @override
  ExtensionCategory get category => ExtensionCategory.localModels;

  @override
  IconData get icon => Icons.record_voice_over_rounded;

  @override
  Color get tint => const Color(0xFF0EA5E9);

  @override
  String title(AppL10n t) => t.extSubnauticaVoiceTitle;

  @override
  String summary(AppL10n t) => t.extSubnauticaVoiceSummary;

  @override
  String? status(AppL10n t, ExtensionInfo info) {
    if (info.status['downloading'] == true) return t.extSubnauticaVoiceStatusDownloading;
    final count = info.status['installed'];
    if (count is! num) return null;
    return switch (count.toInt()) {
      0 => t.extSubnauticaVoiceStatusNone,
      1 => t.extSubnauticaVoiceStatusOne,
      final n => t.extSubnauticaVoiceStatusMany('$n'),
    };
  }

  @override
  Widget? serverPanel(BuildContext context, NeoRouterController controller, ExtensionInfo info) =>
      _PdaVoicesPanel(controller: controller, admin: true);

  @override
  Widget? panel(BuildContext context, NeoRouterController controller, ExtensionInfo info) =>
      _PdaVoicesPanel(controller: controller, admin: false);
}

class _PdaVoicesPanel extends StatefulWidget {
  const _PdaVoicesPanel({required this.controller, required this.admin});

  final NeoRouterController controller;
  final bool admin;

  @override
  State<_PdaVoicesPanel> createState() => _PdaVoicesPanelState();
}

class _PdaVoicesPanelState extends State<_PdaVoicesPanel> {
  PdaVoiceState? _state;
  bool _loading = true;
  String? _error;
  String? _busyLang;
  String? _previewingLang;
  Timer? _pollTimer;
  AudioHandle? _playing;

  NeoRouterController get controller => widget.controller;

  @override
  void initState() {
    super.initState();
    controller.addListener(_onControllerChanged);
    _load();
  }

  @override
  void dispose() {
    controller.removeListener(_onControllerChanged);
    _pollTimer?.cancel();
    _playing?.stop();
    super.dispose();
  }

  void _onControllerChanged() {
    if (!mounted || _loading) return;
    unawaited(_load(silent: true));
  }

  Future<void> _load({bool silent = false}) async {
    if (!silent) {
      setState(() {
        _loading = true;
        _error = null;
      });
    }
    try {
      final wasDownloading = _state?.anyDownloading ?? false;
      final next = await controller.api.pdaVoiceStatus();
      if (!mounted) return;
      setState(() {
        _state = next;
        _loading = false;
        _error = null;
      });
      _syncPolling(next);
      if (wasDownloading && !next.anyDownloading) {
        unawaited(controller.refreshExtensions());
      }
    } on ApiException catch (error) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = error.message;
      });
    }
  }

  void _syncPolling(PdaVoiceState state) {
    if (state.anyDownloading) {
      _pollTimer ??= Timer.periodic(const Duration(milliseconds: 1500), (_) => _load(silent: true));
    } else {
      _pollTimer?.cancel();
      _pollTimer = null;
    }
  }

  Future<void> _install(PdaVoiceEntry voice) async {
    setState(() => _busyLang = voice.lang);
    try {
      final next = await controller.api.installPdaVoice(voice.lang);
      if (!mounted) return;
      setState(() => _state = next);
      _syncPolling(next);
      unawaited(controller.refreshExtensions());
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _busyLang = null);
    }
  }

  Future<void> _remove(PdaVoiceEntry voice) async {
    final t = AppL10n.of(context);
    final confirmed = await confirmAction(
      context,
      title: t.extSubnauticaVoiceRemoveTitle(voice.label),
      message: t.extSubnauticaVoiceRemoveMessage,
      confirmLabel: t.extSubnauticaVoiceRemove,
      cancelLabel: t.cancel,
      destructive: true,
    );
    if (!confirmed || !mounted) return;
    setState(() => _busyLang = voice.lang);
    try {
      final next = await controller.api.removePdaVoice(voice.lang);
      if (!mounted) return;
      setState(() => _state = next);
      unawaited(controller.refreshExtensions());
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _busyLang = null);
    }
  }

  Future<void> _preview(PdaVoiceEntry voice) async {
    _playing?.stop();
    setState(() => _previewingLang = voice.lang);
    try {
      final res = await controller.api.previewPdaVoice(voice.lang, text: voice.sampleText);
      if (!mounted) return;
      final audioB64 = '${res['audio'] ?? ''}';
      final mime = '${res['mime'] ?? 'audio/wav'}';
      if (audioB64.isNotEmpty && kIsWeb) {
        final bytes = base64Decode(audioB64);
        final handle = playAudio(bytes, mime);
        _playing = handle;
        unawaited(
          handle.done.future.then((_) {
            if (mounted && _playing == handle) {
              setState(() => _playing = null);
            }
          }),
        );
      }
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _previewingLang = null);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    if (_loading && _state == null) {
      return const Padding(
        padding: EdgeInsets.symmetric(vertical: 16),
        child: Center(child: SizedBox(width: 20, height: 20, child: CircularProgressIndicator(strokeWidth: 2))),
      );
    }
    if (_error != null && _state == null) {
      return InlineHint(message: _error!, icon: Icons.error_outline_rounded);
    }
    final state = _state;
    if (state == null) return const SizedBox.shrink();

    if (!widget.admin) {
      final installed = state.installedVoices;
      if (installed.isEmpty) {
        return InlineHint(
          message: controller.extensions.isAdmin ? t.extSubnauticaVoiceEmptyAdmin : t.extSubnauticaVoiceEmptyUser,
          icon: Icons.info_outline_rounded,
        );
      }
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          SettingsCardList(
            children: <Widget>[
              for (final voice in installed)
                SettingsRow(
                  label: voice.label,
                  description: voice.modelRef,
                  control: OutlinedButton.icon(
                    key: ValueKey<String>('pdavoice-preview-${voice.lang}'),
                    onPressed: _previewingLang != null ? null : () => _preview(voice),
                    icon: _previewingLang == voice.lang
                        ? const SizedBox(width: 14, height: 14, child: CircularProgressIndicator(strokeWidth: 2))
                        : const Icon(Icons.volume_up_rounded, size: 16),
                    label: Text(t.extSubnauticaVoicePreview),
                  ),
                ),
            ],
          ),
          const SizedBox(height: AppSpacing.sm),
          Text(t.extSubnauticaVoiceUsageHint, style: TextStyle(color: palette.textMuted, fontSize: 12.5, height: 1.4)),
        ],
      );
    }

    return SettingsCardList(
      children: <Widget>[
        for (final voice in state.voices) _buildAdminVoiceRow(t, palette, voice),
      ],
    );
  }

  Widget _buildAdminVoiceRow(AppL10n t, NeoRouterPalette palette, PdaVoiceEntry voice) {
    final busy = _busyLang == voice.lang;
    final pct = ((voice.progress ?? 0) * 100).round().clamp(0, 100);
    final statusText = switch (voice.state) {
      'downloading' => t.extSubnauticaVoiceDownloading('$pct'),
      'loaded' => '${t.extSubnauticaVoiceLoaded} · ${voice.modelRef}',
      'ready' => '${t.extSubnauticaVoiceReady} · ${voice.modelRef}',
      'error' => voice.error ?? t.extSubnauticaVoiceNotInstalled,
      _ => '${t.extSubnauticaVoiceNotInstalled} · ~${voice.sizeMb} MB',
    };

    Widget control;
    if (voice.downloading) {
      control = SizedBox(
        width: 120,
        child: LinearProgressIndicator(value: voice.progress, borderRadius: BorderRadius.circular(4)),
      );
    } else if (voice.installed) {
      control = Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          IconButton(
            key: ValueKey<String>('pdavoice-admin-preview-${voice.lang}'),
            tooltip: t.extSubnauticaVoicePreview,
            onPressed: _previewingLang != null ? null : () => _preview(voice),
            icon: _previewingLang == voice.lang
                ? const SizedBox(width: 16, height: 16, child: CircularProgressIndicator(strokeWidth: 2))
                : const Icon(Icons.volume_up_rounded, size: 18),
          ),
          const SizedBox(width: 4),
          OutlinedButton(
            key: ValueKey<String>('pdavoice-remove-${voice.lang}'),
            onPressed: busy ? null : () => _remove(voice),
            child: Text(t.extSubnauticaVoiceRemove),
          ),
        ],
      );
    } else {
      control = FilledButton.tonal(
        key: ValueKey<String>('pdavoice-install-${voice.lang}'),
        onPressed: busy ? null : () => _install(voice),
        child: Text(t.extSubnauticaVoiceInstall),
      );
    }

    return SettingsRow(label: voice.label, description: statusText, control: control);
  }
}
