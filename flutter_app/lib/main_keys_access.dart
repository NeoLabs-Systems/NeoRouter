import 'package:material_ui/material_ui.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/models.dart';

/// Named presets that fill in a key's per-service access & billing tiers in one tap.
enum KeyAccessPreset { freeChat, codingAgent, assistant, fullAccess }

/// Canonical descriptor for one service section in the Create / Edit Key form.
class KeyServiceDescriptor {
  const KeyServiceDescriptor({
    required this.id,
    required this.icon,
    required this.title,
    required this.hint,
  });

  final String id;
  final IconData icon;
  final String title;
  final String hint;
}

/// Builds the ordered list of visible service sections for a key form:
/// LLM is always shown; Search, Weather, Media, and Sandboxes appear only when
/// their service or extension is active.
List<KeyServiceDescriptor> buildKeyServices(
  AppL10n t, {
  required bool hasMedia,
  required bool hasSearch,
  required bool hasWeather,
  bool hasSandboxes = true,
}) => <KeyServiceDescriptor>[
  KeyServiceDescriptor(id: 'llm', icon: Icons.auto_awesome_outlined, title: t.keyServiceLlm, hint: t.keyServiceLlmHint),
  if (hasSearch) KeyServiceDescriptor(id: 'search', icon: Icons.travel_explore_rounded, title: t.keyServiceSearch, hint: t.keyServiceSearchHint),
  if (hasWeather) KeyServiceDescriptor(id: 'weather', icon: Icons.wb_sunny_outlined, title: t.keyServiceWeather, hint: t.keyServiceWeatherHint),
  if (hasMedia) KeyServiceDescriptor(id: 'media', icon: Icons.perm_media_outlined, title: t.keyServiceMedia, hint: t.keyServiceMediaHint),
  if (hasSandboxes) KeyServiceDescriptor(id: 'sandbox', icon: Icons.terminal_rounded, title: t.keySandboxesLabel, hint: t.keySandboxesHint),
];

/// Returns the preset service-access configuration for [preset].
Map<String, ServiceTierAccess> presetServiceAccess(
  KeyAccessPreset preset, {
  required bool hasMedia,
  required bool hasSearch,
  required bool hasWeather,
  bool hasSandboxes = true,
}) => switch (preset) {
  KeyAccessPreset.freeChat => <String, ServiceTierAccess>{
    'llm': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: false),
    if (hasSearch) 'search': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: false, allowPaid: false),
    if (hasWeather) 'weather': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: false, allowPaid: false),
    if (hasMedia) 'media': const ServiceTierAccess(enabled: false, allowFree: true, allowPlan: false, allowPaid: false),
    if (hasSandboxes) 'sandbox': const ServiceTierAccess(enabled: false, allowFree: true, allowPlan: false, allowPaid: false),
  },
  KeyAccessPreset.codingAgent => <String, ServiceTierAccess>{
    'llm': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: false),
    if (hasSearch) 'search': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: false),
    if (hasWeather) 'weather': const ServiceTierAccess(enabled: false, allowFree: true, allowPlan: false, allowPaid: false),
    if (hasMedia) 'media': const ServiceTierAccess(enabled: false, allowFree: true, allowPlan: false, allowPaid: false),
    if (hasSandboxes) 'sandbox': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: false, allowPaid: false),
  },
  KeyAccessPreset.assistant => <String, ServiceTierAccess>{
    'llm': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: false),
    if (hasSearch) 'search': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: false),
    if (hasWeather) 'weather': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: false),
    if (hasMedia) 'media': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: false),
    if (hasSandboxes) 'sandbox': const ServiceTierAccess(enabled: false, allowFree: true, allowPlan: false, allowPaid: false),
  },
  KeyAccessPreset.fullAccess => <String, ServiceTierAccess>{
    'llm': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: true),
    if (hasSearch) 'search': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: true),
    if (hasWeather) 'weather': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: true),
    if (hasMedia) 'media': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: true),
    if (hasSandboxes) 'sandbox': const ServiceTierAccess(enabled: true, allowFree: true, allowPlan: true, allowPaid: true),
  },
};

/// One-tap preset pills shown at the top of the Create / Edit Key dialog.
class KeyPresetBar extends StatelessWidget {
  const KeyPresetBar({
    super.key,
    required this.active,
    required this.onSelect,
  });

  final KeyAccessPreset? active;
  final ValueChanged<KeyAccessPreset> onSelect;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final items = <(KeyAccessPreset, IconData, String)>[
      (KeyAccessPreset.freeChat, Icons.chat_bubble_outline_rounded, t.keyPresetFreeChat),
      (KeyAccessPreset.codingAgent, Icons.terminal_rounded, t.keyPresetCodingAgent),
      (KeyAccessPreset.assistant, Icons.auto_awesome_outlined, t.keyPresetAssistant),
      (KeyAccessPreset.fullAccess, Icons.all_inclusive_rounded, t.keyPresetFullAccess),
    ];
    return Wrap(
      spacing: 8,
      runSpacing: 8,
      children: <Widget>[
        for (final (preset, icon, label) in items)
          ChoiceChip(
            avatar: Icon(icon, size: 15, color: active == preset ? palette.accent : palette.textMuted),
            label: Text(label),
            selected: active == preset,
            showCheckmark: false,
            selectedColor: palette.accentSoft,
            side: BorderSide(color: active == preset ? palette.accent.withValues(alpha: 0.65) : palette.border),
            onSelected: (_) => onSelect(preset),
          ),
      ],
    );
  }
}

