import 'package:neolabs_flutter/neolabs_flutter.dart' show NeoAccountApi;

import '../discovery/models.dart';
import 'account_api.dart';
import 'backend_client.dart';
import 'capabilities.dart';
import 'models.dart';

/// Typed calls against the NeoRouter management API (/api/v1).
class RouterApi {
  RouterApi(this.client);

  final BackendClient client;

  /// Export, deletion, email change and sessions of the signed-in account.
  late final NeoAccountApi account = NeoAccountApi(RouterAccountTransport(client), routes: routerAccountRoutes);

  static const String _base = '/api/v1';

  // ---- auth ---------------------------------------------------------------
  Future<Map<String, dynamic>> authOptions() => client.get('$_base/auth/options');
  // Passkeys and security keys.
  Future<Map<String, dynamic>> passkeyLoginOptions(String account) =>
      client.post('$_base/auth/webauthn/options', <String, Object>{if (account.isNotEmpty) 'account': account});
  Future<Map<String, dynamic>> passkeyLogin(String challengeId, Map<String, dynamic> response, [String? code]) =>
      client.post('$_base/auth/webauthn/verify', <String, Object>{'challengeId': challengeId, 'response': response, if (code != null) 'twoFactorCode': code});
  Future<List<Map<String, dynamic>>> passkeys() async => _credentials(await client.get('$_base/settings/security-keys'));
  Future<Map<String, dynamic>> passkeyCreateOptions(String currentPassword) =>
      client.post('$_base/settings/security-keys/options', <String, Object>{'currentPassword': currentPassword});
  Future<List<Map<String, dynamic>>> addPasskey(String challengeId, Map<String, dynamic> response, String label) async => _credentials(
    await client.post('$_base/settings/security-keys', <String, Object>{'challengeId': challengeId, 'response': response, if (label.isNotEmpty) 'label': label}),
  );
  Future<List<Map<String, dynamic>>> renamePasskey(int id, String label) async =>
      _credentials(await client.putJson('$_base/settings/security-keys/$id', <String, Object>{'label': label}));
  Future<List<Map<String, dynamic>>> removePasskey(int id) async => _credentials(await client.deleteJson('$_base/settings/security-keys/$id'));
  static List<Map<String, dynamic>> _credentials(Map<String, dynamic> payload) =>
      (payload['credentials'] as List? ?? const <Object>[]).map((item) => Map<String, dynamic>.from(item as Map)).toList();
  Future<Map<String, dynamic>> login(String account, String password) =>
      client.post('$_base/auth/login', <String, Object>{'account': account, 'password': password});
  Future<Map<String, dynamic>> register(String username, String email, String password) =>
      client.post('$_base/auth/register', <String, Object>{'username': username, 'email': email, 'password': password});
  Future<Map<String, dynamic>> loginTwoFactor(String challenge, String code) =>
      client.post('$_base/auth/login/2fa', <String, Object>{'challenge': challenge, 'code': code});
  Future<Map<String, dynamic>> twoFactorStatus() => client.get('$_base/auth/2fa');
  Future<Map<String, dynamic>> twoFactorSetup(String currentPassword) =>
      client.post('$_base/auth/2fa/setup', <String, Object>{'currentPassword': currentPassword});
  Future<Map<String, dynamic>> twoFactorEnable(String code) => client.post('$_base/auth/2fa/enable', <String, Object>{'code': code});
  Future<Map<String, dynamic>> twoFactorDisable(String currentPassword, String code) =>
      client.post('$_base/auth/2fa/disable', <String, Object>{'currentPassword': currentPassword, 'code': code});
  Future<Map<String, dynamic>> twoFactorRecoveryCodes(String currentPassword, String code) =>
      client.post('$_base/auth/2fa/recovery-codes', <String, Object>{'currentPassword': currentPassword, 'code': code});
  // Your own account; each asks for the password again and a code when 2FA is on.
  Map<String, Object> _confirmation(String password, String? code) =>
      <String, Object>{'currentPassword': password, if (code != null && code.isNotEmpty) 'code': code};
  Future<Map<String, dynamic>> exportSavedKeys(String password, String code) => client.post('$_base/auth/account/export-keys', _confirmation(password, code));
  /// Adds connections from a key file exported from NeoRouter; returns imported, skipped and failed.
  Future<Map<String, dynamic>> importKeys(Map<String, dynamic> file) => client.post('$_base/providers/accounts/import', file);
  Future<AppUser> me() async => AppUser(Map<String, dynamic>.from((await client.get('$_base/auth/me'))['user'] as Map));
  /// The account, its second factor and the address waiting for confirmation.
  Future<Map<String, dynamic>> accountStatus() => client.get('$_base/auth/me');
  /// Mails the pending address (or the unconfirmed one) its link again.
  Future<Map<String, dynamic>> resendEmailConfirmation() => client.post('$_base/auth/email/resend');
  Future<void> logout() => client.post('$_base/auth/logout');
  /// Lets the landing page see that this browser is signed in, so it opens the app.
  Future<void> rememberBrowserSession() => client.put('$_base/auth/browser-session', const <String, Object>{});
  Future<void> forgetBrowserSession() => client.delete('$_base/auth/browser-session');
  Future<void> changePassword(String current, String next) =>
      client.put('$_base/auth/password', <String, Object>{'currentPassword': current, 'newPassword': next});
  Future<AppUser> updateProfile({required String displayName}) async =>
      AppUser(Map<String, dynamic>.from((await client.patch('$_base/auth/profile', <String, Object>{'displayName': displayName}))['user'] as Map));
  Future<Map<String, dynamic>> info() => client.get('$_base/info');

