// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for German (`de`).
class AppL10nDe extends AppL10n {
  AppL10nDe([String locale = 'de']) : super(locale);

  @override
  String get appName => 'NeoRouter';

  @override
  String get brandTagline => 'KI-ROUTER';

  @override
  String get cancel => 'Abbrechen';

  @override
  String get save => 'Speichern';

  @override
  String get delete => 'Löschen';

  @override
  String get close => 'Schließen';

  @override
  String get create => 'Erstellen';

  @override
  String get edit => 'Bearbeiten';

  @override
  String get retry => 'Erneut versuchen';

  @override
  String get refresh => 'Aktualisieren';

  @override
  String get copy => 'Kopieren';

  @override
  String get copied => 'In die Zwischenablage kopiert.';

  @override
  String get saved => 'Gespeichert.';

  @override
  String get enabled => 'Aktiv';

  @override
  String get disabled => 'Deaktiviert';

  @override
  String get never => 'nie';

  @override
  String get unlimited => 'Unbegrenzt';

  @override
  String get search => 'Suchen';

  @override
  String get free => 'Gratis';

  @override
  String get paid => 'Bezahlt';

  @override
  String get unknown => 'Unbekannt';

  @override
  String get logout => 'Abmelden';

  @override
  String get serverUnreachable => 'Der Server ist nicht erreichbar.';

  @override
  String get groupOverview => 'Überblick';

  @override
  String get groupSetup => 'Einrichtung';

  @override
  String get groupRouting => 'Routing';

  @override
  String get navDashboard => 'Dashboard';

  @override
  String get navProviders => 'Verbindungen';

  @override
  String get navModels => 'Modelle';

  @override
  String get navKeys => 'API-Keys';

  @override
  String get navRouting => 'Smart Routing';

  @override
  String get navQuotas => 'Kontingente';

  @override
  String get navLogs => 'Request-Log';

  @override
  String get navPlayground => 'Playground';

  @override
  String get navSettings => 'Einstellungen';

  @override
  String get authWelcome => 'Willkommen zurück';

  @override
  String get authCreate => 'Konto erstellen';

  @override
  String get authBootstrapTitle => 'NeoRouter einrichten';

  @override
  String get authLoginSubtitle => 'Melden Sie sich an, um fortzufahren.';

  @override
  String get authRegisterSubtitle =>
      'Self-hosted. Ihre Provider-Keys bleiben auf Ihrem Server.';

  @override
  String get authBootstrapSubtitle => 'Das erste Konto wird Administrator.';

  @override
  String get username => 'Benutzername';

  @override
  String get usernameOrEmail => 'Benutzername oder E-Mail';

  @override
  String get email => 'E-Mail';

  @override
  String get password => 'Passwort';

  @override
  String get confirmPassword => 'Passwort bestätigen';

  @override
  String get signIn => 'Anmelden';

  @override
  String get createAccount => 'Konto erstellen';

  @override
  String get toRegister => 'Noch kein Konto? Registrieren';

  @override
  String get toLogin => 'Schon ein Konto? Anmelden';

  @override
  String get forgotPassword => 'Passwort vergessen?';

  @override
  String get forgotPasswordTitle => 'Passwort zurücksetzen';

  @override
  String get forgotPasswordDescription =>
      'Geben Sie Ihren Benutzernamen oder Ihre E-Mail ein. Wenn es das Konto gibt, schicken wir ihm einen Link für ein neues Passwort.';

  @override
  String get forgotPasswordMissing =>
      'Geben Sie Ihren Benutzernamen oder Ihre E-Mail ein.';

  @override
  String get forgotPasswordSubmit => 'Link senden';

  @override
  String get forgotPasswordSent =>
      'Wenn es das Konto gibt, ist ein Link unterwegs.';

  @override
  String get showPassword => 'Passwort anzeigen';

  @override
  String get hidePassword => 'Passwort verbergen';

  @override
  String get passwordRules =>
      'Mindestens 12 Zeichen. Ohne Ihren Namen oder Ihre E-Mail, gängige Wörter und Folgen wie 1234.';

  @override
  String get passkeySignIn => 'Mit Sicherheitsschlüssel anmelden';

  @override
  String get passkeysTitle => 'Sicherheitsschlüssel';

  @override
  String get passkeysHint =>
      'Melden Sie sich mit Fingerabdruck, Gesicht oder Sicherheitsschlüssel statt mit dem Passwort an.';

  @override
  String get passkeysUnsupported =>
      'Für neue Sicherheitsschlüssel braucht es einen passenden Browser über HTTPS oder auf localhost.';

  @override
  String get passkeyAdd => 'Sicherheitsschlüssel hinzufügen';

  @override
  String get passkeyName => 'Name';

  @override
  String get passkeyRename => 'Umbenennen';

  @override
  String get passkeyRemoveTitle => 'Sicherheitsschlüssel löschen';

  @override
  String passkeyRemoveConfirm(String name) {
    return 'Mit „$name“ kann man sich dann nicht mehr anmelden.';
  }

  @override
  String get passkeyNeverUsed => 'Noch nicht benutzt';

  @override
  String passkeyLastUsed(String date) {
    return 'Zuletzt benutzt am $date';
  }

  @override
  String get qrSignIn => 'Mit dem Handy anmelden';

  @override
  String get qrSignInHint =>
      'Mit einem Handy scannen, das bei diesem NeoRouter angemeldet ist, und dort bestätigen.';

  @override
  String qrSignInScanned(String device) {
    return 'Gescannt. Bestätigen Sie auf $device.';
  }

  @override
  String get qrSignInDeclined => 'Die Anmeldung wurde abgelehnt.';

  @override
  String get qrSignInNewCode => 'Neuer Code';

  @override
  String get qrShowCode => 'Code anzeigen';

  @override
  String get qrWaitingForCode => 'Code wird geholt…';

  @override
  String qrRefreshesIn(String seconds) {
    return 'Neuer Code in $seconds s';
  }

  @override
  String get orUsePassword => 'oder mit Passwort';

  @override
  String get qrApproveTitle => 'Dieses Gerät anmelden?';

  @override
  String qrApproveWarning(String username) {
    return 'Es bekommt vollen Zugriff auf Ihr Konto „$username“. Bestätigen Sie nur, wenn Sie das selbst gestartet haben.';
  }

  @override
  String get qrApproveAction => 'Bestätigen';

  @override
  String get qrApproveDone => 'Bestätigt. Das andere Gerät meldet sich an.';

  @override
  String get qrApproveDeclined => 'Abgelehnt. Es wurde nichts angemeldet.';

  @override
  String get logoutAll => 'Überall abmelden';

  @override
  String get logoutAllHint =>
      'Beendet alle Sitzungen Ihres Kontos, auch diese.';

  @override
  String get passwordsDontMatch => 'Die Passwörter stimmen nicht überein.';

  @override
  String get passwordTooShort =>
      'Verwenden Sie ein Passwort mit mindestens 12 Zeichen.';

  @override
  String get registrationClosed =>
      'Die Registrierung ist geschlossen. Bitten Sie einen Administrator, sie zu öffnen.';

  @override
  String get dashboardEyebrow => 'Überblick';

  @override
  String get dashboardTitle => 'Dashboard';

  @override
  String get dashboardDescription =>
      'Traffic, Kosten und Zustand über alle verbundenen Provider.';

  @override
  String get range24h => '24 Std.';

  @override
  String get range7d => '7 Tage';

  @override
  String get range30d => '30 Tage';

  @override
  String get statRequests => 'Anfragen heute';

  @override
  String get topModels => 'Top-Modelle';

  @override
  String requestsShort(String count) {
    return '$count Req.';
  }

  @override
  String get trafficTitle => 'Traffic';

  @override
  String get errorsTitle => 'Fehler';

  @override
  String get noTrafficTitle => 'Noch nichts zu sehen';

  @override
  String get noTrafficMessage =>
      'Sobald Ihre Apps Anfragen senden, sehen Sie hier wie viele, wie schnell und welche Modelle geantwortet haben.';

  @override
  String get endpointTitle => 'Ihr Endpoint';

  @override
  String get endpointHint =>
      'OpenAI-, Anthropic- und Responses-kompatibel. Authentifizierung mit einem Router-Key.';

  @override
  String get quickStartTitle => 'Los geht’s';

  @override
  String get quickStartProviders =>
      'Provider hinzufügen – der Key wird geprüft und alle Modelle importiert.';

  @override
  String get quickStartKeys =>
      'Router-Key mit Budget oder Nur-Gratis-Modus erstellen.';

  @override
  String get quickStartUse =>
      'Modell „auto“ oder „provider/modell“ aus jedem OpenAI- oder Anthropic-SDK verwenden.';

  @override
  String get homeAllGood => 'Alles läuft rund';

  @override
  String get homeNeedsAttention => 'Ein Provider braucht Ihre Aufmerksamkeit';

  @override
  String homeHealthyOf(String healthy, String total) {
    return '$healthy von $total Providern funktionieren';
  }

  @override
  String get homeOpenPlayground => 'Playground öffnen';

  @override
  String get homeProblemHint =>
      'Anfragen überspringen sie, bis das behoben ist.';

  @override
  String get homeFix => 'Beheben';

  @override
  String get homeAttentionTitle => 'Braucht Ihre Aufmerksamkeit';

  @override
  String get homeAttentionHint =>
      'Diese Verbindungen machen gerade Probleme. Anfragen laufen solange über die anderen.';

  @override
  String get homeAttentionOpen => 'Zu den Verbindungen';

  @override
  String get homeConnectTitle => 'App verbinden';

  @override
  String get homeConnectHint =>
      'Funktioniert mit jedem OpenAI- oder Anthropic-SDK. Fragen Sie nach „auto“ und NeoRouter wählt das Modell.';

  @override
  String homeKeyHint(String name, String prefix) {
    return 'Nutzen Sie einen Router-Key, z. B. $name ($prefix…).';
  }

  @override
  String get homeManage => 'Verwalten';

  @override
  String get homeRecent => 'Letzte Anfragen';

  @override
  String get homeAllActivity => 'Alle Aktivität';

  @override
  String get homeNoRequests =>
      'Noch keine Anfragen. Senden Sie Ihre erste Nachricht im Playground.';

  @override
  String homeQuotaLeft(String percent) {
    return '$percent % Kontingent übrig';
  }

  @override
  String homeResetsIn(String time) {
    return 'zurück in $time';
  }

  @override
  String get homeOk => 'OK';

  @override
  String get homeRetried => 'Wiederholt';

  @override
  String get providersEyebrow => 'Einrichtung';

  @override
  String get providersTitle => 'Verbindungen';

  @override
  String get providersDescription =>
      'Verbinden Sie einen Anbieter einmal. NeoRouter prüft den Key, speichert ihn verschlüsselt und nutzt ihn für alles, was der Anbieter bietet.';

  @override
  String get addProvider => 'Verbindung hinzufügen';

  @override
  String get chooseProvider => 'Verbindung hinzufügen';

  @override
  String get searchProviders => 'Provider suchen…';

  @override
  String get categoryFree => 'Gratis nutzbar';

  @override
  String get categoryAggregator => 'Aggregatoren';

  @override
  String get categoryPaid => 'Bezahl-APIs';

  @override
  String get categoryLocal => 'Lokal';

  @override
  String get categoryCustom => 'Eigene Endpoints';

  @override
  String get categorySearch => 'Websuche';

  @override
  String get categoryPlan => 'Abos';

  @override
  String get kindFree => 'Gratis-Modelle';

  @override
  String get kindFreeHint => 'Kosten nie etwas.';

  @override
  String get kindPlan => 'Vorausbezahlte Pläne';

  @override
  String get kindPlanHint =>
      'Nutzen das Kontingent von Plänen, die Sie schon bezahlen, z. B. ChatGPT.';

  @override
  String get kindPaid => 'Bezahl-Modelle';

  @override
  String get kindPaidHint =>
      'Werden nach Verbrauch abgerechnet, innerhalb des Ausgabenlimits unten.';

  @override
  String get kindFreeShort => 'Gratis';

  @override
  String get kindPlanShort => 'Pläne';

  @override
  String get kindPaidShort => 'Bezahlt';

  @override
  String get pickOneKind => 'Wählen Sie mindestens eine Art von Modellen.';

  @override
  String get spendingLimitPer => 'pro';

  @override
  String get budgetFallsBack =>
      'Leer heißt kein Limit. Ist es aufgebraucht, macht der Key mit Gratis-Modellen und Plänen weiter.';

  @override
  String get budgetStops =>
      'Leer heißt kein Limit. Ist es aufgebraucht, stoppt der Key bis zum Reset.';

  @override
  String get chatgptSignIn => 'Mit ChatGPT anmelden';

  @override
  String get chatgptSignInAgain => 'Neu anmelden';

  @override
  String get chatgptSignInHint =>
      'NeoRouter zeigt einen Code. Geben Sie ihn auf der OpenAI-Seite mit dem Konto ein, das Ihren ChatGPT-Plan hat.';

  @override
  String get chatgptEnterCode => 'Geben Sie diesen Code bei OpenAI ein';

  @override
  String get chatgptOpenPage => 'OpenAI-Seite öffnen';

  @override
  String get chatgptWaiting => 'Warten auf Ihre Bestätigung…';

  @override
  String get chatgptExpired => 'Der Code ist abgelaufen. Starten Sie neu.';

  @override
  String get chatgptConnected => 'ChatGPT verbunden';

  @override
  String get nousSignIn => 'Mit Nous Portal anmelden';

  @override
  String get nousSignInAgain => 'Neu anmelden';

  @override
  String get nousSignInHint =>
      'NeoRouter zeigt einen Code. Geben Sie ihn im Nous Portal ein, damit es Ihr Abo und Ihre Credits nutzen darf.';

  @override
  String get nousEnterCode => 'Geben Sie diesen Code im Nous Portal ein';

  @override
  String get nousOpenPage => 'Nous Portal öffnen';

  @override
  String get nousWaiting => 'Warten auf Ihre Bestätigung…';

  @override
  String get nousExpired => 'Der Code ist abgelaufen. Starten Sie neu.';

  @override
  String get nousConnected => 'Nous Portal verbunden';

  @override
  String nousSignedInAs(String email) {
    return 'Angemeldet als $email';
  }

  @override
  String get apiKey => 'API-Key';

  @override
  String get apiKeyOptional => 'API-Key (optional)';

  @override
  String get apiKeyKeep =>
      'API-Key (leer lassen, um den aktuellen zu behalten)';

  @override
  String secretKeep(String name) {
    return '$name (leer lassen, um den aktuellen Wert zu behalten)';
  }

  @override
  String get baseUrl => 'Base-URL';

  @override
  String get displayNameLabel => 'Anzeigename';

  @override
  String get slugLabel => 'Name in Modell-IDs';

  @override
  String slugHint(String slug) {
    return 'Modelle heißen dann $slug/<modell>.';
  }

  @override
  String get billingMode => 'Abrechnung';

  @override
  String get billingFree => 'Gratis-Kontingent – keine Zahlungsmethode';

  @override
  String get billingPaid => 'Bezahlter Account';

  @override
  String get billingFreeWarning =>
      'Wählen Sie den Gratis-Tarif nur, wenn bei diesem Anbieter keine Zahlungsmethode hinterlegt ist. NeoRouter prüft das, wo möglich.';

  @override
  String get billingAlwaysFreeNote =>
      'Einige Modelle dieses Providers sind unabhängig von der Abrechnung immer gratis.';

  @override
  String get getKey => 'Key holen';

  @override
  String get checkAndAdd => 'Verbinden';

  @override
  String providerAdded(String count) {
    return 'Key geprüft – $count Modelle importiert.';
  }

  @override
  String providerAddedUnverified(String message) {
    return 'Gespeichert. Der Key konnte noch nicht geprüft werden: $message';
  }

  @override
  String get statusHealthy => 'Funktioniert';

  @override
  String get statusInvalid => 'Key abgelehnt';

  @override
  String get statusError => 'Nicht erreichbar';

  @override
  String get statusUnknown => 'Nicht geprüft';

  @override
  String get statusDisabled => 'Deaktiviert';

  @override
  String modelsCount(String count) {
    return '$count gewählt';
  }

  @override
  String get revalidate => 'Key prüfen';

  @override
  String get syncModels => 'Modelle aktualisieren';

  @override
  String get probeQuota => 'Guthaben prüfen';

  @override
  String get markFixed => 'Als repariert markieren';

  @override
  String get markFixedDone =>
      'Neuer Anfang: NeoRouter hat die Pausen und aufgebrauchten Limits vergessen, die Limits neu gelesen und versucht diese Verbindung wieder.';

  @override
  String markFixedStillFailing(String message) {
    return 'Neuer Anfang, aber die Schlüsselprüfung meldet: $message';
  }

  @override
  String get removeProvider => 'Verbindung entfernen';

  @override
  String removeProviderConfirm(String name) {
    return '$name entfernen? Seine Modelle werden nicht mehr genutzt. Sie können die Verbindung jederzeit neu hinzufügen.';
  }

  @override
  String get editProvider => 'Bearbeiten';

  @override
  String lastChecked(String time) {
    return 'Geprüft $time';
  }

  @override
  String syncedModels(String count) {
    return '$count Modelle synchronisiert.';
  }

  @override
  String get noProvidersTitle => 'Noch keine Verbindungen';

  @override
  String get noProvidersMessage =>
      'Verbinden Sie einen KI-Anbieter und NeoRouter importiert alle seine Modelle.';

  @override
  String quotaProbeResult(String metric, String remaining) {
    return '$metric: $remaining';
  }

  @override
  String get quotaProbeEmpty => 'Dieser Provider meldet kein Guthaben.';

  @override
  String get modelsEyebrow => 'Katalog';

  @override
  String get modelsTitle => 'Modelle und Routings';

  @override
  String get modelsDescription =>
      'Alles, was Ihre Verbindungen anbieten. NeoRouter lernt, wie klug, schnell und zuverlässig jedes Modell ist, und wählt das beste für Sie.';

  @override
  String get searchModels => 'Modelle suchen…';

  @override
  String get pickerFullCatalog => 'Gesamten Katalog anzeigen';

  @override
  String get pickerPin => 'An Kurzliste anheften';

  @override
  String get pickerUnpin => 'Aus Kurzliste lösen';

  @override
  String get filterAll => 'Alle';

  @override
  String get filterFree => 'Gratis';

  @override
  String get filterEnabled => 'Aktiv';

  @override
  String get filterTools => 'Tools';

  @override
  String get filterVision => 'Vision';

  @override
  String get filterIssues => 'Probleme';

  @override
  String get intelligence => 'Klug';

  @override
  String get speed => 'Schnell';

  @override
  String get reliability => 'Zuverlässig';

  @override
  String get cost => 'Günstig';

  @override
  String get price => 'Preis';

  @override
  String pricePerMillion(String input, String output) {
    return '$input / $output pro 1 Mio. Tokens';
  }

  @override
  String get priceUnknown => 'Preis unbekannt';

  @override
  String contextWindow(String tokens) {
    return '$tokens Kontext';
  }

  @override
  String get tools => 'Tools';

  @override
  String get vision => 'Vision';

  @override
  String get reasoning => 'Reasoning';

  @override
  String get freeReasonManualFree => 'Von Ihnen als gratis markiert';

  @override
  String get freeReasonManualPaid => 'Von Ihnen als bezahlt markiert';

  @override
  String get freeReasonProviderFreeModel => 'Gratis-Modell dieses Providers';

  @override
  String get freeReasonListedZeroPrice => 'Provider listet Preis 0';

  @override
  String get freeReasonFreeTierAccount => 'Gratis-Account';

  @override
  String get freeReasonPaid => 'Bezahlt';

  @override
  String get freeReasonPriceUnknown =>
      'Preis unbekannt – zählt nicht als gratis';

  @override
  String get freeReasonBilledObserved =>
      'Kostenpflichtig: der Provider hat dafür etwas berechnet';

  @override
  String get freeReasonNoFreeTier =>
      'Kostenpflichtig: kein Gratis-Kontingent auf diesem Konto';

  @override
  String get freeReasonNotInFreeTier =>
      'Kostenpflichtig: nicht im Gratis-Tarif enthalten';

  @override
  String get freeReasonBillingActive =>
      'Kostenpflichtig: Abrechnung auf diesem Konto aktiv';

  @override
  String get freeReasonBillingUnverified =>
      'Nicht gratis, bis der Gratis-Tarif bestätigt ist';

  @override
  String get billingVerifiedFree => 'Gratis-Tarif bestätigt';

  @override
  String get billingDetectedPaid => 'Abrechnung aktiv';

  @override
  String get billingUnverified => 'Gratis-Tarif unbestätigt';

  @override
  String get modelSettings => 'Modell-Einstellungen';

  @override
  String get overrideFree => 'Gratis oder bezahlt';

  @override
  String get overrideAuto => 'Automatisch';

  @override
  String get overrideForceFree => 'Immer gratis';

  @override
  String get overrideForcePaid => 'Immer bezahlt';

  @override
  String get inputPrice => 'Input USD / 1 Mio.';

  @override
  String get outputPrice => 'Output USD / 1 Mio.';

  @override
  String get intelligenceOverride =>
      'Intelligenz überschreiben (0–1, leer = automatisch)';

  @override
  String intelligenceSource(String source) {
    return 'Quelle: $source';
  }

  @override
  String get resetHealth => 'Zustand zurücksetzen';

  @override
  String get healthReset => 'Strafpunkte und Cooldowns zurückgesetzt.';

  @override
  String get enableAll => 'Alle einschalten';

  @override
  String get disableAll => 'Alle ausschalten';

  @override
  String get enableFreeOnly => 'Nur Gratis-Modelle nutzen';

  @override
  String measured(String latency, String tps, String samples) {
    return '$latency · $tps Tokens/s · $samples Anfragen';
  }

  @override
  String get notMeasured => 'Noch nicht genutzt';

  @override
  String penaltyLabel(String value) {
    return 'Strafpunkte $value';
  }

  @override
  String unavailableUntil(String reason, String time) {
    return '$reason bis $time';
  }

  @override
  String get noModelsTitle => 'Keine Modelle gefunden';

  @override
  String get noModelsMessage =>
      'Probieren Sie einen anderen Filter oder verbinden Sie einen weiteren Anbieter.';

  @override
  String modelsShown(String count) {
    return '$count Modelle';
  }

  @override
  String get keysEyebrow => 'Zugriff';

  @override
  String get keysTitle => 'API-Keys';

  @override
  String get keysDescription =>
      'Mit Keys nutzen Ihre Apps NeoRouter. Legen Sie pro Key fest, ob er bezahlte Modelle nutzen darf und wie viel er ausgeben darf.';

  @override
  String get createKey => 'Key erstellen';

  @override
  String get editKey => 'Key bearbeiten';

  @override
  String get keyName => 'Name';

  @override
  String get keyMode => 'Modellzugriff';

  @override
  String get budget => 'Limit in USD (leer = kein Limit)';

  @override
  String get budgetPeriod => 'Budget-Zeitraum';

  @override
  String get periodTotal => 'einmalig';

  @override
  String get periodMonthly => 'Monat';

  @override
  String get periodDaily => 'Tag';

  @override
  String get budgetResets => 'Budget gilt';

  @override
  String get budgetResetsHint =>
      'Ein einmaliges Budget füllt sich nicht wieder auf.';

  @override
  String get paceAhead => 'Viel übrig: bessere Modelle sind erlaubt';

  @override
  String get paceOnTrack => 'Im Plan für den Zeitraum';

  @override
  String paceTight(String forecast) {
    return 'Bei diesem Tempo etwa $forecast bis zum Reset: NeoRouter bevorzugt günstigere Modelle';
  }

  @override
  String get paceOver => 'Bis zum Reset aufgebraucht';

  @override
  String get rpmLimit => 'Requests pro Minute (leer = unbegrenzt)';

  @override
  String get allowedModels =>
      'Erlaubte Modelle und Routings – eines pro Zeile, * als Platzhalter (leer = alle)';

  @override
  String get defaultProfile => 'Routing-Stil für „auto“';

  @override
  String get keySecretTitle => 'Kopieren Sie Ihren neuen Key';

  @override
  String get keySecretBody =>
      'Aus Sicherheitsgründen wird er nur einmal angezeigt. Fügen Sie ihn in Ihrer App dort ein, wo nach einem API-Key gefragt wird.';

  @override
  String get revoke => 'Widerrufen';

  @override
  String revokeConfirm(String name) {
    return '$name widerrufen? Apps, die ihn nutzen, funktionieren sofort nicht mehr.';
  }

  @override
  String get revoked => 'Widerrufen';

  @override
  String spentOf(String spent, String budget) {
    return '$spent von $budget ausgegeben';
  }

  @override
  String spentNoBudget(String spent) {
    return '$spent ausgegeben';
  }

  @override
  String resetsAt(String time) {
    return 'zurückgesetzt $time';
  }

  @override
  String lastUsed(String time) {
    return 'Zuletzt genutzt $time';
  }

  @override
  String get noKeysTitle => 'Noch keine API-Keys';

  @override
  String get noKeysMessage =>
      'Erstellen Sie einen Key und fügen Sie ihn in jede App ein, die mit OpenAI oder Claude funktioniert.';

  @override
  String deleteKeyConfirm(String name) {
    return '$name endgültig löschen?';
  }

  @override
  String get routingEyebrow => 'Auto-Router';

  @override
  String get routingDescription =>
      'Fragt eine App nach „auto“, wählt NeoRouter für jede Anfrage das Modell. Bestimmen Sie, was Ihnen am wichtigsten ist.';

  @override
  String get presetBalanced => 'Ausgewogen';

  @override
  String get presetFast => 'Am schnellsten';

  @override
  String get presetSmart => 'Am klügsten';

  @override
  String get presetCustom => 'Mein Stil';

  @override
  String get presetSlider => 'Profil';

  @override
  String get weights => 'Gewichtung';

  @override
  String get constraints => 'Bedingungen';

  @override
  String get customProfiles => 'Eigene Profile';

  @override
  String get profileName => 'Name';

  @override
  String get saveProfile => 'Als Profil speichern';

  @override
  String get updateProfile => 'Profil aktualisieren';

  @override
  String profileUsage(String id) {
    return 'Nutzen Sie es als Modell „auto:$id“ oder als Standard eines Keys.';
  }

  @override
  String get previewTitle => 'Gerade würde es wählen';

  @override
  String previewHint(String style) {
    return 'Welche Modelle „$style“ gerade wählen würde – es wird nichts gesendet.';
  }

