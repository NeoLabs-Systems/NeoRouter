import 'dart:convert';

import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:material_ui/material_ui.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart' show NeoAuthClient, NeoFestiveController, parseNeoFestiveEnabled;
import 'package:shared_preferences/shared_preferences.dart';

import 'src/auth/address_bar.dart';
import 'src/auth/auth_transport.dart';
import 'src/auth/qr_link.dart';
import 'src/auth/webauthn_client.dart';
import 'src/backend_client.dart';
import 'src/models.dart';
import 'src/router_api.dart';

enum AppPage { home, playground, models, providers, sandboxes, extensions, keys, activity, routing, groups, team, settings, admin, benchmarks, search, weather }

/// Former pages that are extensions now, by their old name, so bookmarks and
/// assistant links still land in the right panel.
const Map<String, String> movedPages = <String, String>{'mail': 'mail', 'processing': 'privacy_shield'};

/// The page a stored or linked name means.
AppPage? pageNamed(String? name) {
  if (movedPages.containsKey(name)) return AppPage.extensions;
  return AppPage.values.where((item) => item.name == name).firstOrNull;
}

/// What a team member needs to open a page in someone else's space. Pages
/// missing here are only ever shown in the user's own space.
const Map<AppPage, String> pagePermissions = <AppPage, String>{
  AppPage.home: 'activity.view',
  AppPage.benchmarks: 'providers.view',
  AppPage.activity: 'activity.view',
  AppPage.playground: 'playground.use',
  AppPage.models: 'providers.view',
  AppPage.providers: 'providers.view',
  AppPage.sandboxes: 'sandboxes.view',
  AppPage.keys: 'keys.view',
  AppPage.routing: 'routing.view',
  AppPage.groups: 'routing.view',
  AppPage.search: 'providers.view',
  AppPage.weather: 'providers.view',
};

/// Pages that exist only while an extension is on, by the extension's id.
const Map<AppPage, String> extensionPages = <AppPage, String>{
  AppPage.benchmarks: 'benchmarks',
  AppPage.weather: 'weather',
  AppPage.sandboxes: 'sandboxes',
};

/// Single root state object. Pages own their page-local data and talk to the
/// API through [api]; the controller holds session, navigation and prefs.
class NeoRouterController extends ChangeNotifier {
  NeoRouterController({BackendClient? client, WebAuthnClient? webAuthn})
    : client = client ?? BackendClient(),
      webAuthn = webAuthn ?? createWebAuthnClient();

  static const String _tokenKey = 'neorouter.session';
  static const String _themeKey = 'neorouter.theme';
  static const String _festiveKey = 'neorouter.festiveThemes';
  static const String _localeKey = 'neorouter.locale';
  static const String _spaceKey = 'neorouter.space';
  // The open page and each screen's tab, so a reload lands where you were.
  static const String _pageKey = 'neorouter.page';
  static const String _tabsKey = 'neorouter.tabs';
  SharedPreferences? _prefs;
  Map<String, String> _tabs = <String, String>{};

  late final NeoFestiveController festive = NeoFestiveController(
    onPersist: (enabled) async {
      final prefs = _prefs ?? await SharedPreferences.getInstance();
      _prefs = prefs;
      await prefs.setBool(_festiveKey, enabled);
    },
  )..addListener(notifyListeners);

  final BackendClient client;
  late final RouterApi api = RouterApi(client);
  late final NeoAuthClient auth = NeoAuthClient(neoAuthPost(client));
  final WebAuthnClient webAuthn;

  bool bootstrapping = true;
  bool loading = false;
  String? authError;

  /// The server's error code behind [authError], for wording of our own.
  String? authErrorCode;

  /// What the server offers on the sign-in screen; false until it answered.
  bool authOptionsLoaded = false;
  bool passwordResetAvailable = false;

  /// A scanned sign-in code waiting for this account to approve or decline it.
  QrApprovalLink? pendingQrApproval;

  /// The account of a passkey sign-in that also needs a 2FA code.
  String? _passkeyAccount;
  bool registrationOpen = false;
  bool bootstrapRegistration = false;
  AppUser? user;
  AppPage page = AppPage.home;
  ThemeMode themeMode = ThemeMode.system;
  Locale? locale;
  String? endpoint;

  /// The user's team state; null until loaded.
  TeamSummary? team;

  /// The extensions of the space that is shown; empty until loaded.
  ExtensionsState extensions = ExtensionsState.empty();

