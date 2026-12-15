import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart'
    show
        NeoUpdateBanner,
        NeoUpdateController,
        NeoUpdateSettings,
        showNeoCreateUserDialog,
        showNeoCredentialHandoffDialog,
        showNeoResetPasswordDialog;
import 'package:google_fonts/google_fonts.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_admin_update.dart';
import 'main_admin_proxies.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/page_reload.dart';
import 'src/backend_client.dart';
import 'src/models.dart';

enum _AdminTab { users, server, metadata, proxies }

/// One line for a team event, e.g. "anna joined neo's team".
String teamEventLabel(AppL10n t, Map<String, dynamic> event) {
  final actor = event['actor'] as String? ?? t.formerMember;
  final subject = event['subject'] as String? ?? t.formerMember;
  return switch (event['action']) {
    'invite.create' => t.teamEventInviteCreate(actor),
    'invite.revoke' => t.teamEventInviteRevoke(actor),
    'member.join' => t.teamEventJoin(actor, subject),
    'member.add' => '$actor added $subject to their team',
    'member.permissions' => t.teamEventPermissions(actor, subject),
    'member.release' => t.teamEventRelease(actor, subject),
    'member.leave' => t.teamEventLeave(actor, subject),
    'user.create' => '$actor created account $subject',
    'user.password_reset' => '$actor reset password for $subject',
    'user.login_link' => '$actor created a login link for $subject',
    _ => '${event['action']}',
  };
}

extension on _AdminTab {
  IconData get icon => switch (this) {
        _AdminTab.users => Icons.group_outlined,
        _AdminTab.server => Icons.dns_outlined,
        _AdminTab.metadata => Icons.auto_awesome_outlined,
        _AdminTab.proxies => Icons.route_outlined,
      };

  String label(AppL10n t) => switch (this) {
        _AdminTab.users => t.users,
        _AdminTab.server => t.serverTitle,
        _AdminTab.metadata => t.metadataSources,
        _AdminTab.proxies => t.proxyTitle,
      };
}

/// One thing an admin might look for and the tab that has it.
class _AdminSearchEntry {
  const _AdminSearchEntry(this.title, this.tab, this.keywords);

  final String title;
  final _AdminTab tab;
  final String keywords;

  bool matches(String query) {
    final haystack = '${title.toLowerCase()} $keywords';
    return query.split(RegExp(r'\s+')).where((word) => word.isNotEmpty).every(haystack.contains);
  }
}

/// Server administration in NeoAgent's layout: page title, search, tab chips.
class AdminScreen extends StatefulWidget {
  const AdminScreen({super.key, required this.controller});

  final NeoRouterController controller;

  @override
  State<AdminScreen> createState() => _AdminScreenState();
}

class _AdminScreenState extends State<AdminScreen> {
  final TextEditingController _search = TextEditingController();
  final TextEditingController _aaKey = TextEditingController();
  late _AdminTab _tab = widget.controller.savedTab('admin', _AdminTab.values, _AdminTab.users);
  List<AppUser> _users = <AppUser>[];
  Map<String, dynamic>? _settings;
  Map<String, dynamic>? _info;
  List<Map<String, dynamic>> _teamEvents = <Map<String, dynamic>>[];
  bool _loading = true;
  bool _refreshing = false;
  String? _error;

  late final NeoUpdateController _updates = updateController(widget.controller.api);

  @override
  void initState() {
    super.initState();
    _load();
    _updates.load();
  }

