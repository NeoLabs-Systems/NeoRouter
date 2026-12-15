import 'package:material_ui/material_ui.dart';

import '../l10n/gen/app_localizations.dart';
import '../main_controller.dart';
import '../main_mail.dart';
import '../src/models.dart';
import 'app_extension.dart';

/// Email for keys: mailboxes a person connects over IMAP/SMTP, which their
/// router keys may read, send and sort with.
class MailExtension extends AppExtension {
  const MailExtension();

  @override
  String get id => 'mail';

  @override
  ExtensionCategory get category => ExtensionCategory.services;

  @override
  IconData get icon => Icons.alternate_email_rounded;

  @override
  Color get tint => const Color(0xFF2F9E8F);

  @override
  String title(AppL10n t) => t.mailTitle;

  @override
  String summary(AppL10n t) => t.extMailSummary;

  @override
  String? status(AppL10n t, ExtensionInfo info) {
    final count = info.status['mailboxes'];
    if (count is! num) return null;
    return switch (count.toInt()) {
      0 => t.extMailStatusNone,
      1 => t.extMailStatusOne,
      final n => t.extMailStatusMany('$n'),
    };
  }

  @override
  Widget? panel(BuildContext context, NeoRouterController controller, ExtensionInfo info) =>
      MailboxesPanel(controller: controller, onChanged: controller.refreshExtensions);

  @override
  List<(String, String)> teamPermissions(AppL10n t) => <(String, String)>[
    ('mail.view', t.permView),
    ('mail.manage', t.permMailManage),
    ('mail.delete', t.permDelete),
  ];

  @override
  String? keySectionTitle(AppL10n t) => t.mailKeySection;

  @override
  Widget? keyAccess(KeyAccessScope scope) => MailKeyAccess(
    controller: scope.controller,
    initial: MailAccess.from(scope.initial),
    onChanged: scope.onChanged,
    openSetup: scope.openSetup,
  );
}
