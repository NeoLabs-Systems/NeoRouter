import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart'
    show NeoAccountSession, NeoConfirmIdentityDialog, NeoSensitiveBlur, NeoSessionsController, NeoSessionsGroup, NeoSessionsTexts, NeoSettingsLayout;
import 'package:qr_flutter/qr_flutter.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_connect_apps.dart';
import 'main_settings_account_data.dart';
import 'main_settings_passkeys.dart';
import 'main_settings_smoothing.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/account_api.dart';
import 'src/backend_client.dart';
import 'src/models.dart';

/// Width from which the rail sits beside the open page instead of replacing it.
/// These are the neolabs_flutter defaults, stated here because the navigation's
/// finish follows the same breakpoint.
const double _railBreakpoint = 760;
const double _railWidth = 268;

enum _SettingsPage { account, usage, connect, appearance }

enum _SettingsScope { you, app }

extension on _SettingsPage {
  _SettingsScope get scope => this == _SettingsPage.appearance ? _SettingsScope.app : _SettingsScope.you;

  IconData get icon => switch (this) {
        _SettingsPage.account => Icons.person_outline,
        _SettingsPage.usage => Icons.waves_rounded,
        _SettingsPage.appearance => Icons.palette_outlined,
        _SettingsPage.connect => Icons.code_rounded,
      };

  String label(AppL10n t) => switch (this) {
        _SettingsPage.account => t.account,
        _SettingsPage.usage => t.settingsUsage,
        _SettingsPage.appearance => t.appearance,
        _SettingsPage.connect => t.connectApps,
      };

  String description(AppL10n t) => switch (this) {
        _SettingsPage.account => t.settingsAccountDescription,
        _SettingsPage.usage => t.settingsUsageDescription,
        _SettingsPage.appearance => t.settingsAppearanceDescription,
        _SettingsPage.connect => t.settingsConnectDescription,
      };
}

extension on _SettingsScope {
  String label(AppL10n t) => this == _SettingsScope.app ? t.settingsScopeApp : t.settingsScopeYou;

  String? hint(AppL10n t) => this == _SettingsScope.app ? t.settingsScopeAppHint : t.settingsScopeYouHint;
}

/// Settings in the NeoAgent layout: a page rail beside the open page on wide
/// screens, a page list that opens one page at a time on a phone.
class SettingsScreen extends StatefulWidget {
  const SettingsScreen({super.key, required this.controller});

  final NeoRouterController controller;

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  final TextEditingController _search = TextEditingController();
  _SettingsPage? _page;

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  List<_SettingsPage> _pages(AppL10n t) {
    final query = _search.text.trim().toLowerCase();
    return _SettingsPage.values
        .where((page) => query.isEmpty || '${page.label(t)} ${page.description(t)}'.toLowerCase().contains(query))
        .toList();
  }

  void _open(_SettingsPage page) => setState(() {
        _page = page;
        _search.clear();
      });

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    final t = AppL10n.of(context);
    final pages = _pages(t);
    return LayoutBuilder(
      builder: (context, constraints) {
        // The rail beside the open page, and the phone's one-or-the-other
        // switch, come from neolabs_flutter; this builder only tells the
        // navigation which of its two finishes the width allows.
        final compact = constraints.maxWidth < _railBreakpoint;
        final shown = _page ?? _SettingsPage.account;
        return NeoSettingsLayout(
          breakpoint: _railBreakpoint,
          railWidth: _railWidth,
          railColor: palette.surface,
          borderColor: palette.border,
          showNavigationOnCompact: _page == null,
          navigation: _SettingsNav(pages: pages, search: _search, onSearch: () => setState(() {}), selected: compact ? null : shown, compact: compact, onOpen: _open),
          content: _SettingsPageView(
            key: ValueKey<_SettingsPage>(shown),
            controller: widget.controller,
            page: shown,
            onBack: compact ? () => setState(() => _page = null) : null,
          ),
        );
      },
    );
  }
}

class _SettingsNav extends StatelessWidget {
  const _SettingsNav({required this.pages, required this.search, required this.onSearch, required this.selected, required this.compact, required this.onOpen});