  @override
  void dispose() {
    _privacyPoll?.cancel();
    _updates.dispose();
    _search.dispose();
    _aaKey.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final api = widget.controller.api;
      final results = await Future.wait(<Future<Object>>[api.users(), api.adminSettings(), api.info(), api.teamAudit()]);
      setState(() {
        _users = results[0] as List<AppUser>;
        _settings = results[1] as Map<String, dynamic>;
        WidgetsBinding.instance.addPostFrameCallback((_) => _watchPrivacyModel());
        _info = results[2] as Map<String, dynamic>;
        _teamEvents = results[3] as List<Map<String, dynamic>>;
      });
    } catch (error) {
      setState(() => _error = '$error');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Timer? _privacyPoll;

  // Follows the privacy filter's download until it is done.
  void _watchPrivacyModel() {
    final status = '${(_settings?['privacyModel'] as Map?)?['status']}';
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

  Future<void> _guard(Future<void> Function() action) async {
    try {
      await action();
      await _load();
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    }
  }


  List<_AdminSearchEntry> _index(AppL10n t) => <_AdminSearchEntry>[
        _AdminSearchEntry(t.users, _AdminTab.users, 'accounts konten people email username admin role delete disable'),
        _AdminSearchEntry(t.registrationOpenLabel, _AdminTab.users, 'registration registrierung signup sign-up open close'),
        _AdminSearchEntry(t.serverTitle, _AdminTab.server, 'version endpoint url capabilities server'),
        _AdminSearchEntry(t.adminExtensionsTitle, _AdminTab.server, 'extensions erweiterungen plugins integrations addons mail email availability local lokal models modelle ollama lm studio self-hosted'),
        _AdminSearchEntry(t.updatesTitle, _AdminTab.server, 'update upgrade version channel beta stable github release aktualisieren'),
        _AdminSearchEntry(t.privacyModelTitle, _AdminTab.server, 'privacy filter openai datenschutz pii ai detection'),
        _AdminSearchEntry(t.proxyTitle, _AdminTab.proxies, 'socks socks5 proxy proxies connect network import'),
        _AdminSearchEntry(t.metadataSources, _AdminTab.metadata, 'models.dev openrouter prices preise context intelligence'),
        _AdminSearchEntry(t.aaKey, _AdminTab.metadata, 'artificial analysis benchmark key api'),
      ];

  void _open(_AdminTab tab) => setState(() {
        widget.controller.rememberChoice('admin', tab);
        _tab = tab;
        _search.clear();
      });

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final query = _search.text.trim().toLowerCase();
    final results = query.isEmpty ? const <_AdminSearchEntry>[] : _index(t).where((entry) => entry.matches(query)).toList();
    return ListView(
      padding: pagePadding(context),
      children: <Widget>[
        ScreenHeader(title: t.navAdmin, description: t.adminDescription),
        NeoUpdateBanner(
          palette: neoLabsPaletteOf(context),
          controller: _updates,
          strings: updateStrings(AppL10n.of(context)),
          onReload: reloadPage,
        ),
        TextField(
          controller: _search,
          onChanged: (_) => setState(() {}),
          onSubmitted: (_) {
            if (results.isNotEmpty) _open(results.first.tab);
          },
          decoration: InputDecoration(
            isDense: true,
            hintText: t.adminSearchHint,
            prefixIcon: Icon(Icons.search, size: 18, color: palette.textMuted),
            suffixIcon: _search.text.isEmpty
                ? null
                : IconButton(icon: Icon(Icons.close, size: 18, color: palette.textMuted), onPressed: () => setState(_search.clear)),
          ),
        ),
        const SizedBox(height: 14),
        if (query.isNotEmpty)
          results.isEmpty
              ? SectionCard(child: EmptyState(icon: Icons.search_off, title: t.nothingMatches, message: t.adminSearchHint))
              : SettingsCardList(
                  children: <Widget>[
                    for (final entry in results)
                      ListTile(
                        leading: Icon(entry.tab.icon, color: palette.accent),
                        title: Text(entry.title),
                        subtitle: Text(entry.tab.label(t), style: TextStyle(color: palette.textMuted, fontSize: 12)),
                        trailing: const Icon(Icons.chevron_right),
                        onTap: () => _open(entry.tab),
                      ),
                  ],
                )
        else ...<Widget>[
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: <Widget>[for (final tab in _AdminTab.values) _AdminTabChip(icon: tab.icon, label: tab.label(t), active: tab == _tab, onTap: () => _open(tab))],
          ),
          const SizedBox(height: 20),
          AsyncBody(loading: _loading, error: _error, onRetry: _load, child: _body(t, palette)),
        ],
      ],
    );
  }

