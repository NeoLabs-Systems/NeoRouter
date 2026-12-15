import 'package:material_ui/material_ui.dart';

import 'extensions/app_extension.dart';
import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/backend_client.dart';
import 'src/models.dart';

/// Extensions: optional features that stay out of the way until someone
/// wants them. Everything about one lives in its panel here (what it does,
/// switching it on, its settings, and for admins who on the server may use
/// it), so the rest of the app only grows where an extension is on.
class ExtensionsScreen extends StatefulWidget {
  const ExtensionsScreen({super.key, required this.controller});

  final NeoRouterController controller;

  @override
  State<ExtensionsScreen> createState() => _ExtensionsScreenState();
}

class _ExtensionsScreenState extends State<ExtensionsScreen> {
  bool _loading = true;

  NeoRouterController get controller => widget.controller;

  @override
  void initState() {
    super.initState();
    controller.refreshExtensions().whenComplete(() {
      if (!mounted) return;
      setState(() => _loading = false);
      _openPending();
    });
  }

  /// Opens the panel a link or the assistant asked for.
  void _openPending() {
    final id = controller.pendingExtension;
    controller.pendingExtension = null;
    final info = id == null ? null : controller.extensions.byId(id);
    final extension = id == null ? null : appExtension(id);
    if (info != null && extension != null) openExtensionPanel(context, controller, extension);
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        if (controller.pendingExtension != null && !_loading) {
          WidgetsBinding.instance.addPostFrameCallback((_) {
            if (mounted) _openPending();
          });
        }
        final state = controller.extensions;
        final shown = <(AppExtension, ExtensionInfo)>[
          for (final info in state.items)
            if (appExtension(info.id) != null) (appExtension(info.id)!, info),
        ];
        // One group per category, the ones that are on first in each; the
        // card itself says whether it is on.
        final groups = <(ExtensionCategory, List<(AppExtension, ExtensionInfo)>)>[
          for (final category in ExtensionCategory.values)
            if (shown.where((item) => item.$1.category == category).toList() case final items when items.isNotEmpty)
              (category, <(AppExtension, ExtensionInfo)>[
                ...items.where((item) => item.$2.active),
                ...items.where((item) => !item.$2.active),
              ]),
        ];
        return PageScaffold(
          header: ScreenHeader(title: t.extensionsTitle, description: t.extensionsDescription),
          children: <Widget>[
            AsyncBody(
              loading: _loading && shown.isEmpty,
              error: null,
              onRetry: controller.refreshExtensions,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: <Widget>[
                  if (state.isAdmin) ...<Widget>[
                    InlineHint(message: t.extensionsAdminHint, icon: Icons.admin_panel_settings_outlined),
                    const SizedBox(height: AppSpacing.lg),
                  ],
                  if (shown.isEmpty)
                    AppCard(
                      child: EmptyState(icon: Icons.extension_outlined, title: t.extensionsEmptyTitle, message: t.extensionsEmptyMessage),
                    ),
                  for (final (index, (category, items)) in groups.indexed) ...<Widget>[
                    if (index > 0) const SizedBox(height: AppSpacing.xl),
                    _SectionLabel(category.label(t)),
                    _ExtensionGrid(controller: controller, items: items),
                  ],
                ],
              ),
            ),
          ],
        );
      },
    );
  }
}

class _SectionLabel extends StatelessWidget {
  const _SectionLabel(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    return Padding(
      padding: const EdgeInsets.only(bottom: 10, left: 2),
      child: Text(text, style: TextStyle(color: palette.textMuted, fontSize: 12.5, fontWeight: FontWeight.w600, letterSpacing: 0.2)),
    );
  }
}

/// Cards in up to three columns, as NeoAgent lays out its integrations.
class _ExtensionGrid extends StatelessWidget {
  const _ExtensionGrid({required this.controller, required this.items});

  final NeoRouterController controller;
  final List<(AppExtension, ExtensionInfo)> items;

