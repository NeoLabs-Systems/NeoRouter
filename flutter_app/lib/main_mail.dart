import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/backend_client.dart';
import 'src/models.dart';

/// The Email extension's panel: the IMAP/SMTP mailboxes router keys may read
/// and send from. It lives inside the extension's dialog on the Extensions
/// page, so it has no page header of its own.
class MailboxesPanel extends StatefulWidget {
  const MailboxesPanel({super.key, required this.controller, this.onChanged});

  final NeoRouterController controller;

  /// Called after a mailbox was added, changed or removed (the card's status).
  final VoidCallback? onChanged;

  @override
  State<MailboxesPanel> createState() => _MailboxesPanelState();
}

enum _MailboxAction { edit, test, remove }

class _MailboxesPanelState extends State<MailboxesPanel> {
  List<Mailbox> _mailboxes = <Mailbox>[];
  List<MailPreset> _presets = <MailPreset>[];
  final Set<String> _busy = <String>{};
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final api = widget.controller.api;
      final results = await Future.wait(<Future<Object>>[api.mailboxes(), if (_presets.isEmpty) api.mailPresets()]);
      if (!mounted) return;
      setState(() {
        _mailboxes = results[0] as List<Mailbox>;
        if (results.length > 1) _presets = results[1] as List<MailPreset>;
      });
    } catch (error) {
      if (mounted) setState(() => _error = '$error');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _run(String id, Future<String?> Function() action) async {
    setState(() => _busy.add(id));
    try {
      final message = await action();
      if (mounted && message != null) showSnack(context, message);
      await _load();
      widget.onChanged?.call();
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _busy.remove(id));
    }
  }

  Future<void> _open({Mailbox? existing}) async {
    final saved = await showDialog<String>(
      context: context,
      barrierDismissible: false,
      builder: (_) => MailboxForm(controller: widget.controller, presets: _presets, existing: existing),
    );
    if (saved != null && mounted) {
      showSnack(context, saved);
      await _load();
      widget.onChanged?.call();
    }
  }

  Future<void> _action(Mailbox mailbox, _MailboxAction action) async {
    final t = AppL10n.of(context);
    final api = widget.controller.api;
    switch (action) {
      case _MailboxAction.edit:
        await _open(existing: mailbox);
      case _MailboxAction.test:
        await _run(mailbox.id, () async {
          final result = await api.testMailbox(mailbox.id);
          return result['ok'] == true ? t.mailTestOk : mailTestSummary(t, result);
        });
      case _MailboxAction.remove:
        final confirmed = await confirmAction(
          context,
          title: t.mailRemove,
          message: t.mailRemoveConfirm(mailbox.emailAddress),
          confirmLabel: t.mailRemove,
          cancelLabel: t.cancel,
        );
        if (confirmed) {
          await _run(mailbox.id, () async {
            await api.deleteMailbox(mailbox.id);
            return null;
          });
        }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final controller = widget.controller;
    final canManage = controller.can('mail.manage');
    final canDelete = controller.can('mail.delete');
    final add = canManage
        ? FilledButton.icon(onPressed: _presets.isEmpty ? null : () => _open(), icon: const Icon(Icons.add_rounded, size: 18), label: Text(t.mailAdd))
        : null;
    return AsyncBody(
      loading: _loading,
      error: _error,
      onRetry: _load,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          // With no mailbox the empty state says it all; with some, a quiet
          // label names the list under the panel's own heading.
          if (_mailboxes.isNotEmpty) ...<Widget>[
            Row(
              children: <Widget>[
                Expanded(child: Text(t.mailboxesHeading, style: TextStyle(color: palette.textMuted, fontSize: 12.5, fontWeight: FontWeight.w600))),
                ?add,
              ],
            ),
            const SizedBox(height: AppSpacing.sm),
          ],
          if (_mailboxes.isEmpty)
            Container(
              decoration: BoxDecoration(border: Border.all(color: palette.border), borderRadius: BorderRadius.circular(AppRadius.card)),
              child: EmptyState(icon: Icons.mail_outline_rounded, title: t.mailEmptyTitle, message: t.mailEmptyMessage, action: add),
            )
          else ...<Widget>[
            SettingsCardList(
              children: <Widget>[
                for (final mailbox in _mailboxes)
                  _MailboxRow(
                    mailbox: mailbox,
                    busy: _busy.contains(mailbox.id),
                    canManage: canManage,
                    canDelete: canDelete,
                    onToggle: (enabled) => _run(mailbox.id, () async {
                      await controller.api.updateMailbox(mailbox.id, <String, Object?>{'enabled': enabled});
                      return null;
                    }),
                    onAction: (action) => _action(mailbox, action),
                  ),
              ],
            ),
            const SizedBox(height: AppSpacing.md),
            InlineHint(
              message: t.mailKeysHint,
              icon: Icons.key_outlined,
              action: controller.canOpen(AppPage.keys)
                  ? TextButton(
                      onPressed: () {
                        Navigator.of(context).maybePop();
                        controller.go(AppPage.keys);
                      },
                      child: Text(t.mailOpenKeys),
                    )
                  : null,
            ),
          ],
        ],
      ),
    );
  }
}