  Widget _body(AppL10n t, NeoRouterPalette palette) {
    switch (_tab) {
      case _AdminTab.users:
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            SettingsGroup(
              title: t.registrationTitle,
              children: <Widget>[
                SettingsRow(
                  label: t.registrationOpenLabel,
                  description: t.registrationOpenHint,
                  control: Switch(
                    value: _settings?['registrationOpen'] == true,
                    onChanged: (value) => _guard(() => widget.controller.api.updateAdminSettings(<String, Object?>{'registrationOpen': value})),
                  ),
                ),
              ],
            ),
            SettingsGroup(
              title: t.users,
              description: t.usersCount('${_users.length}'),
              trailing: FilledButton.icon(
                onPressed: () => _openCreateUser(t),
                icon: const Icon(Icons.person_add_outlined, size: 18),
                label: const Text('Create user'),
              ),
              children: <Widget>[for (final user in _users) _userRow(t, palette, user)],
            ),
            SettingsGroup(
              title: t.teamActivityTitle,
              description: t.teamActivityHint,
              children: <Widget>[
                if (_teamEvents.isEmpty)
                  SettingsRow(label: t.teamActivityEmpty)
                else
                  for (final event in _teamEvents.take(30))
                    ListRow(
                      title: teamEventLabel(t, event),
                      subtitle: formatTime(DateTime.parse(event['createdAt'] as String).toLocal()),
                    ),
              ],
            ),
          ],
        );
      case _AdminTab.server:
        final capabilities = ((_info?['capabilities'] as List?) ?? const <Object>[]).map((item) => '${(item as Map)['label']}').join(', ');
        final privacyModel = Map<String, dynamic>.from((_settings?['privacyModel'] as Map?) ?? <String, Object>{});
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            // Extensions keep their admin settings in their own panel; this
            // only points there, so there is one place for each extension.
            SettingsGroup(
              title: t.adminExtensionsTitle,
              children: <Widget>[
                SettingsRow(
                  label: t.adminExtensionsHint,
                  control: TextButton(
                    key: const ValueKey<String>('admin-open-extensions'),
                    onPressed: () => widget.controller.go(AppPage.extensions),
                    child: Text(t.adminExtensionsOpen),
                  ),
                ),
              ],
            ),
            SettingsGroup(
              title: t.serverTitle,
              description: t.serverInfoHint,
              children: <Widget>[
                SettingsRow(label: t.versionLabel, control: Text('${_info?['version'] ?? '—'}', style: GoogleFonts.geistMono(color: palette.textSoft, fontSize: 13))),
                SettingsRow(label: t.endpointTitle, description: t.endpointHint, control: SelectableText('${_info?['endpoint'] ?? '—'}', style: GoogleFonts.geistMono(color: palette.textSoft, fontSize: 13))),
                SettingsRow(label: t.capabilitiesLabel, control: Text(capabilities, style: TextStyle(color: palette.textSoft, fontSize: 13))),
              ],
            ),
            NeoUpdateSettings(
              palette: neoLabsPaletteOf(context),
              controller: _updates,
              strings: updateStrings(AppL10n.of(context)),
            ),
            SettingsGroup(
              title: t.privacyModelTitle,
              description: t.privacyModelHint,
              children: <Widget>[
                SettingsRow(
                  label: t.privacyModelEnable,
                  description: privacyFilterState(t, privacyModel),
                  control: Switch(
                    value: privacyModel['enabled'] == true,
                    onChanged: (value) => _guard(() => widget.controller.api.updateAdminSettings(<String, Object?>{'privacyModel': value})),
                  ),
                ),
              ],
            ),
          ],
        );
      case _AdminTab.proxies:
        return AdminProxies(controller: widget.controller);
      case _AdminTab.metadata:
        final metadata = Map<String, dynamic>.from((_settings?['metadata'] as Map?) ?? <String, Object>{});
        final fetchedAt = Map<String, dynamic>.from((metadata['fetchedAt'] as Map?) ?? <String, Object>{});
        String fetched(String source) => fetchedAt[source] == null ? t.notFetched : formatTime(DateTime.parse(fetchedAt[source] as String).toLocal());
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            SettingsGroup(
              title: t.metadataSources,
              description: t.metadataHint,
              trailing: FilledButton.icon(
                onPressed: _refreshing
                    ? null
                    : () async {
                        final messenger = ScaffoldMessenger.of(context);
                        setState(() => _refreshing = true);
                        await _guard(() async {
                          await widget.controller.api.refreshMetadata();
                          messenger.showSnackBar(SnackBar(content: Text(t.metadataRefreshed), behavior: SnackBarBehavior.floating));
                        });
                        if (mounted) setState(() => _refreshing = false);
                      },
                icon: _refreshing ? const SizedBox.square(dimension: 14, child: CircularProgressIndicator(strokeWidth: 2)) : const Icon(Icons.cloud_download_outlined, size: 18),
                label: Text(t.refreshMetadata),
              ),
              children: <Widget>[
                SettingsRow(label: 'models.dev', control: MetaPill(label: fetched('modelsDev'), tone: fetchedAt['modelsDev'] == null ? PillTone.neutral : PillTone.success)),
                SettingsRow(label: 'OpenRouter', control: MetaPill(label: fetched('openrouter'), tone: fetchedAt['openrouter'] == null ? PillTone.neutral : PillTone.success)),
                SettingsRow(
                  label: 'Artificial Analysis',
                  description: metadata['artificialAnalysisConfigured'] == true ? t.aaConfigured : null,
                  control: MetaPill(label: fetched('artificialAnalysis'), tone: fetchedAt['artificialAnalysis'] == null ? PillTone.neutral : PillTone.success),
                ),
              ],
            ),
            SettingsGroup(
              title: t.aaKey,
              children: <Widget>[
                Padding(
                  padding: const EdgeInsets.all(20),
                  child: Row(
                    children: <Widget>[
                      Expanded(child: TextField(controller: _aaKey, obscureText: true, decoration: InputDecoration(labelText: t.aaKey, isDense: true))),
                      const SizedBox(width: AppSpacing.sm),
                      OutlinedButton(
                        onPressed: () => _guard(() async {
                          await widget.controller.api.updateAdminSettings(<String, Object?>{'artificialAnalysisKey': _aaKey.text.trim().isEmpty ? null : _aaKey.text.trim()});
                          _aaKey.clear();
                        }),
                        child: Text(t.save),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ],
        );
    }
  }

  Widget _userRow(AppL10n t, NeoRouterPalette palette, AppUser user) {
    final self = user.id == widget.controller.user?.id;
    final initial = user.displayName.trim().isEmpty ? '?' : user.displayName.trim()[0].toUpperCase();
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 14),
      child: Row(
        children: <Widget>[
          Container(
            width: 32,
            height: 32,
            alignment: Alignment.center,
            decoration: BoxDecoration(shape: BoxShape.circle, color: palette.surfaceRaised, border: Border.all(color: palette.borderStrong)),
            child: Text(initial, style: TextStyle(color: palette.text, fontWeight: FontWeight.w700, fontSize: 12)),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text('${user.displayName}${self ? ' (${t.you})' : ''}', style: TextStyle(fontSize: 14.5, fontWeight: FontWeight.w600, color: palette.text)),
                const SizedBox(height: 2),
                Text(
                  <String>[user.username, user.email, if (user.teamOwner != null) t.inTeamOf(user.teamOwner!.displayName)].join(' · '),
                  style: TextStyle(color: palette.textSoft, fontSize: 13),
                ),
              ],
            ),
          ),
          if (user.disabled) ...<Widget>[MetaPill(label: t.disabled, tone: PillTone.error), const SizedBox(width: 8)],
          MetaPill(label: user.isAdmin ? t.roleAdmin : t.roleUser, tone: user.isAdmin ? PillTone.accent : PillTone.neutral),
          if (!self)
            PopupMenuButton<String>(
              onSelected: (value) async {
                if (value == 'reset_password') {
                  await _openResetPassword(user);
                  return;
                }
                if (value == 'login_link') {
                  await _mintLoginLink(user);
                  return;
                }
                if (value == 'delete') {
                  final confirmed = await confirmAction(context, title: t.delete, message: t.deleteUserConfirm(user.username), confirmLabel: t.delete, cancelLabel: t.cancel);
                  if (confirmed) await _guard(() => widget.controller.api.deleteUser(user.id));
                  return;
                }
                await _guard(() => widget.controller.api.updateUser(
                      user.id,
                      disabled: value == 'toggle' ? !user.disabled : null,
                      role: value == 'role' ? (user.isAdmin ? 'user' : 'admin') : null,
                    ));
              },
              itemBuilder: (_) => <PopupMenuEntry<String>>[
                PopupMenuItem<String>(value: 'toggle', child: Text(user.disabled ? t.enableUser : t.disableUser)),
                PopupMenuItem<String>(value: 'role', child: Text(user.isAdmin ? t.makeUser : t.makeAdmin)),
                const PopupMenuItem<String>(value: 'reset_password', child: Text('Reset password')),
                if (!user.disabled) const PopupMenuItem<String>(value: 'login_link', child: Text('Create login link')),
                PopupMenuItem<String>(value: 'delete', child: Text(t.delete)),
              ],
            ),
        ],
      ),
    );
  }

  Future<void> _openCreateUser(AppL10n t) async {
    var addToTeam = false;
    var preset = 'keys';
    String? tempPassword;
    String? createdName;
    final ok = await showNeoCreateUserDialog(
      context,
      requireEmail: true,
      extraBuilder: (ctx, setDialogState) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            value: addToTeam,
            onChanged: (v) => setDialogState(() => addToTeam = v),
            title: const Text('Add to my team'),
            subtitle: const Text('Attach immediately with a permission preset'),
          ),
          if (addToTeam)
            SegmentedButton<String>(
              segments: const <ButtonSegment<String>>[
                ButtonSegment<String>(value: 'view', label: Text('View')),
                ButtonSegment<String>(value: 'keys', label: Text('Keys')),
                ButtonSegment<String>(value: 'full', label: Text('Full')),
              ],
              selected: <String>{preset},
              onSelectionChanged: (s) => setDialogState(() => preset = s.first),
            ),
        ],
      ),
      extraPayload: () => <String, dynamic>{if (addToTeam) 'teamPreset': preset},
      onSubmit: (draft) async {
        try {
          final res = await widget.controller.api.createUser(
            username: draft.username,
            email: draft.email,
            displayName: draft.displayName,
            isAdmin: draft.isAdmin,
            password: draft.password,
            teamPreset: draft.extra['teamPreset'] as String?,
          );
          tempPassword = res['temporaryPassword'] as String?;
          createdName = draft.username;
          return null;
        } catch (error) {
          return '$error';
        }
      },
    );
    if (!ok || !mounted) return;
    await _load();
    await widget.controller.refreshTeam();
    if (tempPassword != null && tempPassword!.isNotEmpty && mounted) {
      await showNeoCredentialHandoffDialog(
        context,
        title: 'Temporary password for ${createdName ?? 'new user'}',
        subtitle: 'The user must set a new password after signing in.',
        secret: tempPassword!,
      );
    }
  }

  Future<void> _openResetPassword(AppUser user) async {
    String? tempPassword;
    final ok = await showNeoResetPasswordDialog(
      context,
      username: user.username,
      onSubmit: (draft) async {
        try {
          final res = await widget.controller.api.resetUserPassword(
            user.id,
            password: draft.password,
            mustChangePassword: draft.mustChangePassword,
          );
          tempPassword = res['temporaryPassword'] as String?;
          return null;
        } catch (error) {
          return '$error';
        }
      },
    );
    if (!ok || !mounted) return;
    await _load();
    if (tempPassword != null && tempPassword!.isNotEmpty && mounted) {
      await showNeoCredentialHandoffDialog(
        context,
        title: 'Temporary password for ${user.username}',
        subtitle: 'All previous sessions were revoked.',
        secret: tempPassword!,
      );
    }
  }

  Future<void> _mintLoginLink(AppUser user) async {
    try {
      final res = await widget.controller.api.createLoginLink(user.id);
      final link = (res['link'] ?? '').toString();
      final expiresAt = (res['expiresAt'] ?? '').toString();
      if (!mounted) return;
      await _load();
      if (!mounted) return;
      await showNeoCredentialHandoffDialog(
        context,
        title: 'One-time login link for ${user.username}',
        subtitle: expiresAt.isNotEmpty ? 'Single use · expires $expiresAt' : 'Single use · short-lived link',
        secret: link,
      );
    } catch (error) {
      if (mounted) setState(() => _error = '$error');
    }
  }
}

/// Pill-shaped tab chip, copied from NeoAgent's admin console.
class _AdminTabChip extends StatelessWidget {
  const _AdminTabChip({required this.icon, required this.label, required this.active, required this.onTap});

  final IconData icon;
  final String label;
  final bool active;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    final radius = BorderRadius.circular(999);
    return Material(
      color: Colors.transparent,
      child: InkWell(
        borderRadius: radius,
        onTap: onTap,
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 9),
          decoration: BoxDecoration(
            borderRadius: radius,
            color: active ? palette.surfaceRaised : Colors.transparent,
            border: Border.all(color: active ? palette.borderStrong : palette.border),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              Icon(icon, size: 15, color: active ? palette.text : palette.textMuted),
              const SizedBox(width: 7),
              Text(label, style: GoogleFonts.geist(fontSize: 12.5, fontWeight: FontWeight.w600, color: active ? palette.text : palette.textSoft)),
            ],
          ),
        ),
      ),
    );
  }
}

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