  /// An extension to open once the Extensions page shows (a link or the
  /// assistant asked for it).
  String? pendingExtension;

  /// The owner whose space is shown, or null for the user's own space.
  String? spaceOwnerId;

  /// The pool of the space that is shown (other NeoRouters sharing free
  /// capacity); null until loaded. Pool controls appear only while in one.
  PoolsSummary? pools;

  /// A pool invite link the app was opened with ("?pool=…"), joined from the
  /// Team page's pool tab after sign-in.
  String? pendingPoolInvite;

  /// An invite link the app was opened with ("?invite=…"), redeemed on the
  /// Team page after sign-in.
  String? pendingInvite;

  /// An app asking to connect ("?connect=" plus the request id, empty to type a
  /// code), answered on the connect screen after sign-in.
  String? pendingConnect;
  String? connectError;

  /// Result of a provider OAuth redirect (e.g. OpenRouter connect), read once
  /// from the URL the browser came back to: 'connected' or an error message.
  String? oauthStatus;
  String? oauthError;

  /// Set between the password step and the authenticator-code step.
  String? twoFactorChallenge;

  bool get hasUser => user != null;
  bool get awaitingTwoFactor => twoFactorChallenge != null || _passkeyAccount != null;

  bool get inSharedSpace => spaceOwnerId != null;
  TeamUser? get spaceOwner => inSharedSpace ? team?.owner : null;

  /// Whether the user may do [permission] in the space that is shown. In
  /// their own space they may do everything.
  bool can(String permission) => !inSharedSpace || (team?.grantedToMe.contains(permission) ?? false);

  bool canOpen(AppPage target) {
    final extension = extensionPages[target];
    if (extension != null && extensions.loaded && !extensionActive(extension)) return false;
    if (!inSharedSpace) return true;
    if (target == AppPage.settings) return true;
    // The server lists only the extensions a member was given the rights to.
    if (target == AppPage.extensions) return extensions.items.isNotEmpty;
    final needed = pagePermissions[target];
    return needed != null && can(needed);
  }

  bool get inPool => pools?.inPool ?? false;

  /// Pool settings belong to the space owner.
  bool get canManagePool => !inSharedSpace;

  Future<void> refreshPool() async {
    try {
      pools = await api.pools();
    } catch (_) {
      pools = null;
    }
    notifyListeners();
  }

  /// The quick switch (home and pool page): pause or resume giving and using in one pool.
  Future<void> setPoolPaused(String poolId, bool paused) async {
    pools = await api.setPoolPaused(poolId, paused);
    notifyListeners();
  }

  void updatePools(PoolsSummary next) {
    pools = next;
    notifyListeners();
  }

  /// "Created by" tags only matter once more than one person works in a space.
  bool get showCreators => inSharedSpace || (team?.members.isNotEmpty ?? false);

  Future<void> bootstrap() async {
    final prefs = await SharedPreferences.getInstance();
    _prefs = prefs;
    _tabs = _readTabs(prefs.getString(_tabsKey));
    themeMode = ThemeMode.values.firstWhere((mode) => mode.name == prefs.getString(_themeKey), orElse: () => ThemeMode.system);
    festive.hydrateEnabled(parseNeoFestiveEnabled(prefs.getBool(_festiveKey)));
    final savedLocale = prefs.getString(_localeKey);
    locale = savedLocale == null ? null : Locale(savedLocale);
    final token = prefs.getString(_tokenKey);
    if (token != null) {
      client.setToken(token);
      try {
        user = await api.me();
        _rememberBrowserSession();
        // Independent calls go out together: start-up waits for the slowest, not for all in a row.
        await Future.wait(<Future<void>>[_loadInfo(), _restoreSpace(prefs.getString(_spaceKey)).then((_) => refreshPool()), refreshAuthOptions()]);
      } on ApiException {
        client.setToken(null);
        await prefs.remove(_tokenKey);
      } catch (_) {
        // Server unreachable: keep the token, show the sign-in screen.
      }
    }
    if (user == null) {
      await _redeemLoginLinkIfPresent(prefs);
    }
    _restorePage(prefs.getString(_pageKey));
    _readOAuthResult();
    _readPageLink();
    _readInviteLink();
    _readPoolLink();
    _readConnectLink();
    pendingQrApproval = QrApprovalLink.from(Uri.base);
    if (user == null) await refreshAuthOptions();
    // A page a link opened is where a reload should land, too.
    if (user != null) prefs.setString(_pageKey, page.name);
    bootstrapping = false;
    notifyListeners();
  }