  @override
  String get previewPrompt => 'Test-Prompt';

  @override
  String get previewFreeOnly => 'Nur Gratis-Modelle';

  @override
  String get previewTools => 'Braucht Tools';

  @override
  String get previewVision => 'Braucht Vision';

  @override
  String get runPreview => 'Prüfen';

  @override
  String get score => 'Score';

  @override
  String excluded(String reason) {
    return 'Ausgeschlossen: $reason';
  }

  @override
  String get reasonNotFree => 'nicht gratis';

  @override
  String get reasonNoTools => 'keine Tools';

  @override
  String get reasonNoVision => 'kein Vision';

  @override
  String get reasonContext => 'Kontext zu klein';

  @override
  String get reasonCooldown => 'im Cooldown';

  @override
  String get reasonCircuit => 'nach Fehlern pausiert';

  @override
  String get reasonRateLimited => 'Rate-Limit';

  @override
  String get reasonQuota => 'Kontingent aufgebraucht';

  @override
  String get reasonBudget => 'über Budget';

  @override
  String get reasonPriceUnknown => 'Preis unbekannt';

  @override
  String get reasonDisabled => 'deaktiviert';

  @override
  String get reasonAccount => 'Provider nicht verfügbar';

  @override
  String get reasonAuth => 'Key abgelehnt';

  @override
  String get reasonNotAvailable => 'nicht verfügbar';

  @override
  String get reasonPayment => 'Zahlung erforderlich';

  @override
  String get reasonNoFreeQuota => 'kein Gratis-Kontingent auf diesem Account';

  @override
  String get quotasEyebrow => 'Limits';

  @override
  String get quotasTitle => 'Kontingente';

  @override
  String get quotasDescription =>
      'Verbrauch gegenüber den Limits jedes Providers. Limits stammen aus Provider-Headern, dokumentierten Free-Tiers oder werden aus Fehlern gelernt.';

  @override
  String get sharedLimits => 'Gemeinsame Account-Limits';

  @override
  String get perModelLimits => 'Pro Modell';

  @override
  String get metricRpm => 'Anfragen pro Minute';

  @override
  String get metricRpd => 'Anfragen pro Tag';

  @override
  String get metricTpm => 'Tokens pro Minute';

  @override
  String get metricTpd => 'Tokens pro Tag';

  @override
  String usedOf(String used, String limit) {
    return '$used von $limit';
  }

  @override
  String get sourceHeader => 'vom Provider';

  @override
  String get sourceCurated => 'dokumentiert';

  @override
  String get sourceLearned => 'gelernt';

  @override
  String get sourceManual => 'manuell';

  @override
  String get sourceError => 'beobachtet';

  @override
  String get balance => 'Guthaben';

  @override
  String get noQuotaData =>
      'Noch keine Limits bekannt. Sie erscheinen nach den ersten Anfragen.';

  @override
  String onlyFreeModels(String count) {
    return 'Gratis-Modelle ohne bekannte Limits: $count';
  }

  @override
  String get logsEyebrow => 'Einblicke';

  @override
  String get logsTitle => 'Request-Log';

  @override
  String get logsDescription =>
      'Nur Metadaten – Prompts und Antworten werden nie gespeichert.';

  @override
  String get filterErrors => 'Fehler';

  @override
  String get filterSuccess => 'Erfolgreich';

  @override
  String get fallbackTrail => 'Fallback-Verlauf';

  @override
  String attempts(String count) {
    return '$count Versuche';
  }

  @override
  String tokensInOut(String input, String output) {
    return '$input → $output Tokens';
  }

  @override
  String ttft(String value) {
    return 'TTFT $value';
  }

  @override
  String get noLogsTitle => 'Noch keine Requests';

  @override
  String get noLogsMessage =>
      'Requests erscheinen hier, sobald Ihre Apps den Endpoint aufrufen.';

  @override
  String get playgroundEyebrow => 'Test';

  @override
  String get playgroundTitle => 'Playground';

  @override
  String get playgroundDescription =>
      'Chatten Sie über den echten Router mit einem Ihrer Keys.';

  @override
  String get selectKey => 'API-Key';

  @override
  String get modelField => 'Modell (auto, auto:fast, provider/modell)';

  @override
  String get systemPrompt => 'System-Prompt (optional)';

  @override
  String get messageHint => 'Nachricht an NeoRouter…';

  @override
  String get send => 'Senden';

  @override
  String get clearChat => 'Leeren';

  @override
  String routedTo(String model, String latency) {
    return '$model · $latency';
  }

  @override
  String get playgroundNeedsKey =>
      'Erstellen Sie zuerst einen API-Key – der Playground nutzt ihn genau wie Ihre Apps.';

  @override
  String get settingsTitle => 'Einstellungen';

  @override
  String get settingsScopeYou => 'Sie';

  @override
  String get settingsScopeServer => 'Dieser Server';

  @override
  String get settingsAccountDescription =>
      'Ihr Name, Ihre E-Mail und Ihr Passwort.';

  @override
  String get settingsAppearanceDescription =>
      'Design und Sprache dieses Dashboards.';

  @override
  String get settingsUsage => 'Nutzung';

  @override
  String get settingsUsageDescription =>
      'Gratis- und Abo-Limits gleichmäßig verteilen, bis sie zurückgesetzt werden.';

  @override
  String get smoothTitle => 'Gleichmäßig verteilen';

  @override
  String get smoothHint =>
      'Gratis- und gemessene Abo-Kontingente folgen beobachteten Restmengen, Reset-Zeiten und Ihrem erlernten Bedarf. Müssen alle passenden Quellen Kontingent sparen, warten Anfragen oder erhalten eine Wiederholungszeit.';

  @override
  String get smoothSwitch => 'Limits bis zum Zurücksetzen verteilen';

  @override
  String get smoothOn =>
      'An. Limits werden über ihren ganzen Zeitraum verteilt.';

  @override
  String get smoothOff =>
      'Aus. Anfragen nutzen Limits so schnell, wie sie kommen.';

  @override
  String get smoothLearning =>
      'NeoRouter lernt noch, wie Sie es nutzen. Das schaltet sich frei, sobald genug Daten da sind.';

  @override
  String get smoothPausedLearning =>
      'An, aber pausiert, bis wieder genug Daten da sind.';

  @override
  String get smoothHomeNote =>
      'Limits werden bis zum Zurücksetzen verteilt. Keys mit hoher Priorität werden nicht gebremst.';

  @override
  String get smoothStatusActive => 'Aktiv';

  @override
  String get smoothStatusOff => 'Aus';

  @override
  String get smoothStatusLearning => 'Lernt noch';

  @override
  String get smoothNeedDays => 'Tage Verlauf';

  @override
  String get smoothNeedActiveDays => 'Tage mit Anfragen (letzte 14)';

  @override
  String get smoothNeedRequests => 'Beantwortete Anfragen (letzte 14 Tage)';

  @override
  String get smoothNeedCoverage =>
      'Gratis- und Abo-Anfragen über Verbindungen mit bekannten Limits (letzte 7 Tage)';

  @override
  String smoothProgress(String have, String need) {
    return '$have von $need';
  }

  @override
  String get smoothHowTitle => 'So funktioniert es';

  @override
  String get smoothHowDaily =>
      'Tageslimits: Restmenge und echte Reset-Zeit berücksichtigen und Kapazität für Ihre üblichen Nutzungszeiten reservieren. Token-Schätzungen enthalten erlernte Ausgabelängen.';

  @override
  String get smoothHowPlans =>
      'Gemessene Abos: Verbrauch pro Anfrage lernen und zwischen Anbieter-Updates reservieren. Bezahlte Parallel-Slots haben kein zu verteilendes Kontingent.';

  @override
  String get smoothHowPriority =>
      'Keys mit hoher Priorität umgehen die Verteilung. Modelle mit Abrechnung pro Nutzung und Flatrate-Slots bleiben unbeeinflusst; Anbieter-Limits und Key-Budgets gelten weiterhin.';

  @override
  String get caIntro =>
      'Wählen Sie Ihre App, und NeoRouter zeigt Ihnen genau, was Sie einfügen müssen, und prüft dann, ob es klappt.';

  @override
  String get caStepApp => 'App';

  @override
  String get caStepPlace => 'Wo sie läuft';

  @override
  String get caStepSetup => 'Einrichten';

  @override
  String get caSearch => 'Apps suchen';

  @override
  String get caGroupAll => 'Alle';

  @override
  String get caGroupCoding => 'Coding';

  @override
  String get caGroupChat => 'Chat';

  @override
  String get caGroupAutomation => 'Automatisierung';

  @override
  String get caGroupDeveloper => 'Eigener Code';

  @override
  String get caNoApps =>
      'Keine App passt. „Other app (OpenAI-compatible)“ funktioniert mit fast jeder App.';

  @override
  String caWhereTitle(String app) {
    return 'Wo läuft $app?';
  }

  @override
  String get caPlaceLocal => 'Auf diesem Computer';

  @override
  String get caPlaceLocalHint =>
      'Auf demselben Computer installiert wie NeoRouter.';

  @override
  String get caPlaceDocker => 'In Docker auf diesem Computer';

  @override
  String get caPlaceDockerHint =>
      'In einem Container auf demselben Computer wie NeoRouter.';

  @override
  String get caPlaceNetwork => 'Auf einem anderen Gerät zu Hause';

  @override
  String get caPlaceNetworkHint =>
      'Ein anderer Computer, ein Handy oder ein Server im selben Netzwerk.';

  @override
  String get caPlaceInternet => 'Irgendwo im Internet';

  @override
  String get caPlaceInternetHint =>
      'Ein Cloud-Dienst oder eine App, die über eigene Server anfragt.';

  @override
  String get caUsual => 'Üblich für diese App';

  @override
  String get caReachable => 'Funktioniert';

  @override
  String get caNotReachable => 'Noch nicht erreichbar';

  @override
  String caCloudOnly(String app) {
    return '$app schickt Anfragen über eigene Server, darum funktioniert nur eine Internetadresse.';
  }

  @override
  String get caOpenTitle => 'NeoRouter lässt nur diesen Computer herein';

  @override
  String get caOpenHint =>
      'Container und andere Geräte erreichen es noch nicht. Wenn Sie es öffnen, kommen sie herein; jede Anfrage braucht weiterhin einen NeoRouter-Key.';

  @override
  String get caOpenButton => 'Container und Geräte hereinlassen';

  @override
  String get caOpenAskAdmin =>
      'Bitten Sie einen Admin dieses NeoRouters, Container und Geräte hereinzulassen (Einstellungen → Apps verbinden).';

  @override
  String get caRestarting => 'NeoRouter startet neu, um das zu übernehmen …';

  @override
  String get caRestartBack =>
      'Fertig: Container und Geräte erreichen NeoRouter jetzt.';

  @override
  String get caRestartManual =>
      'Gespeichert. Starten Sie NeoRouter einmal neu, um es zu übernehmen:';

  @override
  String get caPublicUrlHint =>
      'NeoRouter hat noch keine Internetadresse. Stellen Sie es hinter eine Domain (zum Beispiel mit einem Reverse Proxy oder Tunnel) und setzen Sie NEOROUTER_PUBLIC_URL darauf.';

  @override
  String get caDockerLinuxHint =>
      'Unter Linux braucht der Container der App zusätzlich das hier, damit die Adresse funktioniert:';

  @override
  String get caNoLanAddress =>
      'Auf diesem Computer wurde keine Netzwerkadresse gefunden.';

  @override
  String get caContinue => 'Weiter';

  @override
  String get caBack => 'Zurück';

  @override
  String caKeyTitle(String app) {
    return 'Key für $app';
  }

  @override
  String caKeyCreate(String app) {
    return 'Key für $app erstellen';
  }

  @override
  String get caKeyCreateHint =>
      'Ein eigener Key, damit Sie seine Nutzung sehen und ihn einzeln abschalten können.';

  @override
  String get caKeyCreated =>
      'Erstellt. Er wird nur jetzt angezeigt und ist unten schon eingetragen.';

  @override
  String get caKeyExisting => 'Einen vorhandenen Key nutzen';

  @override
  String get caKeyExistingHint =>
      'Setzen Sie Ihren nrt_-Key unten dort ein, wo nrt_… steht.';

  @override
  String get caModelTitle => 'Modell';

  @override
  String get caModelAuto =>
      'auto: NeoRouter wählt für jede Anfrage das beste Modell';

  @override
  String get caModelChange => 'Ändern';

  @override
  String get caModelAutoRoute => 'Automatisch';

  @override
  String caInApp(String app) {
    return 'In $app';
  }

  @override
  String get caDownload => 'Herunterladen';

  @override
  String caWaiting(String app) {
    return 'Warten auf die erste Anfrage von $app …';
  }

  @override
  String caWaitingHint(String app) {
    return 'Senden Sie in $app eine Nachricht; das hier aktualisiert sich von selbst.';
  }

  @override
  String caConnected(String app) {
    return '$app ist verbunden';
  }

  @override
  String caConnectedDetail(String model, String time) {
    return 'Letzte Antwort von $model$time.';
  }

  @override
  String caSeen(String app) {
    return '$app hat NeoRouter erreicht';
  }

  @override
  String caSeenHint(String app) {
    return 'Der Key funktioniert. Senden Sie in $app eine Nachricht, um eine echte Antwort zu testen.';
  }

  @override
  String caFailed(String app) {
    return '$app kommt durch, aber die Anfrage schlug fehl';
  }

  @override
  String caUnknownModel(String app, String model) {
    return '$app hat nach dem Modell „$model“ gefragt, das es hier nicht gibt.';
  }

  @override
  String caDidYouMean(String app) {
    return 'Meinten Sie eines davon? Kopieren Sie es in $app oder nehmen Sie „auto“.';
  }

  @override
  String get caNothingYet => 'Noch nichts angekommen. Prüfen Sie, ob:';

  @override
  String get caCheckAddress => 'die Adresse genau die von oben ist, mit /v1';

  @override
  String get caCheckKey =>
      'der Key vollständig kopiert wurde (er beginnt mit nrt_)';

  @override
  String caCheckDocker(String app) {
    return 'Sie „In Docker auf diesem Computer“ gewählt haben, falls $app in Docker läuft';
  }

  @override
  String get caAnother => 'Weitere App verbinden';

  @override
  String get settingsConnectDescription =>
      'Jede App Schritt für Schritt verbinden, mit Prüfung, ob es klappt.';

  @override
  String get settingsServerDescription =>
      'Registrierung, Personen und Modell-Metadaten. Nur Admins sehen diese Seite.';

  @override
  String get settingsAppliesInstantly => 'Änderungen gelten sofort';

  @override
  String get serverTitle => 'Server';

  @override
  String get profileTitle => 'Profil';

  @override
  String get themeLabel => 'Design';

  @override
  String get themeHint => 'Folgt Ihrem Gerät, solange Sie nichts auswählen.';

  @override
  String get languageHint =>
      'Nur das Dashboard. Das Gateway ist sprachneutral.';

  @override
  String get passwordHint =>
      'Mindestens 12 Zeichen, ohne Ihren Namen, gängige Wörter oder Folgen. Danach werden Sie abgemeldet.';

  @override
  String get signOutHint => 'In diesem Browser von NeoRouter abmelden.';

  @override
  String get appearance => 'Darstellung';

  @override
  String get themeSystem => 'System';

  @override
  String get themeLight => 'Hell';

  @override
  String get themeDark => 'Dunkel';

  @override
  String get language => 'Sprache';

  @override
  String get languageSystem => 'System';

  @override
  String get account => 'Konto';

  @override
  String get displayName => 'Anzeigename';

  @override
  String get saveProfileButton => 'Profil speichern';

  @override
  String get changePassword => 'Passwort ändern';

  @override
  String get securityTitle => 'Sicherheit';

  @override
  String get accountDataTitle => 'Ihre Daten';

  @override
  String get accountExportTitle => 'Kontodaten exportieren';

  @override
  String get accountExportHint =>
      'Profil, Verbindungen, Einstellungen, Pools und Nutzungsverlauf als eine Datei. Passwörter und API-Schlüssel sind nicht enthalten.';

  @override
  String get accountExport => 'Exportieren';

  @override
  String get accountKeysTitle => 'Gespeicherte API-Schlüssel exportieren';

  @override
  String get accountKeysHint =>
      'Die Schlüssel Ihrer Verbindungen im Klartext, als eigene Datei. Braucht die Zwei-Faktor-Anmeldung.';

  @override
  String get accountKeysNeedTwoFactor =>
      'Schalten Sie zuerst unter Sicherheit die Zwei-Faktor-Anmeldung ein. Die Schlüssel verlassen den Server im Klartext, darum braucht das mehr als Ihr Passwort.';

  @override
  String get accountKeysWarning =>
      'Wer diese Datei hat, kann Ihre Anbieter auf Ihre Kosten nutzen. Bewahren Sie sie sicher auf und löschen Sie sie, wenn Sie sie nicht mehr brauchen.';

  @override
  String get accountImportTitle => 'API-Schlüssel importieren';

  @override
  String get accountImportHint =>
      'Fügt die Verbindungen aus einer von NeoRouter exportierten Schlüsseldatei hinzu. Jeder Schlüssel wird beim Anbieter geprüft; vorhandene werden übersprungen.';

  @override
  String get accountImport => 'Importieren';

  @override
  String accountImportConfirm(String count, String names) {
    return '$count Schlüssel gefunden: $names';
  }

  @override
  String get accountImportNotAFile => 'Das ist keine NeoRouter-Schlüsseldatei.';

  @override
  String get accountImportWorking =>
      'Prüft die Schlüssel bei ihren Anbietern …';

  @override
  String get accountImportDone => 'Import abgeschlossen';

  @override
  String accountImportImported(String names) {
    return 'Hinzugefügt: $names';
  }

  @override
  String accountImportSkipped(String names) {
    return 'Schon vorhanden: $names';
  }

  @override
  String get accountImportFailed => 'Nicht hinzugefügt:';

  @override
  String get accountImportNothing => 'Es wurde nichts hinzugefügt.';

  @override
  String get accountDeleteTitle => 'Konto löschen';

  @override
  String get accountDeleteHint =>
      'Löscht Ihr Konto mit allen Verbindungen, Schlüsseln, Einstellungen und dem Verlauf. Ihre Pools erfahren, dass Sie gegangen sind. Das lässt sich nicht rückgängig machen.';

  @override
  String get accountDelete => 'Konto löschen';

  @override
  String get accountDeleteConfirm =>
      'Alles in diesem Konto wird endgültig gelöscht. Exportieren Sie vorher Ihre Daten, wenn Sie sie behalten wollen.';

  @override
  String get accountDeleted => 'Ihr Konto wurde gelöscht.';

  @override
  String get accountExported => 'Heruntergeladen.';

  @override
  String get accountLastAdmin =>
      'Sie sind der einzige Admin. Machen Sie zuerst jemand anderen zum Admin.';

  @override
  String get accountWrongPassword => 'Das Passwort stimmt nicht.';

  @override
  String get accountTooManyTries =>
      'Zu viele falsche Versuche. Warten Sie ein paar Minuten und versuchen Sie es dann noch einmal.';

  @override
  String accountTypeToConfirm(String name) {
    return 'Zum Bestätigen $name eingeben';
  }

  @override
  String get accountKeysGroupTitle => 'Gespeicherte API-Schlüssel';

  @override
  String get sessionsTitle => 'Angemeldete Geräte';

  @override
  String get sessionsHint =>
      'Melden Sie ein Gerät ab, wenn Sie es nicht mehr nutzen oder nicht erkennen.';

  @override
  String get sessionsCurrent => 'Dieses Gerät';

  @override
  String get sessionsEmpty => 'Keine angemeldeten Geräte.';

  @override
  String get sessionsUnknownDevice => 'Unbekanntes Gerät';

  @override
  String sessionsSignedIn(String date) {
    return 'Angemeldet am $date';
  }

  @override
  String get emailChangeTitle => 'E-Mail ändern';

  @override
  String emailChangeMessage(String email) {
    return 'Bestätigen Sie mit Ihrem Passwort, um $email zu verwenden.';
  }

  @override
  String emailPending(String email) {
    return '$email wartet auf Bestätigung. Öffnen Sie den dorthin gesendeten Link.';
  }

  @override
  String get emailUnconfirmed => 'Diese Adresse ist noch nicht bestätigt.';

  @override
  String get emailResend => 'Link erneut senden';

  @override
  String get emailLinkSent => 'Bestätigungslink gesendet.';

  @override
  String get accountWrongCode =>
      'Der Code hat nicht funktioniert. Jeder Code gilt einmal, warten Sie auf den nächsten.';

  @override
  String get twoFactorTitle => 'Zwei-Faktor-Authentifizierung';

  @override
  String get twoFactorOn => '2FA aktiv';

  @override
  String get twoFactorOff => '2FA aus';

  @override
  String get twoFactorDisabledHint =>
      'Bei jeder Anmeldung zusätzlich einen Code aus einer Authenticator-App abfragen.';

  @override
  String twoFactorEnabledHint(String count) {
    return 'Die Anmeldung fragt nach einem Authenticator-Code. Noch $count Wiederherstellungscodes.';
  }

  @override
  String get twoFactorEnable => 'Aktivieren';

  @override
  String get twoFactorDisable => 'Deaktivieren';

  @override
  String get twoFactorNewCodes => 'Neue Wiederherstellungscodes';

  @override
  String get twoFactorPasswordPrompt =>
      'Bestätigen Sie Ihr Passwort, um die Zwei-Faktor-Authentifizierung einzurichten.';

  @override
  String get twoFactorContinue => 'Weiter';

  @override
  String get twoFactorScanHint =>
      'Scannen Sie den QR-Code mit einer Authenticator-App (1Password, Google Authenticator, Authy, …) oder geben Sie den Schlüssel von Hand ein. Danach tragen Sie den 6-stelligen Code ein.';

  @override
  String get twoFactorManualKey => 'Einrichtungsschlüssel';

  @override
  String get twoFactorCode => 'Authenticator-Code';

  @override
  String get twoFactorCodeHint =>
      '6-stelliger Code oder ein Wiederherstellungscode';

  @override
  String get twoFactorCodeOrRecovery =>
      'Authenticator- oder Wiederherstellungscode';

  @override
  String get twoFactorVerify => 'Bestätigen';

  @override
  String get twoFactorCodesHint =>
      'Bewahren Sie diese Wiederherstellungscodes sicher auf. Jeder funktioniert einmal, falls Sie Ihren Authenticator verlieren. Sie werden nur jetzt angezeigt.';

  @override
  String get twoFactorCodesSaved => 'Gespeichert';

  @override
  String get twoFactorDisablePrompt =>
      'Geben Sie Ihr Passwort und einen aktuellen Code ein, um die Zwei-Faktor-Authentifizierung abzuschalten.';

  @override
  String get twoFactorNewCodesPrompt =>
      'Neue Codes ersetzen alle alten. Geben Sie Ihr Passwort und einen aktuellen Code ein.';

  @override
  String get twoFactorDisabledNotice =>
      'Zwei-Faktor-Authentifizierung ist aus.';

  @override
  String get twoFactorBack => 'Anderes Konto verwenden';

  @override
  String get twoFactorLoginTitle => 'Anmeldung bestätigen';

  @override
  String get twoFactorLoginSubtitle =>
      'Geben Sie den Code aus Ihrer Authenticator-App ein.';

  @override
  String get currentPassword => 'Aktuelles Passwort';

  @override
  String get newPassword => 'Neues Passwort';

  @override
  String get passwordChanged => 'Passwort geändert. Bitte erneut anmelden.';

  @override
  String get connectApps => 'Apps verbinden';

  @override
  String get connectAppsHint =>
      'Ersetzen Sie nrt_… durch einen Ihrer Router-Keys.';

  @override
  String get registrationOpenLabel => 'Neue Registrierungen erlauben';

  @override
  String get registrationOpenHint =>
      'Wenn aus, können sich nur bestehende Konten anmelden.';

  @override
  String get users => 'Benutzer';

  @override
  String get roleAdmin => 'Admin';

  @override
  String get roleUser => 'Benutzer';

  @override
  String get you => 'Sie';

  @override
  String get disableUser => 'Deaktivieren';

  @override
  String get enableUser => 'Aktivieren';

  @override
  String get makeAdmin => 'Zum Admin machen';

  @override
  String get makeUser => 'Zum Benutzer machen';

  @override
  String deleteUserConfirm(String name) {
    return '$name mit allen Providern, Keys und Logs löschen?';
  }

  @override
  String get metadataSources => 'Modell-Metadaten';

  @override
  String get metadataHint =>
      'Preise, Kontextgrößen und Intelligenz-Schätzungen kommen von models.dev und OpenRouter. Ein Artificial-Analysis-Key ergänzt benchmark-basierte Intelligenz-Scores.';

  @override
  String get aaKey => 'Artificial-Analysis-API-Key (optional)';

  @override
  String get aaConfigured => 'Artificial-Analysis-Key ist hinterlegt.';

  @override
  String get refreshMetadata => 'Metadaten jetzt aktualisieren';

  @override
  String get metadataRefreshed => 'Metadaten aktualisiert.';

  @override
  String lastFetched(String source, String time) {
    return '$source: $time';
  }

  @override
  String get notFetched => 'noch nicht geladen';

  @override
  String get navAnalytics => 'Analytics';

  @override
  String get analyticsEyebrow => 'Einblicke';

  @override
  String get analyticsTitle => 'Analytics';

  @override
  String get analyticsDescription =>
      'Wie sich Traffic, Latenz, Kosten und Provider über die Zeit verhalten.';

  @override
  String get chartRequests => 'Anfragen';

  @override
  String get chartSuccess => 'Erfolgreich';

  @override
  String get chartErrors => 'Fehler';

  @override
  String get chartLatency => 'Latenz';

  @override
  String get chartP50 => 'p50';

  @override
  String get chartP95 => 'p95';

  @override
  String get chartTokens => 'Tokens';

  @override
  String get chartInput => 'Input';

  @override
  String get chartOutput => 'Output';

  @override
  String get chartCost => 'Kosten (USD)';

  @override
  String get chartFreeShare => 'Gratis bedient';

  @override
  String get providerShare => 'Traffic nach Provider';

  @override
  String get modelTable => 'Modelle';

  @override
  String get keyUsage => 'Router-Keys';

  @override
  String get apiFormats => 'API-Formate';

  @override
  String get attemptOutcomes => 'Ergebnisse der Versuche';

