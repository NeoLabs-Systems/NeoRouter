import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/backend_client.dart';
import 'src/models.dart';
import 'src/router_api.dart';

/// The playground's Email mode: a small mail client that runs every call as
/// the chosen key, so it shows exactly which mailboxes the key reaches and
/// what it may do there. Actions the key may not take are not offered.
class MailPlayground extends StatefulWidget {
  const MailPlayground({super.key, required this.controller, required this.keys, required this.keyId, required this.onKey});

  final NeoRouterController controller;
  final List<RouterKey> keys;
  final String keyId;
  final ValueChanged<String> onKey;

  @override
  State<MailPlayground> createState() => _MailPlaygroundState();
}

class _MailPlaygroundState extends State<MailPlayground> {
  bool _loading = true;
  bool _noAccess = false;
  String? _error;
  List<Map<String, dynamic>> _mailboxes = <Map<String, dynamic>>[];
  String? _mailboxId;

  List<Map<String, dynamic>> _folders = <Map<String, dynamic>>[];
  String _folder = 'INBOX';
  final TextEditingController _query = TextEditingController();
  Timer? _debounce;
  bool _unread = false;

  bool _listLoading = false;
  String? _listError;
  List<Map<String, dynamic>> _messages = <Map<String, dynamic>>[];
  String? _cursor;
  int _total = 0;
  int _searchRun = 0;

  String? _openId;
  Map<String, dynamic>? _message;
  bool _messageLoading = false;
  String? _messageError;