  Future<void> _redeemLoginLinkIfPresent(SharedPreferences prefs) async {
    final loginToken = Uri.base.queryParameters['login'];
    if (loginToken == null || loginToken.isEmpty) return;
    try {
      final result = await api.redeemLoginLink(loginToken);
      if (result['twoFactorRequired'] == true) {
        twoFactorChallenge = result['challenge'] as String?;
        return;
      }
      final session = result['session'] as Map<String, dynamic>?;
      final sessionToken = session?['token'] as String?;
      final userMap = result['user'] as Map<String, dynamic>?;
      if (sessionToken != null && userMap != null) {
        client.setToken(sessionToken);
        await prefs.setString(_tokenKey, sessionToken);
        user = AppUser(userMap);
        _rememberBrowserSession();
        if (!user!.mustChangePassword) {
          await Future.wait(<Future<void>>[_loadInfo(), _restoreSpace(prefs.getString(_spaceKey)).then((_) => refreshPool()), refreshAuthOptions()]);
        }
      }
    } catch (error) {
      authError = '$error';
    }
  }

  void _readOAuthResult() {
    final params = Uri.base.queryParameters;
    if (params['oauth'] == null) return;
    oauthStatus = params['oauth_status'];
    oauthError = params['oauth_error'];
    if (user != null) page = AppPage.providers;
  }

  /// "?page=keys" opens that page after sign-in, so pages can be bookmarked.
  void _readPageLink() {
    final name = Uri.base.queryParameters['page'];
    final match = pageNamed(name);
    if (match != null && user != null && canOpen(match)) page = match;
    // "?extension=mail" and a former page such as "?page=processing" open that
    // extension's panel.
    final extension = Uri.base.queryParameters['extension'] ?? movedPages[name];
    if (match == AppPage.extensions && extension != null) pendingExtension = extension;
  }

  void _readInviteLink() {
    final invite = Uri.base.queryParameters['invite'];
    if (invite == null || invite.isEmpty) return;
    pendingInvite = invite;
    if (user != null) _openInvite();
  }

  // "?join-pool=<invite link>" comes from the host's invite page; "?pool=<token>"
  // is an invite opened on this NeoRouter's own address (the host's server).
  void _readPoolLink() {
    final params = Uri.base.queryParameters;
    final forwarded = params['join-pool'];
    final token = params['pool'];
    if (forwarded != null && forwarded.isNotEmpty) {
      pendingPoolInvite = forwarded;
    } else if (token != null && token.isNotEmpty) {
      pendingPoolInvite = Uri.base.toString();
    } else {
      return;
    }
    if (user != null) _openPoolInvite();
  }

  void _openPoolInvite() {
    if (spaceOwnerId != null) _setSpace(null);
    page = AppPage.team;
  }

  void consumePoolInvite() {
    pendingPoolInvite = null;
  }

  void _readConnectLink() {
    final params = Uri.base.queryParameters;
    pendingConnect = params['connect'] ?? (params['connect_error'] != null ? '' : null);
    connectError = params['connect_error'];
  }

  void finishConnect() {
    pendingConnect = null;
    connectError = null;
    notifyListeners();
  }

  void _openInvite() {
    if (spaceOwnerId != null) _setSpace(null);
    page = AppPage.team;
  }

  void consumeInvite() {
    pendingInvite = null;
  }

  Future<void> refreshTeam() async {
    // The team summary always belongs to the user's own account.
    try {
      client.setSpace(null);
      team = await api.team();
    } catch (_) {
      team = null;
    } finally {
      client.setSpace(spaceOwnerId);
    }
    if (spaceOwnerId != null && team?.owner?.id != spaceOwnerId) _setSpace(null);
    notifyListeners();
  }

  Future<void> _restoreSpace(String? saved) async {
    await refreshTeam();
    if (saved != null && team?.owner?.id == saved) _setSpace(saved);
    await refreshExtensions();
    if (!canOpen(page)) page = _firstOpenPage();
  }

  /// Reloads the extensions of the space that is shown.
  Future<void> refreshExtensions() async {
    try {
      extensions = await api.extensions();
    } catch (_) {
      extensions = ExtensionsState.empty();
    }
    notifyListeners();
  }

  /// Takes the list an extension change answered with.
  void updateExtensions(ExtensionsState next) {
    extensions = next;
    notifyListeners();
  }

  /// Whether an extension is on for the space that is shown.
  bool extensionActive(String id) => extensions.isActive(id);

