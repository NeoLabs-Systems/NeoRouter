import 'package:material_ui/material_ui.dart';
import 'package:google_fonts/google_fonts.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/backend_client.dart';
import 'src/models.dart';
import 'src/router_api.dart';

class _TermEntry {
  _TermEntry({
    required this.command,
    required this.exitCode,
    required this.stdout,
    required this.stderr,
    required this.durationMs,
    this.error,
  });

  final String command;
  final int exitCode;
  final String stdout;
  final String stderr;
  final int durationMs;
  final String? error;
}

/// The playground's Sandboxes mode: start an isolated cloud sandbox as the
/// chosen router key, run shell commands, inspect/write files, and stop it.
class SandboxPlayground extends StatefulWidget {
  const SandboxPlayground({
    super.key,
    required this.controller,
    required this.keys,
    required this.keyId,
    required this.onKey,
  });

  final NeoRouterController controller;
  final List<RouterKey> keys;
  final String keyId;
  final ValueChanged<String> onKey;

  @override
  State<SandboxPlayground> createState() => _SandboxPlaygroundState();
}

class _SandboxPlaygroundState extends State<SandboxPlayground> {
  bool _loading = true;
  bool _starting = false;
  bool _runningCmd = false;
  bool _fileBusy = false;
  bool _noAccess = false;
  String? _error;
  String? _notice;

  List<SandboxProviderStatus> _providers = <SandboxProviderStatus>[];
  String _selectedProvider = ''; // '' = auto
  List<Map<String, dynamic>> _sandboxes = <Map<String, dynamic>>[];
  String? _activeId;
  int _tab = 0; // 0 = Terminal, 1 = Files

  final TextEditingController _cmd = TextEditingController();
  final TextEditingController _filePath = TextEditingController(text: '/workspace/hello.py');
  final TextEditingController _fileContent = TextEditingController(text: "print('hello from NeoRouter sandbox')\n");
  final ScrollController _termScroll = ScrollController();
  final List<_TermEntry> _history = <_TermEntry>[];