  // Writing: a new email, or a reply to the open one.
  bool _composing = false;
  bool _replying = false;
  bool _replyAll = false;
  bool _sending = false;
  bool _busy = false;
  String? _actionError;
  final TextEditingController _to = TextEditingController();
  final TextEditingController _subject = TextEditingController();
  final TextEditingController _body = TextEditingController();
  // On the web a text field hands Cmd/Ctrl+Enter to the browser and stops it
  // there, so the send shortcut has to sit on the field's own focus node.
  late final FocusNode _bodyFocus = FocusNode(onKeyEvent: _bodyKey);
  final GlobalKey _replyBox = GlobalKey();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(MailPlayground oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.keyId != widget.keyId) _load();
  }

  @override
  void dispose() {
    _debounce?.cancel();
    for (final controller in <TextEditingController>[_query, _to, _subject, _body]) {
      controller.dispose();
    }
    _bodyFocus.dispose();
    super.dispose();
  }

  RouterApi get _api => widget.controller.api;

  Map<String, dynamic>? get _mailbox => _mailboxes.where((box) => box['id'] == _mailboxId).firstOrNull;

  Set<String> get _perms => <String>{...((_mailbox?['permissions'] as List?) ?? const <Object>[]).cast<String>()};

  bool _can(String perm) => _perms.contains(perm);

  String _messageOf(Object error) => error is ApiException ? error.message : AppL10n.of(context).serverUnreachable;

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _noAccess = false;
      _error = null;
      _resetMessage();
      _composing = false;
    });
    try {
      final boxes = await _api.pgMailboxes(widget.keyId);
      if (!mounted) return;
      setState(() {
        _mailboxes = boxes;
        if (!boxes.any((box) => box['id'] == _mailboxId)) _mailboxId = boxes.isEmpty ? null : boxes.first['id'] as String;
      });
      if (_mailboxId != null) await _openMailbox();
    } on ApiException catch (error) {
      if (!mounted) return;
      setState(() {
        if (error.code == 'MAIL_NOT_ALLOWED') {
          _noAccess = true;
        } else {
          _error = error.message;
        }
      });
    } catch (error) {
      if (mounted) setState(() => _error = _messageOf(error));
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _openMailbox() async {
    final id = _mailboxId;
    if (id == null) return;
    setState(() {
      _folders = <Map<String, dynamic>>[];
      _folder = 'INBOX';
      _resetMessage();
      _composing = false;
    });
    if (_can('read')) {
      try {
        final folders = await _api.pgMailFolders(widget.keyId, id);
        if (!mounted || id != _mailboxId) return;
        final inbox = folders.where((folder) => folder['role'] == 'inbox').firstOrNull;
        setState(() {
          _folders = folders.where((folder) => folder['selectable'] != false).toList();
          _folder = (inbox?['name'] as String?) ?? 'INBOX';
        });
      } catch (_) {
        // The inbox still opens without the folder list.
      }
      await _search();
    }
  }

  void _resetMessage() {
    _openId = null;
    _message = null;
    _messageError = null;
    _replying = false;
    _actionError = null;
  }

  Future<void> _search({bool more = false}) async {
    final id = _mailboxId;
    if (id == null || !_can('read')) return;
    final run = ++_searchRun;
    setState(() {
      _listLoading = true;
      _listError = null;
      if (!more) {
        _messages = <Map<String, dynamic>>[];
        _cursor = null;
      }
    });
    try {
      final result = await _api.pgMailSearch(widget.keyId, id, <String, String>{
        'folder': _folder,
        'limit': '30',
        if (_query.text.trim().isNotEmpty) 'q': _query.text.trim(),
        if (_unread) 'unread': 'true',
        if (more && _cursor != null) 'cursor': _cursor!,
      });
      if (!mounted || run != _searchRun) return;
      setState(() {
        final page = ((result['messages'] as List?) ?? const <Object>[]).map((item) => Map<String, dynamic>.from(item as Map));
        _messages = <Map<String, dynamic>>[if (more) ..._messages, ...page];
        _cursor = result['nextCursor'] as String?;
        _total = (result['total'] as num?)?.toInt() ?? _messages.length;
      });
    } catch (error) {
      if (mounted && run == _searchRun) setState(() => _listError = _messageOf(error));
    } finally {
      if (mounted && run == _searchRun) setState(() => _listLoading = false);
    }
  }

  void _queryChanged(String _) {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 400), _search);
  }

  Future<void> _open(Map<String, dynamic> summary) async {
    final id = summary['id'] as String;
    setState(() {
      _composing = false;
      _resetMessage();
      _openId = id;
      _messageLoading = true;
    });
    try {
      final message = await _api.pgMailRead(widget.keyId, _mailboxId!, id);
      if (mounted && _openId == id) setState(() => _message = message);
    } catch (error) {
      if (mounted && _openId == id) setState(() => _messageError = _messageOf(error));
    } finally {
      if (mounted && _openId == id) setState(() => _messageLoading = false);
    }
  }

  void _compose() => setState(() {
    _resetMessage();
    _composing = true;
    _to.clear();
    _subject.clear();
    _body.clear();
  });

  KeyEventResult _bodyKey(FocusNode node, KeyEvent event) {
    final keyboard = HardwareKeyboard.instance;
    if (event is KeyDownEvent && event.logicalKey == LogicalKeyboardKey.enter && (keyboard.isMetaPressed || keyboard.isControlPressed)) {
      if (!_sending) _send();
      return KeyEventResult.handled;
    }
    return KeyEventResult.ignored;
  }

  void _startReply(bool all) {
    setState(() {
      _replying = true;
      _replyAll = all;
      _actionError = null;
      _body.clear();
    });
    // The reply box opens under the message; bring it into view.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final box = _replyBox.currentContext;
      if (box == null || !box.mounted) return;
      Scrollable.ensureVisible(box, duration: const Duration(milliseconds: 250), curve: Curves.easeOutCubic, alignmentPolicy: ScrollPositionAlignmentPolicy.keepVisibleAtEnd);
    });
  }

  List<String> _recipients() => _to.text.split(RegExp(r'[,;\n]')).map((item) => item.trim()).where((item) => item.isNotEmpty).toList();

  Future<void> _send() async {
    final t = AppL10n.of(context);
    if (_composing && _recipients().isEmpty) {
      setState(() => _actionError = t.pgMailNeedRecipient);
      return;
    }
    if (_body.text.trim().isEmpty) {
      setState(() => _actionError = t.pgMailNeedBody);
      return;
    }
    setState(() {
      _sending = true;
      _actionError = null;
    });
    try {
      if (_composing) {
        await _api.pgMailSend(widget.keyId, _mailboxId!, <String, Object?>{'to': _recipients(), 'subject': _subject.text.trim(), 'text': _body.text});
      } else {
        await _api.pgMailReply(widget.keyId, _mailboxId!, _openId!, <String, Object?>{'text': _body.text, 'replyAll': _replyAll});
      }
      if (!mounted) return;
      showSnack(context, t.pgMailSent);
      final replied = _composing ? null : _openId;
      setState(() {
        if (replied != null) {
          for (final item in _messages.where((item) => item['id'] == replied)) {
            item['answered'] = true;
          }
        }
        _composing = false;
        _replying = false;
        _body.clear();
      });
    } catch (error) {
      if (mounted) setState(() => _actionError = _messageOf(error));
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  Future<void> _update(Map<String, Object?> change) async {
    final id = _openId;
    if (id == null) return;
    setState(() {
      _busy = true;
      _actionError = null;
    });
    try {
      await _api.pgMailUpdate(widget.keyId, _mailboxId!, id, change);
      if (!mounted) return;
      void apply(Map<String, dynamic> item) => change.forEach((name, value) => item[name] = value);
      setState(() {
        if (_message != null) apply(_message!);
        for (final item in _messages.where((item) => item['id'] == id)) {
          apply(item);
        }
      });
    } catch (error) {
      if (mounted) setState(() => _actionError = _messageOf(error));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _delete() async {
    final id = _openId;
    if (id == null) return;
    setState(() {
      _busy = true;
      _actionError = null;
    });
    try {
      await _api.pgMailDelete(widget.keyId, _mailboxId!, id);
      if (!mounted) return;
      showSnack(context, AppL10n.of(context).pgMailDeleted);
      setState(() {
        _messages.removeWhere((item) => item['id'] == id);
        _total = _total > 0 ? _total - 1 : 0;
        _resetMessage();
      });
    } catch (error) {
      if (mounted) setState(() => _actionError = _messageOf(error));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  // ---- layout --------------------------------------------------------------

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    if (_loading) return const Center(child: SizedBox.square(dimension: 22, child: CircularProgressIndicator(strokeWidth: 2)));
    final Widget body;
    if (_noAccess) {
      body = _emptyState(
        icon: Icons.lock_outline_rounded,
        title: t.pgMailNoAccessTitle,
        message: t.pgMailNoAccessBody,
        actions: <Widget>[FilledButton(onPressed: () => widget.controller.go(AppPage.keys), child: Text(t.pgMailKeySettings))],
      );
    } else if (_error != null) {
      body = Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 480),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              InlineError(message: _error!),
              const SizedBox(height: 12),
              TextButton(onPressed: _load, child: Text(t.retry)),
            ],
          ),
        ),
      );
    } else if (_mailboxes.isEmpty) {
      body = _emptyState(
        icon: Icons.mail_outline_rounded,
        title: t.pgMailNoMailboxTitle,
        message: t.pgMailNoMailboxBody,
        actions: <Widget>[
          if (widget.controller.canOpen(AppPage.extensions) && widget.controller.can('mail.manage')) FilledButton(onPressed: () => widget.controller.openExtension('mail'), child: Text(t.mailAdd)),
          TextButton(onPressed: () => widget.controller.go(AppPage.keys), child: Text(t.pgMailKeySettings)),
        ],
      );
    } else {
      body = LayoutBuilder(
        builder: (context, box) {
          final wide = box.maxWidth >= 620;
          final showReader = _composing || _openId != null;
          if (wide) {
            return Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                SizedBox(width: box.maxWidth >= 1000 ? 360 : (box.maxWidth >= 800 ? 300 : 260), child: _listPane(context)),
                const SizedBox(width: AppSpacing.md),
                Expanded(child: _readerPane(context, wide: true)),
              ],
            );
          }
          return showReader ? _readerPane(context, wide: false) : _listPane(context);
        },
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        _toolbar(context),
        const SizedBox(height: AppSpacing.md),
        Expanded(child: body),
      ],
    );
  }

  Widget _emptyState({required IconData icon, required String title, required String message, required List<Widget> actions}) {
    final palette = neoRouterPaletteOf(context);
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
              child: Icon(icon, color: palette.accent),
            ),
            const SizedBox(height: 16),
            Text(title, textAlign: TextAlign.center, style: displayTitleStyle(palette, size: 20)),
            const SizedBox(height: 8),
            Text(
              message,
              textAlign: TextAlign.center,
              style: TextStyle(color: palette.textSoft, height: 1.45),
            ),
            const SizedBox(height: 20),
            Wrap(spacing: 8, runSpacing: 8, alignment: WrapAlignment.center, children: actions),
          ],
        ),
      ),
    );
  }

  // Key, mailbox, what the key may do there, and Write.
  Widget _toolbar(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final key = widget.keys.where((item) => item.id == widget.keyId).firstOrNull;
    final mailbox = _mailbox;
    final chips = Wrap(
      spacing: 8,
      runSpacing: 8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: <Widget>[
        _MenuChip<String>(
          icon: Icons.key_outlined,
          label: '${t.pgMailAsKey}: ${key?.name ?? '—'}',
          tooltip: t.selectKey,
          items: <(String, String)>[for (final item in widget.keys) (item.id, item.name)],
          selected: widget.keyId,
          onSelected: widget.onKey,
        ),
        if (mailbox != null)
          _MenuChip<String>(
            icon: Icons.inbox_outlined,
            label: '${mailbox['emailAddress'] ?? mailbox['name']}',
            tooltip: t.capEmail,
            items: <(String, String)>[for (final box in _mailboxes) (box['id'] as String, '${box['emailAddress'] ?? box['name']}')],
            selected: _mailboxId,
            onSelected: (id) {
              if (id == _mailboxId) return;
              setState(() => _mailboxId = id);
              _openMailbox();
            },
          ),
        if (mailbox != null)
          _PermPill(
            perms: <(String, bool)>[
              for (final perm in const <String>['read', 'send', 'organize', 'delete']) (_permLabel(t, perm), _can(perm)),
            ],
          ),
        if (mailbox != null && !_can('read') && !_can('send')) Text(t.pgMailNoAccessBody, style: TextStyle(color: palette.textMuted, fontSize: 12.5)),
      ],
    );
    if (mailbox == null || !_can('send')) return chips;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Expanded(child: chips),
        const SizedBox(width: 12),
        FilledButton.icon(
          onPressed: _compose,
          icon: const Icon(Icons.edit_outlined, size: 17),
          label: Text(t.pgMailCompose),
          style: FilledButton.styleFrom(visualDensity: VisualDensity.compact),
        ),
      ],
    );
  }

  String _permLabel(AppL10n t, String perm) => switch (perm) {
    'read' => t.mailPermRead,
    'send' => t.mailPermSend,
    'organize' => t.mailPermOrganize,
    _ => t.mailPermDelete,
  };

  Widget _pane({required Widget child}) {
    final palette = neoRouterPaletteOf(context);
    return Container(
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(AppRadius.card),
        border: Border.all(color: palette.border),
      ),
      child: child,
    );
  }

  Widget _listPane(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    if (!_can('read')) {
      return _pane(
        child: Center(
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Text(
              t.capEmailHint,
              textAlign: TextAlign.center,
              style: TextStyle(color: palette.textMuted, height: 1.45),
            ),
          ),
        ),
      );
    }
    final searching = _query.text.trim().isNotEmpty || _unread;
    return _pane(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                TextField(
                  controller: _query,
                  onChanged: _queryChanged,
                  onSubmitted: (_) => _search(),
                  style: const TextStyle(fontSize: 14),
                  decoration: InputDecoration(
                    isDense: true,
                    hintText: t.pgMailSearchHint,
                    prefixIcon: Icon(Icons.search_rounded, size: 18, color: palette.textMuted),
                    suffixIcon: _query.text.isEmpty
                        ? null
                        : IconButton(
                            icon: const Icon(Icons.close_rounded, size: 16),
                            onPressed: () {
                              _query.clear();
                              _search();
                            },
                          ),
                  ),
                ),
                const SizedBox(height: 8),
                Row(
                  children: <Widget>[
                    Expanded(
                      child: Align(
                        alignment: Alignment.centerLeft,
                        child: _folders.length < 2
                            ? const SizedBox.shrink()
                            : _MenuChip<String>(
                                icon: _folderIcon(_folders.where((folder) => folder['name'] == _folder).firstOrNull?['role'] as String?),
                                label: _folderLabel(_folder),
                                tooltip: t.pgMailSearchHint,
                                items: <(String, String)>[for (final folder in _folders) (folder['name'] as String, _folderLabel(folder['name'] as String))],
                                selected: _folder,
                                onSelected: (name) {
                                  setState(() {
                                    _folder = name;
                                    _resetMessage();
                                  });
                                  _search();
                                },
                              ),
                      ),
                    ),
                    const SizedBox(width: 8),
                    FilterChip(
                      label: Text(t.pgMailUnreadOnly),
                      selected: _unread,
                      showCheckmark: false,
                      visualDensity: VisualDensity.compact,
                      selectedColor: palette.accentSoft,
                      side: BorderSide(color: _unread ? palette.accent.withValues(alpha: 0.5) : palette.border),
                      onSelected: (on) {
                        setState(() => _unread = on);
                        _search();
                      },
                    ),
                  ],
                ),
              ],
            ),
          ),
          Divider(height: 1, color: palette.border),
          if (_listLoading && _messages.isEmpty) const LinearProgressIndicator(minHeight: 2),
          Expanded(
            child: _listError != null
                ? Padding(
                    padding: const EdgeInsets.all(12),
                    child: InlineError(message: _listError!),
                  )
                : _messages.isEmpty && !_listLoading
                ? Center(
                    child: Padding(
                      padding: const EdgeInsets.all(24),
                      child: Text(
                        searching ? t.pgMailNoResults : t.pgMailEmptyFolder,
                        textAlign: TextAlign.center,
                        style: TextStyle(color: palette.textMuted),
                      ),
                    ),
                  )
                : ListView.separated(
                    itemCount: _messages.length + (_cursor != null ? 1 : 0),
                    separatorBuilder: (_, _) => Divider(height: 1, indent: 60, color: palette.border),
                    itemBuilder: (context, index) {
                      if (index == _messages.length) {
                        return Padding(
                          padding: const EdgeInsets.all(8),
                          child: Center(
                            child: _listLoading
                                ? const SizedBox.square(dimension: 18, child: CircularProgressIndicator(strokeWidth: 2))
                                : TextButton(onPressed: () => _search(more: true), child: Text(t.pgMailLoadMore)),
                          ),
                        );
                      }
                      final item = _messages[index];
                      return _MessageTile(message: item, selected: item['id'] == _openId, onTap: () => _open(item));
                    },
                  ),
          ),
          if (_total > 0)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 6, 16, 8),
              child: Text('${_messages.length} / $_total', style: TextStyle(color: palette.textMuted, fontSize: 11.5)),
            ),
        ],
      ),
    );
  }

  String _folderLabel(String name) {
    final role = _folders.where((folder) => folder['name'] == name).firstOrNull?['role'] as String?;
    if (role == 'inbox' || name.toUpperCase() == 'INBOX') return 'Inbox';
    final parts = name.split(RegExp(r'[/.]'));
    return parts.isEmpty ? name : parts.last;
  }

  IconData _folderIcon(String? role) => switch (role) {
    'sent' => Icons.send_outlined,
    'drafts' => Icons.drafts_outlined,
    'trash' => Icons.delete_outline_rounded,
    'junk' => Icons.report_gmailerrorred_outlined,
    'archive' => Icons.archive_outlined,
    _ => Icons.inbox_outlined,
  };

  Widget _readerPane(BuildContext context, {required bool wide}) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    Widget content;
    if (_composing) {
      content = _composer(context, reply: false);
    } else if (_openId == null) {
      content = Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            Icon(Icons.mark_email_unread_outlined, size: 30, color: palette.textMuted),
            const SizedBox(height: 10),
            Text(t.pgMailPickMessage, style: TextStyle(color: palette.textMuted)),
          ],
        ),
      );
    } else if (_messageLoading) {
      content = const Center(child: SizedBox.square(dimension: 22, child: CircularProgressIndicator(strokeWidth: 2)));
    } else if (_messageError != null) {
      content = Padding(
        padding: const EdgeInsets.all(20),
        child: InlineError(message: _messageError!),
      );
    } else {
      content = _reader(context);
    }
    return _pane(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          if (!wide)
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 4, 4, 0),
              child: Align(
                alignment: Alignment.centerLeft,
                child: TextButton.icon(
                  onPressed: () => setState(() {
                    _composing = false;
                    _resetMessage();
                  }),
                  icon: const Icon(Icons.arrow_back_rounded, size: 17),
                  label: Text(t.pgMailBack),
                ),
              ),
            ),
          Expanded(child: content),
        ],
      ),
    );
  }

  Widget _reader(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final message = _message!;
    final from = _addresses(message['from']);
    final to = _addresses(message['to']);
    final cc = _addresses(message['cc']);
    final seen = message['seen'] == true;
    final flagged = message['flagged'] == true;
    final attachments = ((message['attachments'] as List?) ?? const <Object>[]).map((item) => Map<String, dynamic>.from(item as Map)).toList();
    final subject = '${message['subject'] ?? ''}'.trim();
    final sender = from.isEmpty ? null : from.first;
    final compact = MediaQuery.sizeOf(context).width < 600;
    final date = Text(_fullDate(context, message['date']), style: TextStyle(color: palette.textMuted, fontSize: 12));
    final text = _bodyText(message);
    return ListView(
      padding: const EdgeInsets.fromLTRB(24, 20, 24, 24),
      children: <Widget>[
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Expanded(child: SelectableText(subject.isEmpty ? t.pgMailNoSubject : subject, style: displayTitleStyle(palette, size: 20))),
            const SizedBox(width: 8),
            _actions(t, seen: seen, flagged: flagged),
          ],
        ),
        const SizedBox(height: 16),
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            _Avatar(name: sender?.$1 ?? sender?.$2 ?? '?', size: 38),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Row(
                    children: <Widget>[
                      Flexible(
                        child: Text(
                          sender == null ? '—' : (sender.$1.isEmpty ? sender.$2 : sender.$1),
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(fontWeight: FontWeight.w600, color: palette.text),
                        ),
                      ),
                      if (sender != null && sender.$1.isNotEmpty) ...<Widget>[
                        const SizedBox(width: 6),
                        Flexible(
                          child: Text(
                            '<${sender.$2}>',
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(color: palette.textMuted, fontSize: 12.5),
                          ),
                        ),
                      ],
                    ],
                  ),
                  const SizedBox(height: 2),
                  Text(
                    <String>[if (to.isNotEmpty) '${t.pgMailTo}: ${to.map(_short).join(', ')}', if (cc.isNotEmpty) '${t.pgMailCc}: ${cc.map(_short).join(', ')}'].join('  ·  '),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(color: palette.textSoft, fontSize: 12.5),
                  ),
                  // On a phone the date gets its own line so the sender keeps the room.
                  if (compact) ...<Widget>[const SizedBox(height: 2), date],
                ],
              ),
            ),
            if (!compact) ...<Widget>[const SizedBox(width: 8), date],
          ],
        ),
        if (_actionError != null) ...<Widget>[const SizedBox(height: 12), InlineError(message: _actionError!)],
        const SizedBox(height: 20),
        if (message['truncated'] == true) ...<Widget>[InlineHint(message: t.pgMailTruncated), const SizedBox(height: 12)],
        SelectableText(text, style: TextStyle(color: palette.text, height: 1.6, fontSize: 14.5)),
        if (attachments.isNotEmpty) ...<Widget>[
          const SizedBox(height: 20),
          Text(t.pgMailAttachments(attachments.length.toString()).toUpperCase(), style: sectionEyebrowStyle(palette)),
          const SizedBox(height: 8),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: <Widget>[for (final attachment in attachments) MetaPill(icon: Icons.attach_file_rounded, label: '${attachment['filename'] ?? '—'} · ${_size(attachment['size'])}')],
          ),
        ],
        if (_can('send')) ...<Widget>[
          const SizedBox(height: 24),
          if (_replying)
            _composer(context, reply: true, replyTo: sender == null ? '' : (sender.$1.isEmpty ? sender.$2 : sender.$1))
          else
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: <Widget>[
                OutlinedButton.icon(onPressed: () => _startReply(false), icon: const Icon(Icons.reply_rounded, size: 17), label: Text(t.pgMailReply)),
                if (to.length + cc.length > 1) OutlinedButton.icon(onPressed: () => _startReply(true), icon: const Icon(Icons.reply_all_rounded, size: 17), label: Text(t.pgMailReplyAll)),
              ],
            ),
        ],
      ],
    );
  }

  Widget _actions(AppL10n t, {required bool seen, required bool flagged}) {
    final palette = neoRouterPaletteOf(context);
    final buttons = <Widget>[
      if (_can('organize')) ...<Widget>[
        IconButton(
          tooltip: seen ? t.pgMailMarkUnread : t.pgMailMarkRead,
          onPressed: _busy ? null : () => _update(<String, Object?>{'seen': !seen}),
          icon: Icon(seen ? Icons.mark_email_unread_outlined : Icons.mark_email_read_outlined, size: 19, color: palette.textSoft),
        ),
        IconButton(
          tooltip: flagged ? t.pgMailUnflag : t.pgMailFlag,
          onPressed: _busy ? null : () => _update(<String, Object?>{'flagged': !flagged}),
          icon: Icon(flagged ? Icons.flag_rounded : Icons.outlined_flag_rounded, size: 19, color: flagged ? palette.accent : palette.textSoft),
        ),
      ],
      if (_can('delete'))
        IconButton(
          tooltip: t.pgMailDelete,
          onPressed: _busy ? null : _delete,
          icon: Icon(Icons.delete_outline_rounded, size: 19, color: palette.textSoft),
        ),
    ];
    return Row(mainAxisSize: MainAxisSize.min, children: buttons);
  }

  Widget _composer(BuildContext context, {required bool reply, String replyTo = ''}) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final from = _mailbox?['emailAddress'] as String? ?? '';
    // Tab walks To, Subject, Message, Send in order instead of jumping to the
    // sidebar item that sits on the same row.
    final fields = FocusTraversalGroup(
      policy: WidgetOrderTraversalPolicy(),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          if (reply)
            Text(
              t.pgMailReplyTo(replyTo),
              style: TextStyle(fontWeight: FontWeight.w600, color: palette.text),
            )
          else ...<Widget>[
            Text(t.pgMailCompose, style: displayTitleStyle(palette, size: 20)),
            const SizedBox(height: 4),
            Text(from, style: TextStyle(color: palette.textMuted, fontSize: 12.5)),
            const SizedBox(height: 16),
            TextField(
              controller: _to,
              autofocus: true,
              keyboardType: TextInputType.emailAddress,
              decoration: InputDecoration(labelText: t.pgMailTo, hintText: t.pgMailToHint),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _subject,
              decoration: InputDecoration(labelText: t.pgMailSubject),
            ),
          ],
          const SizedBox(height: 12),
          TextField(
            controller: _body,
            focusNode: _bodyFocus,
            autofocus: reply,
            minLines: reply ? 4 : 8,
            maxLines: 18,
            style: const TextStyle(height: 1.5),
            decoration: InputDecoration(labelText: t.pgMailBody, alignLabelWithHint: true),
          ),
          if (_actionError != null && (_composing || reply)) ...<Widget>[const SizedBox(height: 12), InlineError(message: _actionError!)],
          const SizedBox(height: 14),
          Row(
            children: <Widget>[
              FilledButton.icon(
                onPressed: _sending ? null : _send,
                icon: _sending ? const SizedBox.square(dimension: 15, child: CircularProgressIndicator(strokeWidth: 2)) : const Icon(Icons.send_rounded, size: 16),
                label: Text(t.pgMailSend),
              ),
              const SizedBox(width: 8),
              TextButton(
                onPressed: _sending
                    ? null
                    : () => setState(() {
                        _composing = false;
                        _replying = false;
                        _actionError = null;
                      }),
                child: Text(t.pgMailDiscard),
              ),
            ],
          ),
        ],
      ),
    );
    if (reply) {
      return Container(
        key: _replyBox,
        padding: const EdgeInsets.all(16),
        decoration: BoxDecoration(color: palette.surfaceRaised, borderRadius: BorderRadius.circular(AppRadius.control)),
        child: fields,
      );
    }
    return ListView(padding: const EdgeInsets.fromLTRB(24, 20, 24, 24), children: <Widget>[fields]);
  }

  // ---- formatting ------------------------------------------------------------

  static List<(String, String)> _addresses(Object? raw) => <(String, String)>[
    for (final item in (raw as List?) ?? const <Object>[])
      if (item is Map) ('${item['name'] ?? ''}'.trim(), '${item['email'] ?? ''}'),
  ];

  static String _short((String, String) address) => address.$1.isEmpty ? address.$2 : address.$1;

  static String _bodyText(Map<String, dynamic> message) {
    final text = '${message['text'] ?? ''}'.trim();
    if (text.isNotEmpty) return text;
    final html = '${message['html'] ?? ''}';
    return html
        .replaceAll(RegExp(r'<(style|script)[^>]*>[\s\S]*?</\1>', caseSensitive: false), '')
        .replaceAll(RegExp(r'<br\s*/?>|</p>|</div>|</li>|</tr>', caseSensitive: false), '\n')
        .replaceAll(RegExp(r'<[^>]+>'), '')
        .replaceAll('&nbsp;', ' ')
        .replaceAll('&amp;', '&')
        .replaceAll('&lt;', '<')
        .replaceAll('&gt;', '>')
        .replaceAll('&quot;', '"')
        .replaceAll(RegExp(r'\n{3,}'), '\n\n')
        .trim();
  }

  static String _size(Object? raw) {
    final bytes = (raw as num?)?.toInt() ?? 0;
    if (bytes >= 1 << 20) return '${(bytes / (1 << 20)).toStringAsFixed(1)} MB';
    return '${(bytes / 1024).ceil()} KB';
  }

  static String _fullDate(BuildContext context, Object? raw) {
    final date = DateTime.tryParse('${raw ?? ''}')?.toLocal();
    if (date == null) return '';
    final local = MaterialLocalizations.of(context);
    return '${local.formatShortDate(date)}, ${local.formatTimeOfDay(TimeOfDay.fromDateTime(date), alwaysUse24HourFormat: MediaQuery.alwaysUse24HourFormatOf(context))}';
  }
}