  Future<BenchmarkPageData> benchmarks({String query = '', String capability = 'chat', String source = '', bool free = false, int offset = 0, List<String> compare = const []}) async =>
      BenchmarkPageData(await client.get(Uri(path: '$_base/discovery/benchmarks', queryParameters: {
        'query': query, 'capability': capability, 'source': source, 'free': free ? '1' : '0', 'offset': '$offset', 'compare': compare.join(','),
      }).toString()));

  // ---- providers ------------------------------------------------------------
  Future<List<ProviderDefinition>> definitions() async => _list(await client.get('$_base/providers/definitions'), 'definitions', ProviderDefinition.new);
  Future<List<ProviderAccount>> accounts() async => _list(await client.get('$_base/providers/accounts'), 'accounts', ProviderAccount.new);
  Future<Map<String, dynamic>> probeProvider(Map<String, Object?> body) => client.post('$_base/providers/probe', _clean(body));
  Future<String> startOpenRouterConnect(String returnTo) async =>
      (await client.post('$_base/oauth/openrouter/start', <String, Object>{'returnTo': returnTo}))['url'] as String;
  Future<Map<String, dynamic>> createAccount(Map<String, Object?> body) => client.post('$_base/providers/accounts', _clean(body));
  Future<ProviderAccount> updateAccount(String id, Map<String, Object?> body) async =>
      ProviderAccount(Map<String, dynamic>.from((await client.patch('$_base/providers/accounts/$id', _clean(body)))['account'] as Map));
  /// A number sets a limit the person states for the account, null clears it, absent keeps it.
  Future<void> setAccountLimits(String id, Map<String, int?> limits) => client.put('$_base/providers/accounts/$id/limits', limits);
  Future<void> deleteAccount(String id) => client.delete('$_base/providers/accounts/$id');
  Future<Map<String, dynamic>> validateAccount(String id) => client.post('$_base/providers/accounts/$id/validate');
  /// The person fixed what was wrong: the router forgets what it held against the connection and tries it again.
  Future<Map<String, dynamic>> markAccountFixed(String id) => client.post('$_base/providers/accounts/$id/mark-fixed');
  Future<Map<String, dynamic>> syncAccount(String id) => client.post('$_base/providers/accounts/$id/sync');
  Future<Map<String, dynamic>> probeQuota(String id) => client.post('$_base/providers/accounts/$id/quota');

  /// ChatGPT (Codex) device sign-in: start, then poll until approved.
  Future<Map<String, dynamic>> chatgptLoginStart({String? accountId, String? billingMode}) =>
      client.post('$_base/providers/chatgpt/login', _clean(<String, Object?>{'accountId': accountId, 'billingMode': billingMode}));
  Future<Map<String, dynamic>> chatgptLoginPoll(String loginId) => client.post('$_base/providers/chatgpt/login/$loginId');