  final List<_SettingsPage> pages;
  final TextEditingController search;
  final VoidCallback onSearch;
  final _SettingsPage? selected;
  final bool compact;
  final ValueChanged<_SettingsPage> onOpen;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return ListView(
      padding: compact ? pagePadding(context) : const EdgeInsets.fromLTRB(14, 26, 14, 24),
      children: <Widget>[
        Padding(
          padding: EdgeInsets.fromLTRB(compact ? 2 : 10, 0, 0, 14),
          child: Text(
            t.settingsTitle,
            style: compact ? displayTitleStyle(palette, size: 26) : TextStyle(fontSize: 20, fontWeight: FontWeight.w700, letterSpacing: -0.3, color: palette.text),
          ),
        ),
        TextField(
          controller: search,
          onChanged: (_) => onSearch(),
          textInputAction: TextInputAction.search,
          decoration: InputDecoration(
            isDense: true,
            hintText: t.settingsSearchHint,
            prefixIcon: Icon(Icons.search, size: 18, color: palette.textMuted),
            suffixIcon: search.text.isEmpty
                ? null
                : IconButton(
                    icon: Icon(Icons.close, size: 18, color: palette.textMuted),
                    onPressed: () {
                      search.clear();
                      onSearch();
                    },
                  ),
          ),
        ),
        for (final scope in _SettingsScope.values) ..._scopeSection(context, scope, pages.where((page) => page.scope == scope).toList()),
      ],
    );
  }

  List<Widget> _scopeSection(BuildContext context, _SettingsScope scope, List<_SettingsPage> pages) {
    if (pages.isEmpty) return const <Widget>[];
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final header = Padding(
      padding: EdgeInsets.fromLTRB(compact ? 4 : 10, 22, 4, 8),
      child: Text(
        scope.label(t).toUpperCase(),
        style: GoogleFonts.geistMono(fontSize: 11, fontWeight: FontWeight.w600, letterSpacing: 1.4, color: palette.textMuted),
      ),
    );
    if (!compact) {
      return <Widget>[
        header,
        for (final page in pages) _SettingsNavItem(icon: page.icon, label: page.label(t), selected: page == selected, onTap: () => onOpen(page)),
      ];
    }
    return <Widget>[
      header,
      SettingsCardList(
        children: <Widget>[
          for (final page in pages)
            InkWell(
              onTap: () => onOpen(page),
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
                child: Row(
                  children: <Widget>[
                    Container(
                      width: 32,
                      height: 32,
                      decoration: BoxDecoration(color: palette.surfaceRaised, borderRadius: BorderRadius.circular(9)),
                      child: Icon(page.icon, size: 17, color: palette.textSoft),
                    ),
                    const SizedBox(width: 12),
                    Expanded(child: Text(page.label(t), style: TextStyle(fontSize: 15, fontWeight: FontWeight.w500, color: palette.text))),
                    Icon(Icons.chevron_right_rounded, size: 20, color: palette.textMuted),
                  ],
                ),
              ),
            ),
        ],
      ),
    ];
  }
}

class _SettingsNavItem extends StatelessWidget {
  const _SettingsNavItem({required this.icon, required this.label, required this.selected, required this.onTap});

  final IconData icon;
  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    return Padding(
      padding: const EdgeInsets.only(bottom: 2),
      child: Material(
        color: selected ? palette.surfaceRaised : Colors.transparent,
        borderRadius: BorderRadius.circular(10),
        child: InkWell(
          borderRadius: BorderRadius.circular(10),
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 10),
            child: Row(
              children: <Widget>[
                Icon(icon, size: 18, color: selected ? palette.accent : palette.textMuted),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    label,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(fontSize: 14, fontWeight: selected ? FontWeight.w600 : FontWeight.w500, color: selected ? palette.text : palette.textSoft),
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

class _SettingsPageView extends StatelessWidget {
  const _SettingsPageView({super.key, required this.controller, required this.page, this.onBack});

  final NeoRouterController controller;
  final _SettingsPage page;

  /// Set on a phone, where the page covers the list.
  final VoidCallback? onBack;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final back = onBack;
    final list = ListView(
      padding: pagePadding(context),
      children: <Widget>[
        Align(
          alignment: Alignment.topLeft,
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 880),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                if (onBack != null)
                  Align(
                    alignment: Alignment.centerLeft,
                    child: TextButton.icon(
                      onPressed: onBack,
                      icon: const Icon(Icons.arrow_back_ios_new_rounded, size: 16),
                      label: Text(t.settingsTitle),
                    ),
                  ),
                _SettingsPageHeader(page: page),
                const SizedBox(height: 26),
                switch (page) {
                  _SettingsPage.account => _AccountPage(controller: controller),
                  _SettingsPage.usage => SmoothingSection(controller: controller),
                  _SettingsPage.appearance => _AppearancePage(controller: controller),
                  _SettingsPage.connect => ConnectAppsPage(controller: controller),
                },
                const SizedBox(height: AppSpacing.xl),
              ],
            ),
          ),
        ),
      ],
    );
    // A phone page covers the list, so the browser's back gesture returns to it.
    return back == null
        ? list
        : PopScope(
            canPop: false,
            onPopInvokedWithResult: (didPop, _) {
              if (!didPop) back();
            },
            child: list,
          );
  }
}