/// One line per failed half of a connection test.
String mailTestSummary(AppL10n t, Map<String, dynamic> result) {
  final imap = Map<String, dynamic>.from(result['imap'] as Map? ?? const <String, dynamic>{});
  final smtp = Map<String, dynamic>.from(result['smtp'] as Map? ?? const <String, dynamic>{});
  return <String>[
    if (imap['ok'] != true) t.mailTestReceiveFailed('${imap['error'] ?? ''}'),
    if (smtp['ok'] != true) t.mailTestSendFailed('${smtp['error'] ?? ''}'),
  ].join('\n');
}

class _MailboxRow extends StatelessWidget {
  const _MailboxRow({
    required this.mailbox,
    required this.busy,
    required this.canManage,
    required this.canDelete,
    required this.onToggle,
    required this.onAction,
  });

  final Mailbox mailbox;
  final bool busy;
  final bool canManage;
  final bool canDelete;
  final ValueChanged<bool> onToggle;
  final ValueChanged<_MailboxAction> onAction;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final (status, tone) = mailbox.lastError != null
        ? (t.mailStatusFailing, PillTone.error)
        : mailbox.lastCheckedAt != null
        ? (t.mailStatusOk, PillTone.success)
        : (t.mailStatusUnchecked, PillTone.neutral);
    return Opacity(
      opacity: mailbox.enabled ? 1 : 0.6,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 14, 8, 14),
        child: Row(
          children: <Widget>[
            ProviderAvatar(label: mailbox.name, size: 38),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(mailbox.name, maxLines: 1, overflow: TextOverflow.ellipsis,
                      style: TextStyle(fontSize: 14.5, fontWeight: FontWeight.w600, color: palette.text)),
                  const SizedBox(height: 3),
                  Text(
                    mailbox.name == mailbox.emailAddress ? mailbox.imapHost : '${mailbox.emailAddress} · ${mailbox.imapHost}',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(fontSize: 13, color: palette.textMuted),
                  ),
                  if (mailbox.enabled && mailbox.lastError != null) ...<Widget>[
                    const SizedBox(height: 4),
                    Text(mailbox.lastError!, maxLines: 2, overflow: TextOverflow.ellipsis, style: TextStyle(fontSize: 12.5, color: palette.error)),
                  ],
                ],
              ),
            ),
            const SizedBox(width: 8),
            if (busy)
              const Padding(padding: EdgeInsets.all(12), child: SizedBox.square(dimension: 16, child: CircularProgressIndicator(strokeWidth: 2)))
            else
              StatusLabel(label: status, tone: tone),
            const SizedBox(width: 4),
            Switch(value: mailbox.enabled, onChanged: canManage && !busy ? onToggle : null),
            if (canManage || canDelete)
              PopupMenuButton<_MailboxAction>(
                tooltip: t.moreActions,
                enabled: !busy,
                onSelected: onAction,
                itemBuilder: (_) => <PopupMenuEntry<_MailboxAction>>[
                  if (canManage) PopupMenuItem(value: _MailboxAction.edit, child: Text(t.edit)),
                  if (canManage) PopupMenuItem(value: _MailboxAction.test, child: Text(t.mailTest)),
                  if (canDelete) PopupMenuItem(value: _MailboxAction.remove, child: Text(t.mailRemove)),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

/// Adds or edits a mailbox. The address picks the provider's servers; only
/// "Other" needs them typed in, under Advanced.
class MailboxForm extends StatefulWidget {
  const MailboxForm({super.key, required this.controller, required this.presets, this.existing});

  final NeoRouterController controller;
  final List<MailPreset> presets;
  final Mailbox? existing;

  @override
  State<MailboxForm> createState() => _MailboxFormState();
}

class _MailboxFormState extends State<MailboxForm> {
  late final Mailbox? _m = widget.existing;
  late final _email = TextEditingController(text: _m?.emailAddress ?? '');
  final _password = TextEditingController();
  late final _displayName = TextEditingController(text: _m?.displayName ?? '');
  late final _name = TextEditingController(text: _m != null && _m.name != _m.emailAddress ? _m.name : '');
  late final _username = TextEditingController(text: _m != null && _m.username != _m.emailAddress ? _m.username : '');
  late final _smtpUsername = TextEditingController(text: _m?.smtpUsername ?? '');
  late final _imapHost = TextEditingController(text: _m?.imapHost ?? '');
  late final _imapPort = TextEditingController(text: '${_m?.imapPort ?? 993}');
  late final _smtpHost = TextEditingController(text: _m?.smtpHost ?? '');
  late final _smtpPort = TextEditingController(text: '${_m?.smtpPort ?? 465}');
  late final _sentFolder = TextEditingController(text: _m?.sentFolder ?? '');
  late final _draftsFolder = TextEditingController(text: _m?.draftsFolder ?? '');
  late final _trashFolder = TextEditingController(text: _m?.trashFolder ?? '');
  late String _imapSecurity = _m?.imapSecurity ?? 'tls';
  late String _smtpSecurity = _m?.smtpSecurity ?? 'tls';
  late String _preset = _m?.preset ?? 'custom';
  // Set once the person picks a provider themselves; the address stops choosing then.
  late bool _presetChosen = _m != null;
  late bool _advanced = _m != null && _m.preset == 'custom';
  bool _saving = false;
  bool _testing = false;
  String? _error;
  Map<String, dynamic>? _test;

  bool get _editing => _m != null;
  MailPreset? get _presetInfo => widget.presets.where((item) => item.id == _preset).firstOrNull;

  @override
  void dispose() {
    for (final controller in <TextEditingController>[
      _email, _password, _displayName, _name, _username, _smtpUsername, _imapHost, _imapPort, _smtpHost, _smtpPort,
      _sentFolder, _draftsFolder, _trashFolder,
    ]) {
      controller.dispose();
    }
    super.dispose();
  }

  void _applyPreset(String id) {
    final preset = widget.presets.where((item) => item.id == id).firstOrNull;
    setState(() {
      _preset = id;
      _test = null;
      if (preset == null) return;
      if (preset.isCustom) {
        _advanced = true;
        return;
      }
      _imapHost.text = preset.imapHost;
      _imapPort.text = '${preset.imapPort}';
      _imapSecurity = preset.imapSecurity;
      _smtpHost.text = preset.smtpHost;
      _smtpPort.text = '${preset.smtpPort}';
      _smtpSecurity = preset.smtpSecurity;
    });
  }

  void _emailChanged(String value) {
    if (_presetChosen) return;
    final preset = MailPreset.forAddress(widget.presets, value);
    final id = preset?.id ?? 'custom';
    if (id != _preset) {
      _applyPreset(id);
      // An unknown domain needs its servers, but don't open Advanced mid-typing.
      if (preset == null) setState(() => _advanced = _imapHost.text.isNotEmpty || _advanced && _editing);
    }
  }

  Map<String, Object?> _body() => <String, Object?>{
    'emailAddress': _email.text.trim(),
    if (_password.text.isNotEmpty) 'password': _password.text,
    'preset': _preset,
    'displayName': _displayName.text.trim(),
    if (_name.text.trim().isNotEmpty || _editing) 'name': _name.text.trim().isEmpty ? _email.text.trim() : _name.text.trim(),
    if (_username.text.trim().isNotEmpty || _editing) 'username': _username.text.trim().isEmpty ? _email.text.trim() : _username.text.trim(),
    'smtpUsername': _smtpUsername.text.trim(),
    'imapHost': _imapHost.text.trim(),
    'imapPort': int.tryParse(_imapPort.text.trim()),
    'imapSecurity': _imapSecurity,
    'smtpHost': _smtpHost.text.trim(),
    'smtpPort': int.tryParse(_smtpPort.text.trim()),
    'smtpSecurity': _smtpSecurity,
    'sentFolder': _sentFolder.text.trim(),
    'draftsFolder': _draftsFolder.text.trim(),
    'trashFolder': _trashFolder.text.trim(),
  };

  String? _check(AppL10n t) {
    if (!_email.text.contains('@')) return t.mailEmailInvalid;
    if (!_editing && _password.text.isEmpty) return t.mailPasswordRequired;
    if (_imapHost.text.trim().isEmpty || _smtpHost.text.trim().isEmpty) {
      setState(() => _advanced = true);
      return t.mailServersRequired;
    }
    return null;
  }

  Future<void> _runTest() async {
    final t = AppL10n.of(context);
    final problem = _check(t);
    if (problem != null) {
      setState(() => _error = problem);
      return;
    }
    setState(() {
      _testing = true;
      _error = null;
      _test = null;
    });
    try {
      final result = await widget.controller.api.testMailSettings(<String, Object?>{..._body(), if (_editing) 'id': _m!.id});
      if (mounted) setState(() => _test = result);
    } on ApiException catch (error) {
      if (mounted) setState(() => _error = error.message);
    } finally {
      if (mounted) setState(() => _testing = false);
    }
  }

  Future<void> _submit() async {
    final t = AppL10n.of(context);
    final problem = _check(t);
    if (problem != null) {
      setState(() => _error = problem);
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final api = widget.controller.api;
      if (_editing) {
        await api.updateMailbox(_m!.id, _body());
        if (mounted) Navigator.of(context).pop(t.saved);
      } else {
        final created = await api.createMailbox(_body());
        if (mounted) Navigator.of(context).pop(t.mailAdded(created.emailAddress));
      }
    } on ApiException catch (error) {
      if (mounted) setState(() => _error = error.message);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    const gap = SizedBox(height: AppSpacing.sm);
    final preset = _presetInfo;
    final busy = _saving || _testing;
    return DialogFrame(
      maxWidth: 560,
      leading: const Icon(Icons.mail_outline_rounded, size: 28),
      title: _editing ? _m!.name : t.mailAdd,
      subtitle: Text(t.mailFormSubtitle, style: TextStyle(color: palette.textSoft, fontSize: 13)),
      actions: <Widget>[
        TextButton(onPressed: busy ? null : () => Navigator.of(context).pop(), child: Text(t.cancel)),
        OutlinedButton.icon(
          onPressed: busy ? null : _runTest,
          icon: _testing
              ? const SizedBox.square(dimension: 14, child: CircularProgressIndicator(strokeWidth: 2))
              : const Icon(Icons.network_check_rounded, size: 16),
          label: Text(t.mailTest),
        ),
        FilledButton(
          onPressed: busy ? null : _submit,
          child: _saving ? const SizedBox.square(dimension: 16, child: CircularProgressIndicator(strokeWidth: 2)) : Text(_editing ? t.save : t.mailAdd),
        ),
      ],
      body: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          TextField(
            key: const ValueKey<String>('mail-email'),
            controller: _email,
            autofocus: !_editing,
            keyboardType: TextInputType.emailAddress,
            onChanged: _emailChanged,
            decoration: InputDecoration(labelText: t.mailEmail, hintText: 'you@example.com'),
          ),
          gap,
          DropdownButtonFormField<String>(
            key: ValueKey<String>('mail-preset-$_preset'),
            initialValue: widget.presets.any((item) => item.id == _preset) ? _preset : null,
            decoration: InputDecoration(labelText: t.mailProvider),
            items: <DropdownMenuItem<String>>[
              for (final item in widget.presets)
                DropdownMenuItem<String>(value: item.id, child: Text(item.isCustom ? t.mailProviderOther : item.name)),
            ],
            onChanged: busy
                ? null
                : (value) {
                    if (value == null) return;
                    _presetChosen = true;
                    _applyPreset(value);
                  },
          ),
          gap,
          TextField(
            key: const ValueKey<String>('mail-password'),
            controller: _password,
            obscureText: true,
            decoration: InputDecoration(labelText: _editing ? t.mailPasswordKeep : t.mailPassword),
          ),
          if (preset?.appPasswordUrl != null) ...<Widget>[
            const SizedBox(height: 6),
            Wrap(
              crossAxisAlignment: WrapCrossAlignment.center,
              children: <Widget>[
                Text(t.mailAppPasswordHint(preset!.name), style: TextStyle(color: palette.textMuted, fontSize: 12.5)),
                TextButton(
                  style: TextButton.styleFrom(visualDensity: VisualDensity.compact),
                  onPressed: () => launchUrl(Uri.parse(preset.appPasswordUrl!)),
                  child: Text(t.mailAppPasswordLink),
                ),
              ],
            ),
          ],
          gap,
          TextField(
            controller: _displayName,
            decoration: InputDecoration(labelText: t.mailDisplayName, helperText: t.mailDisplayNameHint),
          ),
          if (_test != null) ...<Widget>[
            const SizedBox(height: AppSpacing.md),
            _TestResult(result: _test!),
          ],
          if (_error != null) ...<Widget>[const SizedBox(height: AppSpacing.md), InlineError(message: _error!)],
          const SizedBox(height: AppSpacing.sm),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              key: const ValueKey<String>('mail-advanced'),
              onPressed: () => setState(() => _advanced = !_advanced),
              icon: Icon(_advanced ? Icons.expand_less_rounded : Icons.expand_more_rounded, size: 18),
              label: Text(t.advancedOptions),
            ),
          ),
          if (_advanced) ...<Widget>[
            TextField(controller: _name, decoration: InputDecoration(labelText: t.mailName, hintText: _email.text)),
            const SizedBox(height: AppSpacing.md),
            _ServerFields(
              title: t.mailIncoming,
              host: _imapHost,
              port: _imapPort,
              security: _imapSecurity,
              onSecurity: (value) => setState(() => _imapSecurity = value),
            ),
            const SizedBox(height: AppSpacing.md),
            _ServerFields(
              title: t.mailOutgoing,
              host: _smtpHost,
              port: _smtpPort,
              security: _smtpSecurity,
              onSecurity: (value) => setState(() => _smtpSecurity = value),
            ),
            const SizedBox(height: AppSpacing.md),
            TextField(controller: _username, decoration: InputDecoration(labelText: t.mailUsername, hintText: _email.text)),
            gap,
            TextField(controller: _smtpUsername, decoration: InputDecoration(labelText: t.mailSmtpUsername, helperText: t.mailSmtpUsernameHint)),
            const SizedBox(height: AppSpacing.md),
            Text(t.mailFoldersHint, style: TextStyle(color: palette.textMuted, fontSize: 12.5)),
            gap,
            Row(
              children: <Widget>[
                Expanded(child: TextField(controller: _sentFolder, decoration: InputDecoration(labelText: t.mailSentFolder))),
                const SizedBox(width: 8),
                Expanded(child: TextField(controller: _draftsFolder, decoration: InputDecoration(labelText: t.mailDraftsFolder))),
                const SizedBox(width: 8),
                Expanded(child: TextField(controller: _trashFolder, decoration: InputDecoration(labelText: t.mailTrashFolder))),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

class _ServerFields extends StatelessWidget {
  const _ServerFields({required this.title, required this.host, required this.port, required this.security, required this.onSecurity});

  final String title;
  final TextEditingController host;
  final TextEditingController port;
  final String security;
  final ValueChanged<String> onSecurity;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Text(title, style: TextStyle(fontWeight: FontWeight.w600, color: palette.text)),
        const SizedBox(height: AppSpacing.xs),
        Row(
          children: <Widget>[
            Expanded(flex: 3, child: TextField(controller: host, decoration: InputDecoration(labelText: t.mailServer))),
            const SizedBox(width: 8),
            Expanded(
              child: TextField(controller: port, keyboardType: TextInputType.number, decoration: InputDecoration(labelText: t.mailPort)),
            ),
            const SizedBox(width: 8),
            Expanded(
              flex: 2,
              child: DropdownButtonFormField<String>(
                key: ValueKey<String>('$title-$security'),
                initialValue: security,
                isExpanded: true,
                decoration: InputDecoration(labelText: t.mailSecurity),
                items: <DropdownMenuItem<String>>[
                  DropdownMenuItem(value: 'tls', child: Text(t.mailSecurityTls)),
                  DropdownMenuItem(value: 'starttls', child: Text(t.mailSecurityStartTls)),
                  DropdownMenuItem(value: 'none', child: Text(t.mailSecurityNone)),
                ],
                onChanged: (value) => onSecurity(value ?? security),
              ),
            ),
          ],
        ),
      ],
    );
  }
}

class _TestResult extends StatelessWidget {
  const _TestResult({required this.result});

  final Map<String, dynamic> result;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    Widget line(String label, Object? half) {
      final data = Map<String, dynamic>.from(half as Map? ?? const <String, dynamic>{});
      return data['ok'] == true
          ? InlineSuccess(message: t.mailTestHalfOk(label))
          : InlineError(message: t.mailTestHalfFailed(label, '${data['error'] ?? ''}'));
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        line(t.mailReceiving, result['imap']),
        const SizedBox(height: 6),
        line(t.mailSending, result['smtp']),
      ],
    );
  }
}

/// The key form's email section: no access, every mailbox, or only some, each
/// with its own read / send / organize / delete switches.
class KeyMailAccessFields extends StatelessWidget {
  const KeyMailAccessFields({
    super.key,
    required this.mailboxes,
    required this.mode,
    required this.all,
    required this.grants,
    required this.onMode,
    required this.onAll,
    required this.onGrant,
    this.onAddMailbox,
  });

  final List<Mailbox> mailboxes;
  final String mode;
  final Set<String> all;
  final Map<String, Set<String>> grants;
  final ValueChanged<String> onMode;
  final ValueChanged<Set<String>> onAll;
  final void Function(String mailboxId, Set<String> permissions) onGrant;
  final VoidCallback? onAddMailbox;

  static String permissionLabel(AppL10n t, String permission) => switch (permission) {
    'read' => t.mailPermRead,
    'send' => t.mailPermSend,
    'organize' => t.mailPermOrganize,
    _ => t.mailPermDelete,
  };

  Widget _chips(BuildContext context, Set<String> selected, ValueChanged<Set<String>> onChanged) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return Wrap(
      spacing: 6,
      runSpacing: 6,
      children: <Widget>[
        for (final permission in MailAccess.allPermissions)
          FilterChip(
            key: ValueKey<String>('mail-perm-$permission'),
            visualDensity: VisualDensity.compact,
            label: Text(permissionLabel(t, permission), style: TextStyle(color: selected.contains(permission) ? palette.text : palette.textMuted)),
            selected: selected.contains(permission),
            showCheckmark: false,
            selectedColor: palette.accentSoft,
            side: BorderSide(color: selected.contains(permission) ? palette.accent.withValues(alpha: 0.6) : palette.border),
            onSelected: (on) {
              final next = <String>{...selected};
              on ? next.add(permission) : next.remove(permission);
              // Every other permission works on mail it can find, so it brings read along.
              if (on && permission != 'read') next.add('read');
              if (!on && permission == 'read') next.clear();
              onChanged(next);
            },
          ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    if (mailboxes.isEmpty && mode == 'none') {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          InlineHint(message: t.mailKeyNoMailboxes, icon: Icons.mail_outline_rounded),
          if (onAddMailbox != null)
            Align(alignment: Alignment.centerLeft, child: TextButton(onPressed: onAddMailbox, child: Text(t.mailAdd))),
        ],
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SegmentedButton<String>(
          showSelectedIcon: false,
          segments: <ButtonSegment<String>>[
            ButtonSegment<String>(value: 'none', label: Text(t.mailKeyNone)),
            ButtonSegment<String>(value: 'all', label: Text(t.mailKeyAll)),
            ButtonSegment<String>(value: 'selected', label: Text(t.mailKeySome)),
          ],
          selected: <String>{mode},
          onSelectionChanged: (value) => onMode(value.first),
        ),
        const SizedBox(height: AppSpacing.sm),
        if (mode == 'none')
          Text(t.mailKeyNoneHint, style: TextStyle(color: palette.textMuted, fontSize: 12.5))
        else ...<Widget>[
          Text(t.mailKeyPermissionsHint, style: TextStyle(color: palette.textMuted, fontSize: 12.5, height: 1.4)),
          const SizedBox(height: AppSpacing.sm),
          if (mode == 'all')
            _chips(context, all, onAll)
          else
            for (final mailbox in mailboxes)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: <Widget>[
                    KindCheck(
                      title: mailbox.name,
                      description: mailbox.name == mailbox.emailAddress ? mailbox.imapHost : mailbox.emailAddress,
                      value: (grants[mailbox.id] ?? const <String>{}).isNotEmpty,
                      onChanged: (on) => onGrant(mailbox.id, on ? <String>{'read'} : <String>{}),
                    ),
                    if ((grants[mailbox.id] ?? const <String>{}).isNotEmpty)
                      Padding(
                        padding: const EdgeInsets.only(left: 12, bottom: 4),
                        child: _chips(context, grants[mailbox.id]!, (next) => onGrant(mailbox.id, next)),
                      ),
                  ],
                ),
              ),
        ],
      ],
    );
  }
}