  /// Nous Portal device sign-in: start, then poll until approved.
  Future<Map<String, dynamic>> nousLoginStart({String? accountId}) =>
      client.post('$_base/providers/nous/login', _clean(<String, Object?>{'accountId': accountId}));
  Future<Map<String, dynamic>> nousLoginPoll(String loginId) => client.post('$_base/providers/nous/login/$loginId');

  // ---- catalog ---------------------------------------------------------------
  Future<List<CatalogModel>> models({String capability = 'chat'}) async =>
      _list(await client.get('$_base/models?capability=$capability'), 'models', CatalogModel.new);
  Future<List<CatalogModel>> pickerModels({required String capability}) async =>
      _list(await client.get(Uri(path: '$_base/models', queryParameters: {'capability': capability, 'view': 'picker'}).toString()), 'models', CatalogModel.new);
  Future<Map<String, dynamic>> pickerPreferences() => client.get('$_base/model-picker/preferences');
  Future<void> savePickerPreferences(bool showAll, Set<String> pinned) =>
      client.put('$_base/model-picker/preferences', {'showAll': showAll, 'pinned': pinned.toList()});
  /// [all] also lists the kinds nothing is connected for yet.
  Future<List<CapabilitySummary>> capabilities({bool all = false}) async =>
      sortCapabilities(_list(await client.get('$_base/models/capabilities${all ? '?all=1' : ''}'), 'capabilities', CapabilitySummary.new));
  Future<CatalogModel> updateModel(int ref, {bool? enabled, Map<String, Object?>? overrides}) async => CatalogModel(
    Map<String, dynamic>.from(
      (await client.patch('$_base/models/$ref', <String, Object>{
            if (enabled != null) 'enabled': enabled,
            if (overrides != null) 'overrides': overrides,
          }))['model']
          as Map,
    ),
  );
  Future<CatalogModel> resetModelHealth(int ref) async =>
      CatalogModel(Map<String, dynamic>.from((await client.post('$_base/models/$ref/reset-health'))['model'] as Map));
  Future<void> bulkEnable({String? accountId, required bool enabled, bool onlyFree = false}) =>
      client.post('$_base/models/bulk', <String, Object>{if (accountId != null) 'accountId': accountId, 'enabled': enabled, 'onlyFree': onlyFree});

  // ---- email -----------------------------------------------------------------
  Future<ExtensionsState> extensions() async => ExtensionsState(await client.get('$_base/extensions'));
  /// Switches a personal extension on or off for the user's own space.
  Future<ExtensionsState> setExtensionEnabled(String id, bool enabled) async =>
      ExtensionsState(await client.patch('$_base/extensions/$id', <String, Object>{'enabled': enabled}));
  /// Admins: who on this server may use an extension ("everyone", "admins", "off").
  Future<ExtensionsState> setExtensionAvailability(String id, String availability) async =>
      ExtensionsState(await client.patch('$_base/admin/extensions/$id', <String, Object>{'availability': availability}));
  // ---- subnautica PDA voice --------------------------------------------------
  Future<PdaVoiceState> pdaVoiceStatus() async => PdaVoiceState(await client.get('$_base/extensions/subnautica_voice/status'));
  Future<PdaVoiceState> installPdaVoice(String lang) async =>
      PdaVoiceState(await client.post('$_base/admin/extensions/subnautica_voice/voices/$lang/install'));
  Future<PdaVoiceState> removePdaVoice(String lang) async {
    await client.delete('$_base/admin/extensions/subnautica_voice/voices/$lang');
    return pdaVoiceStatus();
  }
  Future<Map<String, dynamic>> previewPdaVoice(String lang, {String? text}) =>
      client.post('$_base/extensions/subnautica_voice/preview', <String, Object>{'lang': lang, if (text != null && text.isNotEmpty) 'text': text});
  Future<List<MailPreset>> mailPresets() async => _list(await client.get('$_base/mail/presets'), 'presets', MailPreset.new);
  Future<List<Mailbox>> mailboxes() async => _list(await client.get('$_base/mail/mailboxes'), 'mailboxes', Mailbox.new);
  Future<Mailbox> createMailbox(Map<String, Object?> body) async =>
      Mailbox(Map<String, dynamic>.from((await client.post('$_base/mail/mailboxes', _clean(body)))['mailbox'] as Map));
  Future<Mailbox> updateMailbox(String id, Map<String, Object?> body) async =>
      Mailbox(Map<String, dynamic>.from((await client.patch('$_base/mail/mailboxes/$id', _clean(body)))['mailbox'] as Map));
  Future<void> deleteMailbox(String id) => client.delete('$_base/mail/mailboxes/$id');
  /// Signs in to a saved mailbox's servers: {"imap": {"ok", "error"}, "smtp": {...}, "ok"}.
  Future<Map<String, dynamic>> testMailbox(String id) => client.post('$_base/mail/mailboxes/$id/test');
  /// Tests settings before they are saved; with an id, changes to that mailbox.
  Future<Map<String, dynamic>> testMailSettings(Map<String, Object?> body) => client.post('$_base/mail/test', _clean(body));