  /// Opens the Extensions page with one extension's panel.
  void openExtension(String id) {
    pendingExtension = id;
    go(AppPage.extensions);
  }

  void _setSpace(String? ownerId) {
    spaceOwnerId = ownerId;
    client.setSpace(ownerId);
    SharedPreferences.getInstance().then((prefs) => ownerId == null ? prefs.remove(_spaceKey) : prefs.setString(_spaceKey, ownerId));
  }

  /// Switches between the user's own space and the owner's space they are a
  /// member of. Pages reload because the shell keys them by space.
  Future<void> switchSpace(String? ownerId) async {
    await refreshTeam();
    _setSpace(ownerId != null && team?.owner?.id == ownerId ? ownerId : null);
    await refreshExtensions();
    if (!canOpen(page)) page = _firstOpenPage();
    await refreshPool();
    notifyListeners();
  }

  AppPage _firstOpenPage() => AppPage.values.where(canOpen).firstOrNull ?? AppPage.settings;

  void consumeOAuthResult() {
    oauthStatus = null;
    oauthError = null;
  }

  Future<void> refreshAuthOptions() async {
    try {
      final options = await api.authOptions();
      registrationOpen = options['registration'] == true;
      bootstrapRegistration = options['bootstrap'] == true;
      passwordResetAvailable = options['passwordReset'] == true;
      authOptionsLoaded = true;
    } catch (_) {
      registrationOpen = false;
      passwordResetAvailable = false;
      authOptionsLoaded = false;
    }
    notifyListeners();
  }

  void finishQrApproval() {
    pendingQrApproval = null;
    replaceAddress(QrApprovalLink.strip(Uri.base));
    notifyListeners();
  }

  Future<void> _loadInfo() async {
    try {
      endpoint = (await api.info())['endpoint'] as String?;
    } catch (_) {
      endpoint = null;
    }
  }

  /// Signs this screen in with an approved QR code.
  Future<bool> claimQrLogin(Future<Map<String, dynamic>> Function() claim) => _authAction(() async {
        await _completeSession(await claim());
      });

  Future<bool> signInWithPasskey(String account, {String? code}) => _authAction(() async {
        final request = await api.passkeyLoginOptions(account);
        final response = await webAuthn.getAssertion(Map<String, dynamic>.from(request['options'] as Map));
        try {
          await _completeSession(await api.passkeyLogin(request['challengeId'] as String, response, code));
          _passkeyAccount = null;
        } on ApiException catch (error) {
          if (error.code != 'TWO_FACTOR_REQUIRED') rethrow;
          _passkeyAccount = account;
        }
      });

  Future<void> _completeSession(Map<String, dynamic> result) async {
    final session = Map<String, dynamic>.from(result['session'] as Map);
    final token = session['token'] as String;
    client.setToken(token);
    (await SharedPreferences.getInstance()).setString(_tokenKey, token);
    user = AppUser(Map<String, dynamic>.from(result['user'] as Map));
    _rememberBrowserSession();
    page = AppPage.home;
    _setSpace(null);
    await Future.wait(<Future<void>>[_loadInfo(), refreshTeam().then((_) => Future.wait(<Future<void>>[refreshPool(), refreshExtensions()]))]);
    if (pendingInvite != null) _openInvite();
    if (pendingPoolInvite != null) _openPoolInvite();
  }

  Future<bool> login(String account, String password) => _authAction(() async {
        final result = await api.login(account, password);
        if (result['twoFactorRequired'] == true) {
          twoFactorChallenge = result['challenge'] as String;
          return;
        }
        await _completeSession(result);
      });

  Future<bool> completeTwoFactor(String code) {
    // A passkey challenge works once, so the code goes with a second ceremony.
    final passkey = _passkeyAccount;
    if (passkey != null) return signInWithPasskey(passkey, code: code);
    return _authAction(() async {
      await _completeSession(await api.loginTwoFactor(twoFactorChallenge!, code));
      twoFactorChallenge = null;
    });
  }

  void cancelTwoFactor() {
    twoFactorChallenge = null;
    _passkeyAccount = null;
    authError = null;
    authErrorCode = null;
    notifyListeners();
  }

  Future<bool> register(String username, String email, String password) => _authAction(() async {
        await _completeSession(await api.register(username, email, password));
      });