/// The Email section of the key editor: loads the mailboxes, then reports the
/// key's mail access whenever it changes. Until the mailboxes are known (or
/// when the person may not see them) it reports nothing, so the key keeps the
/// access it has.
class MailKeyAccess extends StatefulWidget {
  const MailKeyAccess({super.key, required this.controller, required this.initial, required this.onChanged, required this.openSetup});

  final NeoRouterController controller;
  final MailAccess? initial;
  final ValueChanged<Object?> onChanged;
  final VoidCallback openSetup;

  @override
  State<MailKeyAccess> createState() => _MailKeyAccessState();
}

class _MailKeyAccessState extends State<MailKeyAccess> {
  List<Mailbox>? _mailboxes;
  late String _mode = widget.initial?.mode ?? 'none';
  late Set<String> _all = <String>{...?widget.initial?.permissions};
  late Map<String, Set<String>> _grants = <String, Set<String>>{
    for (final entry in (widget.initial?.mailboxes ?? const <String, Set<String>>{}).entries) entry.key: <String>{...entry.value},
  };

  @override
  void initState() {
    super.initState();
    widget.controller.api
        .mailboxes()
        .then((items) {
          if (!mounted) return;
          setState(() {
            _mailboxes = items;
            if (_mode == 'all' && _all.isEmpty) _all = <String>{'read'};
          });
          _report();
        })
        .catchError((_) {});
  }