  // ---- sandboxes ------------------------------------------------------------
  Future<SandboxOverview> sandboxOverview() async => SandboxOverview(await client.get('$_base/sandboxes/overview'));
  Future<void> stopSandbox(String id) => client.delete('$_base/sandboxes/$id');
  Future<SandboxRules> updateSandboxRules(Map<String, Object?> body) async =>
      SandboxRules(Map<String, dynamic>.from((await client.patch('$_base/sandboxes/settings', _clean(body)))['rules'] as Map));

  // ---- router keys ----------------------------------------------------------
  Future<List<RouterKey>> keys() async => _list(await client.get('$_base/keys'), 'keys', RouterKey.new);
  Future<({RouterKey key, String secret})> createKey(Map<String, Object?> body) async {
    final result = await client.post('$_base/keys', _clean(body));
    return (key: RouterKey(Map<String, dynamic>.from(result['key'] as Map)), secret: result['secret'] as String);
  }

  Future<RouterKey> updateKey(String id, Map<String, Object?> body) async =>
      RouterKey(Map<String, dynamic>.from((await client.patch('$_base/keys/$id', body))['key'] as Map));
  Future<ConnectRequest> connectRequest(String reference) async =>
      ConnectRequest(Map<String, dynamic>.from((await client.get('$_base/oauth/apps/requests/${Uri.encodeComponent(reference)}'))['request'] as Map));
  /// Returns where the browser goes next, or null when the app polls (device flow).
  Future<String?> answerConnect(String id, {required bool approve, Map<String, Object?>? access}) async =>
      (await client.post('$_base/oauth/apps/requests/$id/${approve ? 'approve' : 'deny'}', access ?? <String, Object?>{}))['redirect'] as String?;
  Future<void> revokeKey(String id) => client.post('$_base/keys/$id/revoke');
  Future<void> deleteKey(String id) => client.delete('$_base/keys/$id');

  // ---- routing ----------------------------------------------------------------
  /// Settings → Usage → even out usage: { enabled, active, readiness }.
  Future<Map<String, dynamic>> smoothing() => client.get('$_base/routing/smoothing');
  Future<Map<String, dynamic>> setSmoothing(bool enabled) => client.putJson('$_base/routing/smoothing', <String, Object>{'enabled': enabled});
  /// Settings → Connect your apps: { apps, places, network }.
  Future<Map<String, dynamic>> connectApps() => client.get('$_base/apps');
  /// What last happened with a key: { lastUsedAt, request }.
  Future<Map<String, dynamic>> keyActivity(String keyId) => client.get('$_base/apps/keys/$keyId/activity');
  /// Admins: 'local' or 'network'; returns { restarting, restartNeeded, places, ... }.
  Future<Map<String, dynamic>> setNetworkScope(String scope) => client.putJson('$_base/apps/network', <String, Object>{'scope': scope});
  Future<List<Map<String, dynamic>>> routingGroups() async => ((await client.get('$_base/routing/groups'))['groups'] as List).map((row) => Map<String, dynamic>.from(row as Map)).toList();
  Future<void> saveRoutingGroup(Map<String, Object?> body, {String? id}) async {
    if (id == null) {
      await client.post('$_base/routing/groups', body);
    } else {
      await client.put('$_base/routing/groups/$id', body);
    }
  }
  Future<void> deleteRoutingGroup(String id) => client.delete('$_base/routing/groups/$id');