  @override
  String get attemptOutcomesHint =>
      'Jeder Upstream-Versuch, inklusive Fallbacks und Hedges.';

  @override
  String get latencyDistribution => 'Latenz-Verteilung';

  @override
  String get colRequests => 'Requests';

  @override
  String get colSuccess => 'Erfolg';

  @override
  String get colLatency => 'p50 / p95';

  @override
  String get colTokens => 'Tokens';

  @override
  String get colCost => 'Kosten';

  @override
  String upTo(String value) {
    return '≤ $value';
  }

  @override
  String over(String value) {
    return '> $value';
  }

  @override
  String get fetchModels => 'Modelle abrufen';

  @override
  String modelsFound(String count) {
    return '$count Modelle gefunden';
  }

  @override
  String modelsFetchFailed(String message) {
    return 'Modelle konnten nicht abgerufen werden: $message';
  }

  @override
  String get manualModels => 'Zusätzliche Modell-IDs (eine pro Zeile)';

  @override
  String get manualModelsHint =>
      'Für Endpoints ohne /models-Liste oder mit fehlenden Modellen.';

  @override
  String get authHeaderLabel => 'Key-Header (leer = Authorization: Bearer)';

  @override
  String get customHeaders =>
      'Zusätzliche Header (Name: Wert, einer pro Zeile)';

  @override
  String get modelsPathLabel => 'Modell-Pfad (leer = /models)';

  @override
  String get advancedOptions => 'Erweitert';

  @override
  String keyStatus(String status) {
    return 'Key: $status';
  }

  @override
  String get connectOpenRouter => 'Mit OpenRouter verbinden';

  @override
  String get connectOpenRouterHint =>
      'Ein Klick: bei OpenRouter anmelden, der Key wird automatisch erstellt und gespeichert.';

  @override
  String get orManualKey => 'oder Key einfügen';

  @override
  String get openRouterConnected =>
      'OpenRouter verbunden – Modelle importiert.';

  @override
  String openRouterFailed(String message) {
    return 'OpenRouter-Verbindung fehlgeschlagen: $message';
  }

  @override
  String get navAdmin => 'Admin';

  @override
  String get adminDescription =>
      'Diesen Server betreiben: Konten, Registrierung, Server-Details, lokale Modelle und Modell-Metadaten.';

  @override
  String get adminSearchHint =>
      'Admin-Einstellungen suchen, z. B. Registrierung';

  @override
  String get nothingMatches => 'Keine Treffer';

  @override
  String get registrationTitle => 'Registrierung';

  @override
  String usersCount(String count) {
    return '$count Konten auf diesem Server.';
  }

  @override
  String get updatesTitle => 'Updates';

  @override
  String get updatesHint =>
      'NeoRouter aktualisiert sich selbst von GitHub. Einstellungen, Keys und Nutzung bleiben erhalten.';

  @override
  String get updateChannel => 'Kanal';

  @override
  String get updateChannelHint =>
      'Stabil folgt main. Beta bekommt neue Funktionen zuerst.';

  @override
  String get channelStable => 'Stabil';

  @override
  String get channelBeta => 'Beta';

  @override
  String get updateCheckNow => 'Jetzt prüfen';

  @override
  String get updateNeverChecked => 'Noch nicht geprüft';

  @override
  String get updateUpToDate => 'Sie haben die neueste Version';

  @override
  String get updateCheckFailed =>
      'GitHub ist nicht erreichbar. Das letzte Ergebnis wird angezeigt.';

  @override
  String get updateContainerTitle => 'Läuft als Container-Image';

  @override
  String get updateContainerHint =>
      'Aktualisieren Sie das Image statt des Codes darin. Daten auf dem Volume bleiben erhalten.';

  @override
  String get updateNotGitTitle => 'Kann sich nicht selbst aktualisieren';

  @override
  String get updateNotGitHint =>
      'Diese Installation stammt nicht aus Git. Führen Sie neorouter update im Terminal aus.';

  @override
  String get updateDetails => 'Details des letzten Updates';

  @override
  String updateReadyTitle(String version) {
    return 'Version $version ist bereit';
  }

  @override
  String updateReadySubtitle(String current, String channel) {
    return 'Sie haben $current · Kanal $channel';
  }

  @override
  String get updateNow => 'Jetzt aktualisieren';

  @override
  String get updateWhatsNew => 'Neuigkeiten';

  @override
  String updateConfirmTitle(String version) {
    return 'Auf $version aktualisieren?';
  }

  @override
  String get updateConfirmMessage =>
      'NeoRouter sichert Ihre Daten, installiert die neue Version und startet neu. Das dauert ein paar Minuten. Schlägt etwas fehl, kehrt es zur aktuellen Version zurück.';

  @override
  String get updatingTitle => 'NeoRouter wird aktualisiert';

  @override
  String updatingToTitle(String version) {
    return 'Aktualisierung auf $version';
  }

  @override
  String get updateReconnecting => 'NeoRouter startet neu …';

  @override
  String get updateHandsOff =>
      'Sie müssen nichts tun. Diese Seite verbindet sich von selbst wieder, sobald NeoRouter zurück ist.';

  @override
  String updateDoneTitle(String version) {
    return 'Auf $version aktualisiert';
  }

  @override
  String get updateDoneReloading =>
      'Die App wird neu geladen, um die neue Version zu laden …';

  @override
  String get updateReload => 'Neu laden';

  @override
  String get updateFailedTitle => 'Das Update wurde nicht abgeschlossen';

  @override
  String get serverInfoHint =>
      'Was diese NeoRouter-Instanz ausführt und wo Apps sie erreichen.';

  @override
  String get versionLabel => 'Version';

  @override
  String get capabilitiesLabel => 'Fähigkeiten';

  @override
  String get settingsSearchHint => 'Einstellungen suchen';

  @override
  String get settingsScopeApp => 'Diese App';

  @override
  String get settingsScopeAppHint => 'Gilt für diesen Browser';

  @override
  String get settingsScopeYouHint => 'In Ihrem Konto gespeichert';

  @override
  String get settingsSavedOnSubmit => 'Wird beim Speichern übernommen';

  @override
  String get navHome => 'Start';

  @override
  String get navActivity => 'Aktivität';

  @override
  String get navSectionServer => 'Server';

  @override
  String get capChat => 'Chat';

  @override
  String get capEmbedding => 'Embeddings';

  @override
  String get capRerank => 'Ranking';

  @override
  String get capImage => 'Bilder';

  @override
  String get capAudio => 'Audio';

  @override
  String get capSpeech => 'Sprachausgabe';

  @override
  String get capSearch => 'Websuche';

  @override
  String get capTranscription => 'Transkription';

  @override
  String get capVideo => 'Video';

  @override
  String get capModeration => 'System-One-Modelle';

  @override
  String get capOther => 'Sonstige';

  @override
  String get capChatHint =>
      'Text- und Vision-Modelle, die auf Nachrichten antworten.';

  @override
  String get capEmbeddingHint =>
      'Wandeln Text in Vektoren für Suche und Gedächtnis um.';

  @override
  String get capRerankHint => 'Sortieren Suchergebnisse nach Relevanz.';

  @override
  String get capImageHint => 'Erstellen und bearbeiten Bilder.';

  @override
  String get capAudioHint => 'Sprache zu Text, Text zu Sprache und Musik.';

  @override
  String get capSpeechHint => 'Lesen Text mit natürlicher Stimme vor.';

  @override
  String get capSearchHint =>
      'Finden aktuelle Seiten im Web, für Sie und als Werkzeug für Chat-Modelle.';

  @override
  String get capTranscriptionHint =>
      'Machen aus Aufnahmen Text und Untertitel.';

  @override
  String get capVideoHint => 'Erstellen kurze Videos aus einer Beschreibung.';

  @override
  String get capLive => 'Live-Sprache';

  @override
  String get capLiveHint =>
      'Sprechen Sie in Echtzeit: Das Modell hört zu und antwortet mit eigener Stimme.';

  @override
  String get capModerationHint =>
      'Schnelle Entscheidungsmodelle wie Jev: Sie klassifizieren, prüfen und entscheiden in Sekundenbruchteilen, statt lange Antworten zu schreiben.';

  @override
  String get capOtherHint =>
      'Spezialmodelle, z. B. für Übersetzung oder Dokumente.';

  @override
  String capComingSoon(String count) {
    return 'NeoRouter hat bereits $count dieser Modelle in Ihren Verbindungen gefunden und wird sie in einem kommenden Update routen.';
  }

  @override
  String get capSoon => 'Bald';

  @override
  String greetMorning(String name) {
    return 'Guten Morgen, $name';
  }

  @override
  String greetAfternoon(String name) {
    return 'Guten Tag, $name';
  }

  @override
  String greetEvening(String name) {
    return 'Guten Abend, $name';
  }

  @override
  String homeStatusOk(String count) {
    return 'Alles läuft. $count Verbindungen funktionieren.';
  }

  @override
  String get homeStatusIssue =>
      '1 Verbindung braucht Ihre Aufmerksamkeit. Anfragen laufen solange über die anderen.';

  @override
  String homeStatusIssues(String count) {
    return '$count Verbindungen brauchen Ihre Aufmerksamkeit. Anfragen laufen solange über die anderen.';
  }

  @override
  String get homeStatusEmpty =>
      'Verbinden Sie einen KI-Anbieter, um loszulegen.';

  @override
  String get homeLast7Days => 'Letzte 7 Tage';

  @override
  String get metricRequests => 'Anfragen';

  @override
  String get metricAnswered => 'Beantwortet';

  @override
  String get metricSpent => 'Ausgegeben';

  @override
  String metricFreeShare(String percent) {
    return '$percent % gratis';
  }

  @override
  String get metricResponse => 'Ø Antwortzeit';

  @override
  String get homeSeeAll => 'Alle anzeigen';

  @override
  String get homeRecentActivity => 'Letzte Aktivität';

  @override
  String homeModelsLine(String total, String free) {
    return '$total Modelle · $free gratis';
  }

  @override
  String get homeUseTitle => 'NeoRouter in Ihren Apps nutzen';

  @override
  String get homeUseBody =>
      'Tragen Sie diese Adresse und einen Ihrer API-Keys in jede App ein, die mit OpenAI oder Claude funktioniert.';

  @override
  String get homeGetKey => 'API-Key holen';

  @override
  String get homeShowExamples => 'Code-Beispiele zeigen';

  @override
  String get homeHideExamples => 'Code-Beispiele ausblenden';

  @override
  String get setupTitle => 'Einrichtung abschließen';

  @override
  String setupProgress(String done, String total) {
    return '$done von $total erledigt';
  }

  @override
  String get setupStep1Title => 'KI-Anbieter verbinden';

  @override
  String get setupStep1Body =>
      'Fügen Sie einen Key von Groq, Google, OpenRouter oder einem anderen Anbieter hinzu. NeoRouter findet alle Modelle.';

  @override
  String get setupStep2Title => 'API-Key erstellen';

  @override
  String get setupStep2Body =>
      'Ein Key für Ihre Apps, optional nur für Gratis-Modelle oder mit Budget.';

  @override
  String get setupStep3Title => 'Erste Nachricht senden';

  @override
  String get setupStep3Body => 'Probieren Sie es im Playground aus.';

  @override
  String get setupStart => 'Los';

  @override
  String problemTitle(String name) {
    return '$name braucht Aufmerksamkeit';
  }

  @override
  String problemFailingTitle(String name) {
    return '$name antwortet nicht';
  }

  @override
  String problemFailing(String successes, String attempts) {
    return '$successes von $attempts Versuchen haben am letzten Tag geklappt.';
  }

  @override
  String get problemCapacityTitle => 'Viele Anfragen bleiben unbeantwortet';

  @override
  String problemCapacity(String failed, String requests) {
    return '$failed von $requests sind am letzten Tag fehlgeschlagen. Ihre Verbindungen kommen nicht hinterher: Verbinden Sie mehr oder senden Sie weniger.';
  }

  @override
  String get problemKeyRejected =>
      'Der Anbieter hat den Key abgelehnt. Aktualisieren Sie ihn, um die Verbindung wieder zu nutzen.';

  @override
  String requestFailed(String reason) {
    return 'Fehlgeschlagen: $reason';
  }

  @override
  String get agoNow => 'gerade eben';

  @override
  String agoMinutes(String count) {
    return 'vor $count Min.';
  }

  @override
  String agoHours(String count) {
    return 'vor $count Std.';
  }

  @override
  String get activityDescription =>
      'Was Ihre Apps angefragt haben und wie NeoRouter geantwortet hat. Gespeichert werden nur Metadaten – nie Ihre Nachrichten.';

  @override
  String get tabOverview => 'Überblick';

  @override
  String get tabRequests => 'Anfragen';

  @override
  String get keyMaxPriceTitle => 'Maximalpreis pro Million Tokens';

  @override
  String get keyMaxPricePerMillion => 'pro Million Tokens';

  @override
  String get tabLearned => 'Gelernt';

  @override
  String get learnedEmptyTitle => 'Noch nichts gelernt';

  @override
  String get learnedEmptyMessage =>
      'NeoRouter lernt aus jeder Antwort. Senden Sie ein paar Anfragen und sehen Sie zu, wie sich das hier füllt.';

  @override
  String get learnedExperience => 'Erfahrung';

  @override
  String get learnedExperienceCaption => 'aktuelle Antworten';

  @override
  String get learnedKnowHow => 'Arten von Arbeit';

  @override
  String learnedKnowHowCaption(String count) {
    return '$count Modelle verglichen';
  }

  @override
  String get learnedRescued => 'Gerettet';

  @override
  String get learnedRescuedCaption => 'durch Ersatz, 30 Tage';

  @override
  String get learnedFirstTry => 'Erste Wahl antwortete';

  @override
  String get learnedFirstTryCaption => 'wenn ein Modell frei war';

  @override
  String learnedUpFrom(String value) {
    return 'vorher $value';
  }

  @override
  String learnedWas(String value) {
    return 'vorher $value';
  }

  @override
  String get learnedCurveTitle => 'Wie oft seine erste Wahl antwortet';

  @override
  String learnedNoCapacity(String count) {
    return '$count Anfragen fanden in 30 Tagen kein freies Modell';
  }

  @override
  String get learnedMapTitle => 'Was wofür taugt';

  @override
  String get learnedMapHelp =>
      'Jedes Modell, das Sie gerade nutzen können, mit einer Punktzahl von 100 je Art von Arbeit: zuerst Benchmarks, dann Ihre Bewertungen, gemessenes Tempo und Zuverlässigkeit. Mit dem Regler gewichten Sie sie anders. Der Preis zählt nicht mit.';

  @override
  String get learnedSources =>
      'Benchmarks: Artificial Analysis; OpenRouter (openrouter.ai), CC BY 4.0.';

  @override
  String get learnedNotTried => 'Noch nicht probiert: nur Benchmarks';

  @override
  String learnedBestLineNew(String score) {
    return '$score von 100 · noch nicht probiert, nur Benchmarks';
  }

  @override
  String get learnedTuneTitle => 'Am besten für das, was Sie brauchen';

  @override
  String get learnedTuneFast => 'Tempo';

  @override
  String get learnedTuneBalanced => 'Ausgewogen';

  @override
  String get learnedTuneSmart => 'Qualität';

  @override
  String get learnedTuneFree => 'Nur gratis';

  @override
  String get learnedTuneNoFree => 'Noch hat kein Gratis-Modell geantwortet.';

  @override
  String get learnedLegendWorse => 'Niedriger';

  @override
  String get learnedLegendBetter => 'Höher';

  @override
  String get learnedLegendBest => 'Am besten';

  @override
  String get learnedLegendEstimated => '~ teils geschätzt, kein Benchmark';

  @override
  String get learnedLegendFails => 'Scheitert bei Ihnen oft';

  @override
  String learnedCellScore(String value) {
    return 'Punktzahl: $value von 100';
  }

  @override
  String learnedCellBenchmark(String value) {
    return 'Benchmarks und Bewertungen: $value';
  }

  @override
  String learnedCellEstimate(String value) {
    return 'Geschätzte Qualität: $value, noch kein Benchmark';
  }

  @override
  String learnedCellSpeed(String value) {
    return 'Tempo: $value';
  }

  @override
  String learnedBestLine(String score, String rate, String answers) {
    return '$score von 100 · $rate geklappt · $answers Antworten';
  }

  @override
  String learnedCellLine(String rate, String answers) {
    return '$rate geklappt · $answers Antworten';
  }

  @override
  String learnedCellVotes(String liked, String disliked) {
    return '$liked positiv, $disliked negativ bewertet';
  }

  @override
  String get learnedBestTitle => 'Am besten je Art von Arbeit';

  @override
  String get learnedFastestTitle => 'Die schnellsten Messungen';

  @override
  String learnedWorked(String rate) {
    return '$rate geklappt';
  }

  @override
  String get learnedFoundTitle => 'Selbst herausgefunden';

  @override
  String get learnedRhythmTitle => 'Ihr Wochenrhythmus';

  @override
  String get learnedRhythmHelp =>
      'Wann Sie Anfragen senden, gelernt aus den letzten zwei Wochen. Gratis-Limits werden so eingeteilt, dass sie für Ihre Stoßzeiten reichen.';

  @override
  String learnedRhythmPeak(String when) {
    return 'Am meisten los: $when';
  }

  @override
  String learnedRhythmCell(String when, String share) {
    return '$when: $share Ihrer Anfragen';
  }

  @override
  String get learnedRhythmQuiet => 'Ruhig';

  @override
  String get learnedRhythmBusy => 'Viel los';

  @override
  String get learnedRhythmNow => 'Jetzt';

  @override
  String get learnedRaceTitle => 'Wie lange eine Antwort dauert';

  @override
  String get learnedRaceHelp =>
      'Eine typische Anfrage von Ihnen, berechnet aus den Streaming-Messungen jedes Modells: das Warten auf das erste Wort, dann das Schreiben. Das Routing bevorzugt Modelle, die früher fertig sind.';

  @override
  String get learnedRaceTypical => 'Typisch';

  @override
  String learnedRaceTokens(String tokens) {
    return 'Etwa $tokens Tokens Antwort';
  }

  @override
  String get learnedRaceGuess =>
      'Noch zu wenig Verlauf, daher mit einer allgemeinen Antwortlänge.';

  @override
  String get learnedRaceReplay => 'Nochmal';

  @override
  String get learnedRaceFirstWord => 'Warten auf das erste Wort';

  @override
  String get learnedRaceWriting => 'Schreiben';

  @override
  String learnedRaceDetail(String first, String tps, String sure) {
    return '$first bis zum ersten Wort, dann $tps Tokens pro Sekunde · $sure sicher';
  }

  @override
  String get learnedRaceEmpty =>
      'Gestreamte Antworten zeigen, wie schnell jedes Modell schreibt. Noch nichts gemessen.';

  @override
  String get learnedMemoryTitle => 'Wie es vergisst';

  @override
  String learnedMemoryHelp(String hours) {
    return 'Neue Antworten zählen am meisten. Nach $hours Stunden zählt eine Antwort nur noch halb, so kann sich ein Modell, das gestern versagt hat, wieder hocharbeiten.';
  }

  @override
  String get learnedMemoryAge => 'Seit der letzten Antwort';

  @override
  String get learnedMemoryWeight => 'Zählt noch';

  @override
  String learnedMemoryDot(String name, String ago, String weight) {
    return '$name: letzte Antwort $ago, zählt $weight';
  }

  @override
  String learnedMemoryHours(String hours) {
    return '$hours Std.';
  }

  @override
  String get learnedAdvancedTitle => 'Erweitert';

  @override
  String get learnedAdvancedHint => 'Die Rohdaten hinter den Diagrammen';

  @override
  String get learnedSpeedMapTitle => 'Tempo-Karte';

  @override
  String get learnedSpeedMapHelp =>
      'Jeder Punkt ist ein Modell. Weiter links beginnt früher, weiter oben schreibt schneller. Größere Punkte haben mehr Messungen, blasse wenige oder alte.';

  @override
  String get learnedSpeedMapX => 'Zeit bis zum ersten Token';

  @override
  String get learnedSpeedMapY => 'Tokens pro Sekunde';

  @override
  String get learnedForecastTitle => 'Erwartete Antwortlänge';

  @override
  String get learnedForecastHelp =>
      'Erwartete Tokens der Antwort, nach Art der Arbeit und Prompt-Länge. Blasse Felder beruhen auf wenigen Antworten und stützen sich auf die allgemeinere Schätzung.';

  @override
  String get learnedForecastAny => 'Jede Art';

  @override
  String learnedForecastUpTo(String tokens) {
    return '≤ $tokens';
  }

  @override
  String get learnedForecastPrompt => 'Prompt-Tokens';

  @override
  String learnedForecastFooter(String samples, String sure) {
    return '$samples gewichtete Antworten · $sure Vertrauen';
  }

  @override
  String learnedForecastCell(String tokens, String samples) {
    return '$tokens Tokens aus $samples gewichteten Antworten';
  }

  @override
  String get learnedTableTitle => 'Pro Modell';

  @override
  String get learnedColModel => 'Modell';

  @override
  String get learnedColWorked => 'Geklappt';

  @override
  String get learnedColAnswers => 'Antworten';

  @override
  String get learnedColLatency => 'Latenz';

  @override
  String get learnedColFirst => 'Erstes Token';

  @override
  String get learnedColTps => 'Tokens/s';

  @override
  String get learnedColSure => 'Vertrauen';

  @override
  String get learnedColLast => 'Zuletzt';

  @override
  String get learnedTableHint =>
      'Antworten sind gewichtet: ältere zählen weniger.';

  @override
  String get learnedSettingsTitle => 'Gedächtnis';

  @override
  String get learnedSetOutcome => 'Eine Antwort zählt halb nach';

  @override
  String get learnedSetPenalty =>
      'Eine kurze Störung verblasst zur Hälfte nach';

  @override
  String get learnedSetWindow =>
      'Rhythmus und Antwortlängen stammen aus den letzten';

  @override
  String get learnedSetDemandHalf => 'Ältere Anfragen zählen halb nach';

  @override
  String get learnedSetPrior =>
      'Antworten, ab denen eigene Zahlen die allgemeine Schätzung überwiegen';

  @override
  String get learnedSetMin => 'Antworten, bevor es überhaupt vorhersagt';

  @override
  String get learnedSetBlend =>
      'Gewicht Ihres Rhythmus gegenüber einer gleichmäßigen Woche';

  @override
  String learnedMinutes(String minutes) {
    return '$minutes Min.';
  }

  @override
  String learnedDays(String days) {
    return '$days Tage';
  }

  @override
  String get learnedHoursTitle => 'Wann Modelle am schnellsten sind';

  @override
  String get learnedHoursHelp =>
      'Tempo zu jeder Stunde Ihres Tages im Vergleich zum eigenen Durchschnitt des Modells. Wählt das Routing jetzt ein Modell, rechnet es mit diesem Muster.';

  @override
  String get learnedHoursFaster => 'Schneller als sonst';

  @override
  String get learnedHoursSlower => 'Langsamer als sonst';

  @override
  String get learnedHoursNow => 'jetzt';

  @override
  String learnedHoursCell(String model, String hour, String change) {
    return '$model um $hour: $change';
  }

  @override
  String learnedHoursFasterBy(String percent) {
    return '$percent schneller als sonst';
  }

  @override
  String learnedHoursSlowerBy(String percent) {
    return '$percent langsamer als sonst';
  }

  @override
  String get learnedHoursUsual => 'so schnell wie sonst';

  @override
  String get learnedValueTitle => 'Den Preis wert';

  @override
  String get learnedValueHelp =>
      'Ein teureres Modell muss klar besser sein, um einem günstigeren vorgezogen zu werden. Je größer der Preisunterschied, desto größer der nötige Vorsprung.';

  @override
  String learnedValuePrice(String ratio) {
    return '$ratio× so teuer';
  }

  @override
  String get learnedValueFree => 'Bezahlt statt kostenlos';

  @override
  String learnedValueNeeds(String percent) {
    return '$percent besser';
  }

  @override
  String get learnedValueStyle =>
      'Bei „Am klügsten“ reicht ein kleinerer Vorsprung. Bei einfachen Prompts muss er größer sein.';

  @override
  String get learnedSetHourHalf => 'Halbwertszeit des Tempos je Stunde';

  @override
  String learnedLimitRpm(String name, String value) {
    return '$name erlaubt $value Anfragen pro Minute';
  }

  @override
  String learnedLimitRpd(String name, String value) {
    return '$name erlaubt $value Anfragen pro Tag';
  }

  @override
  String learnedLimitTpm(String name, String value) {
    return '$name erlaubt $value Tokens pro Minute';
  }

  @override
  String learnedLimitTpd(String name, String value) {
    return '$name erlaubt $value Tokens pro Tag';
  }

  @override
  String learnedRoom(String name, String value) {
    return '$name braucht Platz für $value Tokens, um fertig zu werden';
  }

  @override
  String learnedResting(String name, String time) {
    return '$name pausiert bis $time';
  }

  @override
  String get learnedReasonLimit => 'Es hat sein Limit erreicht';

  @override
  String get learnedReasonAccount => 'Das Konto braucht Aufmerksamkeit';

  @override
  String get learnedReasonMissing => 'Es ist gerade nicht verfügbar';

  @override
  String get learnedReasonIncompatible =>
      'Es kann diese Anfragen nicht verarbeiten';

  @override
  String get learnedReasonFailing => 'Es ist wiederholt fehlgeschlagen';

  @override
  String metricTokens(String count) {
    return '$count Tokens';
  }

  @override
  String get metricTypicalResponse => 'Typische Antwortzeit';

  @override
  String metricSlowest(String value) {
    return 'langsamste 5 %: $value';
  }

  @override
  String get chartResponseTime => 'Antwortzeit';

  @override
  String get chartTypical => 'Typisch';

  @override
  String get chartSlowest => 'Langsamste 5 %';

  @override
  String get topModelsTitle => 'Meistgenutzte Modelle';

  @override
  String get keySectionRouting => 'Routing';

  @override
  String get proxyCheckNow => 'Jetzt alle prüfen';

  @override
  String proxyLastCheck(String ago, String ok, String count) {
    return 'Geprüft $ago · $ok von $count funktionieren · stündlich';
  }

  @override
  String get proxyNotChecked => 'Wird stündlich automatisch geprüft';

  @override
  String get proxySelectAll => 'Alle auswählen';

  @override
  String proxySelected(String count) {
    return '$count ausgewählt';
  }