/// Renders one clean card per NeoRouter service (LLM, Search, Weather, Media,
/// Sandboxes) with an enable toggle and independent Free / Prepaid / Paid chips.
class KeyServiceAccessList extends StatelessWidget {
  const KeyServiceAccessList({
    super.key,
    required this.services,
    required this.access,
    required this.onChanged,
  });

  final List<KeyServiceDescriptor> services;
  final Map<String, ServiceTierAccess> access;
  final void Function(String serviceId, ServiceTierAccess next) onChanged;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        for (var i = 0; i < services.length; i++) ...<Widget>[
          if (i > 0) const SizedBox(height: AppSpacing.xs + 2),
          _ServiceCard(
            descriptor: services[i],
            state: access[services[i].id] ?? const ServiceTierAccess(enabled: false, allowFree: true, allowPlan: false, allowPaid: false),
            onChanged: (next) => onChanged(services[i].id, next),
          ),
        ],
      ],
    );
  }
}

class _ServiceCard extends StatelessWidget {
  const _ServiceCard({
    required this.descriptor,
    required this.state,
    required this.onChanged,
  });

  final KeyServiceDescriptor descriptor;
  final ServiceTierAccess state;
  final ValueChanged<ServiceTierAccess> onChanged;

  String _tierSummary(AppL10n t) {
    if (!state.enabled) return t.keyServiceOff;
    final parts = <String>[
      if (state.allowFree) t.kindFreeShort,
      if (state.allowPlan) t.kindPlanShort,
      if (state.allowPaid) t.kindPaidShort,
    ];
    return parts.isEmpty ? t.keyServiceOff : parts.join(' · ');
  }

  void _toggle(bool enabled) {
    if (enabled && !state.allowFree && !state.allowPlan && !state.allowPaid) {
      onChanged(state.copyWith(enabled: true, allowFree: true));
    } else {
      onChanged(state.copyWith(enabled: enabled));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final on = state.enabled;
    return Container(
      decoration: BoxDecoration(
        color: on ? palette.surface : palette.surfaceRaised.withValues(alpha: 0.45),
        borderRadius: BorderRadius.circular(AppRadius.card),
        border: Border.all(color: on ? palette.accent.withValues(alpha: 0.35) : palette.border),
      ),
      padding: const EdgeInsets.fromLTRB(12, 10, 10, 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(
                child: GestureDetector(
                  behavior: HitTestBehavior.opaque,
                  onTap: () => _toggle(!on),
                  child: Row(
                    children: <Widget>[
                      Container(
                        width: 30,
                        height: 30,
                        decoration: BoxDecoration(
                          color: on ? palette.accentSoft : palette.surfaceRaised,
                          borderRadius: BorderRadius.circular(AppRadius.control),
                        ),
                        child: Icon(descriptor.icon, size: 16, color: on ? palette.accent : palette.textMuted),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: <Widget>[
                            Row(
                              children: <Widget>[
                                Flexible(
                                  child: Text(
                                    descriptor.title,
                                    style: TextStyle(fontSize: 13.5, fontWeight: FontWeight.w600, color: on ? palette.text : palette.textSoft),
                                    overflow: TextOverflow.ellipsis,
                                  ),
                                ),
                                const SizedBox(width: 8),
                                Text(
                                  _tierSummary(t),
                                  style: TextStyle(fontSize: 11.5, color: on ? palette.accent : palette.textMuted, fontWeight: FontWeight.w500),
                                ),
                              ],
                            ),
                            const SizedBox(height: 1),
                            Text(
                              descriptor.hint,
                              style: TextStyle(fontSize: 11.5, color: palette.textMuted, height: 1.3),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
              ),
              const SizedBox(width: 6),
              Switch(
                value: on,
                onChanged: _toggle,
              ),
            ],
          ),
          if (on) ...<Widget>[
            const SizedBox(height: 8),
            Padding(
              padding: const EdgeInsets.only(left: 40),
              child: Wrap(
                spacing: 6,
                runSpacing: 6,
                children: <Widget>[
                  _TierPill(
                    label: t.kindFreeShort,
                    selected: state.allowFree,
                    tone: palette.success,
                    onTap: () => onChanged(state.copyWith(allowFree: !state.allowFree)),
                  ),
                  _TierPill(
                    label: t.kindPlanShort,
                    selected: state.allowPlan,
                    tone: palette.accent,
                    onTap: () => onChanged(state.copyWith(allowPlan: !state.allowPlan)),
                  ),
                  _TierPill(
                    label: t.kindPaidShort,
                    selected: state.allowPaid,
                    tone: palette.warning,
                    onTap: () => onChanged(state.copyWith(allowPaid: !state.allowPaid)),
                  ),
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _TierPill extends StatelessWidget {
  const _TierPill({
    required this.label,
    required this.selected,
    required this.tone,
    required this.onTap,
  });

  final String label;
  final bool selected;
  final Color tone;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    return InkWell(
      borderRadius: BorderRadius.circular(999),
      onTap: onTap,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 120),
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
        decoration: BoxDecoration(
          color: selected ? tone.withValues(alpha: 0.14) : Colors.transparent,
          borderRadius: BorderRadius.circular(999),
          border: Border.all(color: selected ? tone.withValues(alpha: 0.55) : palette.border),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            Icon(selected ? Icons.check_rounded : Icons.add_rounded, size: 13, color: selected ? tone : palette.textMuted),
            const SizedBox(width: 4),
            Text(
              label,
              style: TextStyle(fontSize: 12, fontWeight: FontWeight.w600, color: selected ? tone : palette.textMuted),
            ),
          ],
        ),
      ),
    );
  }
}