  /// The live view's feed: a snapshot (cards and requests in flight) for
  /// since 0, then the events after [since], waiting up to [waitMs] for one.
  Future<Map<String, dynamic>> routingLive({int since = 0, int waitMs = 0}) => client.get('$_base/routing/live?since=$since&wait=$waitMs');

  /// Requests in flight right now, per model and per provider account.
  Future<Map<String, dynamic>> routingLoad() => client.get('$_base/routing/load');

  // ---- model presets --------------------------------------------------------
  Future<List<Map<String, dynamic>>> modelPresets() async =>
      ((await client.get('$_base/model-presets'))['presets'] as List).cast<Map<String, dynamic>>();
  Future<void> saveModelPresets(List<Map<String, Object>> presets) => client.putJson('$_base/model-presets', <String, Object>{'presets': presets});

  Future<List<RoutingProfile>> profiles() async => _list(await client.get('$_base/routing/profiles'), 'profiles', RoutingProfile.new);
  Future<RoutingProfile> createProfile(String name, RoutingWeights weights, Map<String, Object?> constraints) async => RoutingProfile(
    Map<String, dynamic>.from(
      (await client.post('$_base/routing/profiles', <String, Object>{'name': name, 'weights': weights.toJson(), 'constraints': _clean(constraints)}))['profile']
          as Map,
    ),
  );
  Future<RoutingProfile> updateProfileWeights(String id, {String? name, RoutingWeights? weights, Map<String, Object?>? constraints}) async => RoutingProfile(
    Map<String, dynamic>.from(
      (await client.patch('$_base/routing/profiles/$id', <String, Object>{
            if (name != null) 'name': name,
            if (weights != null) 'weights': weights.toJson(),
            if (constraints != null) 'constraints': _clean(constraints),
          }))['profile']
          as Map,
    ),
  );
  Future<void> deleteProfile(String id) => client.delete('$_base/routing/profiles/$id');
  Future<Map<String, dynamic>> preview(Map<String, Object?> body) => client.post('$_base/routing/preview', _clean(body));

  // ---- request processing (privacy shield, compression) ---------------------
  Future<Map<String, dynamic>> processingSettings() => client.get('$_base/processing/settings');
  Future<void> saveProcessingSettings(Map<String, Object?> settings) => client.put('$_base/processing/settings', settings);
  Future<Map<String, dynamic>> processingPreview(String text, Map<String, Object?> settings, {String role = 'user'}) =>
      client.post('$_base/processing/preview', <String, Object>{'text': text, 'role': role, 'settings': settings});
  Future<Map<String, dynamic>> processingStats() => client.get('$_base/processing/stats');

  // ---- usage ------------------------------------------------------------------
  Future<Map<String, dynamic>> analytics(String range, {List<String> keyIds = const <String>[]}) =>
      client.get('$_base/usage/analytics?range=$range${keyIds.isEmpty ? '' : '&keyIds=${keyIds.map(Uri.encodeQueryComponent).join(',')}'}');
  Future<Map<String, dynamic>> usageHealth() => client.get('$_base/usage/health');
  Future<Map<String, dynamic>> learning() => client.get('$_base/usage/learning');
  Future<Map<String, dynamic>> summary(String range, {bool onlyTotals = false}) => client.get('$_base/usage/summary?range=$range${onlyTotals ? '&only=totals' : ''}');
  Future<List<RequestLog>> logs({int limit = 100, String? status, List<String> keyIds = const <String>[]}) async => _list(
    await client.get('$_base/usage/logs?limit=$limit${status == null ? '' : '&status=$status'}${keyIds.isEmpty ? '' : '&keyIds=${keyIds.map(Uri.encodeQueryComponent).join(',')}'}'),
    'logs',
    RequestLog.new,
  );
  Future<List<Map<String, dynamic>>> quotas() async =>
      ((await client.get('$_base/usage/quotas'))['accounts'] as List).map((item) => Map<String, dynamic>.from(item as Map)).toList();
  Future<Map<String, dynamic>> playground(Map<String, Object?> body) => client.post('$_base/playground/chat', _clean(body));