  Future<bool> _authAction(Future<void> Function() action) async {
    loading = true;
    authError = null;
    authErrorCode = null;
    notifyListeners();
    try {
      await action();
      return true;
    } on ApiException catch (error) {
      authError = error.message;
      authErrorCode = error.code;
      return false;
    } on WebAuthnException catch (error) {
      // Dismissing the browser's prompt is not an error.
      if (!error.cancelled) authError = error.message;
      return false;
    } catch (_) {
      authError = 'The server could not be reached.';
      return false;
    } finally {
      loading = false;
      notifyListeners();
    }
  }

  void showAuthError(String message) {
    authError = message;
    authErrorCode = null;
    notifyListeners();
  }

  /// Ends every session of this account, this one included. Throws when the
  /// server did not do it, so nobody is left believing the others are gone.
  Future<void> logoutEverywhere() async {
    await api.account.signOutEverywhere();
    await _clearSession();
  }

  Future<void> logout() async {
    try {
      await api.logout();
    } catch (_) {}
    await _clearSession();
  }

  /// Signed-in visitors of the landing page go straight to the app; the server
  /// learns this browser's session through a cookie only the landing page reads.
  /// Only for the web client served by this server itself.
  void _rememberBrowserSession() {
    if (kIsWeb && client.baseUrl.isEmpty) api.rememberBrowserSession().catchError((Object _) {});
  }

  Future<void> _clearSession() async {
    if (kIsWeb && client.baseUrl.isEmpty) api.forgetBrowserSession().catchError((Object _) {});
    client.setToken(null);
    (await SharedPreferences.getInstance()).remove(_tokenKey);
    user = null;
    team = null;
    pools = null;
    _setSpace(null);
    await refreshAuthOptions();
    notifyListeners();
  }

  void updateUser(AppUser next) {
    user = next;
    notifyListeners();
  }

  /// A connection to show when the Connections page opens ("Fix" on the home screen).
  String? _focusAccountId;

  void openConnection(String accountId) {
    _focusAccountId = accountId;
    go(AppPage.providers);
  }

  /// The connection to show, once: the Connections page takes it when it loads.
  String? takeFocusAccount() {
    final id = _focusAccountId;
    _focusAccountId = null;
    return id;
  }

  /// A provider definition to open the Add form for when the Connections page loads.
  String? _pendingAddProviderId;

  void openAddProvider(String definitionId) {
    _pendingAddProviderId = definitionId;
    go(AppPage.providers);
  }

  /// The provider definition to add, once: the Connections page takes it when it loads.
  String? takePendingAddProvider() {
    final id = _pendingAddProviderId;
    _pendingAddProviderId = null;
    return id;
  }

  void go(AppPage next) {
    page = canOpen(next) ? next : _firstOpenPage();
    _prefs?.setString(_pageKey, page.name);
    notifyListeners();
  }

  void _restorePage(String? name) {
    final match = pageNamed(name);
    if (match != null && user != null && canOpen(match)) page = match;
  }

  static Map<String, String> _readTabs(String? raw) {
    try {
      final value = raw == null ? null : jsonDecode(raw);
      if (value is Map) return value.map((key, item) => MapEntry('$key', '$item'));
    } catch (_) {
      // A broken value just means no remembered tabs.
    }
    return <String, String>{};
  }

  /// The tab a screen had open last time, or [fallback].
  T savedTab<T extends Enum>(String screen, List<T> values, T fallback) => values.where((item) => item.name == _tabs[screen]).firstOrNull ?? fallback;

  /// A remembered choice that is not a tab, such as the open pool.
  String? savedChoice(String screen) => _tabs[screen];

  /// Remembers a screen's tab or other choice (such as the open pool) for the next reload.
  void rememberChoice(String screen, Object? value) {
    final name = value is Enum ? value.name : value?.toString();
    if (name == null) {
      _tabs.remove(screen);
    } else {
      _tabs[screen] = name;
    }
    _prefs?.setString(_tabsKey, jsonEncode(_tabs));
  }

  Future<void> setThemeMode(ThemeMode mode) async {
    themeMode = mode;
    notifyListeners();
    (await SharedPreferences.getInstance()).setString(_themeKey, mode.name);
  }

  Future<void> setLocale(Locale? next) async {
    locale = next;
    notifyListeners();
    final prefs = await SharedPreferences.getInstance();
    if (next == null) {
      await prefs.remove(_localeKey);
    } else {
      await prefs.setString(_localeKey, next.languageCode);
    }
  }

  @override
  void dispose() {
    festive.dispose();
    super.dispose();
  }
}