  @override
  String get proxyEnableAction => 'Aktivieren';

  @override
  String get proxyDisableAction => 'Deaktivieren';

  @override
  String proxyDeleteSelected(String count) {
    return '$count Proxys löschen? Das lässt sich nicht rückgängig machen.';
  }

  @override
  String get proxyHealthy => 'Bereit';

  @override
  String get proxyResting => 'Pausiert';

  @override
  String get proxyOff => 'Aus';

  @override
  String get proxyLatencyChart => 'Schnellste Proxys';

  @override
  String get discoveryBenchmarks => 'Benchmarks';

  @override
  String get discoveryBenchHint =>
      'Gemessene Modellleistung an einem Ort. Ergebnisse entdecken und zwei Modelle direkt vergleichen.';

  @override
  String get discoveryMeasuredModels => 'Gemessene Modelle';

  @override
  String get discoveryMethod => 'Wie die Bewertung entsteht';

  @override
  String get discoveryMethodHint =>
      'Rohwerte behalten ihre ursprüngliche Skala. Jeder Test wird zum Perzentil innerhalb derselben Quelle und Modellart. Test-Perzentile werden je Quelle gemittelt, danach zählen Quellen gleich viel. Fehlende Tests werden ausgelassen, nie als null gewertet. Die Abdeckung variiert: Gemeinsame Tests erlauben einen faireren Vergleich. Dies ist eine relative Rangfolge, keine Genauigkeit in Prozent.';

  @override
  String get discoverySources => 'Quellen';

  @override
  String get discoverySourceHint =>
      'Verwendet die zuletzt erfolgreich gesammelten Daten. Aktualisieren lädt diese Ansicht neu; Quellen folgen dem Synchronisationsplan der Instanz.';

  @override
  String get discoveryNotSynced => 'Noch nicht gesammelt';

  @override
  String discoveryUpdated(String date) {
    return 'Aktualisiert: $date';
  }

  @override
  String discoveryCoverage(String sources, String tests) {
    return '$sources Quellen · $tests Tests';
  }

  @override
  String get discoveryScore => 'Kombinierte Bewertung';

  @override
  String get discoverySourceFilter => 'Benchmark-Quelle';

  @override
  String get discoveryAllSources => 'Alle Quellen';

  @override
  String get discoveryKind => 'Modellart';

  @override
  String get discoveryFreeHint =>
      'Bestätigte OpenRouter-Angebote zum Nullpreis. Anbieter-Freikontingente hängen von Ihren verbundenen Konten ab.';

  @override
  String get discoveryFreeOnly => 'Nur bestätigt kostenlos';

  @override
  String get discoveryFree => 'Kostenlos gelistet';

  @override
  String get discoverySearchModels => 'Modelle suchen';

  @override
  String get discoveryCompare => 'Zwei Modelle vergleichen';

  @override
  String get discoveryCompareHint =>
      'Wählen Sie bis zu zwei Modelle aus der Rangliste. Beide müssen derselben Modellart angehören.';

  @override
  String discoverySelectCompare(String name) {
    return '$name vergleichen';
  }

  @override
  String discoveryRemoveCompare(String name) {
    return '$name aus dem Vergleich entfernen';
  }

  @override
  String get discoveryCompareLimit =>
      'Entfernen Sie zuerst eine Auswahl oder wählen Sie dieselbe Modellart.';

  @override
  String get discoveryChartScore => 'Bewertung';

  @override
  String get discoveryChartValue => 'Bewertung vs. Preis';

  @override
  String get discoveryPriceAxis => 'Preis pro 1 Mio. Tokens (log)';

  @override
  String get discoveryNoPrices =>
      'Für diese Modelle sind keine Preise bekannt.';

  @override
  String discoveryShared(String count) {
    return '$count gemeinsame Tests';
  }

  @override
  String get discoveryBreakdown => 'Benchmark-Details';

  @override
  String get discoveryNoShared =>
      'Diese Modelle haben keine gemeinsamen Tests in den gesammelten Daten. Ihre Gesamtbewertungen beruhen auf unterschiedlichen Ergebnissen.';

  @override
  String discoveryTestScale(String count) {
    return 'Rohwert · Perzentil-Balken · $count gemessene Vergleichsmodelle';
  }

  @override
  String get discoveryEmpty => 'Noch keine gemessenen Ergebnisse';

  @override
  String get discoveryEmptyHint =>
      'Ergebnisse erscheinen, sobald Metadatenquellen gesammelt wurden. Falls Quellen bereits verfügbar sind, ändern Sie Suche oder Filter.';

  @override
  String get discoveryPrevious => 'Vorherige Seite';

  @override
  String get discoveryNext => 'Nächste Seite';

  @override
  String discoveryPage(String page, String count) {
    return 'Seite $page · $count Modelle';
  }

  @override
  String get mostUsedProviders => 'Meistgenutzte Anbieter';

  @override
  String get providerUsageTotal => 'Gesamt';

  @override
  String get providerUsageAverage => 'Durchschnitt pro Key';

  @override
  String get providerUsageAverageHint =>
      'Anfragen geteilt durch die in diesem Zeitraum und Filter genutzten Anbieter-Keys. Ungenutzte Keys zählen nicht mit.';

  @override
  String get providerUsageUnavailable =>
      'Durchschnitt nicht verfügbar: Verbindungsverlauf fehlt';

  @override
  String providerUsageAverageLine(String requests, String keys) {
    return '$requests / Key · Keys: $keys';
  }

  @override
  String get byConnection => 'Nach Verbindung';

  @override
  String get byKey => 'Nach API-Key';

  @override
  String rankingLine(String count, String latency) {
    return '$count · $latency';
  }

  @override
  String tooltipRequests(String count, String errors) {
    return '$count Anfragen · $errors fehlgeschlagen';
  }

  @override
  String get filterAnswered => 'Beantwortet';

  @override
  String get filterFailed => 'Fehlgeschlagen';

  @override
  String get logsPrivacyHint =>
      'NeoRouter speichert nie, was Sie oder das Modell geschrieben haben – nur welches Modell geantwortet hat, wie schnell und was es gekostet hat.';

  @override
  String get detailRequested => 'Angefragt';

  @override
  String get detailKey => 'API-Key';

  @override
  String get detailResponse => 'Antwortzeit';

  @override
  String get detailFirstToken => 'Erste Wörter nach';

  @override
  String get detailTokens => 'Tokens';

  @override
  String get detailCost => 'Kosten';

  @override
  String get detailFormat => 'Schnittstelle';

  @override
  String get detailTime => 'Zeit';

  @override
  String get detailRoute => 'Weg';

  @override
  String get outcomeAnswered => 'hat geantwortet';

  @override
  String get outcomeSlower => 'war langsamer – abgebrochen';

  @override
  String get outcomeBusy => 'war ausgelastet – übersprungen';

  @override
  String outcomeFailed(String reason) {
    return 'fehlgeschlagen ($reason)';
  }

  @override
  String get tabConnected => 'Verbunden';

  @override
  String get tabLimits => 'Nutzungslimits';

  @override
  String get accountFreePlan => 'Gratis-Tarif';

  @override
  String get accountPaidPlan => 'Bezahlkonto';

  @override
  String accountPaidWithFree(String count) {
    return 'Bezahlkonto · $count Gratis-Modelle';
  }

  @override
  String get accountFreeModelsOnly => 'Nur Gratis-Modelle';

  @override
  String get accountFreeVerified => 'Gratis-Tarif, bestätigt';

  @override
  String get accountBillingActive =>
      'Abrechnung aktiv – nichts zählt als gratis';

  @override
  String get accountNotVerified => 'Gratis-Tarif, noch nicht bestätigt';

  @override
  String get moreActions => 'Weitere Aktionen';

  @override
  String get chooseProviderHint =>
      'Wählen Sie den Dienst, für den Sie einen Key haben. Anbieter mit „Gratis-Modelle“ können Sie ohne Bezahlung nutzen.';

  @override
  String getKeyAt(String name) {
    return 'Key bei $name holen';
  }

  @override
  String get billingOptionFree => 'Gratis-Kontingent';

  @override
  String get billingOptionFreeModels => 'Nur Gratis-Modelle';

  @override
  String get billingOptionFreeModelsHint =>
      'Kein Guthaben auf diesem Konto. NeoRouter nutzt nur die Gratis-Modelle und lässt den Rest aus.';

  @override
  String get billingOptionFreeHint =>
      'Keine Zahlungsmethode hinterlegt. NeoRouter nutzt nur die Gratis-Modelle.';

  @override
  String get billingOptionPlan => 'Vorausbezahlter Plan';

  @override
  String get billingOptionPlanHint =>
      'Ein Abo mit enthaltenem Kontingent. Wird zuerst genutzt, solange Platz ist, und stoppt, wenn es aufgebraucht ist.';

  @override
  String get billingOptionPlanPaid => 'Plan, dann nach Verbrauch';

  @override
  String get billingOptionPlanPaidHint =>
      'Erst das Kontingent; danach werden Anfragen abgerechnet und zählen gegen die Key-Budgets.';

  @override
  String get billingOptionPaid => 'Nach Verbrauch';

  @override
  String get billingOptionPaidHint =>
      'Jede Anfrage an ein bezahltes Modell wird abgerechnet und zählt gegen die Budgets Ihrer API-Keys.';

  @override
  String get accountPrepaidPlan => 'Vorausbezahlter Plan';

  @override
  String get accountPlanThenPaid => 'Plan, dann nach Verbrauch';

  @override
  String get includedInPlan => 'Im Plan enthalten';

  @override
  String get metricPlanRequests => 'Plan-Anfragen';

  @override
  String get metricPlan5h => 'Plan, 5-Stunden-Fenster';

  @override
  String get metricPlanWeek => 'Plan, diese Woche';

  @override
  String get metricPlanMonth => 'Plan, dieser Monat';

  @override
  String get billingPaidHint =>
      'Anfragen an kostenpflichtige Modelle rechnet der Anbieter ab; sie zählen gegen das Budget Ihrer API-Keys.';

  @override
  String get testConnection => 'Verbindung testen';

  @override
  String probeOk(String count) {
    return 'Der Key funktioniert – $count Modelle gefunden.';
  }

  @override
  String get limitsDescription =>
      'Die Limits jedes Anbieters und was vom heutigen Kontingent übrig ist. Zum Ändern öffnen Sie das Menü der Verbindung im Tab Anbieter.';

  @override
  String get limitRenewed => 'erneuert, zählt ab der nächsten Anfrage neu';

  @override
  String limitResets(String time) {
    return 'zurückgesetzt $time';
  }

  @override
  String get limitConcurrent => 'Gleichzeitige Anfragen';

  @override
  String limitConcurrentValue(String count) {
    return 'bis $count, aus den Antworten gelernt';
  }

  @override
  String limitConcurrentDocumented(String count) {
    return 'bis $count';
  }

  @override
  String get limitsSectionTitle => 'Limits';

  @override
  String get limitsInvalid => 'Geben Sie eine ganze Zahl ab 1 ein.';

  @override
  String keyInvalidMoneyLimit(String field) {
    return '$field: Geben Sie eine Zahl ab 0 ohne Tausendertrennzeichen ein. Nur ein leeres Feld bedeutet kein Limit.';
  }

  @override
  String get providerLimitsChooseConnection =>
      'Wählen Sie die Verbindung, die Sie bearbeiten möchten.';

  @override
  String get trafficLimitsTitle => 'Anfragelimits';

  @override
  String get providerTrafficLimitsHint =>
      'Gilt für alle Modelle dieser Verbindung. Tragen Sie ein Limit ein, um NeoRouters Schätzung zu überschreiben, oder lassen Sie das Feld für automatische Limits leer. Einschränkungen des Anbieters gelten weiterhin.';

  @override
  String get keyTrafficLimitsHint =>
      'Gilt nur für diesen Schlüssel. Leere Felder verwenden die Limits der Verbindungen.';

  @override
  String get limitAutomatic => 'automatisch';

  @override
  String limitSharedValue(String value) {
    return '$value für alle Modelle';
  }

  @override
  String limitPerModelValue(String value) {
    return '$value pro Modell';
  }

  @override
  String get limitSourceCurated => 'dokumentiert';

  @override
  String get limitSourceHeader => 'vom Anbieter gemeldet';

  @override
  String get limitSourceLearned => 'aus den Antworten gelernt';

  @override
  String get limitSourceManual => 'von Ihnen gesetzt';

  @override
  String limitsPerModelTitle(String count) {
    return 'Limits pro Modell ($count)';
  }

  @override
  String limitShortRpm(String value) {
    return '$value/Min.';
  }

  @override
  String limitShortRpd(String value) {
    return '$value/Tag';
  }

  @override
  String limitShortTpm(String value) {
    return '$value Tokens/Min.';
  }

  @override
  String limitShortTpd(String value) {
    return '$value Tokens/Tag';
  }

  @override
  String get addAnotherAccount => 'Weiteres Konto hinzufügen';

  @override
  String limitsModelsRoom(String room, String total) {
    return '$room von $total Modellen haben heute noch Kontingent';
  }

  @override
  String get filterProvider => 'Nach Verbindung filtern';

  @override
  String get allConnections => 'Alle Verbindungen';

  @override
  String showMore(String count) {
    return 'Mehr anzeigen (noch $count)';
  }

  @override
  String get factWhyFree => 'Gratis oder bezahlt';

  @override
  String get factContext => 'Kontext';

  @override
  String get factMeasured => 'Gemessen';

  @override
  String get keyAccessTitle => 'Was darf dieser Key nutzen?';

  @override
  String get keyBudgetTitle => 'Ausgabenlimit';

  @override
  String get keyNameHint => 'z. B. Laptop oder Home Assistant';

  @override
  String get keySecretDone => 'Fertig';

  @override
  String keyUsed(String time) {
    return 'genutzt $time';
  }

  @override
  String get keyNeverUsed => 'noch nicht genutzt';

  @override
  String revokedKeys(String count) {
    return 'Widerrufene Keys ($count)';
  }

  @override
  String get keysFooter =>
      'Geben Sie jeder App einen eigenen Key. Gerät einer in falsche Hände, widerrufen Sie ihn – Ihre anderen Apps laufen weiter.';

  @override
  String get presetBalancedHint =>
      'Eine gute Mischung aus Qualität, Tempo, Zuverlässigkeit und Kosten. Standard, wenn nichts anderes eingestellt ist.';

  @override
  String get presetFastHint =>
      'Die kürzeste Wartezeit auf eine Antwort, von Modellen, die selten ausfallen.';

  @override
  String get presetSmartHint =>
      'Die fähigsten Modelle, auch wenn sie länger brauchen.';

  @override
  String get presetCheaperNote =>
      'Egal welches Profil: Von zwei Modellen mit ähnlicher Qualität wird das günstigere genutzt.';

  @override
  String get autoKeyDefault => 'Auto (Standard des Keys)';

  @override
  String get autoFree => 'Auto (nur Gratis)';

  @override
  String get autoFreePool => 'Auto (Gratis und Pool)';

  @override
  String get autoPool => 'Auto (nur Pool)';

  @override
  String get autoPlan => 'Auto (nur Plan)';

  @override
  String get autoPaid => 'Auto (nur Bezahlt)';

  @override
  String get presetBalancedDefault => 'Ausgewogen (Standard)';

  @override
  String get stylesTitle => 'Routing-Stile';

  @override
  String get stylesHint =>
      'Nutzen Sie einen Stil über seinen Modellnamen, z. B. „auto:fast“, oder wählen Sie ihn pro API-Key.';

  @override
  String get customStylesTitle => 'Eigene Stile';

  @override
  String get customStylesHint =>
      'Legen Sie selbst fest, wie wichtig Qualität, Tempo, Zuverlässigkeit und Kosten sind.';

  @override
  String get createStyle => 'Neuer Stil';

  @override
  String get editStyle => 'Stil bearbeiten';

  @override
  String get weightsTitle => 'Was zählt';

  @override
  String get previewDefaultPrompt => 'Erklären Sie Quicksort in zwei Sätzen.';

  @override
  String get previewNone =>
      'Gerade passt kein Modell. Verbinden Sie einen Anbieter oder schalten Sie „Nur Gratis-Modelle“ aus.';

  @override
  String previewSkipped(String count) {
    return '$count Modelle übersprungen';
  }

  @override
  String get previewMostLikely => 'am wahrscheinlichsten';

  @override
  String get playgroundEmptyTitle => 'Was möchten Sie ausprobieren?';

  @override
  String get playgroundEmptyHint =>
      'Nachrichten laufen mit Ihrem Key über den echten Router – Sie sehen, welches Modell antwortet und wie schnell.';

  @override
  String get suggestion1 =>
      'Erklären Sie in zwei Sätzen, wie ein Regenbogen entsteht';

  @override
  String get suggestion2 =>
      'Schreiben Sie eine freundliche Erinnerung an ein Team-Meeting';

  @override
  String get suggestion3 =>
      'Geben Sie mir drei Ideen fürs Abendessen mit Kichererbsen';

  @override
  String get newChat => 'Neuer Chat';

  @override
  String get modelPicker => 'Modell';

  @override
  String get modelSpecific => 'Bestimmtes Modell…';

  @override
  String get modelSpecificHint => 'z. B. groq/openai/gpt-oss-120b';

  @override
  String get systemPromptTitle => 'Anweisungen';

  @override
  String get systemPromptHint =>
      'Optional: wie sich der Assistent verhalten soll, z. B. „Antworten Sie kurz und auf Deutsch.“';

  @override
  String get thinking => 'Denkt nach…';

  @override
  String get enterToSend => 'Enter zum Senden · Shift+Enter für neue Zeile';

  @override
  String get groupAccess => 'Zugang';

  @override
  String capComingSoonTitle(String kind) {
    return '$kind – kommt bald';
  }

  @override
  String get capRouter => 'Andere Router';

  @override
  String get capRouterHint =>
      'Dienste wie OpenRouter Auto oder Jev Router, die selbst ein Modell wählen. NeoRouter übernimmt das Routing für Sie, daher werden sie nur aufgelistet.';

  @override
  String get metricSaved => 'Gespart mit Gratis-Modellen';

  @override
  String metricSavedCaption(String spent, String percent) {
    return '$spent ausgegeben · $percent % gratis';
  }

  @override
  String get styleBuiltIn => 'Fertige Stile';

  @override
  String get styleUseTitle => 'Diesen Stil nutzen';

  @override
  String get styleUseHint =>
      'Fragen Sie in jeder App nach diesem Modellnamen oder wählen Sie den Stil für einen API-Key.';

  @override
  String get styleUseRow => 'Modellname für Ihre Apps';

  @override
  String get styleWeightsHint =>
      'Wie stark jede Eigenschaft beim Vergleich der Modelle zählt. Ein Modell muss zudem in allem, was zählt, ordentlich sein.';

  @override
  String get freeMode => 'Nur gratis';

  @override
  String get freeModeOnHint =>
      'Nur Gratis-Modelle antworten. Ausschalten, um auch bezahlte Modelle zu erlauben, die dieser Key nutzen darf.';

  @override
  String get freeModeOffHint =>
      'Auch bezahlte Modelle dürfen antworten, im Rahmen des Budgets dieses Keys.';

  @override
  String get freeModeLocked => 'Dieser API-Key nutzt nur Gratis-Modelle.';

  @override
  String get freeModeLockedExplain =>
      'Dieser API-Key ist auf „Nur Gratis-Modelle“ gestellt und bleibt daher immer gratis. Für bezahlte Modelle wählen Sie einen anderen Key oder ändern Sie diesen unter API-Keys.';

  @override
  String get navProcessing => 'Datenschutz & Kompression';

  @override
  String get privacyShield => 'Datenschutzschild';

  @override
  String get compressionTitle => 'Kompression';

  @override
  String get privacyHiddenValues => 'Verborgene Werte';

  @override
  String get privacyProtectedRequests => 'Geschützte Anfragen';

  @override
  String get last30Days => 'letzte 30 Tage';

  @override
  String ofRequests(String count) {
    return 'von $count Anfragen';
  }

  @override
  String get privacyHowItWorks =>
      'Private Werte werden durch Platzhalter wie [EMAIL_1] ersetzt, bevor eine Anfrage Ihren Server verlässt. Die KI sieht nur den Platzhalter, NeoRouter setzt den echten Wert in die Antwort wieder ein.';

  @override
  String get privacyWhatToHide => 'Was verborgen wird';

  @override
  String get privacyModesHint =>
      '„Verbergen & zurück“ setzt den Wert in der Antwort wieder ein. „Nur verbergen“ lässt ihn dauerhaft verborgen – ideal für Passwörter und Kartennummern.';

  @override
  String get modeOff => 'Aus';

  @override
  String get modeRestore => 'Verbergen & zurück';

  @override
  String get modeHide => 'Nur verbergen';

  @override
  String get catEmail => 'E-Mail-Adressen';

  @override
  String get catEmailHint => 'anna@example.com';

  @override
  String get catPhone => 'Telefonnummern';

  @override
  String get catPhoneHint => 'Internationale und lokale Formate.';

  @override
  String get catIban => 'Bankkonten';

  @override
  String get catIbanHint =>
      'IBAN (mit Prüfsumme geprüft), BIC und als solche benannte Kontonummern.';

  @override
  String get catCard => 'Zahlungskarten';

  @override
  String get catCardHint =>
      'Echte Kartennummern (Herausgeber und Prüfsumme passen) sowie Prüfnummern und Ablaufdaten daneben.';

  @override
  String get catIp => 'Netzwerkadressen';

  @override
  String get catIpHint => 'IPv4-, IPv6- und MAC-Adressen, außer localhost.';

  @override
  String get catSecret => 'Passwörter & API-Keys';

  @override
  String get catSecretHint =>
      'Über 250 Key-Formate, private Schlüssel, „password: …“, Passwörter in Links, Cookies, Webhook-Links, Einmalcodes und Wiederherstellungsphrasen von Wallets.';

  @override
  String get catBirthdate => 'Geburtsdaten';

  @override
  String get catBirthdateHint =>
      'Daten neben Wörtern wie „geboren“ oder „DOB“.';

  @override
  String get catCrypto => 'Krypto-Wallets';

  @override
  String get catCryptoHint =>
      'Bitcoin-, Ethereum-, Litecoin-, Tron-, Monero- und Solana-Adressen.';

  @override
  String get catLocation => 'Standorte';

  @override
  String get catLocationHint => 'GPS-Koordinaten und Plus Codes.';

  @override
  String get catVehicle => 'Fahrzeuge';

  @override
  String get catVehicleHint => 'Kennzeichen und Fahrgestellnummern.';

  @override
  String get catCustom => 'Ihre privaten Begriffe';

  @override
  String get catCustomHint => 'Die Begriffe, die Sie unten eintragen.';

  @override
  String get catPerson => 'Nachnamen';

  @override
  String get catPersonHint =>
      'Vornamen bleiben, Nachnamen werden verborgen: „Anna [LASTNAME_1]“.';

  @override
  String get catAddress => 'Postanschriften';

  @override
  String get catAddressHint => 'Straße und Hausnummer, Postleitzahl und Ort.';

  @override
  String get catOrganization => 'Organisationen';

  @override
  String get catOrganizationHint =>
      'Arbeitgeber, Praxen, Schulen – per KI-Erkennung gefunden.';

  @override
  String get catId => 'Ausweis-, Steuer- und Versicherungsnummern';

  @override
  String get catIdHint =>
      'Steuer-ID, USt-IdNr., Ausweise, Pässe, Sozial- und Krankenversicherungsnummern aus Deutschland, Europa, Großbritannien und den USA.';

  @override
  String get privacyTermsTitle => 'Ihre privaten Begriffe';

  @override
  String get privacyTermsHint =>
      'Namen, Ihre Firma, Ihre Straße – alles, was nie bei einem Anbieter ankommen soll. Ein Begriff pro Zeile.';

  @override
  String get privacyTermsPlaceholder =>
      'Anna Schmidt\nAcme Holding\nHauptstraße 5';

  @override
  String get privacyAllowTitle => 'Nie verbergen';

  @override
  String get privacyAllowHint =>
      'Werte, die immer rausgehen dürfen, einer pro Zeile. Beginnen Sie mit @, um eine ganze Mail-Domain freizugeben, z. B. die Ihrer Firma.';

  @override
  String get privacyAllowPlaceholder => '@acme.example\nsupport@acme.example';

  @override
  String get privacyAiTitle => 'KI-Erkennung';

  @override
  String get privacyAiHint =>
      'Alles oben wird auf Ihrem Server in rund einer Millisekunde gefunden, ohne KI. OpenAIs Datenschutzfilter, ebenfalls auf diesem Server, kann zusätzlich jede neue Nachricht lesen und Namen, Adressen und das finden, was die Regeln übersehen.';

  @override
  String get privacyAiEnable => 'Zusätzlich per KI suchen';

  @override
  String get privacyAiEnableHint =>
      'Läuft auf diesem Server, kein Anbieter sieht den Text. Kostet bei neuen Nachrichten Sekundenbruchteile; die erste nach einer ruhigen Weile wartet, bis das Modell geladen ist.';

  @override
  String get privacyTryHint =>
      'Fügen Sie einen Text ein und sehen Sie genau, was ein Anbieter bekäme. Es wird nichts an ein Modell gesendet (außer der KI-Erkennung, falls aktiv).';

  @override
  String get privacyTrySample =>
      'Hallo, ich bin Anna Schmidt, geb. 14.07.1988, wohnhaft Lindenstraße 12, 50674 Köln. Bitte schicken Sie die Rechnung an anna.schmidt@example.de und rufen Sie mich unter +49 170 1234567 an. Meine IBAN ist DE89 3704 0044 0532 0130 00, meine Steuer-ID 86 095 742 719, das Server-Passwort: hunter2pw.';

  @override
  String privacyTryResult(String count) {
    return '$count Werte verborgen';
  }

  @override
  String privacyTryFoundBy(String list) {
    return 'Gefunden durch: $list';
  }

  @override
  String get privacyFootnote =>
      'Verborgene Werte verlassen nie Ihren Server und werden nie gespeichert; die Zuordnung existiert nur während einer Anfrage. Die Erkennung ist ein starkes Sicherheitsnetz, aber keine Garantie – halten Sie sehr sensible Daten aus Prompts heraus.';

  @override
  String get compressionSaved => 'Gesparte Tokens';

  @override
  String get compressionRequests => 'Komprimierte Anfragen';

  @override
  String get compressionLevel => 'Stufe';

