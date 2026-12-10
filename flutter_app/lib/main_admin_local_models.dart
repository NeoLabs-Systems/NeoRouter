import 'dart:async';

import 'package:flutter/material.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'src/backend_client.dart';

/// What the privacy filter is doing, in a sentence (also used on the server page).
String privacyFilterState(AppL10n t, Map<String, dynamic> filter) {
  if (filter['enabled'] != true) return t.privacyModelOff;
  return switch ('${filter['status']}') {
    'downloading' => t.privacyModelDownloading('${(((filter['progress'] as num?) ?? 0) * 100).round()}'),
    'loading' => t.privacyModelLoading,
    'ready' => t.privacyModelReady,
    'error' => t.privacyModelError('${filter['error'] ?? ''}'),
    _ => t.privacyModelIdle,
  };
}

/// Admin → Local models: links for external local runtimes (Ollama, LM Studio,
/// custom OpenAI-compatible servers) and the built-in OpenAI privacy filter.
class LocalModelsSection extends StatefulWidget {
  const LocalModelsSection({super.key, required this.controller});

  final NeoRouterController controller;

  @override
  State<LocalModelsSection> createState() => _LocalModelsSectionState();
}

class _LocalModelsSectionState extends State<LocalModelsSection> {
  Map<String, dynamic>? _settings;
  String? _error;
  bool _savingPrivacy = false;
  Timer? _privacyPoll;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _privacyPoll?.cancel();
    super.dispose();
  }

  Map<String, dynamic> get _privacyModel => Map<String, dynamic>.from((_settings?['privacyModel'] as Map?) ?? const <String, Object>{});

  void _watchPrivacyModel() {
    final status = '${_privacyModel['status']}';
    _privacyPoll?.cancel();
    if (status != 'downloading' && status != 'loading') return;
    _privacyPoll = Timer(const Duration(seconds: 3), () async {
      try {
        final settings = await widget.controller.api.adminSettings();
        if (!mounted) return;
        setState(() => _settings = settings);
        _watchPrivacyModel();
      } on ApiException {
        // Tried again on the next visit.
      }
    });
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final settings = await widget.controller.api.adminSettings();
      if (!mounted) return;
      setState(() => _settings = settings);
      _watchPrivacyModel();
    } on ApiException catch (error) {
      if (mounted && _settings == null) setState(() => _error = error.message);
    }
  }

  Future<void> _togglePrivacy(bool enabled) async {
    setState(() => _savingPrivacy = true);
    try {
      final settings = await widget.controller.api.updateAdminSettings(<String, Object?>{'privacyModel': enabled});
      if (!mounted) return;
      setState(() => _settings = settings);
      _watchPrivacyModel();
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _savingPrivacy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return AsyncBody(
      loading: _settings == null && _error == null,
      error: _settings == null ? _error : null,
      onRetry: _load,
      child: _settings == null ? const SizedBox() : _content(context),
    );
  }

  Widget _content(BuildContext context) {
    final t = AppL10n.of(context);
    final privacyModel = _privacyModel;
    final canAddProvider = widget.controller.can('providers.manage');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SettingsGroup(
          title: t.lmExternalTitle,
          description: t.lmExternalHint,
          children: <Widget>[
            for (final runtime in _localRuntimes(t))
              SettingsRow(
                label: runtime.label,
                description: runtime.hint,
                control: canAddProvider
                    ? OutlinedButton.icon(
                        onPressed: () => widget.controller.openAddProvider(runtime.id),
                        icon: const Icon(Icons.add, size: 16),
                        label: Text(t.lmConnectButton),
                      )
                    : null,
              ),
            SettingsRow(
              label: t.lmConnectCustomOpenAi,
              description: t.lmConnectCustomOpenAiHint,
              control: canAddProvider
                  ? OutlinedButton.icon(
                      onPressed: () => widget.controller.openAddProvider('custom_openai'),
                      icon: const Icon(Icons.add, size: 16),
                      label: Text(t.lmConnectButton),
                    )
                  : null,
            ),
          ],
        ),
        SettingsGroup(
          title: t.privacyModelTitle,
          description: t.privacyModelHint,
          children: <Widget>[
            SettingsRow(
              label: t.privacyModelEnable,
              description: privacyFilterState(t, privacyModel),
              control: _savingPrivacy
                  ? const SizedBox.square(dimension: 18, child: CircularProgressIndicator(strokeWidth: 2))
                  : Switch(
                      value: privacyModel['enabled'] == true,
                      onChanged: _togglePrivacy,
                    ),
            ),
          ],
        ),
      ],
    );
  }
}

/// One local model server the Local models page offers to connect.
class _LocalRuntime {
  const _LocalRuntime(this.id, this.label, this.hint);

  final String id;
  final String label;
  final String hint;
}

/// The local model servers NeoRouter has a provider for, most used first.
List<_LocalRuntime> _localRuntimes(AppL10n t) => <_LocalRuntime>[
      _LocalRuntime('ollama', t.lmConnectOllama, t.lmConnectOllamaHint),
      _LocalRuntime('lmstudio', t.lmConnectLmStudio, t.lmConnectLmStudioHint),
      _LocalRuntime('llamacpp', 'llama.cpp', t.lmConnectLlamaCppHint),
      _LocalRuntime('vllm', 'vLLM', t.lmConnectVllmHint),
      _LocalRuntime('mlx', 'MLX', t.lmConnectMlxHint),
      _LocalRuntime('jan', 'Jan', t.lmConnectJanHint),
      _LocalRuntime('llamafile', 'llamafile', t.lmConnectLlamafileHint),
      _LocalRuntime('koboldcpp', 'KoboldCpp', t.lmConnectKoboldCppHint),
      _LocalRuntime('gpt4all', 'GPT4All', t.lmConnectGpt4AllHint),
    ];