/// Scope, title and description of a page, plus who it applies to, as in
/// NeoAgent's settings page header.
class _SettingsPageHeader extends StatelessWidget {
  const _SettingsPageHeader({required this.page});

  final _SettingsPage page;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final compact = MediaQuery.sizeOf(context).width < 760;
    final heading = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Text(page.scope.label(t).toUpperCase(), style: sectionEyebrowStyle(palette)),
        const SizedBox(height: 8),
        Text(page.label(t), style: displayTitleStyle(palette, size: compact ? 24 : 30)),
        const SizedBox(height: 8),
        Text(page.description(t), style: TextStyle(color: palette.textSoft, height: 1.5)),
      ],
    );
    final hint = page.scope.hint(t);
    final scope = hint == null
        ? null
        : Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 7),
            decoration: BoxDecoration(color: palette.surfaceRaised, borderRadius: BorderRadius.circular(999), border: Border.all(color: palette.border)),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                Icon(page.scope == _SettingsScope.you ? Icons.cloud_outlined : Icons.devices_outlined, size: 14, color: palette.textSoft),
                const SizedBox(width: 7),
                Flexible(child: Text(hint, style: TextStyle(color: palette.textSoft, fontSize: 12.5))),
              ],
            ),
          );
    final status = Row(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Icon(Icons.check_rounded, size: 15, color: palette.textMuted),
        const SizedBox(width: 6),
        Flexible(child: Text(page == _SettingsPage.account ? t.settingsSavedOnSubmit : t.settingsAppliesInstantly, style: TextStyle(color: palette.textMuted, fontSize: 12.5))),
      ],
    );
    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth < 640) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              heading,
              const SizedBox(height: 14),
              Wrap(spacing: 14, runSpacing: 10, crossAxisAlignment: WrapCrossAlignment.center, children: <Widget>[?scope, status]),
            ],
          );
        }
        return Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: <Widget>[
            Expanded(child: heading),
            const SizedBox(width: 24),
            Column(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: <Widget>[
                if (scope != null) ...<Widget>[scope, const SizedBox(height: 10)],
                status,
              ],
            ),
          ],
        );
      },
    );
  }
}

class _AppearancePage extends StatelessWidget {
  const _AppearancePage({required this.controller});

  final NeoRouterController controller;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    return SettingsCardList(
      children: <Widget>[
        SettingsRow(
          label: t.themeLabel,
          description: t.themeHint,
          control: _SettingsChoice<ThemeMode>(
            value: controller.themeMode,
            options: <(ThemeMode, String)>[(ThemeMode.system, t.themeSystem), (ThemeMode.light, t.themeLight), (ThemeMode.dark, t.themeDark)],
            onChanged: controller.setThemeMode,
          ),
        ),
        SettingsRow(
          label: t.language,
          description: t.languageHint,
          control: _SettingsChoice<String>(
            value: controller.locale?.languageCode ?? 'system',
            options: <(String, String)>[('system', t.languageSystem), ('de', 'Deutsch'), ('en', 'English')],
            onChanged: (value) => controller.setLocale(value == 'system' ? null : Locale(value)),
          ),
        ),
      ],
    );
  }
}

class _AccountPage extends StatefulWidget {
  const _AccountPage({required this.controller});

  final NeoRouterController controller;

  @override
  State<_AccountPage> createState() => _AccountPageState();
}

class _AccountPageState extends State<_AccountPage> {
  late final TextEditingController _displayName = TextEditingController(text: widget.controller.user?.displayName ?? '');
  late final TextEditingController _email = TextEditingController(text: widget.controller.user?.email ?? '');
  final TextEditingController _currentPassword = TextEditingController();
  final TextEditingController _newPassword = TextEditingController();
  late final NeoSessionsController _sessions = NeoSessionsController(
    load: widget.controller.api.account.sessions,
    revoke: widget.controller.api.account.revokeSession,
    // Every session ends, this one too, so the app signs out here.
    signOutEverywhere: () async {
      await widget.controller.logoutEverywhere();
      return const <NeoAccountSession>[];
    },
  );
  bool _passwordOpen = false;
  bool _twoFactor = false;
  String? _pendingEmail;
  String? _profileError;
  String? _passwordError;