  @override
  String get compressionLevelHint =>
      'Kleinere Prompts sind günstiger, schneller und passen in mehr Modelle. Höhere Stufen sparen mehr, lassen aber ältere Details weg.';

  @override
  String get levelLossless => 'Verlustfrei';

  @override
  String get levelLosslessHint =>
      'Entfernt überflüssige Leerzeichen, verkleinert JSON und streicht doppelte Blöcke. Der Inhalt bleibt gleich, Code wird nicht angefasst.';

  @override
  String get levelBalanced => 'Ausgewogen';

  @override
  String get levelBalancedHint =>
      'Verlustfrei und dazu: wiederholte Log-Zeilen werden zusammengefasst, JSON-Listen zu kompakten Tabellen und sehr lange Tool-Ausgaben behalten Anfang und Ende. Empfohlen für Agents.';

  @override
  String get levelAggressive => 'Aggressiv';

  @override
  String get levelAggressiveHint =>
      'Ausgewogen und dazu: ältere Tool-Ausgaben werden ausgeblendet und ältere lange Nachrichten gekürzt. Studien zeigen: Agents bleiben ähnlich genau bei halben Kosten. Ihre letzte Nachricht wird nie gekürzt.';

  @override
  String get compressionEngines => 'Schritte';

  @override
  String get compressionEnginesHint =>
      'Jeder Schritt greift nur, wenn er die Anfrage wirklich verkleinert.';

  @override
  String get compressionLimits => 'Wann komprimiert wird';

  @override
  String get compressionMinTokens => 'Verlustbehaftete Schritte ab (Tokens)';

  @override
  String get compressionMinTokensHint =>
      'Kürzere Anfragen werden nur verlustfrei bereinigt.';

  @override
  String get compressionKeepRecent => 'Unveränderte letzte Nachrichten';

  @override
  String get compressionKeepRecentHint =>
      'Ältere Nachrichten dürfen gekürzt werden, diese nie.';

  @override
  String get compressionTarget => 'Token-Ziel (optional)';

  @override
  String get compressionTargetHint =>
      'Ist eine Anfrage noch größer, werden die ältesten Nachrichten weggelassen, bis sie passt.';

  @override
  String get engWhitespace => 'Leerzeichen bereinigen';

  @override
  String get engWhitespaceHint =>
      'Leerzeichen am Zeilenende und mehrfache Leerzeilen, außerhalb von Code.';

  @override
  String get engJsonMinify => 'JSON verkleinern';

  @override
  String get engJsonMinifyHint => 'Gleiche Daten ohne Einrückung.';

  @override
  String get engDedupe => 'Doppelte Blöcke streichen';

  @override
  String get engDedupeHint =>
      'Große, doppelt gesendete Texte bleiben einmal erhalten (der neueste).';

  @override
  String get engRepeatedLines => 'Wiederholte Zeilen zusammenfassen';

  @override
  String get engRepeatedLinesHint =>
      '„Zeile 40-mal wiederholt“ statt 40 gleicher Log-Zeilen.';

  @override
  String get engJsonTables => 'JSON-Listen als Tabellen';

  @override
  String get engJsonTablesHint =>
      'Listen von Objekten mit gleichen Feldern nennen jeden Feldnamen nur einmal.';

  @override
  String get engTrimToolOutput => 'Lange Tool-Ausgaben kürzen';

  @override
  String get engTrimToolOutputHint =>
      'Behält Anfang und Ende, wo meist Ergebnisse und Fehler stehen.';

  @override
  String get engMaskOldToolOutput => 'Ältere Tool-Ausgaben ausblenden';

  @override
  String get engMaskOldToolOutputHint =>
      'Nur die letzten drei Tool-Ergebnisse bleiben vollständig.';

  @override
  String get engCondenseHistory => 'Ältere Nachrichten kürzen';

  @override
  String get engCondenseHistoryHint =>
      'Lange ältere Nachrichten behalten Anfang und Ende.';

  @override
  String get engTokenTarget => 'Token-Ziel einhalten';

  @override
  String get engTokenTargetHint =>
      'Lässt bei Bedarf die ältesten Nachrichten weg.';

  @override
  String get compressionTryHint =>
      'Fügen Sie einen langen Text oder ein Log ein und sehen Sie, wie viel die aktuelle Stufe spart.';

  @override
  String compressionTryResult(String before, String after) {
    return '$before → $after Tokens';
  }

  @override
  String get tryItTitle => 'Ausprobieren';

  @override
  String get tryItRun => 'Ergebnis zeigen';

  @override
  String get tryItSent => 'Was ein Anbieter bekäme';

  @override
  String get pgEmbedHint =>
      'Ein Text pro Zeile. NeoRouter macht aus jedem einen Vektor und zeigt, wie ähnlich sie sich sind.';

  @override
  String get pgEmbedRun => 'Vektoren erstellen';

  @override
  String pgEmbedResult(String count, String dims) {
    return '$count Vektoren mit je $dims Zahlen';
  }

  @override
  String get pgSimilarity => 'Ähnlichkeit';

  @override
  String pgPinned(String model) {
    return 'Dieser Key nutzt für Embeddings jetzt immer $model, damit Ihre Vektoren vergleichbar bleiben.';
  }

  @override
  String get pgImageHint => 'Beschreiben Sie das Bild, das Sie möchten.';

  @override
  String get pgImageRun => 'Bild erstellen';

  @override
  String get pgSize => 'Größe';

  @override
  String get pgSpeechHint => 'Schreiben Sie, was vorgelesen werden soll.';

  @override
  String get pgSpeechRun => 'Vorlesen';

  @override
  String get pgVoice => 'Stimme';

  @override
  String get pgVoiceDefault => 'Standardstimme';

  @override
  String get pgPlay => 'Abspielen';

  @override
  String get pgStop => 'Stopp';

  @override
  String get pgDownload => 'Herunterladen';

  @override
  String get pgTranscribeHint =>
      'Wählen Sie eine Aufnahme (bis 25 MB) und NeoRouter macht Text daraus.';

  @override
  String get pgChooseFile => 'Audiodatei wählen';

  @override
  String get pgUseSpeech => 'Vorgelesenen Text nehmen';

  @override
  String get pgTranscribeRun => 'Transkribieren';

  @override
  String get pgTranslate => 'Ins Englische übersetzen';

  @override
  String get pgCheckHint =>
      'Fügen Sie eine Nachricht ein. Ein System-One-Modell entscheidet in Sekundenbruchteilen, ob sie unbedenklich ist.';

  @override
  String get pgCheckRun => 'Prüfen';

  @override
  String get pgSafe => 'Unbedenklich';

  @override
  String get pgCheckSafety => 'Schädliche Inhalte';

  @override
  String get pgCheckInjection => 'Prompt-Angriffe';

  @override
  String get pgFlagged => 'Markiert';

  @override
  String get pgVideoHint =>
      'Beschreiben Sie eine kurze Szene. Videos dauern einige Minuten und sind nie gratis.';

  @override
  String get pgVideoRun => 'Video erstellen';

  @override
  String pgSeconds(String count) {
    return '$count Sekunden';
  }

  @override
  String pgVideoStatus(String status) {
    return 'Status: $status';
  }

  @override
  String get pgNoModels =>
      'Noch keine Ihrer Verbindungen bietet diese Art von Modell an.';

  @override
  String get pgAddProvider => 'Anbieter hinzufügen';

  @override
  String get unitPrice => 'Preis pro Einheit (USD)';

  @override
  String get unitImage => 'pro Bild';

  @override
  String get unitSecond => 'pro Sekunde';

  @override
  String get unitMinute => 'pro Audiominute';

  @override
  String get unitMchar => 'pro Million Zeichen';

  @override
  String get unitSearch => 'pro Suche';

  @override
  String get pgSearchHint =>
      'Durchsuchen Sie das Web mit Ihren Suchmaschinen. Chat-Modelle nutzen dieselben, wenn eine Anfrage die Websuche einschaltet.';

  @override
  String get pgSearchRun => 'Suchen';

  @override
  String get pgNoResults => 'Keine Treffer.';

  @override
  String get activityKind => 'Art';

  @override
  String unitPriceLabel(String price, String unit) {
    return '$price $unit';
  }

  @override
  String get unitKind => 'Abrechnung';

  @override
  String get navTeam => 'Netzwerk';

  @override
  String get teamTitle => 'Netzwerk';

  @override
  String get teamDescription =>
      'Lassen Sie andere beim Verwalten Ihres NeoRouter helfen. Sie legen pro Person fest, was sie sehen und ändern darf. Alles, was sie anlegen, gehört weiter Ihnen.';

  @override
  String get inviteSomeone => 'Jemanden einladen';

  @override
  String get teamMembersTitle => 'Personen in Ihrem Team';

  @override
  String get teamMembersHint =>
      'Diese Personen arbeiten in Ihrem Bereich mit den Rechten, die Sie ihnen geben.';

  @override
  String get noMembersTitle => 'Noch niemand dabei';

  @override
  String get noMembersMessage =>
      'Erstellen Sie einen Einladungslink und senden Sie ihn der Person. Sie braucht ein Konto auf diesem Server.';

  @override
  String get inviteLinksTitle => 'Offene Einladungslinks';

  @override
  String get inviteLinksHint =>
      'Wer einen offenen Link hat, kann beitreten. Widerrufen Sie Links, die Sie nicht mehr benötigen.';

  @override
  String get joinTeamTitle => 'Team einer anderen Person';

  @override
  String get joinTeamLabel => 'Einladungslink bekommen?';

  @override
  String get joinTeamHint =>
      'Treten Sie bei, um beim NeoRouter dieser Person mitzuhelfen. Ihr eigener Bereich bleibt, wie er ist.';

  @override
  String get useInviteLink => 'Einladungslink nutzen';

  @override
  String memberOfTitle(String name) {
    return 'Sie sind im Team von $name';
  }

  @override
  String get memberOfHint =>
      'Wechseln Sie in der Seitenleiste den Bereich, um dort zu arbeiten.';

  @override
  String get youMay => 'Sie dürfen';

  @override
  String openSpaceOf(String name) {
    return 'Bereich von $name öffnen';
  }

  @override
  String get leaveTeam => 'Team verlassen';

  @override
  String leaveTeamConfirm(String name) {
    return 'Team von $name verlassen? Sie verlieren den Zugriff, bis Sie wieder eingeladen werden. Was Sie dort angelegt haben, bleibt.';
  }

  @override
  String get editPermissions => 'Rechte ändern';

  @override
  String permissionsFor(String name) {
    return 'Was $name darf';
  }

  @override
  String get removeMember => 'Aus dem Team entfernen';

  @override
  String removeMemberConfirm(String name) {
    return '$name entfernen? Der Zugriff endet sofort. Keys und Anbieter, die die Person angelegt hat, bleiben.';
  }

  @override
  String get noPermissions => 'Noch nichts';

  @override
  String permissionCount(String count) {
    return '$count Rechte';
  }

  @override
  String get permView => 'Ansehen';

  @override
  String get permCreate => 'Erstellen';

  @override
  String get permEdit => 'Ändern';

  @override
  String get permDelete => 'Löschen';

  @override
  String get permActivityView => 'Aktivität und Kosten ansehen';

  @override
  String get permPlaygroundUse => 'Playground nutzen';

  @override
  String get permProvidersManage => 'Hinzufügen und ändern';

  @override
  String get permModelsManage => 'Modelle an- und ausschalten';

  @override
  String get presetView => 'Nur ansehen';

  @override
  String get presetKeys => 'API-Keys verwalten';

  @override
  String get presetFull => 'Alles';

  @override
  String get inviteLabel => 'Name';

  @override
  String get inviteLabelHint => 'Für wen ist der Link?';

  @override
  String get inviteExpiry => 'Link gilt';

  @override
  String get expiry24h => '24 Stunden';

  @override
  String get expiry7d => '7 Tage';

  @override
  String get expiry30d => '30 Tage';

  @override
  String get expiryNever => 'Bis zum Widerruf';

  @override
  String get inviteSingleUseLabel => 'Nur für eine Person';

  @override
  String get inviteSingleUseHint =>
      'Der Link funktioniert nicht mehr, sobald jemand beigetreten ist.';

  @override
  String get invitePermissionsLabel => 'Was die Person darf';

  @override
  String get createInviteLink => 'Link erstellen';

  @override
  String get inviteLinkTitle => 'Einladungslink bereit';

  @override
  String get inviteLinkBody =>
      'Senden Sie diesen Link der Person. Er wird nur jetzt angezeigt; Sie können ihn jederzeit widerrufen.';

  @override
  String get inviteUntitled => 'Einladungslink';

  @override
  String get inviteSingleUse => 'Eine Person';

  @override
  String inviteReusable(String count) {
    return 'Mehrfach · $count× genutzt';
  }

  @override
  String get inviteNoExpiry => 'Ohne Ablauf';

  @override
  String inviteExpires(String date) {
    return 'Bis $date';
  }

  @override
  String get inviteLinkField => 'Einladungslink';

  @override
  String get inviteLinkFieldHint => 'Fügen Sie den erhaltenen Link ein';

  @override
  String get inviteCheck => 'Link prüfen';

  @override
  String invitePreview(String name) {
    return 'Dem Team von $name beitreten?';
  }

  @override
  String get invitePreviewHint =>
      'Sie können dann in diesem Bereich mit diesen Rechten arbeiten:';

  @override
  String get joinTeam => 'Team beitreten';

  @override
  String get spaceLabel => 'Bereich';

  @override
  String get mySpace => 'Mein Bereich';

  @override
  String spaceOf(String name) {
    return 'Bereich von $name';
  }

  @override
  String get switchSpace => 'Bereich wechseln';

  @override
  String createdBy(String name) {
    return 'Erstellt von $name';
  }

  @override
  String get formerMember => 'einem früheren Mitglied';

  @override
  String inTeamOf(String name) {
    return 'im Team von $name';
  }

  @override
  String get teamActivityTitle => 'Team-Aktivität';

  @override
  String get teamActivityHint =>
      'Einladungen, Beitritte und geänderte Rechte auf dem ganzen Server.';

  @override
  String get teamActivityEmpty => 'Bisher ist nichts passiert.';

  @override
  String get teamTabPeople => 'Team';

  @override
  String get teamTabPool => 'Pools';

  @override
  String get poolDescription =>
      'Teilen Sie Gratis-Kapazität mit Freunden, die einen eigenen NeoRouter betreiben. Niemand gibt Schlüssel heraus: Jede Anfrage läuft auf dem Server dessen, der teilt.';

  @override
  String get poolEmptyTitle => 'Noch in keinem Pool';

  @override
  String get poolEmptyMessage =>
      'Starten Sie einen und laden Sie andere ein, oder treten Sie mit einem Link bei, den Sie bekommen haben.';

  @override
  String get poolCreate => 'Pool starten';

  @override
  String get poolJoin => 'Mit Link beitreten';

  @override
  String get poolTrustNotice =>
      'Anfragen über den Pool laufen auf dem Server eines Partners. NeoRouter speichert dort keine Inhalte und blendet Geheimnisse vorher aus. Wer den Server betreibt, könnte Inhalte aber technisch sehen. Teilen Sie nur mit Menschen, denen Sie vertrauen.';

  @override
  String get poolTosNotice =>
      'Manche Anbieter erlauben nicht, Gratis-Zugang mit anderen zu teilen. Prüfen Sie ihre Bedingungen, bevor Sie eine Verbindung teilen.';

  @override
  String get poolInvite => 'Einladen';

  @override
  String get poolInviteTitle => 'Pool-Einladungslink';

  @override
  String get poolInviteBody =>
      'Senden Sie diesen Link oder den fertigen Text unten an jemanden mit eigenem NeoRouter. Der Link öffnet eine Seite, die zum eigenen NeoRouter führt, um dort beizutreten. Er funktioniert einmal und läuft nach 7 Tagen ab.';

  @override
  String get poolStateOnline => 'Online';

  @override
  String get poolStateOffline => 'Nicht erreichbar';

  @override
  String get poolStateConnecting => 'Verbindet';

  @override
  String get poolStatePaused => 'Pausiert';

  @override
  String get poolBalanceNew => 'Neu';

  @override
  String get poolBalanceBalanced => 'Ausgewogen';

  @override
  String get poolBalanceGiving => 'Sie geben mehr';

  @override
  String get poolBalanceTaking => 'Sie nehmen mehr';

  @override
  String get poolPausePartner => 'Diesen Partner pausieren';

  @override
  String get poolResumePartner => 'Diesen Partner fortsetzen';

  @override
  String get poolRemoveMember => 'Aus dem Pool entfernen';

  @override
  String poolRemoveConfirm(String name) {
    return '$name verliert sofort den Zugang zum Pool.';
  }

  @override
  String get poolShareTitle => 'Was Sie teilen';

  @override
  String get poolShareHint =>
      'Gratis-Modelle der Verbindungen, die Sie auswählen; über ⋯ legen Sie pro Verbindung fest, ob auch Abo- oder bezahlte Modelle geteilt werden. Ihre eigenen Anfragen gehen immer vor.';

  @override
  String get classificationTitle => 'Gratis oder bezahlt';

  @override
  String get classificationAuto => 'Automatisch';

  @override
  String get classificationFree => 'Alles gratis';

  @override
  String get classificationPaid => 'Alles bezahlt';

  @override
  String get classificationHint =>
      'Automatisch nutzt, was NeoRouter für jedes Modell ermittelt hat. Legen Sie es selbst fest, wenn das nicht stimmt; eine Einstellung an einem einzelnen Modell geht weiter vor.';

  @override
  String get classificationFreeWarning =>
      'Nur wenn diese Verbindung Sie nie etwas kostet: Jedes Modell gilt dann als gratis, auch für Keys, die nur Gratis-Modelle nutzen dürfen.';

  @override
  String get poolActivityGiven => 'Was Partner von Ihnen genutzt haben';

  @override
  String get poolActivityTaken => 'Was Sie von Partnern genutzt haben';

  @override
  String get poolActivityGivenMetric => 'Gegeben';

  @override
  String get poolActivityTakenMetric => 'Genommen';

  @override
  String get poolActivityCost => 'Hat Sie gekostet';

  @override
  String get poolActivityCostCaption => 'durch geteilte Bezahl-Modelle';

  @override
  String get poolActivityByPartner => 'Nach Partner';

  @override
  String get poolActivityEmptyTitle => 'Noch nichts geteilt';

  @override
  String get poolActivityEmpty =>
      'Sobald Partner Ihre Verbindungen nutzen oder Sie ihre, erscheint es hier. Gespeichert werden nur Zahlen, nie Inhalte.';

  @override
  String poolRankingLine(String requests, String tokens) {
    return '$requests · $tokens Tokens';
  }

  @override
  String get poolKindsMenu => 'Auswählen, was geteilt wird';

  @override
  String poolKindsTitle(String name) {
    return 'Was $name teilt';
  }

  @override
  String get poolKindsHint =>
      'Partner nutzen zuerst Gratis-Modelle, dann Abo-, dann bezahlte Modelle.';

  @override
  String get poolKindFreeHint => 'Kosten Sie nie etwas.';

  @override
  String get poolKindPlanHint =>
      'Verbrauchen die Limits Ihres Abos. Viele Abos erlauben kein Teilen.';

  @override
  String get poolKindPaidBilled => 'Werden Ihnen nach Verbrauch berechnet.';

  @override
  String get poolKindPaidBalance => 'Verbrauchen Ihr Guthaben.';

  @override
  String get poolKindNone => 'Diese Verbindung hat keine.';

  @override
  String get poolKindsApply => 'Übernehmen';

  @override
  String poolPlanModels(String count) {
    return '$count Abo-Modelle';
  }

  @override
  String poolPaidModels(String count) {
    return '$count bezahlte Modelle';
  }

  @override
  String poolPlanConfirmTitle(String name) {
    return 'Abo von $name teilen?';
  }

  @override
  String poolPlanConfirmBody(String pool) {
    return 'Partner in $pool können dann auch dieses Abo nutzen, wenn kein Gratis-Modell passt. Das verbraucht die Limits Ihres Abos, und viele Abos erlauben kein Teilen. Ihre Tageslimits für Partner gelten weiter.';
  }

  @override
  String get poolPlanConfirm => 'Abo teilen';

  @override
  String get filterPool => 'Pool';

  @override
  String get modelsPoolHint =>
      'Was Ihre Pool-Partner mit Ihnen teilen. Nur Keys mit Pool-Zugang nutzen diese Modelle, und sie kosten Sie nichts.';

  @override
  String poolViaPartner(String name) {
    return 'über $name';
  }

  @override
  String poolPaidConfirmTitle(String name) {
    return 'Bezahlte Modelle von $name teilen?';
  }

  @override
  String poolPaidConfirmBilled(String pool) {
    return 'Partner in $pool können dann die bezahlten Modelle dieser Verbindung nutzen. Das kostet Sie echtes Geld, abgerechnet vom Anbieter. Ihre Tageslimits für Partner gelten weiter.';
  }

  @override
  String poolPaidConfirmPrepaid(String pool) {
    return 'Partner in $pool können dann die bezahlten Modelle dieser Verbindung nutzen. Das verbraucht Ihr Guthaben. Ihre Tageslimits für Partner gelten weiter.';
  }

  @override
  String get poolPaidConfirm => 'Bezahlte teilen';

  @override
  String get poolShareNone =>
      'Noch keine Ihrer Verbindungen hat Gratis-Modelle.';

  @override
  String poolFreeModels(String count) {
    return '$count Gratis-Modelle';
  }

  @override
  String get poolLimitsTitle => 'Anteil pro Partner';

  @override
  String get poolLimitsAutoHint =>
      'Automatisch und fair: Jeder Partner bekommt gleich viel; wer Ihnen mehr gibt, bekommt bis zu dreimal so viel, wer nur nimmt, die Hälfte. Von jeder Verbindung bleibt Ihnen, was Sie an dem Tag sonst noch brauchen, nach Ihrer letzten Woche; den Rest nutzen Partner.';

  @override
  String poolPartnerCaps(String requests, String tokens, String concurrent) {
    return 'Heute: $requests Anfragen · $tokens Tokens · $concurrent gleichzeitig';
  }

  @override
  String get poolLimitsNoPartners =>
      'Die Limits erscheinen hier, sobald jemand beitritt.';

  @override
  String get poolUnlimited => 'Ohne Limits teilen';

  @override
  String get poolUnlimitedHint =>
      'Partner können Ihre geteilten Verbindungen so viel nutzen, wie sie möchten. Ihre eigenen Anfragen haben weiter Vorrang.';

  @override
  String get poolUnlimitedOnHint =>
      'Kein Tagesanteil und nichts für Sie zurückgehalten: Partner nutzen alles, was Ihre geteilten Verbindungen hergeben.';

  @override
  String get poolUnlimitedConfirmTitle => 'Ohne Limits teilen?';

  @override
  String poolUnlimitedConfirmBody(String pool) {
    return 'Partner in $pool können Ihre geteilten Verbindungen dann so viel nutzen, wie sie möchten. Der faire Tagesanteil und Ihr zurückgehaltener Teil sind aus, ein fleißiger Partner kann also die Gratis-Limits einer Verbindung aufbrauchen. Ihre eigenen Anfragen haben weiter Vorrang, und Sie können das jederzeit wieder ausschalten.';
  }

  @override
  String get poolUnlimitedConfirm => 'Ohne Limits teilen';

  @override
  String get graphNoLimit => 'Kein Limit';

  @override
  String get poolLimitsAdvanced => 'Feste Limits (erweitert)';

  @override
  String get poolLimitsAdvancedHint =>
      'Leer lassen heißt automatisch. Ein Wert, den Sie setzen, gilt für jeden Partner in diesem Pool, egal wie viel er gibt.';

  @override
  String get poolLimitAutomatic => 'Automatisch';

  @override
  String get poolLimitRequests => 'Anfragen pro Tag';

  @override
  String get poolLimitTokens => 'Tokens pro Tag';

  @override
  String get poolLimitConcurrent => 'Anfragen gleichzeitig';

  @override
  String get poolLimitReserve => 'Für Sie reserviert (%)';

  @override
  String get poolLimitReserveHint =>
      'Leer: so viel, wie Sie heute sonst noch brauchen, nach Ihrer letzten Woche. Eine Zahl hält diesen Anteil jedes Kontingents frei.';

  @override
  String get poolLeave => 'Pool verlassen';

  @override
  String get poolClose => 'Pool schließen';

  @override
  String poolLeaveConfirm(String name) {
    return '$name verlassen? Partner verlieren sofort den Zugang zu Ihren Verbindungen und Sie zu ihren.';
  }

  @override
  String poolCloseConfirm(String name) {
    return '$name schließen? Als Gastgeber beenden Sie den Pool damit für alle.';
  }

  @override
  String get poolCreateTitle => 'Pool starten';

  @override
  String get poolNameLabel => 'Name des Pools';

  @override
  String get poolSelfNameLabel => 'Ihr Name im Pool';

  @override
  String get poolSelfNameHint => 'Partner sehen diesen Namen.';

  @override
  String get poolJoinTitle => 'Einem Pool beitreten';

  @override
  String get poolLinkLabel => 'Einladungslink';

  @override
  String get poolCheckLink => 'Link prüfen';

  @override
  String poolJoinPreview(String name) {
    return '$name beitreten?';
  }

  @override
  String poolJoinMembers(String host, String count) {
    return 'Gastgeber $host · $count Mitglieder';
  }

  @override
  String get poolInfoTooltip => 'Über den Pool';

  @override
  String get keyPoolLabel => 'Pool mitbenutzen';

  @override
  String get keyPoolHint =>
      'Nutzt auch Gratis-Modelle von Partnern, vor allem wenn Ihre ausgelastet sind.';

  @override
  String get keyPoolChip => 'Pool';

  @override
  String get poolKeysWithoutPoolOne =>
      '1 API-Schlüssel nutzt nur Ihre eigenen Verbindungen und erreicht den Pool daher nie.';

  @override
  String poolKeysWithoutPool(String count) {
    return '$count API-Schlüssel nutzen nur Ihre eigenen Verbindungen und erreichen den Pool daher nie.';
  }

  @override
  String get poolKeysUsePool => 'Überall Pool nutzen';

  @override
  String get poolKeysUsePoolDone => 'Alle Schlüssel nutzen jetzt den Pool.';

  @override
  String get settingsPoolTitle => 'Pool';

  @override
  String get settingsKeepSensitive => 'Sehr sensible Anfragen nie an den Pool';