  /// kind: embedding, image, speech, transcription, moderation or video.
  Future<Map<String, dynamic>> capacity() => client.get('$_base/usage/capacity');
  Future<List<Map<String, dynamic>>> playgroundVoices(String model) async =>
      (((await client.get('$_base/playground/voices?model=${Uri.encodeQueryComponent(model)}'))['voices'] as List?) ?? const <Object>[])
          .map((item) => Map<String, dynamic>.from(item as Map))
          .toList();
  Future<Map<String, dynamic>> playgroundMedia(String kind, Map<String, Object?> body) => client.post('$_base/playground/media/$kind', _clean(body));
  // The playground's Email mode: the /v1/mail calls, run as one of the person's keys.
  String _pgMail(String keyId, String path, [Map<String, String> query = const <String, String>{}]) => Uri(
    path: '$_base/playground/mail/mailboxes$path',
    queryParameters: <String, String>{'keyId': keyId, ...query},
  ).toString();
  Future<List<Map<String, dynamic>>> pgMailboxes(String keyId) async =>
      (((await client.get(_pgMail(keyId, '')))['mailboxes'] as List?) ?? const <Object>[]).map((item) => Map<String, dynamic>.from(item as Map)).toList();
  Future<List<Map<String, dynamic>>> pgMailFolders(String keyId, String mailboxId) async =>
      (((await client.get(_pgMail(keyId, '/$mailboxId/folders')))['folders'] as List?) ?? const <Object>[]).map((item) => Map<String, dynamic>.from(item as Map)).toList();
  Future<Map<String, dynamic>> pgMailSearch(String keyId, String mailboxId, Map<String, String> query) =>
      client.get(_pgMail(keyId, '/$mailboxId/messages', query));
  Future<Map<String, dynamic>> pgMailRead(String keyId, String mailboxId, String messageId) =>
      client.get(_pgMail(keyId, '/$mailboxId/messages/${Uri.encodeComponent(messageId)}'));
  Future<Map<String, dynamic>> pgMailSend(String keyId, String mailboxId, Map<String, Object?> body) => client.post(_pgMail(keyId, '/$mailboxId/send'), body);
  Future<Map<String, dynamic>> pgMailReply(String keyId, String mailboxId, String messageId, Map<String, Object?> body) =>
      client.post(_pgMail(keyId, '/$mailboxId/messages/${Uri.encodeComponent(messageId)}/reply'), body);
  Future<Map<String, dynamic>> pgMailUpdate(String keyId, String mailboxId, String messageId, Map<String, Object?> body) =>
      client.patch(_pgMail(keyId, '/$mailboxId/messages/${Uri.encodeComponent(messageId)}'), body);
  Future<void> pgMailDelete(String keyId, String mailboxId, String messageId) => client.delete(_pgMail(keyId, '/$mailboxId/messages/${Uri.encodeComponent(messageId)}'));
  // The playground's Sandboxes mode: /v1/sandboxes calls run as one of the person's keys.
  String _pgSandbox(String keyId, String path, [Map<String, String> query = const <String, String>{}]) => Uri(
    path: '$_base/playground/sandboxes$path',
    queryParameters: <String, String>{'keyId': keyId, ...query},
  ).toString();
  Future<List<Map<String, dynamic>>> pgSandboxes(String keyId) async =>
      (((await client.get(_pgSandbox(keyId, '')))['data'] as List?) ?? const <Object>[]).map((item) => Map<String, dynamic>.from(item as Map)).toList();
  Future<Map<String, dynamic>> pgSandboxStart(String keyId, [Map<String, Object?> body = const <String, Object?>{}]) =>
      client.post(_pgSandbox(keyId, ''), _clean(body));
  Future<Map<String, dynamic>> pgSandboxExec(String keyId, String sandboxId, Map<String, Object?> body) =>
      client.post(_pgSandbox(keyId, '/$sandboxId/exec'), _clean(body));
  Future<Map<String, dynamic>> pgSandboxReadFile(String keyId, String sandboxId, String filePath) {
    final clean = filePath.replaceFirst(RegExp(r'^/+'), '');
    return client.get(_pgSandbox(keyId, '/$sandboxId/files/$clean', const <String, String>{'format': 'json'}));
  }
  Future<void> pgSandboxWriteFile(String keyId, String sandboxId, String filePath, String content) {
    final clean = filePath.replaceFirst(RegExp(r'^/+'), '');
    return client.put(_pgSandbox(keyId, '/$sandboxId/files/$clean'), <String, Object>{'content': content, 'encoding': 'utf8'});
  }
  Future<void> pgSandboxStop(String keyId, String sandboxId) => client.delete(_pgSandbox(keyId, '/$sandboxId'));
  Future<Map<String, dynamic>> playgroundVideo(String id) => client.get('$_base/playground/videos/$id');
  Future<Map<String, dynamic>> playgroundVideoContent(String id) => client.get('$_base/playground/videos/$id/content');