  @override
  void initState() {
    super.initState();
    _loadStatus();
  }

  @override
  void dispose() {
    _displayName.dispose();
    _email.dispose();
    _currentPassword.dispose();
    _newPassword.dispose();
    _sessions.dispose();
    super.dispose();
  }

  Future<void> _loadStatus() async {
    try {
      final status = await widget.controller.api.accountStatus();
      if (!mounted) return;
      setState(() {
        _twoFactor = (status['twoFactor'] as Map?)?['enabled'] == true;
        _pendingEmail = status['pendingEmail'] as String?;
      });
    } on ApiException catch (error) {
      if (mounted) setState(() => _profileError = error.message);
    }
  }

  /// Takes the account and pending address an email change or resend answers.
  void _applyEmail(Map<String, dynamic> result) {
    final user = AppUser(Map<String, dynamic>.from(result['user'] as Map));
    widget.controller.updateUser(user);
    setState(() {
      _pendingEmail = result['pendingEmail'] as String?;
      _email.text = user.email;
    });
  }

  Future<void> _saveProfile() async {
    final t = AppL10n.of(context);
    setState(() => _profileError = null);
    try {
      final user = await widget.controller.api.updateProfile(displayName: _displayName.text.trim());
      widget.controller.updateUser(user);
      final email = _email.text.trim();
      if (email.toLowerCase() != user.email.toLowerCase()) {
        if (mounted) await _changeEmail(email);
      } else if (mounted) {
        showSnack(context, t.saved);
      }
    } on ApiException catch (error) {
      setState(() => _profileError = error.message);
    }
  }

  // A new address needs the password (and code); with service mail it
  // changes once the link sent to it is opened.
  Future<void> _changeEmail(String email) async {
    final t = AppL10n.of(context);
    final done = await NeoConfirmIdentityDialog.show(
      context,
      NeoConfirmIdentityDialog(
        title: t.emailChangeTitle,
        message: t.emailChangeMessage(email),
        cancelLabel: t.cancel,
        submitLabel: t.emailChangeTitle,
        passwordLabel: t.currentPassword,
        askCode: _twoFactor,
        codeLabel: t.twoFactorCodeOrRecovery,
        onSubmit: (identity) async {
          try {
            _applyEmail(await widget.controller.api.account.changeEmail(email, identity));
            return null;
          } catch (error) {
            return describeAccountError(t, error);
          }
        },
      ),
    );
    if (!mounted) return;
    if (!done) {
      _email.text = widget.controller.user?.email ?? '';
      return;
    }
    showSnack(context, _pendingEmail != null ? t.emailLinkSent : t.saved);
  }

  Future<void> _resendEmail() async {
    final t = AppL10n.of(context);
    try {
      _applyEmail(await widget.controller.api.resendEmailConfirmation());
      if (mounted) showSnack(context, t.emailLinkSent);
    } on ApiException catch (error) {
      if (mounted) showSnack(context, describeAccountError(t, error));
    }
  }

  Future<void> _changePassword() async {
    final t = AppL10n.of(context);
    setState(() => _passwordError = null);
    if (_newPassword.text.length < 12) {
      setState(() => _passwordError = t.passwordTooShort);
      return;
    }
    try {
      await widget.controller.api.changePassword(_currentPassword.text, _newPassword.text);
      if (mounted) showSnack(context, t.passwordChanged);
      await widget.controller.logout();
    } on ApiException catch (error) {
      setState(() => _passwordError = error.message);
    }
  }

  String _sessionLabel(AppL10n t, NeoAccountSession session) {
    final agent = session.userAgent?.trim() ?? '';
    if (agent.isEmpty) return t.sessionsUnknownDevice;
    return agent.length > 80 ? '${agent.substring(0, 80)}…' : agent;
  }