/// Short date for the list: the time today, otherwise the day.
String _listDate(BuildContext context, Object? raw) {
  final date = DateTime.tryParse('${raw ?? ''}')?.toLocal();
  if (date == null) return '';
  final now = DateTime.now();
  final local = MaterialLocalizations.of(context);
  if (date.year == now.year && date.month == now.month && date.day == now.day) {
    return local.formatTimeOfDay(TimeOfDay.fromDateTime(date), alwaysUse24HourFormat: MediaQuery.alwaysUse24HourFormatOf(context));
  }
  return date.year == now.year ? local.formatShortMonthDay(date) : local.formatShortDate(date);
}

class _MessageTile extends StatelessWidget {
  const _MessageTile({required this.message, required this.selected, required this.onTap});

  final Map<String, dynamic> message;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final from = _MailPlaygroundState._addresses(message['from']);
    final sender = from.isEmpty ? '—' : _MailPlaygroundState._short(from.first);
    final unread = message['seen'] != true;
    final subject = '${message['subject'] ?? ''}'.trim();
    return Material(
      color: selected ? palette.accentSoft : Colors.transparent,
      child: InkWell(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(12, 11, 14, 11),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              SizedBox(
                width: 8,
                child: unread
                    ? Padding(
                        padding: const EdgeInsets.only(top: 14),
                        child: Container(
                          width: 6,
                          height: 6,
                          decoration: BoxDecoration(color: palette.accent, shape: BoxShape.circle),
                        ),
                      )
                    : null,
              ),
              const SizedBox(width: 4),
              _Avatar(name: sender, size: 32),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Row(
                      children: <Widget>[
                        Expanded(
                          child: Text(
                            sender,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(color: palette.text, fontWeight: unread ? FontWeight.w700 : FontWeight.w500, fontSize: 13.5),
                          ),
                        ),
                        const SizedBox(width: 8),
                        Text(_listDate(context, message['date']), style: TextStyle(color: unread ? palette.text : palette.textMuted, fontSize: 11.5)),
                      ],
                    ),
                    const SizedBox(height: 2),
                    Row(
                      children: <Widget>[
                        Expanded(
                          child: Text(
                            subject.isEmpty ? t.pgMailNoSubject : subject,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(color: unread ? palette.text : palette.textSoft, fontSize: 13, fontWeight: unread ? FontWeight.w500 : FontWeight.w400),
                          ),
                        ),
                        if (message['flagged'] == true) ...<Widget>[const SizedBox(width: 6), Icon(Icons.flag_rounded, size: 14, color: palette.accent)],
                        if (message['answered'] == true) ...<Widget>[const SizedBox(width: 6), Icon(Icons.reply_rounded, size: 14, color: palette.textMuted)],
                      ],
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Initials in a soft circle.
class _Avatar extends StatelessWidget {
  const _Avatar({required this.name, required this.size});

  final String name;
  final double size;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    final words = name.replaceAll(RegExp(r'[<>"@].*$'), '').trim().split(RegExp(r'\s+')).where((word) => word.isNotEmpty).toList();
    final initials = words.isEmpty ? (name.isEmpty ? '?' : name[0]) : words.take(2).map((word) => word[0]).join();
    return Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: palette.surfaceRaised,
        shape: BoxShape.circle,
        border: Border.all(color: palette.border),
      ),
      child: Text(
        initials.toUpperCase(),
        style: TextStyle(color: palette.textSoft, fontWeight: FontWeight.w600, fontSize: size * 0.36),
      ),
    );
  }
}

/// What the key may do in the mailbox: allowed actions checked, the rest muted.
class _PermPill extends StatelessWidget {
  const _PermPill({required this.perms});