  RouterApi get _api => widget.controller.api;
  RouterKey? get _key => widget.keys.where((k) => k.id == widget.keyId).firstOrNull;
  Map<String, dynamic>? get _active => _sandboxes.where((s) => s['id'] == _activeId).firstOrNull;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(SandboxPlayground oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.keyId != widget.keyId) {
      _history.clear();
      _load();
    }
  }

  @override
  void dispose() {
    _cmd.dispose();
    _filePath.dispose();
    _fileContent.dispose();
    _termScroll.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
      _notice = null;
      _noAccess = false;
    });
    try {
      final overviewFuture = _api.sandboxOverview().catchError((_) => SandboxOverview(const <String, dynamic>{}));
      final list = await _api.pgSandboxes(widget.keyId);
      final overview = await overviewFuture;
      if (!mounted) return;
      final running = list.where((s) => s['status'] == 'running').toList();
      setState(() {
        _providers = overview.providers;
        _sandboxes = running;
        if (!running.any((s) => s['id'] == _activeId)) {
          _activeId = running.isEmpty ? null : running.first['id'] as String?;
        }
      });
    } on ApiException catch (err) {
      if (!mounted) return;
      setState(() {
        if (err.code == 'SANDBOX_FORBIDDEN' || err.status == 403) {
          _noAccess = true;
        } else {
          _error = err.message;
        }
      });
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _start() async {
    setState(() {
      _starting = true;
      _error = null;
      _notice = null;
    });
    try {
      final res = await _api.pgSandboxStart(widget.keyId, <String, Object?>{
        if (_selectedProvider.isNotEmpty) 'provider': _selectedProvider,
      });
      if (!mounted) return;
      final id = res['id'] as String?;
      final provider = '${res['provider'] ?? ''}';
      setState(() {
        _sandboxes = <Map<String, dynamic>>[res, ..._sandboxes.where((s) => s['id'] != id)];
        _activeId = id;
        _notice = AppL10n.of(context).pgSandboxStarted(provider);
      });
    } on ApiException catch (err) {
      if (mounted) setState(() => _error = err.message);
    } finally {
      if (mounted) setState(() => _starting = false);
    }
  }

  Future<void> _stop() async {
    final id = _activeId;
    if (id == null) return;
    setState(() {
      _error = null;
      _notice = null;
    });
    try {
      await _api.pgSandboxStop(widget.keyId, id);
      if (!mounted) return;
      setState(() {
        _sandboxes = _sandboxes.where((s) => s['id'] != id).toList();
        _activeId = _sandboxes.isEmpty ? null : _sandboxes.first['id'] as String?;
        _notice = AppL10n.of(context).sandboxesStopped;
      });
    } on ApiException catch (err) {
      if (mounted) setState(() => _error = err.message);
    }
  }

  Future<void> _runCommand([String? preset]) async {
    final id = _activeId;
    final command = (preset ?? _cmd.text).trim();
    if (id == null || command.isEmpty || _runningCmd) return;
    setState(() {
      _runningCmd = true;
      _error = null;
      if (preset == null) _cmd.clear();
    });
    final started = DateTime.now();
    try {
      final res = await _api.pgSandboxExec(widget.keyId, id, <String, Object?>{'command': command});
      final ms = (res['duration_ms'] as num?)?.toInt() ?? DateTime.now().difference(started).inMilliseconds;
      if (!mounted) return;
      setState(() {
        _history.add(_TermEntry(
          command: command,
          exitCode: (res['exit_code'] as num?)?.toInt() ?? 0,
          stdout: '${res['stdout'] ?? ''}',
          stderr: '${res['stderr'] ?? ''}',
          durationMs: ms,
        ));
      });
    } on ApiException catch (err) {
      if (!mounted) return;
      setState(() {
        _history.add(_TermEntry(
          command: command,
          exitCode: -1,
          stdout: '',
          stderr: '',
          durationMs: DateTime.now().difference(started).inMilliseconds,
          error: err.message,
        ));
      });
    } finally {
      if (mounted) {
        setState(() => _runningCmd = false);
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (_termScroll.hasClients) {
            _termScroll.animateTo(_termScroll.position.maxScrollExtent, duration: const Duration(milliseconds: 180), curve: Curves.easeOut);
          }
        });
      }
    }
  }

  Future<void> _readFile() async {
    final id = _activeId;
    final path = _filePath.text.trim();
    if (id == null || path.isEmpty || _fileBusy) return;
    setState(() {
      _fileBusy = true;
      _error = null;
      _notice = null;
    });
    try {
      final res = await _api.pgSandboxReadFile(widget.keyId, id, path);
      if (!mounted) return;
      setState(() => _fileContent.text = '${res['content'] ?? ''}');
    } on ApiException catch (err) {
      if (mounted) setState(() => _error = err.message);
    } finally {
      if (mounted) setState(() => _fileBusy = false);
    }
  }

  Future<void> _writeFile() async {
    final id = _activeId;
    final path = _filePath.text.trim();
    if (id == null || path.isEmpty || _fileBusy) return;
    setState(() {
      _fileBusy = true;
      _error = null;
      _notice = null;
    });
    try {
      await _api.pgSandboxWriteFile(widget.keyId, id, path, _fileContent.text);
      if (!mounted) return;
      setState(() => _notice = AppL10n.of(context).pgSandboxFileWritten(path));
    } on ApiException catch (err) {
      if (mounted) setState(() => _error = err.message);
    } finally {
      if (mounted) setState(() => _fileBusy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final mono = GoogleFonts.ibmPlexMono(fontSize: 12.5, height: 1.45, color: palette.text);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        // Top control bar: key selector, provider selector, start/stop.
        Wrap(
          spacing: 8,
          runSpacing: 8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: <Widget>[
            PopupMenuButton<String>(
              onSelected: widget.onKey,
              itemBuilder: (_) => <PopupMenuEntry<String>>[
                for (final k in widget.keys)
                  PopupMenuItem<String>(
                    value: k.id,
                    child: Row(
                      children: <Widget>[
                        Expanded(child: Text(k.name)),
                        if (!k.allowSandboxes) Text(t.keyServiceOff, style: TextStyle(fontSize: 11.5, color: palette.textMuted)),
                      ],
                    ),
                  ),
              ],
              child: Container(
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
                decoration: BoxDecoration(
                  color: palette.surfaceRaised,
                  borderRadius: BorderRadius.circular(AppRadius.control),
                  border: Border.all(color: palette.border),
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: <Widget>[
                    Icon(Icons.key_outlined, size: 15, color: palette.textSoft),
                    const SizedBox(width: 6),
                    Text(_key?.name ?? widget.keyId, style: TextStyle(fontSize: 13, color: palette.text)),
                    const SizedBox(width: 4),
                    Icon(Icons.expand_more_rounded, size: 16, color: palette.textMuted),
                  ],
                ),
              ),
            ),
            if (!_noAccess && _providers.isNotEmpty)
              PopupMenuButton<String>(
                onSelected: (value) => setState(() => _selectedProvider = value),
                itemBuilder: (_) => <PopupMenuEntry<String>>[
                  PopupMenuItem<String>(value: '', child: Text(t.pgSandboxProviderAuto)),
                  for (final p in _providers)
                    PopupMenuItem<String>(
                      value: p.slug,
                      child: Text('${p.providerLabel} (${p.label})'),
                    ),
                ],
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
                  decoration: BoxDecoration(
                    color: palette.surfaceRaised,
                    borderRadius: BorderRadius.circular(AppRadius.control),
                    border: Border.all(color: palette.border),
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: <Widget>[
                      Icon(Icons.dns_outlined, size: 15, color: palette.textSoft),
                      const SizedBox(width: 6),
                      Text(
                        _selectedProvider.isEmpty
                            ? t.pgSandboxProviderAuto
                            : _providers.where((p) => p.slug == _selectedProvider).firstOrNull?.providerLabel ?? _selectedProvider,
                        style: TextStyle(fontSize: 13, color: palette.text),
                      ),
                      const SizedBox(width: 4),
                      Icon(Icons.expand_more_rounded, size: 16, color: palette.textMuted),
                    ],
                  ),
                ),
              ),
            if (!_noAccess)
              FilledButton.icon(
                onPressed: _starting ? null : _start,
                icon: _starting
                    ? const SizedBox.square(dimension: 14, child: CircularProgressIndicator(strokeWidth: 2))
                    : const Icon(Icons.play_arrow_rounded, size: 18),
                label: Text(_starting ? t.pgSandboxStarting : t.pgSandboxStart),
              ),
            if (_active != null) ...<Widget>[
              MetaPill(
                label: '${_active!['provider'] ?? ''} · ${_active!['id']}',
                tone: PillTone.success,
              ),
              OutlinedButton.icon(
                onPressed: _stop,
                icon: const Icon(Icons.stop_rounded, size: 16),
                label: Text(t.sandboxesStop),
              ),
            ],
          ],
        ),
        if (_error != null) ...<Widget>[
          const SizedBox(height: AppSpacing.sm),
          InlineError(message: _error!),
        ],
        if (_notice != null) ...<Widget>[
          const SizedBox(height: AppSpacing.sm),
          InlineHint(message: _notice!),
        ],
        const SizedBox(height: AppSpacing.md),
        Expanded(
          child: _loading
              ? const Center(child: SizedBox.square(dimension: 22, child: CircularProgressIndicator(strokeWidth: 2)))
              : _noAccess
              ? Center(
                  child: EmptyState(
                    icon: Icons.terminal_rounded,
                    title: t.pgSandboxNoAccessTitle,
                    message: t.pgSandboxNoAccessMessage,
                    action: widget.controller.canOpen(AppPage.keys)
                        ? FilledButton(onPressed: () => widget.controller.go(AppPage.keys), child: Text(t.navKeys))
                        : null,
                  ),
                )
              : _active == null
              ? Center(
                  child: EmptyState(
                    icon: Icons.terminal_rounded,
                    title: t.sandboxesNoneRunning,
                    message: t.capSandboxHint,
                    action: FilledButton.icon(
                      onPressed: _starting ? null : _start,
                      icon: const Icon(Icons.play_arrow_rounded, size: 18),
                      label: Text(_starting ? t.pgSandboxStarting : t.pgSandboxStart),
                    ),
                  ),
                )
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: <Widget>[
                    Row(
                      children: <Widget>[
                        ChoiceChip(
                          avatar: const Icon(Icons.terminal_rounded, size: 15),
                          label: Text(t.pgSandboxTerminal),
                          selected: _tab == 0,
                          showCheckmark: false,
                          onSelected: (_) => setState(() => _tab = 0),
                        ),
                        const SizedBox(width: 8),
                        ChoiceChip(
                          avatar: const Icon(Icons.description_outlined, size: 15),
                          label: Text(t.pgSandboxFiles),
                          selected: _tab == 1,
                          showCheckmark: false,
                          onSelected: (_) => setState(() => _tab = 1),
                        ),
                        const Spacer(),
                        if (_tab == 0 && _history.isNotEmpty)
                          TextButton(onPressed: () => setState(() => _history.clear()), child: Text(t.pgSandboxClear)),
                      ],
                    ),
                    const SizedBox(height: AppSpacing.sm),
                    Expanded(
                      child: _tab == 0 ? _buildTerminal(context, t, palette, mono) : _buildFiles(context, t, palette, mono),
                    ),
                  ],
                ),
        ),
      ],
    );
  }

  Widget _buildTerminal(BuildContext context, AppL10n t, NeoRouterPalette palette, TextStyle mono) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Wrap(
          spacing: 6,
          runSpacing: 6,
          children: <Widget>[
            for (final preset in const <String>['uname -a', 'python3 --version', 'ls -la'])
              ActionChip(
                visualDensity: VisualDensity.compact,
                label: Text(preset, style: mono.copyWith(fontSize: 11.5)),
                onPressed: _runningCmd ? null : () => _runCommand(preset),
              ),
          ],
        ),
        const SizedBox(height: AppSpacing.sm),
        Expanded(
          child: Container(
            decoration: BoxDecoration(
              color: palette.surfaceRaised,
              borderRadius: BorderRadius.circular(AppRadius.card),
              border: Border.all(color: palette.border),
            ),
            child: _history.isEmpty
                ? Center(child: Text(t.pgSandboxCommandHint, style: TextStyle(color: palette.textMuted, fontSize: 13)))
                : ListView.separated(
                    controller: _termScroll,
                    padding: const EdgeInsets.all(14),
                    itemCount: _history.length,
                    separatorBuilder: (_, _) => Divider(height: 20, color: palette.border),
                    itemBuilder: (_, index) {
                      final entry = _history[index];
                      final ok = entry.error == null && entry.exitCode == 0;
                      return Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: <Widget>[
                          Row(
                            children: <Widget>[
                              Expanded(
                                child: SelectableText('\$ ${entry.command}', style: mono.copyWith(fontWeight: FontWeight.w600)),
                              ),
                              MetaPill(
                                label: entry.error != null ? 'err' : 'exit ${entry.exitCode} · ${formatMs(entry.durationMs)}',
                                tone: ok ? PillTone.success : PillTone.error,
                              ),
                            ],
                          ),
                          const SizedBox(height: 6),
                          if (entry.error != null)
                            SelectableText(entry.error!, style: mono.copyWith(color: palette.error))
                          else ...<Widget>[
                            if (entry.stdout.isNotEmpty) SelectableText(entry.stdout.trimRight(), style: mono),
                            if (entry.stderr.isNotEmpty) SelectableText(entry.stderr.trimRight(), style: mono.copyWith(color: palette.warning)),
                            if (entry.stdout.isEmpty && entry.stderr.isEmpty)
                              Text(t.pgSandboxEmptyOutput, style: mono.copyWith(color: palette.textMuted)),
                          ],
                        ],
                      );
                    },
                  ),
          ),
        ),
        const SizedBox(height: AppSpacing.sm),
        Row(
          children: <Widget>[
            Expanded(
              child: TextField(
                controller: _cmd,
                style: mono,
                decoration: InputDecoration(
                  hintText: t.pgSandboxCommandHint,
                  isDense: true,
                ),
                onSubmitted: (_) => _runCommand(),
              ),
            ),
            const SizedBox(width: 8),
            FilledButton.icon(
              onPressed: _runningCmd ? null : () => _runCommand(),
              icon: _runningCmd
                  ? const SizedBox.square(dimension: 14, child: CircularProgressIndicator(strokeWidth: 2))
                  : const Icon(Icons.play_arrow_rounded, size: 18),
              label: Text(t.pgSandboxRun),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildFiles(BuildContext context, AppL10n t, NeoRouterPalette palette, TextStyle mono) {
    return AppCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(
                child: TextField(
                  controller: _filePath,
                  style: mono,
                  decoration: InputDecoration(labelText: t.pgSandboxFilePath, isDense: true),
                ),
              ),
              const SizedBox(width: 8),
              OutlinedButton.icon(
                onPressed: _fileBusy ? null : _readFile,
                icon: const Icon(Icons.download_outlined, size: 16),
                label: Text(t.pgSandboxRead),
              ),
              const SizedBox(width: 8),
              FilledButton.icon(
                onPressed: _fileBusy ? null : _writeFile,
                icon: const Icon(Icons.upload_outlined, size: 16),
                label: Text(t.pgSandboxWrite),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.sm),
          Expanded(
            child: TextField(
              controller: _fileContent,
              style: mono,
              maxLines: null,
              expands: true,
              textAlignVertical: TextAlignVertical.top,
              decoration: InputDecoration(
                labelText: t.pgSandboxFileContent,
                alignLabelWithHint: true,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
