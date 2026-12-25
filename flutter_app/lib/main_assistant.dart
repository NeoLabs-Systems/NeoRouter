import 'package:material_ui/material_ui.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:intl/intl.dart' show DateFormat;
import 'package:neolabs_flutter/neolabs_flutter.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_theme.dart';
import 'src/backend_client.dart';

/// Whether the shared assistant shows in NeoRouter.
const bool kSetupAssistantEnabled = true;

/// The assistant's API (internal/assistant) for the shared agent session.
/// [language] asks for the tools' labels in the app's language.
class _AssistantApi implements NeoAgentTransport {
  _AssistantApi(this.client, this.language);

  final BackendClient client;
  final String language;
  static const String _base = '/api/v1/assistant';

  @override
  Future<Map<String, dynamic>> view() => client.get('$_base?lang=$language');

  @override
  Future<Map<String, dynamic>> events(int after) =>
      client.get('$_base/events?after=$after&lang=$language');

  @override
  Future<void> send(String text) =>
      client.post('$_base/messages', <String, Object>{'text': text});

  @override
  Future<void> decide(String approvalId, {required bool approve}) =>
      client.post(
        '$_base/approvals/${Uri.encodeComponent(approvalId)}',
        <String, Object>{'approve': approve},
      );

  @override
  Future<void> reset() => client.delete(_base);

  @override
  Future<void> stop() => client.post('$_base/stop');
}

/// The shared NeoLabs assistant over [child], answering through NeoRouter's
/// own agent. A new session starts for each person and space.
class SetupAssistant extends StatefulWidget {
  const SetupAssistant({
    super.key,
    required this.controller,
    required this.child,
  });

  final NeoRouterController controller;
  final Widget child;

  @override
  State<SetupAssistant> createState() => _SetupAssistantState();
}

class _SetupAssistantState extends State<SetupAssistant> {
  NeoAgentSession? _session;
  String? _sessionFor;

  NeoRouterController get app => widget.controller;

  @override
  void dispose() {
    _session?.dispose();
    super.dispose();
  }

  /// The session of the signed-in person in the current space, in the app's
  /// language (a new language reloads the chat with its labels).
  NeoAgentSession _sessionOf(NeoAssistantStrings strings, String language) {
    final who = '${app.user?.id}/${app.spaceOwnerId ?? ''}/$language';
    if (_session == null || _sessionFor != who) {
      _session?.dispose();
      _sessionFor = who;
      _session = NeoAgentSession(
        transport: _AssistantApi(app.client, language),
        strings: strings,
        onLink: _open,
        icons: _icons,
      )..load();
    }
    return _session!..strings = strings;
  }

  /// Opens a page a link element names (an AppPage name).
  void _open(String target) {
    // "extensions/<id>" opens one extension's panel.
    if (target.startsWith('extensions/')) {
      app.openExtension(target.substring('extensions/'.length));
    } else {
      final page = pageNamed(target);
      if (page == null) return;
      final moved = movedPages[target];
      if (moved != null) {
        app.openExtension(moved);
      } else {
        app.go(page);
      }
    }
    // On a phone the sheet covers the page it just opened.
    if (MediaQuery.sizeOf(context).width < NeoBreakpoints.mobile) {
      _session?.controller.hide();
    }
  }

  static const Map<String, IconData> _icons = <String, IconData>{
    'search_help': Icons.menu_book_outlined,
    'list_keys': Icons.key_outlined,
    'create_key': Icons.key_outlined,
    'update_key': Icons.key_outlined,
    'list_providers': Icons.hub_outlined,
    'recommend_providers': Icons.hub_outlined,
    'list_models': Icons.view_list_outlined,
    'usage_overview': Icons.insights_outlined,
    'spend_breakdown': Icons.insights_outlined,
    'model_performance': Icons.speed_outlined,
    'recent_failures': Icons.error_outline_rounded,
  };