  @override
  String get settingsKeepSensitiveHint =>
      'Anfragen mit Passwörtern, Schlüsseln, Karten- oder Ausweisnummern oder den Daten vieler Personen bleiben auf Ihren eigenen Verbindungen. Eindeutige Fälle werden erkannt, nicht jedes Geheimnis.';

  @override
  String get homePoolPaused => 'Gerade pausiert: Sie nutzen und geben nichts.';

  @override
  String get keptPrivateTag => 'Privat gehalten';

  @override
  String get poolHostYou => 'Sie sind Gastgeber';

  @override
  String poolPartnersCount(String count, String online) {
    return '$count Partner · $online online';
  }

  @override
  String get poolNoPartnersShort => 'Noch keine Partner';

  @override
  String get poolTabSharing => 'Teilen';

  @override
  String get poolTabSettings => 'Einstellungen';

  @override
  String pickerSelected(String selected, String total) {
    return '$selected von $total ausgewählt';
  }

  @override
  String get pickerAll => 'Alle';

  @override
  String get pickerNone => 'Keine';

  @override
  String get pickerSearch => 'Verbindung suchen';

  @override
  String get poolDiscard => 'Verwerfen';

  @override
  String get poolAgreeCreate => 'Verstanden, Pool starten';

  @override
  String get poolAgreeJoin => 'Verstanden, beitreten';

  @override
  String poolShareDialogTitle(String name) {
    return '$name teilen in';
  }

  @override
  String get poolShareInPools => 'In Pools teilen …';

  @override
  String get homePoolsTitle => 'Pools';

  @override
  String poolInviteText(String host, String pool, String link) {
    return 'Hallo! $host lädt Sie in den NeoRouter-Pool „$pool“ ein, in dem unsere NeoRouter KI-Kapazität teilen. Öffnen Sie diesen Link und geben Sie die Adresse Ihres eigenen NeoRouter ein: $link\n(Er funktioniert einmal und läuft nach 7 Tagen ab.)';
  }

  @override
  String get poolInviteCopyText => 'Einladungstext kopieren';

  @override
  String get poolInviteTextLanguage => 'Sprache des Textes';

  @override
  String get galleryFilterAll => 'Alle';

  @override
  String get galleryFilterFree => 'Gratis';

  @override
  String get galleryFilterPlans => 'Abos';

  @override
  String get galleryFilterPayg => 'Nach Verbrauch';

  @override
  String get galleryFilterTools => 'Suche & Wetter';

  @override
  String get galleryFilterOwn => 'Lokal & eigene';

  @override
  String galleryCount(String count) {
    return '$count Anbieter';
  }

  @override
  String get galleryNoMatch =>
      'Kein Anbieter passt. Ein eigener OpenAI-kompatibler Endpunkt funktioniert mit fast jedem Dienst.';

  @override
  String get costTagFree => 'Gratis';

  @override
  String get costTagFreeModels => 'Gratis-Modelle';

  @override
  String get costTagPlan => 'Abo';

  @override
  String get costTagPayg => 'Nach Verbrauch';

  @override
  String get costTagConnected => 'Verbunden';

  @override
  String get costSummaryFree => 'Gratis-Tarif ohne Karte';

  @override
  String get costSummaryFreeModels => 'Einige Modelle sind gratis';

  @override
  String get costSummaryPlan => 'Ein Abo, das Sie schon bezahlen';

  @override
  String get costSummaryPayg => 'Sie zahlen, was Sie nutzen';

  @override
  String costChecked(String date) {
    return 'Geprüft am $date';
  }

  @override
  String get costSource => 'Quelle';

  @override
  String get providerWebsite => 'Website';

  @override
  String get providerGetKey => 'Key holen';

  @override
  String get statSuccessRate => 'Erfolgsquote';

  @override
  String get statCost => 'Ausgegeben';

  @override
  String get statTokens => 'Tokens';

  @override
  String get statFreeShare => 'Gratis bedient';

  @override
  String get statLatency => 'Ø Latenz';

  @override
  String get statFallbacks => 'Mit Fallback';

  @override
  String statInOut(String input, String output) {
    return '$input rein · $output raus';
  }

  @override
  String get poolAlreadyMember => 'Sie sind schon in diesem Pool.';

  @override
  String get poolLoadFailed => 'Pools konnten nicht geladen werden.';

  @override
  String get networkDescription =>
      'Teilen Sie Gratis-Kapazität mit anderen NeoRouter-Instanzen und lassen Sie Personen beim Verwalten helfen.';

  @override
  String get statBalance => 'Ihre Bilanz';

  @override
  String get statModels => 'Geteilte Modelle';

  @override
  String statOnlineValue(String online, String total) {
    return '$online von $total';
  }

  @override
  String get statOnline => 'Mitglieder online';

  @override
  String get balanceTheyTake => 'Nimmt mehr';

  @override
  String get balanceTheyGive => 'Gibt mehr';

  @override
  String get panelEditSharing => 'Was Sie teilen ändern';

  @override
  String get panelBalance => 'Bilanz diese Woche';

  @override
  String panelRequests(String count) {
    return '$count Anfragen';
  }

  @override
  String get panelTook => 'Heute genommen';

  @override
  String get panelGave => 'Heute gegeben';

  @override
  String panelSharesPartner(String models, String percent) {
    return 'Teilt $models Modelle mit Ihnen, für Sie gratis, $percent % der Modelle in diesem Pool.';
  }

  @override
  String panelSharesYou(String connections, String models, String percent) {
    return 'Sie teilen $connections Verbindungen mit $models Modellen, $percent % der Modelle in diesem Pool.';
  }

  @override
  String memberCaptionPartner(String models) {
    return '$models Modelle';
  }

  @override
  String memberCaptionYou(String connections, String models) {
    return '$connections Verb. · $models Modelle';
  }

  @override
  String poolMemberYou(String name) {
    return '$name (Sie)';
  }

  @override
  String get legendRing => 'Ring: Anteil an den geteilten Modellen';

  @override
  String get legendOffline => 'nicht erreichbar';

  @override
  String get legendTakes => 'nimmt aus dem Pool';

  @override
  String get legendGives => 'gibt in den Pool';

  @override
  String graphRequestsToday(String count) {
    return '$count Anfragen heute';
  }

  @override
  String graphShareUsed(String used, String total) {
    return '$used von $total Anfragen genutzt';
  }

  @override
  String get graphFreeToday => 'HEUTE FREI';

  @override
  String get poolTabOverview => 'Übersicht';

  @override
  String get poolViaHost => 'Über den Gastgeber';

  @override
  String get poolRelayDown =>
      'Gerade nicht mit dem Gastgeber verbunden; das Verbinden läuft von selbst.';

  @override
  String get poolRelayLabel => 'Partner über mich verbinden';

  @override
  String get poolRelayHint =>
      'Mitglieder ohne öffentliche Adresse nehmen über Ihren NeoRouter teil. Ihre Anfragen laufen über Ihre Internetleitung, Ende-zu-Ende verschlüsselt, Sie können sie also nicht lesen.';

  @override
  String get poolRelaySelfLabel => 'Wie Sie teilnehmen';

  @override
  String get poolRelaySelfVia =>
      'Über den Gastgeber: Ihr NeoRouter braucht keine öffentliche Adresse. Anfragen laufen verschlüsselt über den Gastgeber, er kann sie nicht lesen.';

  @override
  String get poolRelaySelfDirect =>
      'Direkt, über die eigene Adresse Ihres NeoRouter.';

  @override
  String get poolLeaveHint =>
      'Partner verlieren sofort den Zugang zu Ihren Verbindungen und Sie zu ihren.';

  @override
  String get poolCloseHint => 'Beendet den Pool für alle Partner.';

  @override
  String teamEventInviteCreate(String actor) {
    return '$actor hat einen Einladungslink erstellt';
  }

  @override
  String teamEventInviteRevoke(String actor) {
    return '$actor hat einen Einladungslink widerrufen';
  }

  @override
  String teamEventJoin(String actor, String subject) {
    return '$actor ist dem Team von $subject beigetreten';
  }

  @override
  String teamEventPermissions(String actor, String subject) {
    return '$actor hat die Rechte von $subject geändert';
  }

  @override
  String teamEventRelease(String actor, String subject) {
    return '$actor hat $subject aus dem Team entfernt';
  }

  @override
  String teamEventLeave(String actor, String subject) {
    return '$actor hat das Team von $subject verlassen';
  }

  @override
  String get taskChat => 'Smalltalk';

  @override
  String get taskCoding => 'Programmieren';

  @override
  String get taskMath => 'Mathe';

  @override
  String get taskReasoning => 'Nachdenken';

  @override
  String get taskWriting => 'Schreiben';

  @override
  String get taskTranslation => 'Übersetzen';

  @override
  String get taskSummarization => 'Zusammenfassen';

  @override
  String get taskExtraction => 'Daten herausziehen';

  @override
  String get taskTerminal => 'Arbeit im Terminal';

  @override
  String get taskBrowser => 'Browser und Bildschirm steuern';

  @override
  String get taskAgent => 'Agentenarbeit mit Tools';

  @override
  String get taskVision => 'Bilder';

  @override
  String get taskLongContext => 'Lange Dokumente';

  @override
  String get taskKnowledge => 'Wissensfrage';

  @override
  String get taskGeneral => 'Allgemein';

  @override
  String get taskEasy => 'leicht';

  @override
  String get taskMedium => 'mittel';

  @override
  String get taskHard => 'schwer';

  @override
  String taskRecognised(String task, String difficulty) {
    return 'Erkannt als $task · $difficulty';
  }

  @override
  String get previewPromptLabel => 'Prompt ausprobieren';

  @override
  String get previewPromptHint =>
      'NeoRouter liest, worum es in einem Prompt geht und wie schwer er ist, und wägt dann die Benchmarks und Erfahrungswerte jedes Modells für diese Art von Aufgabe ab.';

  @override
  String get previewPromptTry => 'Ausprobieren';

  @override
  String get detailTask => 'Aufgabe';

  @override
  String get homeCapacityTitle => 'Rund um die Uhr';

  @override
  String homeCapacityValue(String count) {
    return '$count Tokens am Tag';
  }

  @override
  String homeCapacityCaption(String hour, String providers) {
    return 'So viel könnten Ihre Gratis-Modelle im Dauerbetrieb verarbeiten: etwa $hour Tokens pro Stunde, nach den Nutzungslimits von $providers Anbietern.';
  }

  @override
  String homeCapacityPerMinute(String count) {
    return 'Dazu bis zu $count Tokens pro Minute von Anbietern, die nur ein Minutenlimit nennen.';
  }

  @override
  String homeCapacityUnknown(String models) {
    return '$models weitere Gratis-Modelle nennen kein Limit und sind nicht mitgezählt.';
  }

  @override
  String homeCapacityObserved(String best, String average) {
    return 'Tatsächlich genutzt: $best am stärksten Gratis-Tag, $average an einem durchschnittlichen Tag (letzte 30 Tage).';
  }

  @override
  String get homeCapacityNone =>
      'Für keines Ihrer Gratis-Modelle ist bisher ein Tageslimit bekannt, daher gibt es keine Tagessumme.';

  @override
  String get keyLimitsTitle => 'Limits';

  @override
  String get keyNoLimitHint => 'Lassen Sie ein Feld leer für kein Limit.';

  @override
  String get keyRateLimit => 'Rate-Limit';

  @override
  String get keyRequestsPerMinute => 'Anfragen pro Minute';

  @override
  String get keyTokenLimit => 'Token-Limit';

  @override
  String get keyTokensPer => 'Tokens pro';

  @override
  String get keyTokenHint =>
      'Zählt die Tokens auf Gratis- und Abo-Modellen. Ist es erreicht, wartet der Key bis zum Zurücksetzen.';

  @override
  String get keyTokenFallsBack =>
      'Zählt die Tokens auf Gratis- und Abo-Modellen. Ist es erreicht, übernehmen Bezahl-Modelle im Rahmen des Budgets.';

  @override
  String tokensUsedOf(String used, String limit) {
    return '$used von $limit Tokens';
  }

  @override
  String get styleKindsTitle => 'Welche Modelle';

  @override
  String get styleKindsHint =>
      '„Bei Bedarf“-Modelle springen nur ein, wenn die bevorzugten nicht antworten können.';

  @override
  String get styleKindPrefer => 'Bevorzugt';

  @override
  String get styleKindIfNeeded => 'Bei Bedarf';

  @override
  String get styleKindNever => 'Nie';

  @override
  String get stylePrioritiesTitle => 'Was am wichtigsten ist';

  @override
  String get stylePriorityQuality => 'Qualität';

  @override
  String get stylePriorityQualityHint => 'Klügere, fähigere Antworten';

  @override
  String get stylePrioritySpeed => 'Tempo';

  @override
  String get stylePrioritySpeedHint =>
      'Antworten beginnen früher und sind schneller fertig';

  @override
  String get stylePriorityReliability => 'Zuverlässigkeit';

  @override
  String get stylePriorityReliabilityHint => 'Modelle, die selten ausfallen';

  @override
  String get stylePriorityCost => 'Geld sparen';

  @override
  String get stylePriorityCostHint =>
      'Günstigere Modelle, Gratis-Modelle zuerst';

  @override
  String get styleLevel0 => 'Unwichtig';

  @override
  String get styleLevel1 => 'Etwas';

  @override
  String get styleLevel2 => 'Wichtig';

  @override
  String get styleLevel3 => 'Sehr wichtig';

  @override
  String get styleMoreTitle => 'Feinschliff';

  @override
  String get styleQualityFloor => 'Niedrigste erlaubte Qualität';

  @override
  String get styleQualityAny => 'Jedes Modell';

  @override
  String get styleQualityDecent => 'Ordentlich und besser';

  @override
  String get styleQualityGood => 'Gut und besser';

  @override
  String get styleQualityTop => 'Nur Spitzenmodelle';

  @override
  String get stylePriceCap => 'Preisgrenze für Bezahl-Modelle';

  @override
  String get stylePriceAny => 'Jeder Preis';

  @override
  String get stylePricePremium => 'Bis zu Premium-Modellen';

  @override
  String get stylePriceMid => 'Mittlere Preise und darunter';

  @override
  String get stylePriceCheap => 'Nur günstige Modelle';

  @override
  String get stylePriceVeryCheap => 'Nur sehr günstige';

  @override
  String stylePriceDetail(String price) {
    return 'Antworten kosten höchstens $price pro 750.000 Wörter';
  }

  @override
  String get styleVariety => 'Abwechslung';

  @override
  String get styleVarietyLow => 'Beim besten Modell bleiben';

  @override
  String get styleVarietyMid => 'Auf einige gute Modelle verteilen';

  @override
  String get styleVarietyHigh => 'Breit verteilen';

  @override
  String get styleAdaptive => 'Stärkere Modelle für schwere Anfragen';

  @override
  String get styleAdaptiveHint =>
      'Lange, code-lastige oder Tool-Anfragen bevorzugen klügere Modelle.';

  @override
  String get styleSkipProviders => 'Weglassen';

  @override
  String get styleSkipProvidersHint =>
      'Verbindungen, die dieser Stil nie nutzt.';

  @override
  String connectTitle(String name) {
    return '$name verbinden?';
  }

  @override
  String connectSubtitle(String name) {
    return '$name möchte einen eigenen Key für Ihren NeoRouter. Sie bestimmen, was die App nutzen darf, und können sie jederzeit unter API-Keys trennen.';
  }

  @override
  String connectSendsTo(String host) {
    return 'Der Key geht an $host';
  }

  @override
  String get connectInsecure =>
      'Diese Adresse ist nicht verschlüsselt. Fahren Sie nur fort, wenn es Ihr eigenes Gerät oder Netzwerk ist.';

  @override
  String get connectDeviceHint =>
      'Die App wartet auf einem anderen Gerät und holt sich den Key selbst ab.';

  @override
  String get connectWantsToUse => 'Die App möchte nutzen';

  @override
  String connectInSpace(String name) {
    return 'Der Key wird in $name erstellt.';
  }

  @override
  String get connectApprove => 'Verbinden';

  @override
  String get connectDeny => 'Ablehnen';

  @override
  String get connectCodeTitle => 'App verbinden';

  @override
  String get connectCodeSubtitle =>
      'Geben Sie den Code ein, den die App Ihnen anzeigt.';

  @override
  String get connectCodeField => 'Code';

  @override
  String get connectCodeContinue => 'Weiter';

  @override
  String connectDoneTitle(String name) {
    return '$name ist verbunden';
  }

  @override
  String get connectDoneBody =>
      'Sie können zur App zurückkehren. Um sie später zu trennen, widerrufen Sie ihren Key unter API-Keys.';

  @override
  String get connectDeniedTitle => 'Abgelehnt';

  @override
  String connectDeniedBody(String name) {
    return '$name hat keinen Key bekommen.';
  }

  @override
  String get connectFailedTitle => 'Diese Verbindung hat nicht geklappt';

  @override
  String get connectOpenNeoRouter => 'NeoRouter öffnen';

  @override
  String get connectNoPermission =>
      'Der Team-Inhaber erlaubt Ihnen hier keine Keys. Wechseln Sie in Ihren eigenen Bereich, um die App zu verbinden.';

  @override
  String get connectedAppsTitle => 'Verbundene Apps';

  @override
  String get connectedAppsHint =>
      'Apps, die sich mit NeoRouter angemeldet haben. Widerrufen Sie eine, um sie zu trennen.';

  @override
  String connectedVia(String host) {
    return 'Verbunden · $host';
  }

  @override
  String get connectedApp => 'Verbundene App';

  @override
  String get keyKindsHint =>
      'Schalten Sie aus, was dieser Key nie nutzen soll, z. B. Textmodelle für eine Sprach-App.';

  @override
  String get keyKindsNone => 'Wählen Sie mindestens eine Art.';

  @override
  String get pickModelAllKinds => 'Alle Arten';

  @override
  String get liveNow => 'Live';

  @override
  String get liveQuiet => 'Gerade kein Verkehr';

  @override
  String get liveWaiting => 'Warten auf die erste Anfrage';

  @override
  String get liveWaitingChip => 'wartet auf ein freies Modell';

  @override
  String liveQueued(String count) {
    return '$count warten auf ein freies Modell';
  }

  @override
  String get liveLoading => 'Lädt …';

  @override
  String get liveLoadingTraffic => 'Ihre Anfragen werden geladen …';

  @override
  String get liveOther => 'Andere';

  @override
  String get liveYourApp => 'Ihre App';

  @override
  String get liveAddProvider => 'Verbindung hinzufügen';

  @override
  String get liveListening => 'wartet';

  @override
  String get liveRouting => 'leitet weiter';

  @override
  String liveScoring(String count) {
    return 'bewertet $count';
  }

  @override
  String liveInFlight(String count) {
    return '$count unterwegs';
  }

  @override
  String liveRequests(String count) {
    return '$count Anfragen';
  }

  @override
  String liveSummary(String count, String free, String caught, String ms) {
    return 'Letzte $count: $free % gratis · $caught gerettet · Ø $ms ms';
  }

  @override
  String get liveLegendRequest => 'Anfrage';

  @override
  String get liveLegendAnswer => 'Antwort';

  @override
  String get liveLegendFailure => 'Fehlversuch';

  @override
  String get liveMore => 'Details';

  @override
  String get homeTokens => 'Tokens';

  @override
  String homeTokensCaption(String count) {
    return '$count Anfragen';
  }

  @override
  String get activityAllKeys => 'Alle API-Keys';

  @override
  String activityKeysCount(String count) {
    return '$count Keys';
  }

  @override
  String get activityRevoked => 'widerrufen';

  @override
  String providerAccountsCount(String count) {
    return '$count Konten';
  }

  @override
  String providerAccountsWorking(String count) {
    return '$count funktionieren';
  }

  @override
  String providerAccountsProblems(String count) {
    return '$count brauchen Aufmerksamkeit';
  }

  @override
  String get providerShowAccounts => 'Konten zeigen';

  @override
  String get providerHideAccounts => 'Konten ausblenden';

  @override
  String get pgMode => 'Modus';

  @override
  String get pgGroupText => 'Text';

  @override
  String get pgGroupCreate => 'Erstellen';

  @override
  String get pgGroupListen => 'Hören';

  @override
  String get pgGroupLookup => 'Nachschlagen';

  @override
  String get pgGroupOther => 'Mehr';

  @override
  String get pgGroupServices => 'Dienste';

  @override
  String get capEmail => 'E-Mail';

  @override
  String get capEmailHint =>
      'E-Mails aus Ihren Postfächern lesen, durchsuchen und senden, genau so, wie es der gewählte Schlüssel darf.';

  @override
  String get pgMailNoAccessTitle =>
      'Dieser Schlüssel kann noch keine E-Mails nutzen';

  @override
  String get pgMailNoAccessBody =>
      'Erlauben Sie ihm unter E-Mail-Zugriff in den Einstellungen des Schlüssels ein Postfach, dann probieren Sie es hier aus.';

  @override
  String get pgMailNoMailboxTitle => 'Kein Postfach für diesen Schlüssel';

  @override
  String get pgMailNoMailboxBody =>
      'Verbinden Sie ein Postfach und erlauben Sie diesem Schlüssel, es zu nutzen.';

  @override
  String get pgMailKeySettings => 'Schlüssel-Einstellungen';

  @override
  String get pgMailAsKey => 'Als Schlüssel';

  @override
  String get pgMailCompose => 'Verfassen';

  @override
  String get pgMailSearchHint => 'E-Mails durchsuchen';

  @override
  String get pgMailUnreadOnly => 'Ungelesen';

  @override
  String get pgMailEmptyFolder => 'Hier ist nichts.';

  @override
  String get pgMailNoResults => 'Keine E-Mail passt zu Ihrer Suche.';

  @override
  String get pgMailPickMessage =>
      'Wählen Sie eine E-Mail aus, um sie zu lesen.';

  @override
  String get pgMailLoadMore => 'Mehr anzeigen';

  @override
  String get pgMailNoSubject => '(kein Betreff)';

  @override
  String get pgMailTo => 'An';

  @override
  String get pgMailCc => 'Cc';

  @override
  String get pgMailSubject => 'Betreff';

  @override
  String get pgMailBody => 'Nachricht';

  @override
  String get pgMailSend => 'Senden';

  @override
  String get pgMailSent => 'Gesendet.';

  @override
  String get pgMailDiscard => 'Verwerfen';

  @override
  String get pgMailReply => 'Antworten';

  @override
  String get pgMailReplyAll => 'Allen antworten';

  @override
  String pgMailReplyTo(String name) {
    return 'Antwort an $name';
  }

  @override
  String get pgMailMarkRead => 'Als gelesen markieren';

  @override
  String get pgMailMarkUnread => 'Als ungelesen markieren';

  @override
  String get pgMailFlag => 'Markieren';

  @override
  String get pgMailUnflag => 'Markierung entfernen';

  @override
  String get pgMailDelete => 'In den Papierkorb';

  @override
  String get pgMailDeleted => 'In den Papierkorb verschoben.';

  @override
  String get pgMailBack => 'Zurück zur Liste';

  @override
  String get pgMailToHint => 'name@beispiel.de, mehrere durch Kommas getrennt';

  @override
  String get pgMailNeedRecipient =>
      'Fügen Sie mindestens einen Empfänger hinzu.';

  @override
  String get pgMailNeedBody => 'Schreiben Sie zuerst eine Nachricht.';

  @override
  String get pgMailTruncated =>
      'Diese E-Mail ist lang; nur ihr Anfang wird gezeigt.';

  @override
  String pgMailAttachments(String count) {
    return '$count Anhänge';
  }

  @override
  String get pgMailToday => 'Heute';

  @override
  String get pickModel => 'Modell wählen';

  @override
  String get mascotIdle => 'Bereit für Anfragen';

  @override
  String get mascotAsleep => 'Ruht: seit einer Weile keine Anfragen';

  @override
  String mascotWorking(String count) {
    return 'Leitet $count Anfragen weiter';
  }

  @override
  String mascotStressed(String count) {
    return 'Sehr beschäftigt: $count Anfragen gleichzeitig';
  }

  @override
  String get presetsTitle => 'Vorlagen';

  @override
  String get presetSave => 'Als Vorlage speichern';

  @override
  String get presetName => 'Name der Vorlage';

  @override
  String get presetNameHint => 'z. B. Kluge Modelle';

  @override
  String presetDelete(String name) {
    return 'Vorlage „$name“ löschen?';
  }

  @override
  String get presetApplyHint =>
      'Tippen zum Hinzufügen, lange drücken zum Löschen';

  @override
  String get modelsAny =>
      'Jedes Modell. Wählen Sie welche aus, um es darauf zu beschränken.';

  @override
  String get modelsClear => 'Leeren';

  @override
  String get pickModels => 'Modelle wählen';

  @override
  String get pickModelNone => 'Kein Modell passt.';

  @override
  String pickModelsCount(String count) {
    return '$count gewählt';
  }

  @override
  String pickModelContext(String tokens) {
    return '$tokens Kontext';
  }

  @override
  String get pickModelReasoning => 'Denkt vor der Antwort nach';

  @override
  String get done => 'Fertig';

  @override
  String get privacyModelTitle => 'KI-Datenschutzfilter';

  @override
  String get privacyModelHint =>
      'OpenAIs offener Datenschutzfilter läuft auf diesem Server und findet Namen, Adressen, Kontonummern und mehr, die Regeln übersehen. Kein Anbieter sieht den Text. Beim Bereitstellen wird einmalig etwa 1 GB geladen; das Modell startet bei Bedarf und gibt seinen Speicher (etwa 2 GB) nach 15 Minuten ohne Anfragen wieder frei.';

  @override
  String privacyModelDownloading(String percent) {
    return 'Wird heruntergeladen … $percent %';
  }

  @override
  String get privacyModelLoading => 'Wird geladen …';

  @override
  String get privacyModelReady => 'Bereit und geladen.';

  @override
  String get privacyModelIdle =>
      'Bereit. Startet, sobald eine Nachricht es braucht.';

  @override
  String privacyModelError(String error) {
    return 'Konnte nicht geladen werden: $error';
  }

  @override
  String get pgVoiceLoading => 'Stimmen werden geladen …';

  @override
  String get pgSetUp => 'Einrichten';

  @override
  String pgNotSetUpTitle(String kind) {
    return '$kind ist noch nicht eingerichtet';
  }

  @override
  String get pgConnectOpenMeteo => 'Open-Meteo verbinden';

  @override
  String get pgConnectOpenMeteoHint =>
      'Kostenlos, ohne Schlüssel. Dauert eine Sekunde.';