  final List<(String, bool)> perms;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(AppRadius.pill),
        border: Border.all(color: palette.border),
      ),
      child: Wrap(
        spacing: 10,
        runSpacing: 4,
        children: <Widget>[
          for (final (label, allowed) in perms)
            Row(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                Icon(allowed ? Icons.check_rounded : Icons.remove_rounded, size: 13, color: allowed ? palette.accent : palette.textMuted),
                const SizedBox(width: 3),
                Text(
                  label,
                  style: TextStyle(
                    fontSize: 12,
                    color: allowed ? palette.text : palette.textMuted,
                    fontWeight: FontWeight.w500,
                    decoration: allowed ? null : TextDecoration.lineThrough,
                    decorationColor: palette.textMuted,
                  ),
                ),
              ],
            ),
        ],
      ),
    );
  }
}

/// A pill that opens a menu of choices.
class _MenuChip<T> extends StatelessWidget {
  const _MenuChip({required this.icon, required this.label, required this.tooltip, required this.items, required this.selected, required this.onSelected});

  final IconData icon;
  final String label;
  final String tooltip;
  final List<(T, String)> items;
  final T? selected;
  final ValueChanged<T> onSelected;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    final chip = Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      decoration: BoxDecoration(color: palette.surfaceRaised, borderRadius: BorderRadius.circular(AppRadius.pill)),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Icon(icon, size: 14, color: palette.textSoft),
          const SizedBox(width: 6),
          Flexible(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 240),
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(fontSize: 12.5, color: palette.text),
              ),
            ),
          ),
          if (items.length > 1) ...<Widget>[const SizedBox(width: 2), Icon(Icons.expand_more_rounded, size: 16, color: palette.textMuted)],
        ],
      ),
    );
    if (items.length <= 1) return chip;
    return PopupMenuButton<T>(
      tooltip: tooltip,
      onSelected: onSelected,
      itemBuilder: (_) => <PopupMenuEntry<T>>[
        for (final (value, text) in items)
          PopupMenuItem<T>(
            value: value,
            child: Row(
              children: <Widget>[
                SizedBox(width: 22, child: value == selected ? Icon(Icons.check_rounded, size: 16, color: palette.accent) : null),
                Flexible(child: Text(text, overflow: TextOverflow.ellipsis)),
              ],
            ),
          ),
      ],
      child: chip,
    );
  }
}
