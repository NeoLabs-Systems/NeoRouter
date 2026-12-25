import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../l10n/gen/app_localizations.dart';
import '../main_controller.dart';
import '../main_shared.dart';
import '../src/models.dart';
import 'app_extension.dart';

/// OpenAI's privacy filter running on this server: a second look for the
/// privacy shield. An admin offers it here; each person turns it on inside the
/// shield.
class PrivacyFilterExtension extends AppExtension {
  const PrivacyFilterExtension();

  @override
  String get id => 'privacy_filter';

  @override
  ExtensionCategory get category => ExtensionCategory.localModels;

  @override
  IconData get icon => Icons.manage_search_rounded;

  @override
  Color get tint => const Color(0xFF3E8E7E);

  @override
  String title(AppL10n t) => t.privacyModelTitle;

  @override
  String summary(AppL10n t) => t.extPrivacyFilterSummary;

  @override
  String? status(AppL10n t, ExtensionInfo info) {
    final state = '${info.status['status']}';
    if (state != 'downloading' && state != 'loading' && state != 'error') return null;
    return privacyFilterState(t, info.status);
  }

  @override
  Widget? panel(BuildContext context, NeoRouterController controller, ExtensionInfo info) {
    final t = AppL10n.of(context);
    return SettingsCardList(
      children: <Widget>[
        SettingsRow(
          label: t.extPrivacyFilterUse,
          description: t.extPrivacyFilterUseHint,
          control: TextButton(
            onPressed: () {
              Navigator.of(context).pop();
              controller.openExtension('privacy_shield');
            },
            child: Text(t.privacyShield),
          ),
        ),
      ],
    );
  }

  @override
  Widget? serverPanel(BuildContext context, NeoRouterController controller, ExtensionInfo info) =>
      info.available ? _FilterStatus(controller: controller) : null;
}

/// What the privacy filter is doing, in a sentence.
String privacyFilterState(AppL10n t, Map<String, dynamic> filter) => switch ('${filter['status']}') {
  'downloading' => t.privacyModelDownloading('${(((filter['progress'] as num?) ?? 0) * 100).round()}'),
  'loading' => t.privacyModelLoading,
  'ready' => t.privacyModelReady,
  'error' => t.privacyModelError('${filter['error'] ?? ''}'),
  _ => t.privacyModelIdle,
};

/// The model's state for admins, followed while it downloads or loads.
class _FilterStatus extends StatefulWidget {
  const _FilterStatus({required this.controller});

  final NeoRouterController controller;

  @override
  State<_FilterStatus> createState() => _FilterStatusState();
}

class _FilterStatusState extends State<_FilterStatus> {
  Timer? _poll;

  @override
  void initState() {
    super.initState();
    _poll = Timer.periodic(const Duration(seconds: 3), (_) {
      final state = '${widget.controller.extensions.byId('privacy_filter')?.status['status']}';
      if (state == 'downloading' || state == 'loading') unawaited(widget.controller.refreshExtensions());
    });
  }

  @override
  void dispose() {
    _poll?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    return ListenableBuilder(
      listenable: widget.controller,
      builder: (context, _) {
        final status = widget.controller.extensions.byId('privacy_filter')?.status ?? const <String, dynamic>{};
        return SettingsCardList(
          children: <Widget>[SettingsRow(label: privacyFilterState(t, status), description: t.privacyModelHint)],
        );
      },
    );
  }
}