  /// What the key's email access saves as: null turns it off.
  Map<String, Object>? _json() {
    final access = switch (_mode) {
      'all' => MailAccess(mode: 'all', permissions: _all),
      'selected' => MailAccess(mode: 'selected', mailboxes: <String, Set<String>>{
          for (final entry in _grants.entries)
            if (_mailboxes?.any((mailbox) => mailbox.id == entry.key) ?? true) entry.key: entry.value,
        }),
      _ => null,
    };
    if (access == null) return null;
    final json = access.toJson();
    final empty = access.mode == 'all' ? access.permissions.isEmpty : (json['mailboxes'] as List).isEmpty;
    return empty ? null : json;
  }

  void _report() => widget.onChanged(_json());

  void _change(VoidCallback update) {
    setState(update);
    _report();
  }

  @override
  Widget build(BuildContext context) {
    final mailboxes = _mailboxes;
    if (mailboxes == null) return const SizedBox.shrink();
    return KeyMailAccessFields(
      mailboxes: mailboxes,
      mode: _mode,
      all: _all,
      grants: _grants,
      onMode: (value) => _change(() {
        _mode = value;
        if (value == 'all' && _all.isEmpty) _all = <String>{'read'};
      }),
      onAll: (value) => _change(() => _all = value),
      onGrant: (id, value) => _change(() => _grants = <String, Set<String>>{..._grants, id: value}),
      onAddMailbox: widget.controller.can('mail.manage') ? widget.openSetup : null,
    );
  }
}