  // ---- teams --------------------------------------------------------------------
  Future<TeamSummary> team() async => TeamSummary(await client.get('$_base/teams'));

  // Pools (other NeoRouters sharing free capacity)
  Future<PoolsSummary> pools() async => PoolsSummary(await client.get('$_base/pools'));
  Future<PoolsSummary> createPool(String name, String selfName, List<String> sharedAccountIds) async =>
      PoolsSummary(await client.post('$_base/pools', <String, Object>{'name': name, 'selfName': selfName, 'sharedAccountIds': sharedAccountIds}));
  Future<Map<String, dynamic>> previewPool(String link) => client.post('$_base/pools/preview', <String, Object>{'link': link});
  Future<PoolsSummary> joinPool(String link, String selfName, List<String> sharedAccountIds) async =>
      PoolsSummary(await client.post('$_base/pools/join', <String, Object>{'link': link, 'selfName': selfName, 'sharedAccountIds': sharedAccountIds}));
  Future<String> createPoolInvite(String poolId) async => (await client.post('$_base/pools/$poolId/invites'))['link'] as String;
  Future<void> revokePoolInvite(String poolId, String id) => client.delete('$_base/pools/$poolId/invites/$id');
  /// Not cleaned: a null limit means "back to automatic".
  Future<PoolsSummary> updatePoolShare(String poolId, Map<String, Object?> body) async => PoolsSummary(await client.putJson('$_base/pools/$poolId/share', body));
  /// [shared]: the connection's free models; [paid]: its paid ones. One left out stays as it was.
  Future<PoolsSummary> setAccountPoolShare(String poolId, String accountId, {bool? shared, bool? paid}) async => PoolsSummary(
    await client.putJson('$_base/pools/$poolId/accounts/$accountId/share', <String, Object>{if (shared != null) 'shared': shared, if (paid != null) 'paid': paid}),
  );
  /// Counts by connection, model and partner for one pool over [days] (7 or 30).
  Future<Map<String, dynamic>> poolActivity(String poolId, int days) => client.get('$_base/pools/$poolId/activity?days=$days');
  Future<PoolsSummary> setPoolPaused(String poolId, bool paused) async => PoolsSummary(await client.putJson('$_base/pools/$poolId/paused', <String, Object>{'paused': paused}));
  /// The host's switch: pass traffic for members without a public address.
  Future<PoolsSummary> setPoolRelay(String poolId, bool enabled) async => PoolsSummary(await client.putJson('$_base/pools/$poolId/relay', <String, Object>{'enabled': enabled}));
  Future<PoolsSummary> setPartnerPaused(String linkId, bool paused) async =>
      PoolsSummary(await client.putJson('$_base/pools/partners/$linkId/paused', <String, Object>{'paused': paused}));
  Future<PoolsSummary> removePoolMember(String poolId, String memberId) async => PoolsSummary(await client.deleteJson('$_base/pools/$poolId/members/$memberId'));
  Future<PoolsSummary> leavePool(String poolId) async => PoolsSummary(await client.post('$_base/pools/$poolId/leave'));
  /// Lets every active key that uses only own connections use the pools too.
  Future<PoolsSummary> usePoolOnAllKeys() async => PoolsSummary(await client.post('$_base/pools/keys/use-pool'));
  Future<void> setPoolPrivacy(bool keepSensitivePrivate) => client.put('$_base/pools/privacy', <String, Object>{'keepSensitivePrivate': keepSensitivePrivate});
  Future<Map<String, dynamic>> previewInvite(String link) => client.post('$_base/teams/invites/preview', <String, Object>{'link': link});
  Future<TeamSummary> redeemInvite(String link) async => TeamSummary(await client.post('$_base/teams/invites/redeem', <String, Object>{'link': link}));
  Future<String> createInvite({required String label, required List<String> permissions, int? expiresInHours, required bool singleUse}) async =>
      (await client.post('$_base/teams/invites', <String, Object?>{
            'label': label,
            'permissions': permissions,
            'expiresInHours': expiresInHours,
            'singleUse': singleUse,
          }))['link']
          as String;
  Future<TeamSummary> revokeInvite(String id) async => TeamSummary(await client.deleteJson('$_base/teams/invites/$id'));
  Future<TeamSummary> setMemberPermissions(String userId, List<String> permissions) async =>
      TeamSummary(await client.putJson('$_base/teams/members/$userId/permissions', <String, Object>{'permissions': permissions}));
  Future<TeamSummary> releaseMember(String userId) async => TeamSummary(await client.deleteJson('$_base/teams/members/$userId'));
  Future<TeamSummary> leaveTeam() async => TeamSummary(await client.post('$_base/teams/leave'));
  Future<List<Map<String, dynamic>>> teamAudit() async =>
      ((await client.get('$_base/admin/team-audit'))['events'] as List).map((item) => Map<String, dynamic>.from(item as Map)).toList();

