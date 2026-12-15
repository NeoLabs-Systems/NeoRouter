import 'dart:convert';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart';

import 'l10n/gen/app_localizations.dart';
import 'main_controller.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';
import 'src/account_api.dart';
import 'src/backend_client.dart';
import 'src/web_media.dart';

/// Settings → Account → Your data: export everything and delete the account
/// (the shared NeoLabs card), then export and import the saved provider keys.
/// Each export and the deletion ask for the password again, and for a code
/// when 2FA is on; the keys export needs 2FA.
class AccountDataSection extends StatelessWidget {
  const AccountDataSection({super.key, required this.controller, required this.twoFactor});

  final NeoRouterController controller;

  /// 2FA is on, so the dialogs ask for a code.
  final bool twoFactor;

  void _save(Map<String, dynamic> data) {
    final date = DateTime.now().toIso8601String().substring(0, 10);
    final bytes = Uint8List.fromList(utf8.encode(const JsonEncoder.withIndent('  ').convert(data)));
    downloadBytes(bytes, 'application/json', 'neorouter-keys-${controller.user?.username ?? 'account'}-$date.json');
  }

  Future<void> _exportKeys(BuildContext context) async {
    final t = AppL10n.of(context);
    if (!twoFactor) {
      await showDialog<void>(
        context: context,
        builder: (dialogContext) => AlertDialog(
          title: Text(t.accountKeysTitle),
          content: SizedBox(width: 400, child: Text(t.accountKeysNeedTwoFactor, style: TextStyle(color: neoRouterPaletteOf(context).textSoft, height: 1.45))),
          actions: <Widget>[FilledButton(onPressed: () => Navigator.of(dialogContext).pop(), child: Text(t.close))],
        ),
      );
      return;
    }
    final done = await NeoConfirmIdentityDialog.show(
      context,
      NeoConfirmIdentityDialog(
        title: t.accountKeysTitle,
        message: t.accountKeysWarning,
        cancelLabel: t.cancel,
        submitLabel: t.accountExport,
        passwordLabel: t.currentPassword,
        askCode: true,
        codeLabel: t.twoFactorCodeOrRecovery,
        onSubmit: (identity) async {
          try {
            _save(await controller.api.exportSavedKeys(identity.password, identity.code.trim()));
            return null;
          } catch (error) {
            return describeAccountError(t, error);
          }
        },
      ),
    );
    if (done && context.mounted) showSnack(context, t.accountExported);
  }

  // A key file from "export saved API keys": shown, confirmed, then each key
  // is checked with its provider on the server.
  Future<void> _importKeys(BuildContext context) async {
    final t = AppL10n.of(context);
    final picked = await pickFile(accept: '.json,application/json');
    if (picked == null || !context.mounted) return;
    Map<String, dynamic>? file;
    try {
      final decoded = jsonDecode(utf8.decode(picked.bytes));
      if (decoded is Map<String, dynamic> && decoded['kind'] == 'neorouter-keys' && decoded['keys'] is List && (decoded['keys'] as List).isNotEmpty) file = decoded;
    } on FormatException {
      file = null;
    }
    if (file == null) {
      showSnack(context, t.accountImportNotAFile);
      return;
    }
    final keys = (file['keys'] as List).whereType<Map>().toList();
    final names = keys.map((key) => '${key['label'] ?? key['provider'] ?? key['definitionId']}').join(', ');
    final confirmed = await confirmAction(
      context,
      title: t.accountImportTitle,
      message: t.accountImportConfirm('${keys.length}', names),
      confirmLabel: t.accountImport,
      cancelLabel: t.cancel,
      destructive: false,
    );
    if (!confirmed || !context.mounted) return;
    final result = await showDialog<Map<String, dynamic>>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _ImportProgressDialog(run: () => controller.api.importKeys(file!)),
    );
    if (result == null || !context.mounted) return;
    await showDialog<void>(context: context, builder: (_) => _ImportResultDialog(result: result));
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        NeoAccountDataGroup(
          palette: neoLabsPaletteOf(context),
          api: controller.api.account,
          username: controller.user?.username ?? '',
          twoFactor: twoFactor,
          texts: NeoAccountDataTexts(
            title: t.accountDataTitle,
            exportLabel: t.accountExportTitle,
            exportDescription: t.accountExportHint,
            exportButton: t.accountExport,
            exportTitle: t.accountExportTitle,
            deleteLabel: t.accountDeleteTitle,
            deleteDescription: t.accountDeleteHint,
            deleteButton: t.accountDelete,
            deleteTitle: t.accountDeleteTitle,
            deleteMessage: t.accountDeleteConfirm,
            passwordLabel: t.currentPassword,
            codeLabel: t.twoFactorCodeOrRecovery,
            confirmLabel: t.accountTypeToConfirm,
            cancel: t.cancel,
          ),
          save: (file) async => downloadBytes(file.bytes, file.mimeType, file.filename),
          onExported: (_) => showSnack(context, t.accountExported),
          onDeleted: () async {
            showSnack(context, t.accountDeleted);
            await controller.logout();
          },
          describeError: (error) => describeAccountError(t, error),
        ),
        SettingsGroup(
          title: t.accountKeysGroupTitle,
          children: <Widget>[
            SettingsRow(
              label: t.accountKeysTitle,
              description: t.accountKeysHint,
              control: OutlinedButton(onPressed: () => _exportKeys(context), child: Text(t.accountExport)),
            ),
            SettingsRow(
              label: t.accountImportTitle,
              description: t.accountImportHint,
              control: OutlinedButton(onPressed: () => _importKeys(context), child: Text(t.accountImport)),
            ),
          ],
        ),
      ],
    );
  }
}