  static const double _gap = 12;
  static const double _minCardWidth = 280;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final columns = ((constraints.maxWidth + _gap) / (_minCardWidth + _gap)).floor().clamp(1, 3);
        final width = (constraints.maxWidth - _gap * (columns - 1)) / columns;
        return Wrap(
          spacing: _gap,
          runSpacing: _gap,
          children: <Widget>[
            for (final (extension, info) in items)
              SizedBox(width: width, child: _ExtensionCard(controller: controller, extension: extension, info: info)),
          ],
        );
      },
    );
  }
}

/// The tile in front of an extension, in the color it has in NeoAgent.
class ExtensionIcon extends StatelessWidget {
  const ExtensionIcon({super.key, required this.extension, this.size = 40});

  final AppExtension extension;
  final double size;

  @override
  Widget build(BuildContext context) {
    final color = extension.tint;
    return Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.18),
        borderRadius: BorderRadius.circular(size * 0.32),
        border: Border.all(color: color.withValues(alpha: 0.36)),
      ),
      child: Icon(extension.icon, color: color, size: size * 0.5),
    );
  }
}

/// Who an extension is for, in plain words.
String extensionScopeLabel(AppL10n t, ExtensionInfo info) => info.serverWide ? t.extensionScopeServer : t.extensionScopePersonal;

/// One extension on the page. An extension that is on says how it stands;
/// one that is off says what it is and offers to turn it on. Everything else
/// is in the panel behind the tap.
class _ExtensionCard extends StatelessWidget {
  const _ExtensionCard({required this.controller, required this.extension, required this.info});

  final NeoRouterController controller;
  final AppExtension extension;
  final ExtensionInfo info;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final state = controller.extensions;
    // Only an admin ever sees an extension the server does not offer them.
    final offForMe = !info.available;
    final status = info.active ? extension.status(t, info) : null;
    final Widget statusLine = info.active
        ? Row(
            children: <Widget>[
              const ToneDot(tone: PillTone.success),
              const SizedBox(width: 7),
              Expanded(
                child: Text(
                  status == null ? t.extensionOn : '${t.extensionOn} · $status',
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(color: palette.textSoft, fontSize: 12.5, fontWeight: FontWeight.w600),
                ),
              ),
            ],
          )
        : Text(
            offForMe ? availabilityLabel(t, info.availability) : extensionScopeLabel(t, info),
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(color: palette.textMuted, fontSize: 12.5, fontWeight: FontWeight.w600),
          );
    final card = Material(
      color: palette.surface,
      borderRadius: BorderRadius.circular(18),
      child: InkWell(
        key: ValueKey<String>('extension-card-${info.id}'),
        borderRadius: BorderRadius.circular(18),
        onTap: () => openExtensionPanel(context, controller, extension),
        child: Container(
          height: 124,
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(borderRadius: BorderRadius.circular(18), border: Border.all(color: palette.border)),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Row(
                children: <Widget>[
                  ExtensionIcon(extension: extension),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Text(
                          extension.title(t),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(fontSize: 15.5, fontWeight: FontWeight.w700, color: palette.text),
                        ),
                        const SizedBox(height: 3),
                        statusLine,
                      ],
                    ),
                  ),
                  if (info.active || offForMe || !state.canManage || info.serverWide)
                    Icon(Icons.chevron_right_rounded, color: palette.textMuted)
                  else
                    Text(t.extensionTurnOn, style: TextStyle(color: palette.accent, fontWeight: FontWeight.w700, fontSize: 13.5)),
                ],
              ),
              const Spacer(),
              Text(
                extension.summary(t),
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(color: palette.textSoft, fontSize: 13, height: 1.35),
              ),
            ],
          ),
        ),
      ),
    );
    // Off for everyone: still listed for the admin, but muted.
    return offForMe ? Opacity(opacity: 0.6, child: card) : card;
  }
}

/// "Everyone", "Only admins" or "Off for everyone".
String availabilityLabel(AppL10n t, String? availability) => switch (availability) {
  'admins' => t.extensionAvailabilityAdminsShort,
  'off' => t.extensionAvailabilityOffShort,
  _ => t.extensionAvailabilityEveryoneShort,
};

/// Opens an extension's panel.
Future<void> openExtensionPanel(BuildContext context, NeoRouterController controller, AppExtension extension) {
  return showDialog<void>(
    context: context,
    builder: (_) => ExtensionPanel(controller: controller, extension: extension),
  );
}