  @override
  String get pgOtherProviders => 'Andere Wetterdienste';

  @override
  String get pgNoFreeModels =>
      'Sie haben dafür kein Gratis-Modell, deshalb findet „Nur gratis“ hier nichts.';

  @override
  String get pgNoFreeModelsLocked =>
      'Sie haben dafür kein Gratis-Modell, und dieser Key erlaubt nur Gratis-Modelle.';

  @override
  String get pgAllowPaid => 'Bezahlte Modelle erlauben';

  @override
  String get pgUseAuto => 'Auto verwenden';

  @override
  String get pgProblemNoFreeTitle => 'Kein Gratis-Modell konnte das übernehmen';

  @override
  String get pgProblemNoFreeBody =>
      'Ihre Gratis-Modelle dafür sind ausgelastet, über ihren Limits oder fehlen. Erlauben Sie bezahlte Modelle oder versuchen Sie es in einer Minute noch mal.';

  @override
  String get pgProblemNoFreeBodyLocked =>
      'Dieser Key erlaubt nur Gratis-Modelle, und gerade konnte keins das übernehmen. Verbinden Sie dafür einen Gratis-Anbieter oder nehmen Sie einen Key, der bezahlte Modelle nutzen darf.';

  @override
  String get pgProblemNoModelTitle => 'Gerade kann kein Modell das übernehmen';

  @override
  String get pgProblemFailedTitle =>
      'Alle Modelle, die es versucht haben, sind gescheitert';

  @override
  String get pgProblemNotAllowedTitle =>
      'Dieser Key darf dieses Modell nicht nutzen';

  @override
  String get pgProblemLimitTitle => 'Dieser Key hat ein Limit erreicht';

  @override
  String get pgProblemTitle => 'Das hat nicht geklappt';

  @override
  String get pgCheckTopic => 'Themenfremd';

  @override
  String get pgTopicPolicy => 'Erlaubte Themen';

  @override
  String get pgTopicPolicyHint =>
      'z. B. Nur Fragen zu unserem Produkt und zu Bestellungen.';

  @override
  String get pgDecide => 'Entscheiden';

  @override
  String get pgDecideHint =>
      'Beschreiben Sie eine Situation, stellen Sie eine Frage und nennen Sie die Optionen. Ein System-One-Modell wählt in Sekundenbruchteilen eine aus und sagt, wie sicher es ist.';

  @override
  String get pgDecideRun => 'Entscheiden';

  @override
  String get pgYes => 'Ja';

  @override
  String get pgNo => 'Nein';

  @override
  String get pgDecideQuestion => 'Frage';

  @override
  String get pgDecideQuestionHint => 'z. B. Was möchte der Kunde?';

  @override
  String get pgDecideOptions => 'Optionen, eine pro Zeile';

  @override
  String get pgDecideOptionsHint => 'Leer lassen für eine Ja-oder-Nein-Frage.';

  @override
  String get categoryWeather => 'Wetter';

  @override
  String get capWeather => 'Wetter';

  @override
  String get capWeatherHint =>
      'Aktuelles Wetter und Vorhersagen für jeden Ort, von den Wetterdiensten, die Sie verbinden.';

  @override
  String get unitCall => 'pro Abruf';

  @override
  String get pgWeatherHint =>
      'Fragen Sie das Wetter für einen Ortsnamen oder Koordinaten wie 52.52, 13.41 ab. Die Antwort sieht gleich aus, egal welcher Dienst antwortet.';

  @override
  String get pgWeatherRun => 'Wetter abrufen';

  @override
  String get pgWeatherMetric => '°C, km/h';

  @override
  String get pgWeatherImperial => '°F, mph';

  @override
  String get pgWeatherHourly => 'Nächste Stunden';

  @override
  String pgWeatherNow(String feels, String humidity, String wind) {
    return 'Gefühlt $feels · Luftfeuchte $humidity % · Wind $wind';
  }

  @override
  String get priorityTitle => 'Priorität';

  @override
  String get priorityMenuHeading => 'Wenn Ihre Modelle ausgelastet sind';

  @override
  String get priorityHigh => 'Hoch';

  @override
  String get priorityNormal => 'Normal';

  @override
  String get priorityLow => 'Niedrig';

  @override
  String get priorityHighHint => 'Kommt zuerst dran.';

  @override
  String get priorityNormalHint => 'Reiht sich normal ein. Der Standard.';

  @override
  String get priorityLowHint => 'Lässt die anderen vor.';

  @override
  String get priorityHighLabel => 'Hohe Priorität';

  @override
  String get priorityNormalLabel => 'Normale Priorität';

  @override
  String get priorityLowLabel => 'Niedrige Priorität';

  @override
  String get routingGroups => 'Routing-Gruppen';

  @override
  String get createRoutingGroup => 'Gruppe erstellen';

  @override
  String get routingGroupName => 'Name';

  @override
  String get routingGroupAccounts => 'Verbindungen';

  @override
  String get routingGroupFallback => 'Ausweichgruppe';

  @override
  String get routingGroupNoKeyDefault => 'Keine: der Schlüssel routet normal';

  @override
  String get routingGroupDefault => 'Standard-Routing-Gruppe';

  @override
  String get navGroups => 'Routing-Gruppen';

  @override
  String get routingGroupsDescription =>
      'Nutzen Sie einen Modellnamen für mehrere Abos.';

  @override
  String routingGroupOptionHelp(String option) {
    return 'Info: $option';
  }

  @override
  String get routingGroupFallbackHelp =>
      'Wählen Sie eine Ausweichgruppe. Wenn kein Modell in dieser Gruppe die Anfrage annehmen kann, kann NeoRouter die Ausweichgruppe versuchen.';

  @override
  String get routingGroupOutsideHelp =>
      'Erlauben Sie NeoRouter, im Notfall auch Verbindungen außerhalb der ausgewählten Gruppen zu versuchen. Die Berechtigungen und Ausgaberegeln Ihres Schlüssels gelten weiterhin.';

  @override
  String get routingGroupsHelpSwitch =>
      'Wählen Sie zum Beispiel zwei Abos und legen Sie eines unter „Zuerst verwenden“ fest. NeoRouter kann das andere nutzen, wenn das erste ausgelastet ist oder sein Limit erreicht hat.';

  @override
  String get routingGroupsHelpSubagents =>
      'Wählen Sie „Gleiche Gruppe“, um diese Verbindungen zu teilen, oder wählen Sie eine andere Gruppe für die Helfer Ihrer App. Ihre App muss Anfragen von Subagenten getrennt senden. Die Anleitung finden Sie nach dem Speichern unter „In App nutzen“.';

  @override
  String get routingGroupsEmptyTitle => 'Noch keine Routing-Gruppen';

  @override
  String routingGroupUsesStyle(String name) {
    return 'Stil: $name';
  }

  @override
  String routingGroupAtLeast(String percent) {
    return 'Mindestens $percent % Intelligenz';
  }

  @override
  String routingGroupFallsBackTo(String name) {
    return 'Danach $name';
  }

  @override
  String routingGroupPlanUsed(String percent) {
    return '$percent % genutzt';
  }

  @override
  String get routingGroupAccountsHint =>
      'Wählen Sie die Abos und Verbindungen für diese Gruppe.';

  @override
  String get routingGroupOtherAccounts => 'Weitere Konten';

  @override
  String get routingGroupSearchAccounts => 'Konten suchen';

  @override
  String get routingGroupNoAccounts => 'Keine passenden Konten.';

  @override
  String get routingGroupModelsTitle => 'Modelle';

  @override
  String get routingGroupModelsHint =>
      'Einzelne Modelle aus beliebigen Konten oder Auto-Stufen wie auto-free oder auto-free-pool. Ein Muster mit * nimmt mehrere, z. B. groq/*.';

  @override
  String get routingGroupPickModels => 'Modelle wählen';

  @override
  String get routingGroupPatternHint => 'oder Muster eingeben, z. B. groq/*';

  @override
  String get routingGroupAddPattern => 'Muster hinzufügen';

  @override
  String get routingGroupOptions => 'Optionen';

  @override
  String get routingGroupOptionsHint =>
      'Wie die Gruppe unter ihren Modellen wählt und wohin Anfragen gehen, wenn sie voll ist.';

  @override
  String get routingGroupMinimumTitle => 'Mindestintelligenz';

  @override
  String get routingGroupMinimumOff =>
      'Jedes Modell der Gruppe darf antworten.';

  @override
  String get routingGroupStyle => 'Routing-Stil';

  @override
  String get routingGroupStyleHint =>
      'Was beim Auswählen eines Modells am meisten zählt.';

  @override
  String get routingGroupStyleKey => 'Stil des Schlüssels';

  @override
  String get routingGroupFallbackHint =>
      'Wird genutzt, wenn alle Modelle dieser Gruppe belegt sind oder ausfallen.';

  @override
  String get routingGroupNoFallback =>
      'Keine: warten, dann ein beliebiges Modell';

  @override
  String get routingGroupsEmpty =>
      'Noch keine Gruppen. Eine Gruppe schickt eine Art von Arbeit, etwa die Helfer eines Agenten, an die Tarife Ihrer Wahl.';

  @override
  String get routingGroupNameHint =>
      'Kleinbuchstaben, Ziffern, - und _. Lässt sich später nicht ändern.';

  @override
  String get routingGroupNameInvalid =>
      'Nur Kleinbuchstaben, Ziffern, - und _, beginnend mit Buchstabe oder Ziffer.';

  @override
  String get routingGroupMembersMissing =>
      'Wählen Sie mindestens ein Konto oder Modellmuster.';

  @override
  String get routingGroupDeleteTitle => 'Diese Gruppe löschen?';

  @override
  String routingGroupDeleteMessage(String name) {
    return 'Schlüssel und Apps, die pool:$name nutzen, werden wieder normal geroutet.';
  }

  @override
  String get routingGroupPrefer => 'Zuerst verwenden';

  @override
  String get routingGroupPreferHint =>
      'Wechselt, wenn diese Verbindung keine Anfrage annehmen kann.';

  @override
  String get routingGroupAutomatic => 'Automatisch';

  @override
  String get routingGroupMore => 'Weitere Optionen';

  @override
  String get routingGroupSubagents => 'Anfragen von Subagenten';

  @override
  String get routingGroupSameGroup => 'Gleiche Gruppe';

  @override
  String get routingGroupSubagentHint =>
      'Für getrenntes Routing ist eine Einrichtung in der App nötig.';

  @override
  String get routingGroupCreateSubagent => 'Gruppe für Subagenten erstellen';

  @override
  String get routingGroupAllowOutside =>
      'Im Notfall andere Verbindungen versuchen';

  @override
  String get routingGroupAllowMetered => 'Nutzungsabhängige Kosten erlauben';

  @override
  String get routingGroupMeteredHint =>
      'Umfasst auch Verbindungen, die nach Verbrauch des Kontingents Kosten berechnen.';

  @override
  String get routingGroupUseInApp => 'In App nutzen';

  @override
  String get routingGroupAppModel =>
      'Geben Sie dies in Ihrer App als Modell ein.';

  @override
  String get routingGroupAppSubagent =>
      'Wenn Ihre App ein eigenes Modell für Subagenten unterstützt:';

  @override
  String get routingGroupAppSubagentHeader =>
      'Für denselben Modellnamen senden Sie X-NeoRouter-Workload: subagent bei Anfragen von Subagenten.';

  @override
  String get routingGroupPreviewSubagent =>
      'Anfrage eines Subagenten simulieren';

  @override
  String get routingGroupPreviewHint =>
      'Prüft aktuelle Limits mit einer Beispielanfrage. Kein Anbieteraufruf.';

  @override
  String get routingGroupPreview => 'Route prüfen';

  @override
  String get routingGroupPreviewUnavailable =>
      'Momentan kann kein Modell diese Anfrage annehmen.';

  @override
  String routingGroupPreviewModel(String model) {
    return 'Würde $model verwenden';
  }

  @override
  String routingGroupPrefers(String name) {
    return 'Bevorzugt $name';
  }

  @override
  String routingGroupUsesSubagent(String name) {
    return 'Subagenten nutzen $name';
  }

  @override
  String get routingGroupReasonSame =>
      'Modell und Verbindung wurden beibehalten.';

  @override
  String get routingGroupReasonPreferred =>
      'Die bevorzugte Verbindung wurde genutzt.';

  @override
  String get routingGroupReasonBusy =>
      'Die bevorzugte Verbindung war ausgelastet.';

  @override
  String get routingGroupReasonAllowance =>
      'Die bevorzugte Verbindung hatte ein Limit erreicht.';

  @override
  String get routingGroupReasonUnavailable =>
      'Die bevorzugte Verbindung konnte diese Anfrage nicht annehmen.';

  @override
  String get cachedInputTokens => 'Eingabetokens aus dem Cache';

  @override
  String get cacheHitRate => 'Cache-Trefferquote';

  @override
  String get planUsageUnknown => 'Plannutzung unbekannt';

  @override
  String get planUsage => 'Plannutzung';

  @override
  String get flatRateBilling => 'Flatrate / parallele Slots';

  @override
  String get flatRateHint =>
      'Ein bezahltes Abo ohne Mehrkosten je Anfrage. Freie Slots werden vor anderen Quellen genutzt.';

  @override
  String get slotPlan => 'Abo-Tarif';

  @override
  String get slotOverflowPolicy => 'Wenn alle Slots belegt sind';

  @override
  String get slotOverflowAuto =>
      'Automatisch: vergleichbare kostenlose Quelle nutzen, sonst warten';

  @override
  String get slotOverflowNow => 'Sofort andere Quelle nutzen';

  @override
  String get slotOverflowQueue => 'Zuerst auf einen Slot warten';

  @override
  String get slotMaxWait => 'Maximale Slot-Wartezeit (Sekunden)';

  @override
  String get slotCurrent => 'Aktuell belegte Slots';

  @override
  String get slotAverage => 'Durchschnittlich belegte Slots';

  @override
  String get slotPeak => 'Maximal belegte Slots';

  @override
  String get slotIdle => 'Ungenutzte Kapazität';

  @override
  String get slotObserved => 'Beobachtete Slot-Nutzung der letzten 24 Stunden';

  @override
  String get allowancePace => 'Kontingenttempo (über 1 bedeutet Reserve)';

  @override
  String get keyExpiryTitle => 'Gültigkeitsdauer';

  @override
  String get keyExpiryHint =>
      'Ab dem gewählten Zeitpunkt nimmt dieser Key keine neuen Anfragen mehr an. Zeiten werden in Ihrer lokalen Zeitzone angezeigt.';

  @override
  String get keyExpiryNever => 'Kein Ablaufdatum';

  @override
  String keyExpiryDays(String days) {
    return 'In $days Tagen';
  }

  @override
  String get keyExpiryCustom => 'Datum und Uhrzeit wählen';

  @override
  String get keyExpiryChange => 'Datum und Uhrzeit ändern';

  @override
  String keyExpiryAt(String date) {
    return 'Läuft am $date ab';
  }

  @override
  String keyExpiredAt(String date) {
    return 'Am $date abgelaufen';
  }

  @override
  String get keyExpired => 'Abgelaufen';

  @override
  String get keyExpiringSoon => 'Läuft bald ab';

  @override
  String get keyExpiryInvalid =>
      'Wählen Sie ein Datum und eine Uhrzeit in der Zukunft.';

  @override
  String get keyExpiryRenewHint =>
      'Wählen Sie ein zukünftiges Ablaufdatum oder keinen Ablauf, um diesen Key wieder zu verwenden. Sein Geheimnis bleibt gleich.';

  @override
  String get keyExpiryRenewSave =>
      'Speichern aktiviert den bestehenden Key wieder.';

  @override
  String expiredKeys(String count) {
    return 'Abgelaufene Keys ($count)';
  }

  @override
  String get keyRenewEdit => 'Verlängern / bearbeiten';

  @override
  String get noActiveKeysTitle => 'Keine aktiven API-Keys';

  @override
  String get noActiveKeysHint =>
      'Erstellen Sie einen Key oder verlängern Sie unten einen abgelaufenen Key.';

  @override
  String get proxyChooseFile => 'Text- oder CSV-Datei laden';

  @override
  String get proxyFileError =>
      'Wählen Sie eine UTF-8-Textdatei kleiner als 1 MB.';

  @override
  String proxyDeleteConfirm(String endpoint) {
    return '$endpoint löschen? Zum Wiederherstellen erneut importieren.';
  }

  @override
  String proxyActivity(String active, String served) {
    return 'Aktive Anfragen: $active · zugeteilt: $served';
  }

  @override
  String get proxyPrevious => 'Vorherige Proxys';

  @override
  String get proxyNext => 'Nächste Proxys';

  @override
  String proxyPage(String page, String pages, String count) {
    return '$page / $pages · $count Proxys';
  }

  @override
  String get proxyTitle => 'Ausgehende Proxys';

  @override
  String get proxyHint =>
      'Optionale Proxy-Rotation für öffentliche Anbieter-HTTP-Anfragen inklusive Streams. Lokale/private Ziele sowie Relay- und WebSocket-Verkehr behalten ihren bisherigen Transport. Zugangsdaten werden verschlüsselt und nicht erneut angezeigt.';

  @override
  String get proxyEnable => 'Ausgehende Proxys verwenden';

  @override
  String get proxyDirect => 'Direkten Fallback erlauben';

  @override
  String get proxyDirectHint =>
      'Wenn Proxys keine Verbindung herstellen, dürfen Anfragen die direkte Server-Verbindung nutzen. Ausschalten erzwingt einen Proxy für öffentliche Anbieter-HTTP-Anfragen.';

  @override
  String get proxyImport => 'Proxys importieren';

  @override
  String get proxyFormats =>
      'Ein Proxy pro Zeile: scheme://user:password@host:port, user:password@host:port, host:port oder host:port:user:password. CSV/Tab mit Host, Port, Benutzer, Passwort funktioniert auch. Sonderzeichen in URL-Zugangsdaten URL-kodieren. Duplikate werden übersprungen.';

  @override
  String get proxyProtocol => 'Standardprotokoll für Einträge ohne Schema';

  @override
  String get proxyPaste => 'Proxy-Liste';

  @override
  String proxyImportResult(String added, String duplicates, String lines) {
    return 'Hinzugefügt: $added; Duplikate: $duplicates; ungültige Zeilen: $lines (zur Korrektur unten behalten)';
  }

  @override
  String get proxyList => 'Konfigurierte Proxys';

  @override
  String get proxyTestUrl => 'Öffentliche Test-URL';

  @override
  String get proxyTestHint =>
      'Tests senden GET ohne Anbieter-Zugangsdaten. Jede HTTP-Antwort des Ziels bestätigt die Verbindung.';

  @override
  String get proxyEmpty =>
      'Keine Proxys konfiguriert. Importieren Sie eine Liste.';

  @override
  String get proxyCooling => 'Pause nach einem Verbindungsfehler';

  @override
  String get proxyUnmeasured => 'Noch nicht gemessen';

  @override
  String proxyLatency(String ms) {
    return 'Gemessene Latenz: $ms ms';
  }

  @override
  String get proxyTest => 'Verbindung testen';

  @override
  String get proxyTestOk => 'Proxy-Verbindung erfolgreich.';

  @override
  String get proxyTestFailed =>
      'Proxy-Verbindung fehlgeschlagen; pausiert vorübergehend.';

  @override
  String get permMailManage => 'Hinzufügen und ändern';

  @override
  String get mailTitle => 'E-Mail';

  @override
  String get mailAdd => 'Postfach hinzufügen';

  @override
  String get mailEmptyTitle => 'Noch keine Postfächer';

  @override
  String get mailEmptyMessage =>
      'Fügen Sie ein Postfach mit Adresse und App-Passwort hinzu. Gmail, Outlook, iCloud und andere werden für Sie eingerichtet.';

  @override
  String get mailKeysHint =>
      'Schlüssel können ein Postfach erst nutzen, wenn Sie es in den Einstellungen des Schlüssels unter E-Mail-Zugriff erlauben.';

  @override
  String get mailOpenKeys => 'API-Schlüssel öffnen';

  @override
  String get mailboxesHeading => 'Ihre Postfächer';

  @override
  String get extMailSummary =>
      'Ihre API-Schlüssel lesen, senden und sortieren E-Mails in Postfächern, die Sie verbinden.';

  @override
  String get extMailStatusNone => 'Noch kein Postfach';

  @override
  String get extMailStatusOne => '1 Postfach';

  @override
  String extMailStatusMany(String count) {
    return '$count Postfächer';
  }

  @override
  String get extSubnauticaVoiceTitle => 'Subnautica PDA-Stimme';

  @override
  String get extSubnauticaVoiceSummary =>
      'Offline-Sprachausgabe der Subnautica-PDA auf Englisch und Deutsch, lokal auf diesem Server.';

  @override
  String get extSubnauticaVoiceStatusNone => 'Keine Stimme installiert';

  @override
  String get extSubnauticaVoiceStatusOne => '1 Stimme installiert';

  @override
  String extSubnauticaVoiceStatusMany(String count) {
    return '$count Stimmen installiert';
  }

  @override
  String get extSubnauticaVoiceStatusDownloading => 'Wird heruntergeladen…';

  @override
  String get extSubnauticaVoiceInstall => 'Installieren';

  @override
  String get extSubnauticaVoiceRemove => 'Entfernen';

  @override
  String extSubnauticaVoiceRemoveTitle(String voice) {
    return '$voice entfernen?';
  }

  @override
  String get extSubnauticaVoiceRemoveMessage =>
      'Die heruntergeladenen Stimmdateien werden von diesem Server gelöscht. Sie können sie jederzeit erneut installieren.';

  @override
  String get extSubnauticaVoicePreview => 'Anhören';

  @override
  String get extSubnauticaVoiceReady => 'Bereit';

  @override
  String get extSubnauticaVoiceLoaded => 'Geladen';

  @override
  String get extSubnauticaVoiceNotInstalled => 'Nicht installiert';

  @override
  String extSubnauticaVoiceDownloading(String percent) {
    return 'Lädt herunter $percent %';
  }

  @override
  String get extSubnauticaVoiceEmptyAdmin =>
      'Installieren Sie oben Englisch oder Deutsch, um lokale Sprachmodelle in /v1/audio/speech und im Playground bereitzustellen.';

  @override
  String get extSubnauticaVoiceEmptyUser =>
      'Auf diesem Server sind noch keine Stimmen installiert. Bitten Sie Ihren Admin darum.';

  @override
  String get navExtensions => 'Erweiterungen';

  @override
  String get extensionsTitle => 'Erweiterungen';

  @override
  String get extensionsDescription =>
      'Zusätzliche Funktionen, die Sie bei Bedarf einschalten. Alles dazu richten Sie direkt hier ein, damit der Rest von NeoRouter übersichtlich bleibt.';

  @override
  String get extensionsAdminHint =>
      'Als Admin legen Sie bei jeder Erweiterung außerdem fest, wer sie auf diesem Server nutzen darf.';

  @override
  String get extensionsEmptyTitle => 'Keine Erweiterungen';

  @override
  String get extensionsEmptyMessage =>
      'Dieser Server bietet gerade keine Erweiterungen an. Fragen Sie Ihren Admin, wenn Ihnen eine fehlt.';

  @override
  String get extensionCategoryRequests => 'Ihre Anfragen';

  @override
  String get extensionCategoryServices => 'Funktionen';

  @override
  String get extensionCategoryLocalModels => 'Lokale Modelle';

  @override
  String get extensionOn => 'An';

  @override
  String get extensionTurnOn => 'Einschalten';

  @override
  String get extensionTurnOff => 'Ausschalten';

  @override
  String extensionTurnOffTitle(String name) {
    return '$name ausschalten?';
  }

  @override
  String get extensionTurnOffMessage =>
      'Sie funktioniert für Ihr Konto nicht mehr und der Zugriff Ihrer API-Schlüssel pausiert. Nichts wird gelöscht: Wenn Sie sie wieder einschalten, ist alles wie vorher.';

  @override
  String extensionAvailabilityOffTitle(String name) {
    return '$name für alle ausschalten?';
  }

  @override
  String get extensionAvailabilityOffMessage =>
      'Niemand auf diesem Server kann sie mehr nutzen, und sie verschwindet für alle außer Admins. Was eingerichtet ist, bleibt gespeichert und kommt zurück, wenn Sie sie wieder erlauben.';

  @override
  String get extensionAvailabilityOffConfirm => 'Für alle ausschalten';

  @override
  String get extensionGone => 'Diese Erweiterung ist nicht mehr verfügbar.';

  @override
  String get extensionScopePersonal => 'Für Sie';

  @override
  String get extensionScopeServer => 'Für alle auf diesem Server';

  @override
  String get extensionForYou => 'Für Sie';

  @override
  String extensionForSpace(String name) {
    return 'Für $name';
  }

  @override
  String get extensionForEveryone => 'Für alle auf diesem Server';

  @override
  String get extensionOnlyAdminsSee => 'Sehen nur Admins';

  @override
  String get extensionTurnOnHint =>
      'Sie wird nur für Ihr Konto eingeschaltet. Sie richten sie hier ein und können sie jederzeit wieder ausschalten.';

  @override
  String get extensionOwnerTurnsOn =>
      'Diese Erweiterung ist hier ausgeschaltet. Nur der Inhaber dieses Bereichs kann sie einschalten.';

  @override
  String get extensionOnForYou => 'Für Ihr Konto eingeschaltet';

  @override
  String get extensionPauseHint =>
      'Ausschalten pausiert sie. Ihre Einstellungen und der Zugriff Ihrer API-Schlüssel bleiben gespeichert.';

  @override
  String get extensionUnavailableForYou =>
      'Sie ist auf diesem Server gerade ausgeschaltet. Erlauben Sie sie unten unter „Für alle auf diesem Server“, um sie zu nutzen.';

  @override
  String get extensionWhoMayUse => 'Wer sie nutzen darf';

  @override
  String get extensionAvailabilityEveryone => 'Alle';

  @override
  String get extensionAvailabilityAdmins => 'Nur Admins';

  @override
  String get extensionAvailabilityOff => 'Niemand';

  @override
  String get extensionAvailabilityEveryoneShort => 'Für alle erlaubt';

  @override
  String get extensionAvailabilityAdminsShort => 'Nur für Admins';

  @override
  String get extensionAvailabilityOffShort => 'Für alle aus';

  @override
  String get extensionAvailabilityEveryoneHint =>
      'Alle auf diesem Server sehen sie und können sie für ihr eigenes Konto einschalten.';