  // ---- admin --------------------------------------------------------------------
  Future<List<AppUser>> users() async => _list(await client.get('$_base/admin/users'), 'users', AppUser.new);
  Future<Map<String, dynamic>> createUser({
    required String username,
    required String email,
    String displayName = '',
    bool isAdmin = false,
    String? password,
    String? teamPreset,
    List<String>? teamPermissions,
  }) =>
      client.post('$_base/admin/users', <String, Object>{
        'username': username,
        'email': email,
        if (displayName.isNotEmpty) 'displayName': displayName,
        'role': isAdmin ? 'admin' : 'user',
        if (password != null && password.isNotEmpty) 'password': password,
        if (teamPreset != null && teamPreset.isNotEmpty) 'teamPreset': teamPreset,
        if (teamPermissions != null && teamPermissions.isNotEmpty) 'teamPermissions': teamPermissions,
      });
  Future<Map<String, dynamic>> resetUserPassword(String id, {String? password, bool? mustChangePassword}) =>
      client.post('$_base/admin/users/$id/reset-password', <String, Object>{
        if (password != null && password.isNotEmpty) 'password': password,
        if (mustChangePassword != null) 'mustChangePassword': mustChangePassword,
      });
  Future<Map<String, dynamic>> createLoginLink(String id) => client.post('$_base/admin/users/$id/login-link', const <String, Object>{});
  Future<Map<String, dynamic>> redeemLoginLink(String token) => client.post('$_base/auth/login-link', <String, Object>{'token': token});
  Future<void> updateUser(String id, {bool? disabled, String? role}) =>
      client.patch('$_base/admin/users/$id', <String, Object>{if (disabled != null) 'disabled': disabled, if (role != null) 'role': role});
  Future<void> deleteUser(String id) => client.delete('$_base/admin/users/$id');
  Future<Map<String, dynamic>> adminSettings() => client.get('$_base/admin/settings');
  Future<Map<String, dynamic>> updateAdminSettings(Map<String, Object?> body) => client.patch('$_base/admin/settings', body);
  Future<Map<String, dynamic>> refreshMetadata() => client.post('$_base/admin/metadata/refresh');

  // ---- updates --------------------------------------------------------------
  Future<Map<String, dynamic>> updateStatus() => client.get('$_base/admin/update');
  Future<Map<String, dynamic>> checkForUpdate() => client.post('$_base/admin/update/check');
  Future<Map<String, dynamic>> startUpdate() => client.post('$_base/admin/update');
  Future<Map<String, dynamic>> setUpdateChannel(String channel) => client.putJson('$_base/admin/update/channel', <String, Object>{'channel': channel});

  static List<T> _list<T>(Map<String, dynamic> payload, String key, T Function(Map<String, dynamic>) build) =>
      (payload[key] as List? ?? const <Object>[]).map((item) => build(Map<String, dynamic>.from(item as Map))).toList();

  static Map<String, Object> _clean(Map<String, Object?> body) => <String, Object>{
    for (final entry in body.entries)
      if (entry.value != null) entry.key: entry.value!,
  };
}