  String? _sessionDetail(AppL10n t, NeoAccountSession session) {
    final created = session.createdAt?.toLocal();
    final parts = <String>[
      if (session.ipAddress != null) session.ipAddress!,
      if (created != null) t.sessionsSignedIn(MaterialLocalizations.of(context).formatMediumDate(created)),
    ];
    return parts.isEmpty ? null : parts.join(' · ');
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SettingsHeading(title: t.profileTitle),
        SettingsCardList(
          children: <Widget>[
            Padding(
              padding: const EdgeInsets.all(20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: <Widget>[
                  Wrap(
                    spacing: AppSpacing.sm,
                    runSpacing: AppSpacing.sm,
                    children: <Widget>[
                      SizedBox(width: 340, child: TextField(controller: _displayName, decoration: InputDecoration(labelText: t.displayName))),
                      SizedBox(
                        width: 340,
                        child: NeoSensitiveBlur.field(
                          child: TextField(controller: _email, decoration: InputDecoration(labelText: t.email)),
                        ),
                      ),
                    ],
                  ),
                  if (_pendingEmail != null || widget.controller.user?.emailVerified == false) ...<Widget>[
                    const SizedBox(height: AppSpacing.sm),
                    Wrap(
                      spacing: AppSpacing.sm,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: <Widget>[
                        NeoSensitiveBlur(
                          enabled: _pendingEmail != null,
                          child: Text(
                            _pendingEmail != null ? t.emailPending(_pendingEmail!) : t.emailUnconfirmed,
                            style: TextStyle(color: palette.textSoft, height: 1.45),
                          ),
                        ),
                        TextButton(onPressed: _resendEmail, child: Text(t.emailResend)),
                      ],
                    ),
                  ],
                  if (_profileError != null) ...<Widget>[const SizedBox(height: AppSpacing.sm), InlineError(message: _profileError!)],
                  const SizedBox(height: AppSpacing.md),
                  Align(alignment: Alignment.centerLeft, child: FilledButton(onPressed: _saveProfile, child: Text(t.save))),
                ],
              ),
            ),
          ],
        ),
        const SizedBox(height: 28),
        _TwoFactorSection(controller: widget.controller, onEnabled: (on) => setState(() => _twoFactor = on)),
        const SizedBox(height: 28),
        PasskeysSection(controller: widget.controller),
        // Only relevant while this account is in a pool.
        if (widget.controller.inPool && widget.controller.canManagePool) _PoolPrivacySetting(controller: widget.controller),
        SettingsCardList(
          children: <Widget>[
            SettingsRow(
              label: t.changePassword,
              description: t.passwordHint,
              control: _passwordOpen ? null : OutlinedButton(onPressed: () => setState(() => _passwordOpen = true), child: Text(t.changePassword)),
            ),
            if (_passwordOpen)
              Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: <Widget>[
                    Wrap(
                      spacing: AppSpacing.sm,
                      runSpacing: AppSpacing.sm,
                      children: <Widget>[
                        SizedBox(width: 340, child: TextField(controller: _currentPassword, obscureText: true, decoration: InputDecoration(labelText: t.currentPassword))),
                        SizedBox(width: 340, child: TextField(controller: _newPassword, obscureText: true, decoration: InputDecoration(labelText: t.newPassword))),
                      ],
                    ),
                    if (_passwordError != null) ...<Widget>[const SizedBox(height: AppSpacing.sm), InlineError(message: _passwordError!)],
                    const SizedBox(height: AppSpacing.md),
                    Wrap(
                      spacing: AppSpacing.sm,
                      runSpacing: AppSpacing.sm,
                      children: <Widget>[
                        OutlinedButton(
                          onPressed: () => setState(() {
                            _passwordOpen = false;
                            _passwordError = null;
                            _currentPassword.clear();
                            _newPassword.clear();
                          }),
                          child: Text(t.cancel),
                        ),
                        FilledButton(onPressed: _changePassword, child: Text(t.changePassword)),
                      ],
                    ),
                  ],
                ),
              ),
            SettingsRow(
              label: t.logout,
              description: t.signOutHint,
              control: OutlinedButton.icon(
                onPressed: widget.controller.logout,
                style: OutlinedButton.styleFrom(foregroundColor: palette.error),
                icon: const Icon(Icons.logout, size: 16),
                label: Text(t.logout),
              ),
            ),
          ],
        ),
        const SizedBox(height: 28),
        NeoSessionsGroup(
          palette: neoLabsPaletteOf(context),
          controller: _sessions,
          texts: NeoSessionsTexts(
            title: t.sessionsTitle,
            description: t.sessionsHint,
            currentTag: t.sessionsCurrent,
            revoke: t.logout,
            signOutEverywhere: t.logoutAll,
            empty: t.sessionsEmpty,
          ),
          label: (session) => _sessionLabel(t, session),
          description: (session) => _sessionDetail(t, session),
          describeError: (error) => describeAccountError(t, error),
          confirmSignOutEverywhere: () =>
              confirmAction(context, title: t.logoutAll, message: t.logoutAllHint, confirmLabel: t.logoutAll, cancelLabel: t.cancel),
        ),
        AccountDataSection(controller: widget.controller, twoFactor: _twoFactor),
      ],
    );
  }
}