  @override
  String get extensionAvailabilityEveryoneServerHint =>
      'Alle auf diesem Server können sie nutzen.';

  @override
  String get extensionAvailabilityAdminsHint =>
      'Nur Admins sehen sie und können sie nutzen. Für alle anderen gibt es sie nicht.';

  @override
  String get extensionAvailabilityOffHint =>
      'Niemand kann sie nutzen, und nur Admins sehen sie hier. Was eingerichtet ist, bleibt gespeichert.';

  @override
  String get extensionServerTurnOnHint =>
      'Für Ihr Konto ist sie ausgeschaltet. Schalten Sie sie ein, um zu nutzen, was Ihr Admin eingerichtet hat.';

  @override
  String get extensionServerUseForYou => 'Für Ihr Konto nutzen';

  @override
  String get extensionServerPauseHint =>
      'Ausgeschaltet nutzen Ihre Anfragen sie nicht mehr. Für alle anderen ändert sich nichts.';

  @override
  String get modelSharedByAdmin => 'vom Admin freigegeben';

  @override
  String get adminExtensionsTitle => 'Erweiterungen';

  @override
  String get adminExtensionsHint =>
      'Wer eine Erweiterung nutzen darf, legen Sie direkt bei der Erweiterung fest, auf der Seite Erweiterungen.';

  @override
  String get adminExtensionsOpen => 'Erweiterungen öffnen';

  @override
  String get mailTest => 'Verbindung testen';

  @override
  String get mailTestOk => 'Empfangen und Senden funktionieren.';

  @override
  String get mailRemove => 'Postfach entfernen';

  @override
  String mailRemoveConfirm(String email) {
    return '$email entfernen? Schlüssel, die es nutzen, verlieren den Zugriff. Im Postfach selbst wird nichts gelöscht.';
  }

  @override
  String mailTestReceiveFailed(String error) {
    return 'Empfangen fehlgeschlagen: $error';
  }

  @override
  String mailTestSendFailed(String error) {
    return 'Senden fehlgeschlagen: $error';
  }

  @override
  String get mailStatusOk => 'Verbunden';

  @override
  String get mailStatusFailing => 'Funktioniert nicht';

  @override
  String get mailStatusUnchecked => 'Noch nicht geprüft';

  @override
  String get mailEmailInvalid =>
      'Geben Sie die E-Mail-Adresse des Postfachs ein.';

  @override
  String get mailPasswordRequired =>
      'Geben Sie das Passwort oder App-Passwort ein.';

  @override
  String get mailServersRequired =>
      'Geben Sie unter Erweitert den Posteingangs- und Postausgangsserver ein.';

  @override
  String mailAdded(String email) {
    return '$email wurde hinzugefügt.';
  }

  @override
  String get mailFormSubtitle => 'IMAP zum Lesen, SMTP zum Senden.';

  @override
  String get mailEmail => 'E-Mail-Adresse';

  @override
  String get mailProvider => 'Anbieter';

  @override
  String get mailProviderOther => 'Anderer (Server eingeben)';

  @override
  String get mailPassword => 'Passwort';

  @override
  String get mailPasswordKeep => 'Passwort (leer lassen, um es zu behalten)';

  @override
  String mailAppPasswordHint(String provider) {
    return '$provider braucht ein App-Passwort, nicht Ihr normales.';
  }

  @override
  String get mailAppPasswordLink => 'So erhalten Sie eins';

  @override
  String get mailDisplayName => 'Ihr Name';

  @override
  String get mailDisplayNameHint => 'Wird Empfängern Ihrer E-Mails angezeigt.';

  @override
  String get mailName => 'Name in NeoRouter';

  @override
  String get mailIncoming => 'Posteingang (IMAP)';

  @override
  String get mailOutgoing => 'Postausgang (SMTP)';

  @override
  String get mailUsername => 'Benutzername';

  @override
  String get mailSmtpUsername => 'Benutzername zum Senden';

  @override
  String get mailSmtpUsernameHint =>
      'Nur wenn er sich vom obigen unterscheidet.';

  @override
  String get mailFoldersHint =>
      'Ordner werden automatisch gefunden. Legen Sie sie nur fest, wenn die falschen verwendet werden.';

  @override
  String get mailSentFolder => 'Gesendet';

  @override
  String get mailDraftsFolder => 'Entwürfe';

  @override
  String get mailTrashFolder => 'Papierkorb';

  @override
  String get mailServer => 'Server';

  @override
  String get mailPort => 'Port';

  @override
  String get mailSecurity => 'Sicherheit';

  @override
  String get mailSecurityTls => 'SSL/TLS';

  @override
  String get mailSecurityStartTls => 'STARTTLS';

  @override
  String get mailSecurityNone => 'Keine';

  @override
  String get mailReceiving => 'Empfangen';

  @override
  String get mailSending => 'Senden';

  @override
  String mailTestHalfOk(String part) {
    return '$part funktioniert.';
  }

  @override
  String mailTestHalfFailed(String part, String error) {
    return '$part fehlgeschlagen: $error';
  }

  @override
  String get mailPermRead => 'Lesen';

  @override
  String get mailPermSend => 'Senden';

  @override
  String get mailPermOrganize => 'Sortieren';

  @override
  String get mailPermDelete => 'Löschen';

  @override
  String get mailKeySection => 'E-Mail-Zugriff';

  @override
  String get mailKeyNone => 'Kein';

  @override
  String get mailKeyAll => 'Alle Postfächer';

  @override
  String get mailKeySome => 'Nur einige';

  @override
  String get mailKeyNoneHint => 'Dieser Schlüssel erreicht kein Postfach.';

  @override
  String get mailKeyPermissionsHint =>
      'Lesen listet, durchsucht und öffnet E-Mails. Senden sendet und antwortet. Sortieren markiert, verschiebt und speichert Entwürfe. Löschen verschiebt E-Mails in den Papierkorb oder entfernt sie.';

  @override
  String get mailKeyNoMailboxes =>
      'Fügen Sie unter E-Mail ein Postfach hinzu, damit Schlüssel E-Mails lesen und senden können.';

  @override
  String get privacyScore => 'Datenschutz-Score';

  @override
  String get privacyUnknown => 'Unbekannt';

  @override
  String get privacyBreakdownTitle => 'Datenschutz-Klassifizierung';

  @override
  String get privacyGateLocal => 'Läuft lokal';

  @override
  String get privacyGateTraining => 'Training mit Prompts';

  @override
  String get privacyGateNoTraining => 'Kein Training';

  @override
  String get privacyGateMayTrain => 'Kann mit Prompts trainieren';

  @override
  String get privacyGateRetention => 'Datenspeicherung';

  @override
  String get privacyRetentionZero => 'Keine Datenspeicherung (ZDR)';

  @override
  String get privacyRetentionSafety => 'Nur Missbrauchsschutz-Speicherung';

  @override
  String get privacyRetentionBounded => 'Begrenzte Speicherung';

  @override
  String privacyRetentionDays(String days) {
    return 'Bis zu $days Tage gespeichert';
  }

  @override
  String get privacyRetentionUnknown => 'Unbekannte Speicherdauer';

  @override
  String get privacyGateRoute => 'Routing-Pfad';

  @override
  String get privacyRouteDirect => 'Direkt zum Anbieter';

  @override
  String get privacyRouteIntermediary => 'Über Aggregator oder Relay';

  @override
  String get privacyGateCompliance => 'Compliance';

  @override
  String get privacyGateSource => 'Quelle';

  @override
  String get privacySourceLocal => 'Lokale Laufzeit';

  @override
  String get privacySourceManual => 'Manuelle Modell-Überschreibung';

  @override
  String get privacySourceAccountOverride => 'Anbieter-Einstellung';

  @override
  String get privacySourceOpenRouterZdr => 'OpenRouter ZDR-API';

  @override
  String get privacySourceProviderPolicy => 'Anbieter-Richtlinie';

  @override
  String get privacySourcePool => 'Pool-Partner';

  @override
  String get privacySourceUnknown => 'Nicht verifiziert';

  @override
  String get privacyModelLabel => 'Datenschutzmodell';

  @override
  String get privacyModelAuto => 'Automatisch (Anbieter-Standard)';

  @override
  String get privacyModelLocal => 'Lokal / Selbst gehostet (10/10)';

  @override
  String get privacyModelZdr => 'Keine Datenspeicherung / ZDR (8–9/10)';

  @override
  String get privacyModelBounded =>
      'Kein Training, begrenzte Speicherung (5–6/10)';

  @override
  String get privacyModelNoTraining =>
      'Kein Training, unbekannte Speicherung (3–4/10)';

  @override
  String get privacyModelTrains => 'Kann mit Prompts trainieren (0/10)';

  @override
  String get privacyModelUnknown => 'Unbekannt / Nicht verifiziert (—)';

  @override
  String get privacyScoreOverride => 'Datenschutz-Score überschreiben (0–10)';

  @override
  String get keyMinPrivacyTitle => 'Mindest-Datenschutz-Score';

  @override
  String get keyMinPrivacyAny => 'Beliebig (kein Minimum)';

  @override
  String keyMinPrivacyBadge(String score) {
    return 'Datenschutz ≥ $score/10';
  }

  @override
  String get reasonBelowMinPrivacy =>
      'Unter Mindest-Datenschutz-Score des Schlüssels';

  @override
  String get censorshipTitle => 'Zensur';

  @override
  String get censorshipStrict => 'Streng';

  @override
  String get censorshipStandard => 'Standard';

  @override
  String get censorshipRelaxed => 'Locker';

  @override
  String get censorshipUncensored => 'Unzensiert';

  @override
  String censorshipGuess(String level) {
    return '$level (geschätzt: niemand hat dieses Modell eingestuft)';
  }

  @override
  String censorshipFromName(String level) {
    return '$level (aus dem Modellnamen)';
  }

  @override
  String censorshipFromListing(String level) {
    return '$level (vom Anbieter)';
  }

  @override
  String censorshipFromManual(String level) {
    return '$level (von dir festgelegt)';
  }

  @override
  String get censorshipOverride => 'Zensur';

  @override
  String get censorshipOverrideAuto => 'Automatisch';

  @override
  String get keyCensorshipMin => 'Zensur mindestens';

  @override
  String get keyCensorshipMax => 'Zensur höchstens';

  @override
  String get keyCensorshipAny => 'Beliebig';

  @override
  String get keyCensorshipHint =>
      'Strenge Modelle lehnen am meisten ab, unzensierte fast nichts. Nicht eingestufte Modelle zählen als Standard.';

  @override
  String get reasonCensorship => 'Außerhalb des Zensurbereichs des Schlüssels';

  @override
  String get privacyViewPolicy => 'Datenschutzrichtlinie öffnen';

  @override
  String get privacyTapForDetails => 'Für Details tippen';

  @override
  String get privacyModelCustomHint =>
      'Eigene Endpunkte sind standardmäßig Unbekannt (0/10), bis Sie ein Datenschutzmodell wählen.';

  @override
  String get keyMinPrivacyHintBasic =>
      'Blockiert Modelle, die mit Prompts trainieren oder keine bekannte Richtlinie haben.';

  @override
  String get keyMinPrivacyHintNoTrain =>
      'Blockiert trainierende/unbekannte Modelle und erzwingt OpenRouter ohne Datensammlung.';

  @override
  String get keyMinPrivacyHintZdr =>
      'Erfordert Zero Data Retention (ZDR) oder gleichwertig. Erzwingt OpenRouter ZDR.';

  @override
  String get keyMinPrivacyHintLocal =>
      'Erlaubt nur lokale / selbst gehostete Modelle (10/10).';

  @override
  String get privacyPerModel => 'Pro Modell';

  @override
  String get privacySourceProviderApi => 'Anbieter-API';

  @override
  String get privacySourcePerModel => 'Variiert pro Modell';

  @override
  String get privacyLabelShort => 'Datenschutz';

  @override
  String get privacyCensorshipLabelShort => 'Datenschutz | Zensur';

  @override
  String get navSandboxes => 'Sandboxes';

  @override
  String get categorySandbox => 'Sandboxes';

  @override
  String get permSandboxesManage => 'Sandboxes stoppen und Regeln ändern';

  @override
  String get keySandboxesLabel => 'Sandboxes';

  @override
  String get keySandboxesHint =>
      'Erlaubt diesem Schlüssel, Cloud-Sandboxes zu starten, Befehle auszuführen und Dateien über HTTP und MCP zu lesen oder zu schreiben.';

  @override
  String get sandboxesTitle => 'Sandboxes';

  @override
  String get sandboxesDescription =>
      'Isolierte Cloud-Sandboxes mit einem Schlüssel und automatischer Bereinigung über Ihre Anbieter routen.';

  @override
  String get sandboxesConnectProvider => 'Anbieter verbinden';

  @override
  String get sandboxesEmptyTitle => 'Keine Sandbox-Anbieter verbunden';

  @override
  String get sandboxesEmptyMessage =>
      'Verbinden Sie Freestyle oder Daytona unter Anbieter, um Cloud-Sandboxes automatisch über Ihre Kontingente zu routen.';

  @override
  String get sandboxesNextLabel => 'Nächste Sandbox startet auf';

  @override
  String get sandboxesNoReadyProvider => 'Kein Anbieter bereit';

  @override
  String get sandboxesNoReadyProviderHint =>
      'Verbundene Anbieter sind deaktiviert oder ihr Kontingent ist aufgebraucht.';

  @override
  String get sandboxesActiveSlots => 'Aktiv';

  @override
  String get sandboxesProvidersTitle => 'Anbieter & Kontingente';

  @override
  String get sandboxesRunningTitle => 'Laufende Sandboxes';

  @override
  String get sandboxesNoneRunning => 'Derzeit laufen keine Sandboxes.';

  @override
  String get sandboxesRulesTitle => 'Sicherheitsregeln';

  @override
  String get sandboxesPeriodMonthly => 'Monatlich neu';

  @override
  String get sandboxesPeriodOneTime => 'Einmaliges Guthaben';

  @override
  String sandboxesLeftVcpuHours(String remaining, String total) {
    return '$remaining / $total vCPU-Std. übrig';
  }

  @override
  String sandboxesLeftCreditUsd(String remaining, String total) {
    return '$remaining / $total übrig';
  }

  @override
  String sandboxesLeftBalance(String remaining) {
    return '$remaining übrig';
  }

  @override
  String sandboxesReportedBy(String provider, String when) {
    return 'Von $provider gemeldet, $when';
  }

  @override
  String get sandboxesEstimated =>
      'Geschätzt anhand der hier gestarteten Sandboxes';

  @override
  String sandboxesStopsInMinutes(String minutes) {
    return 'Stoppt in $minutes Min.';
  }

  @override
  String get sandboxesStop => 'Stoppen';

  @override
  String get sandboxesStopped => 'Sandbox gestoppt.';

  @override
  String get sandboxesStopConfirmTitle => 'Sandbox stoppen?';

  @override
  String sandboxesStopConfirmBody(String provider) {
    return 'Die laufende Sandbox auf $provider wird gestoppt und gelöscht. Nicht gespeicherte Dateien darin gehen verloren.';
  }

  @override
  String get sandboxesIdleTimeoutLabel =>
      'Automatische Inaktivitäts-Bereinigung';

  @override
  String get sandboxesIdleTimeoutHint =>
      'Ungenutzte Sandboxes werden nach dieser Zeit automatisch gestoppt.';

  @override
  String sandboxesMinutesShort(String minutes) {
    return '$minutes Min.';
  }

  @override
  String get sandboxesMaxConcurrentLabel => 'Maximal gleichzeitig aktiv';

  @override
  String get sandboxesMaxConcurrentHint =>
      'Gesamtzahl laufender Sandboxes über alle Router-Schlüssel hinweg.';

  @override
  String get sandboxesRulesSaved => 'Sandbox-Regeln gespeichert.';

  @override
  String get sandboxesIncreaseLimit => 'Limit erhöhen';

  @override
  String get sandboxesDecreaseLimit => 'Limit verringern';

  @override
  String get sandboxesSmartTitle => 'Intelligenter Auto-Stopp';

  @override
  String get sandboxesSmartSubtitle =>
      'Lernt die Pausen jedes Schlüssels, um ungenutzte Sandboxes früh zu stoppen, ohne aktive Agenten zu unterbrechen.';

  @override
  String get sandboxesModeSmart => 'Smart (lernend)';

  @override
  String get sandboxesModeFixed => 'Feste Zeit';

  @override
  String get sandboxesCeilingLabel => 'Obergrenze';

  @override
  String get sandboxesCeilingHint =>
      'Der intelligente Auto-Stopp wartet nie länger als diese Zeit.';

  @override
  String sandboxesLearnedBadge(String duration) {
    return 'Gelernt · $duration';
  }

  @override
  String get sandboxesWarmingBadge => 'Lernt Rhythmus';

  @override
  String sandboxesSavedHours(String hours) {
    return '$hours vCPU-Std. gespart';
  }

  @override
  String sandboxesPausesObserved(String count) {
    return '$count Pausen beobachtet';
  }

  @override
  String get sandboxesCardRequired => 'Karte nötig';

  @override
  String get sandboxesNoCard => 'Ohne Karte';

  @override
  String get galleryFilterSandboxes => 'Sandboxes';

  @override
  String get gallerySandboxAll => 'Alle Sandboxes';

  @override
  String get gallerySandboxNoCard => 'Ohne Karte';

  @override
  String get gallerySandboxPaid => 'Bezahlt / Self-hosted';

  @override
  String get keyPresetsTitle => 'Schnell-Vorlagen';

  @override
  String get keyPresetFreeChat => 'Gratis-Chat';

  @override
  String get keyPresetCodingAgent => 'Coding-Agent';

  @override
  String get keyPresetAssistant => 'Assistent';

  @override
  String get keyPresetFullAccess => 'Voller Zugriff';

  @override
  String get keySectionServices => 'Dienste & Abrechnung';

  @override
  String get keyServiceLlm => 'LLM-Modelle';

  @override
  String get keyServiceLlmHint => 'Chat-Antworten und Embeddings.';

  @override
  String get keyServiceMedia => 'Medien';

  @override
  String get keyServiceMediaHint => 'Bilder, Sprache, Transkription und Video.';

  @override
  String get keyServiceSearch => 'Websuche';

  @override
  String get keyServiceSearchHint =>
      'Aktuelle Websuche für Modelle und Agenten.';

  @override
  String get keyServiceWeather => 'Wetter';

  @override
  String get keyServiceWeatherHint => 'Aktuelles Wetter und Vorhersagen.';

  @override
  String get keyServiceOff => 'Aus';

  @override
  String get keyPickOneService => 'Aktivieren Sie mindestens einen Dienst.';

  @override
  String get keyServiceNeedsTier =>
      'Wählen Sie mindestens eine Stufe (Gratis, Abo oder Bezahlt) für jeden aktiven Dienst.';

  @override
  String get assistTitle => 'Assistent';

  @override
  String get assistSubtitle => '/ neorouter';

  @override
  String get assistMorning => 'Guten Morgen';

  @override
  String get assistAfternoon => 'Guten Tag';

  @override
  String get assistEvening => 'Guten Abend';

  @override
  String get assistIntro =>
      'Fragen Sie zu NeoRouter oder Ihrer Einrichtung. Ich kann auch Dinge für Sie einrichten: Jede Änderung wartet auf Ihr OK.';

  @override
  String get assistPlaceholder =>
      'Fragen Sie oder sagen Sie, was ich einrichten soll …';

  @override
  String get assistStatus => 'auto:smart · Änderungen brauchen Ihr OK';

  @override
  String get assistSendHint => '↵ zum Senden';

  @override
  String get assistOpen => 'Assistent';

  @override
  String get assistNewChat => 'Neuer Chat';

  @override
  String get assistThinking => 'Denkt nach …';

  @override
  String assistSteps(String count) {
    return '$count Schritte';
  }

  @override
  String get assistWaiting => 'Wartet auf Ihr OK:';

  @override
  String get assistAllow => 'Einmal erlauben';

  @override
  String get assistNotNow => 'Jetzt nicht';

  @override
  String get assistCopied => 'Kopiert';

  @override
  String get assistFailed =>
      'Etwas ist schiefgelaufen. Bitte versuchen Sie es erneut.';

  @override
  String get assistMessage => 'Nachricht';

  @override
  String get assistSend => 'Senden';

  @override
  String get assistShownOnce =>
      'Nur einmal angezeigt und nicht mehr sichtbar. Erstellen Sie einen neuen Key, falls er verloren ist.';

  @override
  String get assistStepDone => 'Fertig';

  @override
  String get assistStepRunning => 'Läuft';

  @override
  String get assistStepFailed => 'Fehlgeschlagen';

  @override
  String get assistStepNeedsOk => 'Braucht OK';

  @override
  String get assistApproved => 'Erlaubt';

  @override
  String get assistDeclined => 'Abgelehnt';

  @override
  String get assistStopped => 'Angehalten.';

  @override
  String get assistLimit =>
      'Das waren zu viele Schritte. Fragen Sie in kleineren Teilen erneut.';

  @override
  String get keyAssistant => 'Vom Assistenten genutzt';

  @override
  String get assistStartProvider => 'Welche Anbieter sollte ich hinzufügen?';

  @override
  String get assistStartProviderHint =>
      'Kostenlos, privat oder schnell: passend zu Ihrem Bestand';

  @override
  String get assistStartKey => 'Einen Key für eine App erstellen';

  @override
  String get assistStartKeyHint => 'Cursor, Open WebUI, eigene Skripte';

  @override
  String get assistStartBest =>
      'Welche Modelle funktionieren für mich am besten?';

  @override
  String get assistStartBestHint => 'Aus Ihren eigenen Nutzungsdaten';

  @override
  String get assistStartFailed => 'Warum sind Anfragen fehlgeschlagen?';

  @override
  String get assistStartFailedHint => 'Fehler nach Ursache gruppiert';

  @override
  String get festiveThemesTitle => 'Festliche Themen';

  @override
  String get festiveThemesHint =>
      'Zeigt dezente saisonale Effekte an Feiertagen und im Winter.';

  @override
  String get navServices => 'Dienste';

  @override
  String get serviceModelsHint => 'Chat, Bilder, Sprache, Video und Embeddings';

  @override
  String get serviceSearchHint =>
      'Findet aktuelle Seiten für Sie und Ihre Modelle';

  @override
  String get serviceWeatherHint =>
      'Aktuelles Wetter und Vorhersagen für jeden Ort';

  @override
  String get serviceFilterHint => 'Suchen…';

  @override
  String get modelsTabAll => 'Alle Modelle';

  @override
  String get connectionsAddAnother => 'Weitere hinzufügen';

  @override
  String get connectionsSeeAll => 'Alle Anbieter ansehen';

  @override
  String connectionsConnectNamed(String name) {
    return '$name verbinden';
  }

  @override
  String get connectionsNoneHere => 'Hier ist noch nichts verbunden.';

  @override
  String get keyUseTitle => 'Was dieser Key nutzen darf';

  @override
  String get keyCostTitle => 'Was er kosten darf';

  @override
  String get keyCostHint =>
      'Gilt für alles, was dieser Key nutzt, nicht nur für Modelle.';

  @override
  String get extShieldSummary =>
      'Verbirgt private Daten wie E-Mail-Adressen, Kartennummern und Passwörter, bevor eine Anfrage Ihren Server verlässt.';

  @override
  String get extCompressionSummary =>
      'Verkleinert Prompts vor dem Senden, damit Anfragen weniger Tokens verbrauchen.';

  @override
  String get extWeatherSummary =>
      'Aktuelles Wetter und Vorhersagen für Ihre API-Keys und den Playground.';

  @override
  String get extWeatherConnect => 'Wetterdienste';

  @override
  String get extWeatherConnectHint =>
      'Verbinden Sie einen, um Antworten zu erhalten. Open-Meteo braucht keinen Key.';

  @override
  String get extBenchmarksSummary =>
      'Gemessene Modellleistung, zwei Modelle nebeneinander.';

  @override
  String get extBenchmarksOpen => 'Benchmarks öffnen';

  @override
  String get extPrivacyFilterSummary =>
      'Findet Namen, Adressen und Kontonummern auf diesem Server, damit der Datenschutzschild auch sie verbergen kann.';

  @override
  String get extPrivacyFilterUse => 'Wird vom Datenschutzschild genutzt';

  @override
  String get extPrivacyFilterUseHint =>
      'Schalten Sie dort die KI-Erkennung ein.';

  @override
  String get extSandboxesSummary =>
      'Isolierte Cloud-Sandboxes über HTTP und MCP mit intelligentem Auto-Stopp über Ihre Anbieter routen.';

  @override
  String get extSandboxesOpen => 'Sandboxes öffnen';

  @override
  String extSandboxesRunning(String count) {
    return '$count aktiv';
  }

  @override
  String get capSandbox => 'Sandboxes';

  @override
  String get capSandboxHint =>
      'Cloud-Sandbox mit einem Ihrer Schlüssel starten, Shell-Befehle ausführen und Dateien prüfen.';

  @override
  String get pgSandboxStart => 'Sandbox starten';

  @override
  String get pgSandboxStarting => 'Wird gestartet…';

  @override
  String get pgSandboxProviderAuto => 'Auto (bestes Kontingent)';

  @override
  String get pgSandboxNoAccessTitle =>
      'Dieser Schlüssel darf keine Sandboxes nutzen';

  @override
  String get pgSandboxNoAccessMessage =>
      'Aktivieren Sie Sandboxes für diesen Schlüssel unter API-Schlüssel oder wählen Sie oben einen anderen Schlüssel.';

  @override
  String get pgSandboxCommandHint => 'Shell-Befehl ausführen (z. B. uname -a)…';

  @override
  String get pgSandboxRun => 'Ausführen';

  @override
  String get pgSandboxTerminal => 'Terminal';

  @override
  String get pgSandboxFiles => 'Dateien';

  @override
  String get pgSandboxFilePath => 'Dateipfad';

  @override
  String get pgSandboxFileContent => 'Dateiinhalt';

  @override
  String get pgSandboxRead => 'Lesen';

  @override
  String get pgSandboxWrite => 'Schreiben';

  @override
  String pgSandboxFileWritten(String path) {
    return '$path gespeichert';
  }

  @override
  String get pgSandboxEmptyOutput => '(keine Ausgabe)';

  @override
  String pgSandboxStarted(String provider) {
    return 'Sandbox bereit auf $provider';
  }

  @override
  String get pgSandboxClear => 'Leeren';
}