/// Everything about one extension. "For you" holds switching it on and its
/// settings for this account; admins also get "For everyone on this server",
/// with who may use it and any server-wide settings. A server extension shows
/// the server part first, because that is where it is set up.
class ExtensionPanel extends StatefulWidget {
  const ExtensionPanel({super.key, required this.controller, required this.extension});

  final NeoRouterController controller;
  final AppExtension extension;

  @override
  State<ExtensionPanel> createState() => _ExtensionPanelState();
}

class _ExtensionPanelState extends State<ExtensionPanel> {
  bool _busy = false;

  NeoRouterController get controller => widget.controller;
  AppExtension get extension => widget.extension;

  Future<void> _change(Future<ExtensionsState> Function() action) async {
    setState(() => _busy = true);
    try {
      controller.updateExtensions(await action());
    } on ApiException catch (error) {
      if (mounted) showSnack(context, error.message);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _setEnabled(bool on) async {
    final t = AppL10n.of(context);
    if (!on) {
      final confirmed = await confirmAction(
        context,
        title: t.extensionTurnOffTitle(extension.title(t)),
        message: (controller.extensions.byId(extension.id)?.serverWide ?? false) ? t.extensionServerPauseHint : t.extensionTurnOffMessage,
        confirmLabel: t.extensionTurnOff,
        cancelLabel: t.cancel,
        destructive: false,
      );
      if (!confirmed) return;
    }
    await _change(() => controller.api.setExtensionEnabled(extension.id, on));
  }

  Future<void> _setAvailability(String value) async {
    final t = AppL10n.of(context);
    if (value == 'off') {
      final confirmed = await confirmAction(
        context,
        title: t.extensionAvailabilityOffTitle(extension.title(t)),
        message: t.extensionAvailabilityOffMessage,
        confirmLabel: t.extensionAvailabilityOffConfirm,
        cancelLabel: t.cancel,
        destructive: false,
      );
      if (!confirmed) return;
    }
    await _change(() => controller.api.setExtensionAvailability(extension.id, value));
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final state = controller.extensions;
        final info = state.byId(extension.id);
        if (info == null) {
          return DialogFrame(
            title: extension.title(t),
            body: InlineHint(message: t.extensionGone),
            actions: <Widget>[FilledButton(onPressed: () => Navigator.of(context).pop(), child: Text(t.close))],
          );
        }
        final forYou = _forYou(t, palette, state, info);
        final forEveryone = state.isAdmin ? _forEveryone(t, palette, info) : null;
        return DialogFrame(
          maxWidth: 680,
          leading: ExtensionIcon(extension: extension, size: 44),
          title: extension.title(t),
          // "For you" already heads the panel; only a server extension needs saying.
          subtitle: !info.serverWide ? null : Text(extensionScopeLabel(t, info), style: TextStyle(color: palette.textMuted, fontSize: 12.5, fontWeight: FontWeight.w600)),
          headerTrailing: IconButton(
            tooltip: t.close,
            onPressed: () => Navigator.of(context).pop(),
            icon: const Icon(Icons.close_rounded),
          ),
          body: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              Text(extension.summary(t), style: TextStyle(color: palette.textSoft, height: 1.45)),
              const SizedBox(height: AppSpacing.lg),
              if (info.serverWide && forEveryone != null) ...<Widget>[forEveryone, const SizedBox(height: AppSpacing.xl)],
              forYou,
              if (!info.serverWide && forEveryone != null) ...<Widget>[const SizedBox(height: AppSpacing.xl), forEveryone],
            ],
          ),
        );
      },
    );
  }

  Widget _heading(NeoRouterPalette palette, String title, {String? note}) => Padding(
    padding: const EdgeInsets.only(bottom: 10),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.end,
      children: <Widget>[
        Expanded(child: Text(title, style: TextStyle(color: palette.text, fontSize: 15, fontWeight: FontWeight.w700))),
        if (note != null) Text(note, style: TextStyle(color: palette.textMuted, fontSize: 12)),
      ],
    ),
  );

  /// The person's own part: switch it on, then its settings.
  Widget _forYou(AppL10n t, NeoRouterPalette palette, ExtensionsState state, ExtensionInfo info) {
    final children = <Widget>[];
    if (!info.available) {
      // Only an admin gets here: the extension is off for them on the server.
      children.add(InlineHint(message: t.extensionUnavailableForYou, icon: Icons.block_outlined));
    } else if (!info.enabled) {
      children.add(
        Container(
          padding: const EdgeInsets.all(18),
          decoration: BoxDecoration(border: Border.all(color: palette.border), borderRadius: BorderRadius.circular(AppRadius.card)),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(
                !state.canManage
                    ? t.extensionOwnerTurnsOn
                    : info.serverWide
                    ? t.extensionServerTurnOnHint
                    : t.extensionTurnOnHint,
                style: TextStyle(color: palette.textSoft, height: 1.45)),
              if (state.canManage) ...<Widget>[
                const SizedBox(height: 14),
                FilledButton.icon(
                  key: const ValueKey<String>('extension-turn-on'),
                  onPressed: _busy ? null : () => _setEnabled(true),
                  icon: const Icon(Icons.power_settings_new_rounded, size: 18),
                  label: Text(t.extensionTurnOn),
                ),
              ],
            ],
          ),
        ),
      );
    } else {
      final panel = extension.panel(context, controller, info);
      if (panel != null) children.addAll(<Widget>[panel, const SizedBox(height: AppSpacing.lg)]);
      if (state.canManage) {
        children.add(
          SettingsCardList(
            children: <Widget>[
              SettingsRow(
                label: info.serverWide ? t.extensionServerUseForYou : t.extensionOnForYou,
                description: info.serverWide ? t.extensionServerPauseHint : t.extensionPauseHint,
                control: Switch(key: const ValueKey<String>('extension-switch'), value: true, onChanged: _busy ? null : _setEnabled),
              ),
            ],
          ),
        );
      }
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        // A member works in someone else's space: say whose.
        _heading(palette, controller.inSharedSpace ? t.extensionForSpace(controller.spaceOwner?.displayName ?? '') : t.extensionForYou),
        ...children,
      ],
    );
  }

  /// The admin's part: who may use it, and any server-wide settings.
  Widget _forEveryone(AppL10n t, NeoRouterPalette palette, ExtensionInfo info) {
    final availability = info.availability ?? 'everyone';
    final serverPanel = extension.serverPanel(context, controller, info);
    final explanation = switch (availability) {
      'admins' => t.extensionAvailabilityAdminsHint,
      'off' => t.extensionAvailabilityOffHint,
      _ => info.serverWide ? t.extensionAvailabilityEveryoneServerHint : t.extensionAvailabilityEveryoneHint,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        _heading(palette, t.extensionForEveryone, note: t.extensionOnlyAdminsSee),
        SettingsCardList(
          children: <Widget>[
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 16, 20, 16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: <Widget>[
                  Text(t.extensionWhoMayUse, style: TextStyle(color: palette.text, fontSize: 14, fontWeight: FontWeight.w500)),
                  const SizedBox(height: 10),
                  SegmentedButton<String>(
                    key: const ValueKey<String>('extension-availability'),
                    showSelectedIcon: false,
                    segments: <ButtonSegment<String>>[
                      ButtonSegment<String>(value: 'everyone', label: Text(t.extensionAvailabilityEveryone)),
                      ButtonSegment<String>(value: 'admins', label: Text(t.extensionAvailabilityAdmins)),
                      ButtonSegment<String>(value: 'off', label: Text(t.extensionAvailabilityOff)),
                    ],
                    selected: <String>{availability},
                    onSelectionChanged: _busy ? null : (value) => _setAvailability(value.first),
                  ),
                  const SizedBox(height: 10),
                  Text(explanation, style: TextStyle(color: palette.textMuted, fontSize: 12.5, height: 1.4)),
                ],
              ),
            ),
          ],
        ),
        if (serverPanel != null) ...<Widget>[const SizedBox(height: AppSpacing.md), serverPanel],
      ],
    );
  }
}