/// Runs the import while saying what is happening; closes with the result,
/// or with nothing after showing why it failed.
class _ImportProgressDialog extends StatefulWidget {
  const _ImportProgressDialog({required this.run});

  final Future<Map<String, dynamic>> Function() run;

  @override
  State<_ImportProgressDialog> createState() => _ImportProgressDialogState();
}

class _ImportProgressDialogState extends State<_ImportProgressDialog> {
  String? _error;

  @override
  void initState() {
    super.initState();
    widget.run().then((result) {
      if (mounted) Navigator.of(context).pop(result);
    }, onError: (Object error) {
      if (mounted) setState(() => _error = error is ApiException ? error.message : '$error');
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    return AlertDialog(
      title: Text(t.accountImportTitle),
      content: SizedBox(
        width: 400,
        child: _error != null
            ? InlineError(message: _error!)
            : Row(
                children: <Widget>[
                  const SizedBox.square(dimension: 18, child: CircularProgressIndicator(strokeWidth: 2)),
                  const SizedBox(width: AppSpacing.md),
                  Expanded(child: Text(t.accountImportWorking, style: TextStyle(color: palette.textSoft, height: 1.45))),
                ],
              ),
      ),
      actions: <Widget>[if (_error != null) FilledButton(onPressed: () => Navigator.of(context).pop(), child: Text(t.close))],
    );
  }
}

/// What was added, what was there already, and what failed with the reason.
class _ImportResultDialog extends StatelessWidget {
  const _ImportResultDialog({required this.result});

  final Map<String, dynamic> result;

  List<Map> _list(String key) => ((result[key] as List?) ?? const <Object>[]).whereType<Map>().toList();

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final text = TextStyle(color: palette.textSoft, height: 1.45);
    final imported = _list('imported');
    final skipped = _list('skipped');
    final failed = _list('failed');
    String names(List<Map> items) => items.map((item) => '${item['label']}').join(', ');
    return AlertDialog(
      title: Text(t.accountImportDone),
      content: SizedBox(
        width: 420,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            if (imported.isNotEmpty) InlineSuccess(message: t.accountImportImported(names(imported))) else Text(t.accountImportNothing, style: text),
            if (skipped.isNotEmpty) ...<Widget>[const SizedBox(height: AppSpacing.sm), Text(t.accountImportSkipped(names(skipped)), style: text)],
            if (failed.isNotEmpty) ...<Widget>[
              const SizedBox(height: AppSpacing.sm),
              Text(t.accountImportFailed, style: text),
              for (final item in failed) Padding(padding: const EdgeInsets.only(top: 4), child: InlineError(message: '${item['label']}: ${item['message']}')),
            ],
          ],
        ),
      ),
      actions: <Widget>[FilledButton(onPressed: () => Navigator.of(context).pop(), child: Text(t.close))],
    );
  }
}