  NeoAssistantStrings _strings(AppL10n t, Locale locale) {
    final now = DateTime.now();
    final tag = locale.toLanguageTag();
    return NeoAssistantStrings(
      title: t.assistTitle,
      subtitle: t.assistSubtitle,
      eyebrow:
          '${DateFormat.EEEE(tag).format(now)} · ${DateFormat.MMMd(tag).format(now)}',
      greeting: now.hour < 12
          ? t.assistMorning
          : now.hour < 18
          ? t.assistAfternoon
          : t.assistEvening,
      intro: t.assistIntro,
      placeholder: t.assistPlaceholder,
      statusLine: t.assistStatus,
      sendHint: t.assistSendHint,
      launcherTooltip: t.assistOpen,
      closeLabel: t.close,
      newChat: t.assistNewChat,
      thinking: t.assistThinking,
      stepsCount: (count) => t.assistSteps('$count'),
      waitingForOk: t.assistWaiting,
      allowOnce: t.assistAllow,
      notNow: t.assistNotNow,
      copy: t.copy,
      copied: t.assistCopied,
      failed: t.assistFailed,
      messageLabel: t.assistMessage,
      sendLabel: t.assistSend,
      shownOnce: t.assistShownOnce,
      stepDone: t.assistStepDone,
      stepRunning: t.assistStepRunning,
      stepFailed: t.assistStepFailed,
      stepNeedsOk: t.assistStepNeedsOk,
      approved: t.assistApproved,
      declined: t.assistDeclined,
      stopped: t.assistStopped,
      limitReached: t.assistLimit,
    );
  }

  static MascotMood _mood(NeoAssistantMood mood) => switch (mood) {
    NeoAssistantMood.idle || NeoAssistantMood.look => MascotMood.idle,
    NeoAssistantMood.thinking => MascotMood.thinking,
    NeoAssistantMood.waiting => MascotMood.waiting,
    NeoAssistantMood.done => MascotMood.done,
    NeoAssistantMood.blocked => MascotMood.blocked,
  };

  @override
  Widget build(BuildContext context) {
    if (!kSetupAssistantEnabled || app.user == null) return widget.child;
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final locale = Localizations.localeOf(context);
    final strings = _strings(t, locale);
    final session = _sessionOf(strings, locale.languageCode);
    return NeoAssistantHost(
      controller: session.controller,
      strings: strings,
      onLink: _open,
      avatarBuilder: (context, mood, size, {bool animate = true}) =>
          NeoMascot(mood: _mood(mood), size: size, animate: animate, product: 'NeoRouter'),
      textBuilder: (context, text) => MarkdownBody(
        data: text,
        styleSheet: MarkdownStyleSheet(
          p: TextStyle(fontSize: 14.5, height: 1.55, color: palette.text),
          strong: TextStyle(fontWeight: FontWeight.w600, color: palette.text),
          // Tables keep their natural width and scroll sideways in the bubble.
          tableColumnWidth: const IntrinsicColumnWidth(),
          tableHead: TextStyle(fontSize: 12.5, fontWeight: FontWeight.w600, color: palette.text),
          tableBody: TextStyle(fontSize: 12.5, color: palette.text),
          tableCellsPadding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        ),
      ),
      starters: <NeoAssistantStarter>[
        NeoAssistantStarter(
          icon: Icons.hub_outlined,
          title: t.assistStartProvider,
          caption: t.assistStartProviderHint,
        ),
        NeoAssistantStarter(
          icon: Icons.key_outlined,
          title: t.assistStartKey,
          caption: t.assistStartKeyHint,
        ),
        NeoAssistantStarter(
          icon: Icons.speed_outlined,
          title: t.assistStartBest,
          caption: t.assistStartBestHint,
        ),
        NeoAssistantStarter(
          icon: Icons.insights_outlined,
          title: t.assistStartFailed,
          caption: t.assistStartFailedHint,
        ),
      ],
      child: widget.child,
    );
  }
}