/// "Keep very sensitive requests off the pool": requests the server judges
/// very sensitive stay on the owner's own connections.
class _PoolPrivacySetting extends StatefulWidget {
  const _PoolPrivacySetting({required this.controller});

  final NeoRouterController controller;

  @override
  State<_PoolPrivacySetting> createState() => _PoolPrivacySettingState();
}

class _PoolPrivacySettingState extends State<_PoolPrivacySetting> {
  bool _busy = false;

  Future<void> _set(bool keep) async {
    setState(() => _busy = true);
    try {
      await widget.controller.api.setPoolPrivacy(keep);
      await widget.controller.refreshPool();
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    return SettingsGroup(
      title: t.settingsPoolTitle,
      children: <Widget>[
        SettingsRow(
          label: t.settingsKeepSensitive,
          description: t.settingsKeepSensitiveHint,
          control: Switch(value: widget.controller.pools?.keepSensitivePrivate ?? true, onChanged: _busy ? null : _set),
        ),
      ],
    );
  }
}

enum _TwoFactorStep { idle, password, scan, codes, manage }

enum _TwoFactorAction { disable, regenerate }

/// Authenticator-app sign-in: enable with password, scan, confirm a code, then
/// keep the one-time recovery codes.
class _TwoFactorSection extends StatefulWidget {
  const _TwoFactorSection({required this.controller, required this.onEnabled});

  final NeoRouterController controller;

  /// Told whether 2FA is on whenever its state is read or changed.
  final ValueChanged<bool> onEnabled;

  @override
  State<_TwoFactorSection> createState() => _TwoFactorSectionState();
}

class _TwoFactorSectionState extends State<_TwoFactorSection> {
  final TextEditingController _password = TextEditingController();
  final TextEditingController _code = TextEditingController();
  Map<String, dynamic>? _status;
  _TwoFactorStep _step = _TwoFactorStep.idle;
  _TwoFactorAction _action = _TwoFactorAction.disable;
  String? _otpauthUrl;
  String? _manualKey;
  List<String> _recoveryCodes = const <String>[];
  String? _error;
  bool _busy = false;

  bool get _enabled => _status?['enabled'] == true;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _password.dispose();
    _code.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final status = await widget.controller.api.twoFactorStatus();
      if (mounted) setState(() => _setStatus(status));
    } on ApiException catch (error) {
      if (mounted) setState(() => _error = error.message);
    }
  }

  void _setStatus(Map<String, dynamic>? status) {
    _status = status;
    widget.onEnabled(_enabled);
  }

  void _reset([_TwoFactorStep step = _TwoFactorStep.idle]) {
    setState(() {
      _step = step;
      _error = null;
      _password.clear();
      _code.clear();
    });
  }

  Future<void> _run(Future<void> Function() action) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await action();
    } on ApiException catch (error) {
      if (mounted) setState(() => _error = error.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _beginSetup() => _run(() async {
        final result = await widget.controller.api.twoFactorSetup(_password.text);
        setState(() {
          _otpauthUrl = result['otpauthUrl'] as String?;
          // Groups of four are easier to type into an authenticator app.
          _manualKey = (result['manualKey'] as String?)?.replaceAllMapped(RegExp(r'.{4}'), (m) => '${m[0]} ').trim();
          _password.clear();
          _step = _TwoFactorStep.scan;
        });
      });

  Future<void> _enable() => _run(() async {
        final result = await widget.controller.api.twoFactorEnable(_code.text.trim());
        setState(() {
          _recoveryCodes = (result['recoveryCodes'] as List<dynamic>).cast<String>();
          _setStatus(result['status'] as Map<String, dynamic>?);
          _code.clear();
          _otpauthUrl = null;
          _manualKey = null;
          _step = _TwoFactorStep.codes;
        });
      });

  Future<void> _submitManage() => _run(() async {
        final api = widget.controller.api;
        final code = _code.text.trim();
        if (_action == _TwoFactorAction.disable) {
          final result = await api.twoFactorDisable(_password.text, code);
          setState(() => _setStatus(result['status'] as Map<String, dynamic>? ?? <String, dynamic>{'enabled': false}));
          _reset();
          if (mounted) showSnack(context, AppL10n.of(context).twoFactorDisabledNotice);
          return;
        }
        final result = await api.twoFactorRecoveryCodes(_password.text, code);
        setState(() {
          _recoveryCodes = (result['recoveryCodes'] as List<dynamic>).cast<String>();
          _setStatus(result['status'] as Map<String, dynamic>?);
          _password.clear();
          _code.clear();
          _step = _TwoFactorStep.codes;
        });
      });

  Widget _form(List<Widget> fields, List<Widget> actions) {
    return Padding(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          ...fields,
          if (_error != null) ...<Widget>[const SizedBox(height: AppSpacing.sm), InlineError(message: _error!)],
          const SizedBox(height: AppSpacing.md),
          Wrap(spacing: AppSpacing.sm, runSpacing: AppSpacing.sm, children: actions),
        ],
      ),
    );
  }

  void _copy(String value) {
    Clipboard.setData(ClipboardData(text: value));
    showSnack(context, AppL10n.of(context).copied);
  }

  Widget _button(String label, Future<void> Function() onPressed) {
    return FilledButton(
      onPressed: _busy ? null : onPressed,
      child: _busy ? const SizedBox.square(dimension: 16, child: CircularProgressIndicator(strokeWidth: 2)) : Text(label),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final cancel = OutlinedButton(onPressed: _busy ? null : () => _reset(), child: Text(t.cancel));
    final passwordField = SizedBox(
      width: 340,
      child: TextField(controller: _password, obscureText: true, decoration: InputDecoration(labelText: t.currentPassword)),
    );
    final remaining = _status?['recoveryCodesRemaining'] as int? ?? 0;

    final rows = <Widget>[
      SettingsRow(
        label: t.twoFactorTitle,
        description: _status == null ? null : (_enabled ? t.twoFactorEnabledHint('$remaining') : t.twoFactorDisabledHint),
        control: _status == null
            ? const SizedBox.square(dimension: 16, child: CircularProgressIndicator(strokeWidth: 2))
            : _step != _TwoFactorStep.idle
            ? null
            : _enabled
            ? Wrap(
                spacing: AppSpacing.sm,
                runSpacing: AppSpacing.sm,
                children: <Widget>[
                  OutlinedButton(
                    onPressed: () {
                      _action = _TwoFactorAction.regenerate;
                      _reset(_TwoFactorStep.manage);
                    },
                    child: Text(t.twoFactorNewCodes),
                  ),
                  OutlinedButton(
                    onPressed: () {
                      _action = _TwoFactorAction.disable;
                      _reset(_TwoFactorStep.manage);
                    },
                    style: OutlinedButton.styleFrom(foregroundColor: palette.error),
                    child: Text(t.twoFactorDisable),
                  ),
                ],
              )
            : FilledButton(onPressed: () => _reset(_TwoFactorStep.password), child: Text(t.twoFactorEnable)),
      ),
    ];

    switch (_step) {
      case _TwoFactorStep.idle:
        if (_error != null && _status == null) {
          rows.add(Padding(padding: const EdgeInsets.all(20), child: InlineError(message: _error!)));
        }
      case _TwoFactorStep.password:
        rows.add(_form(
          <Widget>[
            Text(t.twoFactorPasswordPrompt, style: TextStyle(fontSize: 13, color: palette.textSoft, height: 1.45)),
            const SizedBox(height: AppSpacing.sm),
            Align(alignment: Alignment.centerLeft, child: passwordField),
          ],
          <Widget>[cancel, _button(t.twoFactorContinue, _beginSetup)],
        ));
      case _TwoFactorStep.scan:
        rows.add(_form(
          <Widget>[
            Text(t.twoFactorScanHint, style: TextStyle(fontSize: 13, color: palette.textSoft, height: 1.45)),
            const SizedBox(height: AppSpacing.md),
            Wrap(
              spacing: 24,
              runSpacing: AppSpacing.md,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: <Widget>[
                if (_otpauthUrl != null)
                  Container(
                    padding: const EdgeInsets.all(10),
                    decoration: BoxDecoration(color: Colors.white, borderRadius: BorderRadius.circular(AppRadius.card)),
                    child: QrImageView(data: _otpauthUrl!, size: 168, backgroundColor: Colors.white),
                  ),
                SizedBox(
                  width: 300,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(t.twoFactorManualKey, style: TextStyle(fontSize: 12.5, fontWeight: FontWeight.w600, color: palette.textSoft)),
                      const SizedBox(height: 6),
                      Row(
                        children: <Widget>[
                          Expanded(child: SelectableText(_manualKey ?? '', style: GoogleFonts.geistMono(fontSize: 13, color: palette.text))),
                          IconButton(
                            tooltip: t.copy,
                            icon: const Icon(Icons.copy, size: 16),
                            onPressed: () => _copy(_manualKey ?? ''),
                          ),
                        ],
                      ),
                      const SizedBox(height: AppSpacing.md),
                      TextField(
                        controller: _code,
                        keyboardType: TextInputType.number,
                        autofillHints: const <String>[AutofillHints.oneTimeCode],
                        onSubmitted: (_) => _enable(),
                        decoration: InputDecoration(labelText: t.twoFactorCode),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ],
          <Widget>[cancel, _button(t.twoFactorVerify, _enable)],
        ));
      case _TwoFactorStep.codes:
        rows.add(_form(
          <Widget>[
            Text(t.twoFactorCodesHint, style: TextStyle(fontSize: 13, color: palette.textSoft, height: 1.45)),
            const SizedBox(height: AppSpacing.md),
            Container(
              padding: const EdgeInsets.all(16),
              decoration: BoxDecoration(
                color: palette.surfaceMuted,
                borderRadius: BorderRadius.circular(AppRadius.card),
                border: Border.all(color: palette.border),
              ),
              child: Wrap(
                spacing: 24,
                runSpacing: 8,
                children: <Widget>[
                  for (final code in _recoveryCodes)
                    SizedBox(width: 150, child: SelectableText(code, style: GoogleFonts.geistMono(fontSize: 13.5, color: palette.text))),
                ],
              ),
            ),
          ],
          <Widget>[
            OutlinedButton.icon(
              onPressed: () => _copy(_recoveryCodes.join('\n')),
              icon: const Icon(Icons.copy, size: 16),
              label: Text(t.copy),
            ),
            FilledButton(
              onPressed: () {
                _recoveryCodes = const <String>[];
                _reset();
              },
              child: Text(t.twoFactorCodesSaved),
            ),
          ],
        ));
      case _TwoFactorStep.manage:
        rows.add(_form(
          <Widget>[
            Text(
              _action == _TwoFactorAction.disable ? t.twoFactorDisablePrompt : t.twoFactorNewCodesPrompt,
              style: TextStyle(fontSize: 13, color: palette.textSoft, height: 1.45),
            ),
            const SizedBox(height: AppSpacing.sm),
            Wrap(
              spacing: AppSpacing.sm,
              runSpacing: AppSpacing.sm,
              children: <Widget>[
                passwordField,
                SizedBox(
                  width: 340,
                  child: TextField(
                    controller: _code,
                    onSubmitted: (_) => _submitManage(),
                    decoration: InputDecoration(labelText: t.twoFactorCodeOrRecovery),
                  ),
                ),
              ],
            ),
          ],
          <Widget>[
            cancel,
            _button(_action == _TwoFactorAction.disable ? t.twoFactorDisable : t.twoFactorNewCodes, _submitManage),
          ],
        ));
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SettingsHeading(
          title: t.securityTitle,
          trailing: _status == null
              ? null
              : MetaPill(
                  label: _enabled ? t.twoFactorOn : t.twoFactorOff,
                  tone: _enabled ? PillTone.success : PillTone.neutral,
                  icon: _enabled ? Icons.verified_user_outlined : Icons.shield_outlined,
                ),
        ),
        SettingsCardList(children: rows),
      ],
    );
  }
}

/// A one-of-a-few choice, styled like NeoAgent's.
class _SettingsChoice<T extends Object> extends StatelessWidget {
  const _SettingsChoice({required this.value, required this.options, required this.onChanged});

  final T value;
  final List<(T, String)> options;
  final ValueChanged<T> onChanged;

  @override
  Widget build(BuildContext context) {
    return SegmentedButton<T>(
      segments: <ButtonSegment<T>>[
        for (final (option, label) in options) ButtonSegment<T>(value: option, label: Text(label)),
      ],
      selected: <T>{value},
      showSelectedIcon: false,
      onSelectionChanged: (selection) => onChanged(selection.first),
    );
  }
}

