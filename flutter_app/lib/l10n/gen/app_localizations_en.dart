// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppL10nEn extends AppL10n {
  AppL10nEn([String locale = 'en']) : super(locale);

  @override
  String get appName => 'NeoRouter';

  @override
  String get brandTagline => 'AI ROUTER';

  @override
  String get cancel => 'Cancel';

  @override
  String get save => 'Save';

  @override
  String get delete => 'Delete';

  @override
  String get close => 'Close';

  @override
  String get create => 'Create';

  @override
  String get edit => 'Edit';

  @override
  String get retry => 'Try again';

  @override
  String get refresh => 'Refresh';

  @override
  String get copy => 'Copy';

  @override
  String get copied => 'Copied to clipboard.';

  @override
  String get saved => 'Saved.';

  @override
  String get enabled => 'Enabled';

  @override
  String get disabled => 'Disabled';

  @override
  String get never => 'never';

  @override
  String get unlimited => 'Unlimited';

  @override
  String get search => 'Search';

  @override
  String get free => 'Free';

  @override
  String get paid => 'Paid';

  @override
  String get unknown => 'Unknown';

  @override
  String get logout => 'Sign out';

  @override
  String get serverUnreachable => 'The server could not be reached.';

  @override
  String get groupOverview => 'Overview';

  @override
  String get groupSetup => 'Setup';

  @override
  String get groupRouting => 'Routing';

  @override
  String get navDashboard => 'Dashboard';

  @override
  String get navProviders => 'Connections';

  @override
  String get navModels => 'Models';

  @override
  String get navKeys => 'API keys';

  @override
  String get navRouting => 'Smart routing';

  @override
  String get navQuotas => 'Free quotas';

  @override
  String get navLogs => 'Request log';

  @override
  String get navPlayground => 'Playground';

  @override
  String get navSettings => 'Settings';

  @override
  String get authWelcome => 'Welcome back';

  @override
  String get authCreate => 'Create your account';

  @override
  String get authBootstrapTitle => 'Set up NeoRouter';

  @override
  String get authLoginSubtitle => 'Sign in to continue.';

  @override
  String get authRegisterSubtitle =>
      'Self-hosted. Your provider keys stay on your server.';

  @override
  String get authBootstrapSubtitle =>
      'The first account becomes the administrator.';

  @override
  String get username => 'Username';

  @override
  String get usernameOrEmail => 'Username or email';

  @override
  String get email => 'Email';

  @override
  String get password => 'Password';

  @override
  String get confirmPassword => 'Confirm password';

  @override
  String get signIn => 'Sign in';

  @override
  String get createAccount => 'Create account';

  @override
  String get toRegister => 'Don\'t have an account? Register';

  @override
  String get toLogin => 'Already have an account? Sign in';

  @override
  String get forgotPassword => 'Forgot password?';

  @override
  String get forgotPasswordTitle => 'Reset password';

  @override
  String get forgotPasswordDescription =>
      'Enter your username or email. If the account exists, we send it a link to set a new password.';

  @override
  String get forgotPasswordMissing => 'Enter your username or email.';

  @override
  String get forgotPasswordSubmit => 'Send link';

  @override
  String get forgotPasswordSent =>
      'If the account exists, a reset link is on its way.';

  @override
  String get showPassword => 'Show password';

  @override
  String get hidePassword => 'Hide password';

  @override
  String get passwordRules =>
      'At least 12 characters. Avoid your name or email, common words and sequences like 1234.';

  @override
  String get passkeySignIn => 'Sign in with a security key';

  @override
  String get passkeysTitle => 'Security keys';

  @override
  String get passkeysHint =>
      'Sign in with your fingerprint, face or a security key instead of your password.';

  @override
  String get passkeysUnsupported =>
      'Adding a security key needs a browser that supports it, over HTTPS or on localhost.';

  @override
  String get passkeyAdd => 'Add security key';

  @override
  String get passkeyName => 'Name';

  @override
  String get passkeyRename => 'Rename';

  @override
  String get passkeyRemoveTitle => 'Delete security key';

  @override
  String passkeyRemoveConfirm(String name) {
    return '“$name” can no longer be used to sign in.';
  }

  @override
  String get passkeyNeverUsed => 'Not used yet';

  @override
  String passkeyLastUsed(String date) {
    return 'Last used $date';
  }

  @override
  String get qrSignIn => 'Sign in with your phone';

  @override
  String get qrSignInHint =>
      'Scan with a phone that is signed in to this NeoRouter, then approve there.';

  @override
  String qrSignInScanned(String device) {
    return 'Scanned. Confirm on $device.';
  }

  @override
  String get qrSignInDeclined => 'The sign-in was declined.';

  @override
  String get qrSignInNewCode => 'New code';

  @override
  String get qrShowCode => 'Show the code';

  @override
  String get qrWaitingForCode => 'Getting a code…';

  @override
  String qrRefreshesIn(String seconds) {
    return 'New code in $seconds s';
  }

  @override
  String get orUsePassword => 'or use your password';

  @override
  String get qrApproveTitle => 'Sign in this device?';

  @override
  String qrApproveWarning(String username) {
    return 'It gets full access to your account “$username”. Only approve if you started this yourself.';
  }

  @override
  String get qrApproveAction => 'Approve';

  @override
  String get qrApproveDone => 'Approved. The other device is signing in.';

  @override
  String get qrApproveDeclined => 'Declined. Nothing was signed in.';

  @override
  String get logoutAll => 'Sign out everywhere';

  @override
  String get logoutAllHint =>
      'Ends every session of your account, including this one.';

  @override
  String get passwordsDontMatch => 'Passwords do not match.';

  @override
  String get passwordTooShort => 'Use a password with at least 12 characters.';

  @override
  String get registrationClosed =>
      'Registration is closed. Ask an administrator to open it.';

  @override
  String get dashboardEyebrow => 'Overview';

  @override
  String get dashboardTitle => 'Dashboard';

  @override
  String get dashboardDescription =>
      'Traffic, cost and health across every provider you connected.';

  @override
  String get range24h => '24 h';

  @override
  String get range7d => '7 days';

  @override
  String get range30d => '30 days';

  @override
  String get statRequests => 'Requests today';

  @override
  String get topModels => 'Top models';

  @override
  String requestsShort(String count) {
    return '$count req.';
  }

  @override
  String get trafficTitle => 'Traffic';

  @override
  String get errorsTitle => 'Errors';

  @override
  String get noTrafficTitle => 'Nothing here yet';

  @override
  String get noTrafficMessage =>
      'Once your apps send requests, you will see how much, how fast and which models answered.';

  @override
  String get endpointTitle => 'Your endpoint';

  @override
  String get endpointHint =>
      'OpenAI-, Anthropic- and Responses-compatible. Authenticate with a router key.';

  @override
  String get quickStartTitle => 'Get started';

  @override
  String get quickStartProviders =>
      'Add a provider – the key is checked and all models are imported.';

  @override
  String get quickStartKeys =>
      'Create a router key with a budget or free-only mode.';

  @override
  String get quickStartUse =>
      'Use model \"auto\" or \"provider/model\" from any OpenAI or Anthropic SDK.';

  @override
  String get homeAllGood => 'Everything is routing smoothly';

  @override
  String get homeNeedsAttention => 'A provider needs your attention';

  @override
  String homeHealthyOf(String healthy, String total) {
    return '$healthy of $total providers healthy';
  }

  @override
  String get homeOpenPlayground => 'Open Playground';

  @override
  String get homeProblemHint => 'Requests skip it until this is fixed.';

  @override
  String get homeFix => 'Fix';

  @override
  String get homeAttentionTitle => 'Needs your attention';

  @override
  String get homeAttentionHint =>
      'These connections are giving trouble. Requests use the others meanwhile.';

  @override
  String get homeAttentionOpen => 'Go to connections';

  @override
  String get homeConnectTitle => 'Connect your app';

  @override
  String get homeConnectHint =>
      'Works with any OpenAI or Anthropic SDK. Ask for \"auto\" and NeoRouter picks the model.';

  @override
  String homeKeyHint(String name, String prefix) {
    return 'Use a router key, e.g. $name ($prefix…).';
  }

  @override
  String get homeManage => 'Manage';

  @override
  String get homeRecent => 'Recent requests';

  @override
  String get homeAllActivity => 'All activity';

  @override
  String get homeNoRequests =>
      'No requests yet. Send your first message in the Playground.';

  @override
  String homeQuotaLeft(String percent) {
    return '$percent % quota left';
  }

  @override
  String homeResetsIn(String time) {
    return 'resets in $time';
  }

  @override
  String get homeOk => 'OK';

  @override
  String get homeRetried => 'Retried';

  @override
  String get providersEyebrow => 'Setup';

  @override
  String get providersTitle => 'Connections';

  @override
  String get providersDescription =>
      'Connect a provider once. NeoRouter checks the key, stores it encrypted and uses it for everything the provider offers.';

  @override
  String get addProvider => 'Add connection';

  @override
  String get chooseProvider => 'Add a connection';

  @override
  String get searchProviders => 'Search providers…';

  @override
  String get categoryFree => 'Free to start';

  @override
  String get categoryAggregator => 'Aggregators';

  @override
  String get categoryPaid => 'Paid APIs';

  @override
  String get categoryLocal => 'Local';

  @override
  String get categoryCustom => 'Custom';

  @override
  String get categorySearch => 'Web search';

  @override
  String get categoryPlan => 'Subscriptions';

  @override
  String get kindFree => 'Free models';

  @override
  String get kindFreeHint => 'Never cost anything.';

  @override
  String get kindPlan => 'Prepaid plans';

  @override
  String get kindPlanHint =>
      'Use the allowance of plans you already pay for, like ChatGPT.';

  @override
  String get kindPaid => 'Paid models';

  @override
  String get kindPaidHint => 'Billed per use, within the spending limit below.';

  @override
  String get kindFreeShort => 'Free';

  @override
  String get kindPlanShort => 'Plans';

  @override
  String get kindPaidShort => 'Paid';

  @override
  String get pickOneKind => 'Pick at least one kind of model.';

  @override
  String get spendingLimitPer => 'per';

  @override
  String get budgetFallsBack =>
      'Empty means no limit. Once it is used up, the key keeps going with free models and plans.';

  @override
  String get budgetStops =>
      'Empty means no limit. Once it is used up, the key stops until the reset.';

  @override
  String get chatgptSignIn => 'Sign in with ChatGPT';

  @override
  String get chatgptSignInAgain => 'Sign in again';

  @override
  String get chatgptSignInHint =>
      'NeoRouter shows a code. Enter it on the OpenAI page with the account that has your ChatGPT plan.';

  @override
  String get chatgptEnterCode => 'Enter this code at OpenAI';

  @override
  String get chatgptOpenPage => 'Open the OpenAI page';

  @override
  String get chatgptWaiting => 'Waiting for you to confirm…';

  @override
  String get chatgptExpired => 'The code expired. Start again.';

  @override
  String get chatgptConnected => 'ChatGPT connected';

  @override
  String get nousSignIn => 'Sign in with Nous Portal';

  @override
  String get nousSignInAgain => 'Sign in again';

  @override
  String get nousSignInHint =>
      'NeoRouter shows a code. Enter it in Nous Portal to let it use your subscription and credits.';

  @override
  String get nousEnterCode => 'Enter this code in Nous Portal';

  @override
  String get nousOpenPage => 'Open Nous Portal';

  @override
  String get nousWaiting => 'Waiting for you to confirm…';

  @override
  String get nousExpired => 'The code expired. Start again.';

  @override
  String get nousConnected => 'Nous Portal connected';

  @override
  String nousSignedInAs(String email) {
    return 'Signed in as $email';
  }

  @override
  String get apiKey => 'API key';

  @override
  String get apiKeyOptional => 'API key (optional)';

  @override
  String get apiKeyKeep => 'API key (leave empty to keep the current one)';

  @override
  String secretKeep(String name) {
    return '$name (leave empty to keep the current one)';
  }

  @override
  String get baseUrl => 'Base URL';

  @override
  String get displayNameLabel => 'Display name';

  @override
  String get slugLabel => 'Name in model ids';

  @override
  String slugHint(String slug) {
    return 'Models are addressed as $slug/<model>.';
  }

  @override
  String get billingMode => 'Billing';

  @override
  String get billingFree => 'Free tier – no payment method';

  @override
  String get billingPaid => 'Paid account';

  @override
  String get billingFreeWarning =>
      'Choose the free plan only if no payment method is on file with this provider. NeoRouter double-checks where it can.';

  @override
  String get billingAlwaysFreeNote =>
      'Some models of this provider are always free, independent of billing.';

  @override
  String get getKey => 'Get a key';

  @override
  String get checkAndAdd => 'Connect';

  @override
  String providerAdded(String count) {
    return 'Key verified – $count models imported.';
  }

  @override
  String providerAddedUnverified(String message) {
    return 'Saved. The key could not be verified yet: $message';
  }

  @override
  String get statusHealthy => 'Working';

  @override
  String get statusInvalid => 'Key rejected';

  @override
  String get statusError => 'Not reachable';

  @override
  String get statusUnknown => 'Not checked';

  @override
  String get statusDisabled => 'Disabled';

  @override
  String modelsCount(String count) {
    return '$count chosen';
  }

  @override
  String get revalidate => 'Check key';

  @override
  String get syncModels => 'Refresh models';

  @override
  String get probeQuota => 'Check balance';

  @override
  String get markFixed => 'Mark as fixed';

  @override
  String get markFixedDone =>
      'Fresh start: NeoRouter forgot the cooldowns and used-up limits, read the limits again and will try this connection again.';

  @override
  String markFixedStillFailing(String message) {
    return 'Fresh start, but the key check says: $message';
  }

  @override
  String get removeProvider => 'Remove connection';

  @override
  String removeProviderConfirm(String name) {
    return 'Remove $name? Its models are no longer used. You can add it again at any time.';
  }

  @override
  String get editProvider => 'Edit';

  @override
  String lastChecked(String time) {
    return 'Checked $time';
  }

  @override
  String syncedModels(String count) {
    return '$count models synced.';
  }

  @override
  String get noProvidersTitle => 'No connections yet';

  @override
  String get noProvidersMessage =>
      'Connect an AI provider and NeoRouter imports all of its models.';

  @override
  String quotaProbeResult(String metric, String remaining) {
    return '$metric: $remaining';
  }

  @override
  String get quotaProbeEmpty => 'This provider does not report a balance.';

  @override
  String get modelsEyebrow => 'Catalog';

  @override
  String get modelsTitle => 'Models and routings';

  @override
  String get modelsDescription =>
      'Everything your connections offer. NeoRouter learns how smart, fast and reliable each model is and picks the best one for you.';

  @override
  String get searchModels => 'Search models…';

  @override
  String get pickerFullCatalog => 'Show full catalog';

  @override
  String get pickerPin => 'Pin to short list';

  @override
  String get pickerUnpin => 'Unpin from short list';

  @override
  String get filterAll => 'All';

  @override
  String get filterFree => 'Free';

  @override
  String get filterEnabled => 'Enabled';

  @override
  String get filterTools => 'Tools';

  @override
  String get filterVision => 'Vision';

  @override
  String get filterIssues => 'Problems';

  @override
  String get intelligence => 'Smart';

  @override
  String get speed => 'Fast';

  @override
  String get reliability => 'Reliable';

  @override
  String get cost => 'Cheap';

  @override
  String get price => 'Price';

  @override
  String pricePerMillion(String input, String output) {
    return '$input / $output per 1M tokens';
  }

  @override
  String get priceUnknown => 'Price unknown';

  @override
  String contextWindow(String tokens) {
    return '$tokens context';
  }

  @override
  String get tools => 'Tools';

  @override
  String get vision => 'Vision';

  @override
  String get reasoning => 'Reasoning';

  @override
  String get freeReasonManualFree => 'Marked free by you';

  @override
  String get freeReasonManualPaid => 'Marked paid by you';

  @override
  String get freeReasonProviderFreeModel => 'Free model of this provider';

  @override
  String get freeReasonListedZeroPrice => 'Provider lists a price of 0';

  @override
  String get freeReasonFreeTierAccount => 'Free-tier account';

  @override
  String get freeReasonPaid => 'Paid';

  @override
  String get freeReasonPriceUnknown => 'Price unknown – not counted as free';

  @override
  String get freeReasonBilledObserved =>
      'Paid: the provider reported a charge for it';

  @override
  String get freeReasonNoFreeTier => 'Paid: no free quota on this account';

  @override
  String get freeReasonNotInFreeTier => 'Paid: not part of the free tier';

  @override
  String get freeReasonBillingActive =>
      'Paid: billing is active on this account';

  @override
  String get freeReasonBillingUnverified =>
      'Not free until the free plan is verified';

  @override
  String get billingVerifiedFree => 'Free plan verified';

  @override
  String get billingDetectedPaid => 'Billing active';

  @override
  String get billingUnverified => 'Free plan not verified';

  @override
  String get modelSettings => 'Model settings';

  @override
  String get overrideFree => 'Free or paid';

  @override
  String get overrideAuto => 'Automatic';

  @override
  String get overrideForceFree => 'Always free';

  @override
  String get overrideForcePaid => 'Always paid';

  @override
  String get inputPrice => 'Input USD / 1M';

  @override
  String get outputPrice => 'Output USD / 1M';

  @override
  String get intelligenceOverride =>
      'Intelligence override (0–1, empty = automatic)';

  @override
  String intelligenceSource(String source) {
    return 'Source: $source';
  }

  @override
  String get resetHealth => 'Reset health';

  @override
  String get healthReset => 'Penalties and cooldowns cleared.';

  @override
  String get enableAll => 'Turn all on';

  @override
  String get disableAll => 'Turn all off';

  @override
  String get enableFreeOnly => 'Use only free models';

  @override
  String measured(String latency, String tps, String samples) {
    return '$latency · $tps tokens/s · $samples requests';
  }

  @override
  String get notMeasured => 'Not used yet';

  @override
  String penaltyLabel(String value) {
    return 'Penalty $value';
  }

  @override
  String unavailableUntil(String reason, String time) {
    return '$reason until $time';
  }

  @override
  String get noModelsTitle => 'No models found';

  @override
  String get noModelsMessage =>
      'Try another filter or connect another provider.';

  @override
  String modelsShown(String count) {
    return '$count models';
  }

  @override
  String get keysEyebrow => 'Access';

  @override
  String get keysTitle => 'API keys';

  @override
  String get keysDescription =>
      'Keys let your apps use NeoRouter. Decide per key whether it may use paid models and how much it may spend.';

  @override
  String get createKey => 'Create key';

  @override
  String get editKey => 'Edit key';

  @override
  String get keyName => 'Name';

  @override
  String get keyMode => 'Model access';

  @override
  String get budget => 'Limit in USD (empty = no limit)';

  @override
  String get budgetPeriod => 'Budget period';

  @override
  String get periodTotal => 'one-time';

  @override
  String get periodMonthly => 'month';

  @override
  String get periodDaily => 'day';

  @override
  String get budgetResets => 'Budget applies';

  @override
  String get budgetResetsHint => 'A one-time budget does not refill.';

  @override
  String get paceAhead => 'Plenty left: better models are allowed';

  @override
  String get paceOnTrack => 'On track for the period';

  @override
  String paceTight(String forecast) {
    return 'At this pace about $forecast by the reset: NeoRouter prefers cheaper models';
  }

  @override
  String get paceOver => 'Used up until the reset';

  @override
  String get rpmLimit => 'Requests per minute (empty = no limit)';

  @override
  String get allowedModels =>
      'Allowed models and routings – one per line, * as wildcard (empty = all)';

  @override
  String get defaultProfile => 'Routing style for \"auto\"';

  @override
  String get keySecretTitle => 'Copy your new key';

  @override
  String get keySecretBody =>
      'For your security it is shown only once. Paste it into your app where it asks for an API key.';

  @override
  String get revoke => 'Revoke';

  @override
  String revokeConfirm(String name) {
    return 'Revoke $name? Apps using it stop working immediately.';
  }

  @override
  String get revoked => 'Revoked';

  @override
  String spentOf(String spent, String budget) {
    return '$spent of $budget spent';
  }

  @override
  String spentNoBudget(String spent) {
    return '$spent spent';
  }

  @override
  String resetsAt(String time) {
    return 'resets $time';
  }

  @override
  String lastUsed(String time) {
    return 'Last used $time';
  }

  @override
  String get noKeysTitle => 'No API keys yet';

  @override
  String get noKeysMessage =>
      'Create a key and paste it into any app that works with OpenAI or Claude.';

  @override
  String deleteKeyConfirm(String name) {
    return 'Delete $name permanently?';
  }

  @override
  String get routingEyebrow => 'Auto router';

  @override
  String get routingDescription =>
      'When an app asks for \"auto\", NeoRouter picks the model for each request. Choose what matters most to you.';

  @override
  String get presetBalanced => 'Balanced';

  @override
  String get presetFast => 'Fastest';

  @override
  String get presetSmart => 'Smartest';

  @override
  String get presetCustom => 'My style';

  @override
  String get presetSlider => 'Profile';

  @override
  String get weights => 'Weights';

  @override
  String get constraints => 'Constraints';

  @override
  String get customProfiles => 'Custom profiles';

  @override
  String get profileName => 'Name';

  @override
  String get saveProfile => 'Save as profile';

  @override
  String get updateProfile => 'Update profile';

  @override
  String profileUsage(String id) {
    return 'Use it as model \"auto:$id\" or set it as a key default.';
  }

  @override
  String get previewTitle => 'Right now it would choose';

  @override
  String previewHint(String style) {
    return 'Which models \"$style\" would choose right now – nothing is sent.';
  }

  @override
  String get previewPrompt => 'Test prompt';

  @override
  String get previewFreeOnly => 'Only free models';

  @override
  String get previewTools => 'Needs tools';

  @override
  String get previewVision => 'Needs vision';

  @override
  String get runPreview => 'Check';

  @override
  String get score => 'Score';

  @override
  String excluded(String reason) {
    return 'Excluded: $reason';
  }

  @override
  String get reasonNotFree => 'not free';

  @override
  String get reasonNoTools => 'no tool support';

  @override
  String get reasonNoVision => 'no vision';

  @override
  String get reasonContext => 'context too small';

  @override
  String get reasonCooldown => 'cooling down';

  @override
  String get reasonCircuit => 'paused after errors';

  @override
  String get reasonRateLimited => 'rate limited';

  @override
  String get reasonQuota => 'quota used up';

  @override
  String get reasonBudget => 'over budget';

  @override
  String get reasonPriceUnknown => 'price unknown';

  @override
  String get reasonDisabled => 'disabled';

  @override
  String get reasonAccount => 'provider unavailable';

  @override
  String get reasonAuth => 'key rejected';

  @override
  String get reasonNotAvailable => 'not available';

  @override
  String get reasonPayment => 'payment required';

  @override
  String get reasonNoFreeQuota => 'no free quota on this account';

  @override
  String get quotasEyebrow => 'Limits';

  @override
  String get quotasTitle => 'Free quotas';

  @override
  String get quotasDescription =>
      'Usage against each provider’s limits. Limits come from provider headers, documented free tiers or are learned from errors.';

  @override
  String get sharedLimits => 'Shared account limits';

  @override
  String get perModelLimits => 'Per model';

  @override
  String get metricRpm => 'Requests per minute';

  @override
  String get metricRpd => 'Requests per day';

  @override
  String get metricTpm => 'Tokens per minute';

  @override
  String get metricTpd => 'Tokens per day';

  @override
  String usedOf(String used, String limit) {
    return '$used of $limit';
  }

  @override
  String get sourceHeader => 'from provider';

  @override
  String get sourceCurated => 'documented';

  @override
  String get sourceLearned => 'learned';

  @override
  String get sourceManual => 'manual';

  @override
  String get sourceError => 'observed';

  @override
  String get balance => 'Balance';

  @override
  String get noQuotaData =>
      'No limits reported yet. They appear after the first requests.';

  @override
  String onlyFreeModels(String count) {
    return 'Free models without known limits: $count';
  }

  @override
  String get logsEyebrow => 'Insights';

  @override
  String get logsTitle => 'Request log';

  @override
  String get logsDescription =>
      'Metadata only – prompts and answers are never stored.';

  @override
  String get filterErrors => 'Errors';

  @override
  String get filterSuccess => 'Successful';

  @override
  String get fallbackTrail => 'Fallback trail';

  @override
  String attempts(String count) {
    return '$count attempts';
  }

  @override
  String tokensInOut(String input, String output) {
    return '$input → $output tokens';
  }

  @override
  String ttft(String value) {
    return 'TTFT $value';
  }

  @override
  String get noLogsTitle => 'No requests yet';

  @override
  String get noLogsMessage =>
      'Requests appear here as soon as your apps call the endpoint.';

  @override
  String get playgroundEyebrow => 'Test';

  @override
  String get playgroundTitle => 'Playground';

  @override
  String get playgroundDescription =>
      'Chat through the real router with one of your keys.';

  @override
  String get selectKey => 'API key';

  @override
  String get modelField => 'Model (auto, auto:fast, provider/model)';

  @override
  String get systemPrompt => 'System prompt (optional)';

  @override
  String get messageHint => 'Message NeoRouter…';

  @override
  String get send => 'Send';

  @override
  String get clearChat => 'Clear';

  @override
  String routedTo(String model, String latency) {
    return '$model · $latency';
  }

  @override
  String get playgroundNeedsKey =>
      'Create an API key first – the Playground uses it just like your apps do.';

  @override
  String get settingsTitle => 'Settings';

  @override
  String get settingsScopeYou => 'You';

  @override
  String get settingsScopeServer => 'This server';

  @override
  String get settingsAccountDescription => 'Your name, email and password.';

  @override
  String get settingsAppearanceDescription =>
      'Theme and language of this dashboard.';

  @override
  String get settingsUsage => 'Usage';

  @override
  String get settingsUsageDescription =>
      'Spread free and plan limits evenly until they reset.';

  @override
  String get smoothTitle => 'Even out usage';

  @override
  String get smoothHint =>
      'Free and metered plan allowances follow observed balances, reset times and your learned demand. When every eligible source needs to save allowance, requests wait or return a retry time.';

  @override
  String get smoothSwitch => 'Spread limits until they reset';

  @override
  String get smoothOn => 'On. Limits are spread over their whole period.';

  @override
  String get smoothOff => 'Off. Requests use limits as fast as they come.';

  @override
  String get smoothLearning =>
      'NeoRouter is still learning how you use it. This unlocks by itself once there is enough to go by.';

  @override
  String get smoothPausedLearning =>
      'On, but paused until there is enough data again.';

  @override
  String get smoothHomeNote =>
      'Limits are being spread until they reset. Keys with a high priority are not held back.';

  @override
  String get smoothStatusActive => 'Active';

  @override
  String get smoothStatusOff => 'Off';

  @override
  String get smoothStatusLearning => 'Learning';

  @override
  String get smoothNeedDays => 'Days of history';

  @override
  String get smoothNeedActiveDays => 'Days with requests (last 14)';

  @override
  String get smoothNeedRequests => 'Answered requests (last 14 days)';

  @override
  String get smoothNeedCoverage =>
      'Free and plan requests on connections with known limits (last 7 days)';

  @override
  String smoothProgress(String have, String need) {
    return '$have of $need';
  }

  @override
  String get smoothHowTitle => 'How it works';

  @override
  String get smoothHowDaily =>
      'Daily limits: track the remaining balance and real reset time, reserving room for the hours when you usually need it. Token estimates include learned output sizes.';

  @override
  String get smoothHowPlans =>
      'Metered plans: learn how much requests spend and reserve that allowance between provider updates. Paid concurrency slots have no allowance to spread.';

  @override
  String get smoothHowPriority =>
      'High-priority keys bypass pacing. Pay-per-use models and flat-rate slots are unaffected; provider limits and key budgets still apply.';

  @override
  String get caIntro =>
      'Pick your app and NeoRouter gives you exactly what to paste, then checks that it works.';

  @override
  String get caStepApp => 'App';

  @override
  String get caStepPlace => 'Where it runs';

  @override
  String get caStepSetup => 'Set up';

  @override
  String get caSearch => 'Search apps';

  @override
  String get caGroupAll => 'All';

  @override
  String get caGroupCoding => 'Coding';

  @override
  String get caGroupChat => 'Chat';

  @override
  String get caGroupAutomation => 'Automation';

  @override
  String get caGroupDeveloper => 'Your own code';

  @override
  String get caNoApps =>
      'No app matches. \"Other app (OpenAI-compatible)\" works with almost any app.';

  @override
  String caWhereTitle(String app) {
    return 'Where does $app run?';
  }

  @override
  String get caPlaceLocal => 'On this computer';

  @override
  String get caPlaceLocalHint => 'Installed on the same computer as NeoRouter.';

  @override
  String get caPlaceDocker => 'In Docker on this computer';

  @override
  String get caPlaceDockerHint =>
      'In a container on the same computer as NeoRouter.';

  @override
  String get caPlaceNetwork => 'On another device at home';

  @override
  String get caPlaceNetworkHint =>
      'Another computer, phone or server in the same network.';

  @override
  String get caPlaceInternet => 'Somewhere on the internet';

  @override
  String get caPlaceInternetHint =>
      'A cloud service, or an app that calls through its own servers.';

  @override
  String get caUsual => 'Usual for this app';

  @override
  String get caReachable => 'Works';

  @override
  String get caNotReachable => 'Not reachable yet';

  @override
  String caCloudOnly(String app) {
    return '$app sends requests through its own servers, so only an internet address works.';
  }

  @override
  String get caOpenTitle => 'NeoRouter only lets this computer in';

  @override
  String get caOpenHint =>
      'Containers and other devices cannot reach it yet. Opening it lets them in; every request still needs a NeoRouter key.';

  @override
  String get caOpenButton => 'Let containers and devices in';

  @override
  String get caOpenAskAdmin =>
      'Ask an admin of this NeoRouter to let containers and devices in (Settings → Connect your apps).';

  @override
  String get caRestarting => 'NeoRouter is restarting to apply this …';

  @override
  String get caRestartBack =>
      'Done: containers and devices can reach NeoRouter now.';

  @override
  String get caRestartManual => 'Saved. Restart NeoRouter once to apply it:';

  @override
  String get caPublicUrlHint =>
      'NeoRouter has no internet address yet. Put it behind a domain (for example with a reverse proxy or a tunnel) and set NEOROUTER_PUBLIC_URL to it.';

  @override
  String get caDockerLinuxHint =>
      'On Linux, the app’s container also needs this, so the address works:';

  @override
  String get caNoLanAddress => 'No network address found on this computer.';

  @override
  String get caContinue => 'Continue';

  @override
  String get caBack => 'Back';

  @override
  String caKeyTitle(String app) {
    return 'Key for $app';
  }

  @override
  String caKeyCreate(String app) {
    return 'Create a key for $app';
  }

  @override
  String get caKeyCreateHint =>
      'Its own key, so you can see its usage and switch it off on its own.';

  @override
  String get caKeyCreated =>
      'Created. It is shown only now; it is already filled in below.';

  @override
  String get caKeyExisting => 'Use a key I already have';

  @override
  String get caKeyExistingHint =>
      'Put your nrt_ key where it says nrt_… below.';

  @override
  String get caModelTitle => 'Model';

  @override
  String get caModelAuto =>
      'auto: NeoRouter picks the best model for each request';

  @override
  String get caModelChange => 'Change';

  @override
  String get caModelAutoRoute => 'Automatic';

  @override
  String caInApp(String app) {
    return 'In $app';
  }

  @override
  String get caDownload => 'Download';

  @override
  String caWaiting(String app) {
    return 'Waiting for the first request from $app …';
  }

  @override
  String caWaitingHint(String app) {
    return 'Send a message in $app; this updates by itself.';
  }

  @override
  String caConnected(String app) {
    return '$app is connected';
  }

  @override
  String caConnectedDetail(String model, String time) {
    return 'Last answer from $model$time.';
  }

  @override
  String caSeen(String app) {
    return '$app reached NeoRouter';
  }

  @override
  String caSeenHint(String app) {
    return 'The key works. Send a message in $app to try a real answer.';
  }

  @override
  String caFailed(String app) {
    return '$app got through, but the request failed';
  }

  @override
  String caUnknownModel(String app, String model) {
    return '$app asked for the model \"$model\", which does not exist here.';
  }

  @override
  String caDidYouMean(String app) {
    return 'Did you mean one of these? Copy it into $app, or use \"auto\".';
  }

  @override
  String get caNothingYet => 'Nothing has arrived yet. Check that:';

  @override
  String get caCheckAddress =>
      'the address is exactly the one above, including /v1';

  @override
  String get caCheckKey =>
      'the key was copied completely (it starts with nrt_)';

  @override
  String caCheckDocker(String app) {
    return 'if $app runs in Docker, you picked \"In Docker on this computer\"';
  }

  @override
  String get caAnother => 'Connect another app';

  @override
  String get settingsConnectDescription =>
      'Connect any app step by step, with a check that it works.';

  @override
  String get settingsServerDescription =>
      'Sign-ups, people and model metadata. Only admins see this page.';

  @override
  String get settingsAppliesInstantly => 'Changes apply instantly';

  @override
  String get serverTitle => 'Server';

  @override
  String get profileTitle => 'Profile';

  @override
  String get themeLabel => 'Theme';

  @override
  String get themeHint => 'Follows your device unless you pick one.';

  @override
  String get languageHint =>
      'Only the dashboard. The gateway is language-neutral.';

  @override
  String get passwordHint =>
      'At least 12 characters, without your name, common words or sequences. You will be signed out afterwards.';

  @override
  String get signOutHint => 'Sign out of NeoRouter in this browser.';

  @override
  String get appearance => 'Appearance';

  @override
  String get themeSystem => 'System';

  @override
  String get themeLight => 'Light';

  @override
  String get themeDark => 'Dark';

  @override
  String get language => 'Language';

  @override
  String get languageSystem => 'System';

  @override
  String get account => 'Account';

  @override
  String get displayName => 'Display name';

  @override
  String get saveProfileButton => 'Save profile';

  @override
  String get changePassword => 'Change password';

  @override
  String get securityTitle => 'Security';

  @override
  String get accountDataTitle => 'Your data';

  @override
  String get accountExportTitle => 'Export account data';

  @override
  String get accountExportHint =>
      'Your profile, connections, settings, pools and usage history as one file. Passwords and API keys are not included.';

  @override
  String get accountExport => 'Export';

  @override
  String get accountKeysTitle => 'Export saved API keys';

  @override
  String get accountKeysHint =>
      'The keys of your connections in plain text, as a separate file. Needs two-factor authentication.';

  @override
  String get accountKeysNeedTwoFactor =>
      'Turn on two-factor authentication under Security first. The keys leave the server in plain text, so this needs more than your password.';

  @override
  String get accountKeysWarning =>
      'Anyone with this file can use your providers on your bill. Keep it somewhere safe and delete it when you no longer need it.';

  @override
  String get accountImportTitle => 'Import API keys';

  @override
  String get accountImportHint =>
      'Adds the connections from a key file exported from NeoRouter. Each key is checked with its provider; keys you already have are skipped.';

  @override
  String get accountImport => 'Import';

  @override
  String accountImportConfirm(String count, String names) {
    return '$count keys found: $names';
  }

  @override
  String get accountImportNotAFile => 'This is not a NeoRouter key file.';

  @override
  String get accountImportWorking => 'Checking the keys with their providers …';

  @override
  String get accountImportDone => 'Import finished';

  @override
  String accountImportImported(String names) {
    return 'Added: $names';
  }

  @override
  String accountImportSkipped(String names) {
    return 'Already there: $names';
  }

  @override
  String get accountImportFailed => 'Not added:';

  @override
  String get accountImportNothing => 'Nothing was added.';

  @override
  String get accountDeleteTitle => 'Delete account';

  @override
  String get accountDeleteHint =>
      'Deletes your account with all connections, keys, settings and history. Your pools are told you left. This cannot be undone.';

  @override
  String get accountDelete => 'Delete account';

  @override
  String get accountDeleteConfirm =>
      'Everything in this account is deleted for good. Export your data first if you want to keep it.';

  @override
  String get accountDeleted => 'Your account was deleted.';

  @override
  String get accountExported => 'Downloaded.';

  @override
  String get accountLastAdmin =>
      'You are the only admin. Make someone else an admin first.';

  @override
  String get accountWrongPassword => 'The password is not correct.';

  @override
  String get accountTooManyTries =>
      'Too many wrong tries. Wait a few minutes and try again.';

  @override
  String accountTypeToConfirm(String name) {
    return 'Type $name to confirm';
  }

  @override
  String get accountKeysGroupTitle => 'Saved API keys';

  @override
  String get sessionsTitle => 'Signed-in devices';

  @override
  String get sessionsHint =>
      'Sign a device out if you no longer use it or do not recognise it.';

  @override
  String get sessionsCurrent => 'This device';

  @override
  String get sessionsEmpty => 'No signed-in devices.';

  @override
  String get sessionsUnknownDevice => 'Unknown device';

  @override
  String sessionsSignedIn(String date) {
    return 'Signed in $date';
  }

  @override
  String get emailChangeTitle => 'Change email';

  @override
  String emailChangeMessage(String email) {
    return 'Confirm with your password to use $email.';
  }

  @override
  String emailPending(String email) {
    return '$email is waiting for confirmation. Open the link sent there.';
  }

  @override
  String get emailUnconfirmed => 'This address is not confirmed yet.';

  @override
  String get emailResend => 'Send link again';

  @override
  String get emailLinkSent => 'Confirmation link sent.';

  @override
  String get accountWrongCode =>
      'That code did not work. A code works once, so wait for the next one.';

  @override
  String get twoFactorTitle => 'Two-factor authentication';

  @override
  String get twoFactorOn => '2FA on';

  @override
  String get twoFactorOff => '2FA off';

  @override
  String get twoFactorDisabledHint =>
      'Ask for a code from an authenticator app at every sign-in.';

  @override
  String twoFactorEnabledHint(String count) {
    return 'Sign-in asks for an authenticator code. $count recovery codes left.';
  }

  @override
  String get twoFactorEnable => 'Turn on';

  @override
  String get twoFactorDisable => 'Turn off';

  @override
  String get twoFactorNewCodes => 'New recovery codes';

  @override
  String get twoFactorPasswordPrompt =>
      'Confirm your password to set up two-factor authentication.';

  @override
  String get twoFactorContinue => 'Continue';

  @override
  String get twoFactorScanHint =>
      'Scan the QR code with an authenticator app (1Password, Google Authenticator, Authy, …) or enter the key by hand. Then type the 6-digit code it shows.';

  @override
  String get twoFactorManualKey => 'Setup key';

  @override
  String get twoFactorCode => 'Authenticator code';

  @override
  String get twoFactorCodeHint => '6-digit code or a recovery code';

  @override
  String get twoFactorCodeOrRecovery => 'Authenticator or recovery code';

  @override
  String get twoFactorVerify => 'Verify';

  @override
  String get twoFactorCodesHint =>
      'Store these recovery codes somewhere safe. Each one works once if you lose your authenticator. They are shown only now.';

  @override
  String get twoFactorCodesSaved => 'I saved them';

  @override
  String get twoFactorDisablePrompt =>
      'Enter your password and a current code to turn off two-factor authentication.';

  @override
  String get twoFactorNewCodesPrompt =>
      'New codes replace all old ones. Enter your password and a current code.';

  @override
  String get twoFactorDisabledNotice => 'Two-factor authentication is off.';

  @override
  String get twoFactorBack => 'Use a different account';

  @override
  String get twoFactorLoginTitle => 'Two-step sign-in';

  @override
  String get twoFactorLoginSubtitle =>
      'Enter the code from your authenticator app.';

  @override
  String get currentPassword => 'Current password';

  @override
  String get newPassword => 'New password';

  @override
  String get passwordChanged => 'Password changed. Sign in again.';

  @override
  String get connectApps => 'Connect your apps';

  @override
  String get connectAppsHint => 'Replace nrt_… with one of your router keys.';

  @override
  String get registrationOpenLabel => 'Allow new registrations';

  @override
  String get registrationOpenHint =>
      'When off, only existing accounts can sign in.';

  @override
  String get users => 'Users';

  @override
  String get roleAdmin => 'Admin';

  @override
  String get roleUser => 'User';

  @override
  String get you => 'you';

  @override
  String get disableUser => 'Disable';

  @override
  String get enableUser => 'Enable';

  @override
  String get makeAdmin => 'Make admin';

  @override
  String get makeUser => 'Make user';

  @override
  String deleteUserConfirm(String name) {
    return 'Delete $name with all providers, keys and logs?';
  }

  @override
  String get metadataSources => 'Model metadata';

  @override
  String get metadataHint =>
      'Prices, context sizes and intelligence estimates come from models.dev and OpenRouter. An Artificial Analysis key adds benchmark-based intelligence scores.';

  @override
  String get aaKey => 'Artificial Analysis API key (optional)';

  @override
  String get aaConfigured => 'Artificial Analysis key is configured.';

  @override
  String get refreshMetadata => 'Refresh metadata now';

  @override
  String get metadataRefreshed => 'Metadata refreshed.';

  @override
  String lastFetched(String source, String time) {
    return '$source: $time';
  }

  @override
  String get notFetched => 'not fetched yet';

  @override
  String get navAnalytics => 'Analytics';

  @override
  String get analyticsEyebrow => 'Insights';

  @override
  String get analyticsTitle => 'Analytics';

  @override
  String get analyticsDescription =>
      'How your traffic, latency, cost and providers behave over time.';

  @override
  String get chartRequests => 'Requests';

  @override
  String get chartSuccess => 'Successful';

  @override
  String get chartErrors => 'Errors';

  @override
  String get chartLatency => 'Latency';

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
  String get chartCost => 'Cost (USD)';

  @override
  String get chartFreeShare => 'Served free';

  @override
  String get providerShare => 'Traffic by provider';

  @override
  String get modelTable => 'Models';

  @override
  String get keyUsage => 'Router keys';

  @override
  String get apiFormats => 'API formats';

  @override
  String get attemptOutcomes => 'Attempt outcomes';

  @override
  String get attemptOutcomesHint =>
      'Every upstream attempt, including fallbacks and hedges.';

  @override
  String get latencyDistribution => 'Latency distribution';

  @override
  String get colRequests => 'Requests';

  @override
  String get colSuccess => 'Success';

  @override
  String get colLatency => 'p50 / p95';

  @override
  String get colTokens => 'Tokens';

  @override
  String get colCost => 'Cost';

  @override
  String upTo(String value) {
    return '≤ $value';
  }

  @override
  String over(String value) {
    return '> $value';
  }

  @override
  String get fetchModels => 'Fetch models';

  @override
  String modelsFound(String count) {
    return '$count models found';
  }

  @override
  String modelsFetchFailed(String message) {
    return 'Could not list models: $message';
  }

  @override
  String get manualModels => 'Additional model ids (one per line)';

  @override
  String get manualModelsHint =>
      'Used when the endpoint has no /models list or misses some models.';

  @override
  String get authHeaderLabel => 'Key header (empty = Authorization: Bearer)';

  @override
  String get customHeaders => 'Extra headers (Name: value, one per line)';

  @override
  String get modelsPathLabel => 'Models path (empty = /models)';

  @override
  String get advancedOptions => 'Advanced';

  @override
  String keyStatus(String status) {
    return 'Key: $status';
  }

  @override
  String get connectOpenRouter => 'Connect with OpenRouter';

  @override
  String get connectOpenRouterHint =>
      'One click: sign in at OpenRouter and the key is created and stored automatically.';

  @override
  String get orManualKey => 'or paste a key';

  @override
  String get openRouterConnected => 'OpenRouter connected – models imported.';

  @override
  String openRouterFailed(String message) {
    return 'OpenRouter connection failed: $message';
  }

  @override
  String get navAdmin => 'Admin';

  @override
  String get adminDescription =>
      'Run this server: accounts, sign-ups, server details, local models and model metadata.';

  @override
  String get adminSearchHint => 'Search admin settings, e.g. registration';

  @override
  String get nothingMatches => 'Nothing matches';

  @override
  String get registrationTitle => 'Sign-ups';

  @override
  String usersCount(String count) {
    return '$count accounts on this server.';
  }

  @override
  String get updatesTitle => 'Updates';

  @override
  String get updatesHint =>
      'NeoRouter updates itself from GitHub. Your settings, keys and usage are kept.';

  @override
  String get updateChannel => 'Channel';

  @override
  String get updateChannelHint =>
      'Stable follows main. Beta gets new features first.';

  @override
  String get channelStable => 'Stable';

  @override
  String get channelBeta => 'Beta';

  @override
  String get updateCheckNow => 'Check now';

  @override
  String get updateNeverChecked => 'Not checked yet';

  @override
  String get updateUpToDate => 'You have the latest version';

  @override
  String get updateCheckFailed =>
      'Couldn\'t reach GitHub. Showing the last result.';

  @override
  String get updateContainerTitle => 'Runs from a container image';

  @override
  String get updateContainerHint =>
      'Update the image instead of the code inside it. Data on the volume is kept.';

  @override
  String get updateNotGitTitle => 'Can\'t update itself';

  @override
  String get updateNotGitHint =>
      'This install did not come from Git. Run neorouter update in a terminal.';

  @override
  String get updateDetails => 'Details of the last update';

  @override
  String updateReadyTitle(String version) {
    return 'Version $version is ready';
  }

  @override
  String updateReadySubtitle(String current, String channel) {
    return 'You have $current · $channel channel';
  }

  @override
  String get updateNow => 'Update now';

  @override
  String get updateWhatsNew => 'What\'s new';

  @override
  String updateConfirmTitle(String version) {
    return 'Update to $version?';
  }

  @override
  String get updateConfirmMessage =>
      'NeoRouter saves a backup, installs the new version and restarts. This takes a few minutes. If anything fails, it goes back to the current version.';

  @override
  String get updatingTitle => 'Updating NeoRouter';

  @override
  String updatingToTitle(String version) {
    return 'Updating to $version';
  }

  @override
  String get updateReconnecting => 'Restarting NeoRouter…';

  @override
  String get updateHandsOff =>
      'Nothing to do here. This page reconnects by itself when NeoRouter is back.';

  @override
  String updateDoneTitle(String version) {
    return 'Updated to $version';
  }

  @override
  String get updateDoneReloading =>
      'Reloading the app to load the new version…';

  @override
  String get updateReload => 'Reload';

  @override
  String get updateFailedTitle => 'The update did not finish';

  @override
  String get serverInfoHint =>
      'What this NeoRouter instance runs and where apps reach it.';

  @override
  String get versionLabel => 'Version';

  @override
  String get capabilitiesLabel => 'Capabilities';

  @override
  String get settingsSearchHint => 'Search settings';

  @override
  String get settingsScopeApp => 'This app';

  @override
  String get settingsScopeAppHint => 'Applies to this browser';

  @override
  String get settingsScopeYouHint => 'Saved to your account';

  @override
  String get settingsSavedOnSubmit => 'Saved when you press Save';

  @override
  String get navHome => 'Home';

  @override
  String get navActivity => 'Activity';

  @override
  String get navSectionServer => 'Server';

  @override
  String get capChat => 'Chat';

  @override
  String get capEmbedding => 'Embeddings';

  @override
  String get capRerank => 'Ranking';

  @override
  String get capImage => 'Images';

  @override
  String get capAudio => 'Audio';

  @override
  String get capSpeech => 'Speech';

  @override
  String get capSearch => 'Web search';

  @override
  String get capTranscription => 'Transcription';

  @override
  String get capVideo => 'Video';

  @override
  String get capModeration => 'System One models';

  @override
  String get capOther => 'Other';

  @override
  String get capChatHint => 'Text and vision models that answer messages.';

  @override
  String get capEmbeddingHint =>
      'Turn text into vectors for search and memory.';

  @override
  String get capRerankHint => 'Sort search results by relevance.';

  @override
  String get capImageHint => 'Create and edit images.';

  @override
  String get capAudioHint => 'Speech to text, text to speech and music.';

  @override
  String get capSpeechHint => 'Read text aloud in a natural voice.';

  @override
  String get capSearchHint =>
      'Find current pages on the web, for you and as a tool for chat models.';

  @override
  String get capTranscriptionHint => 'Turn recordings into text and subtitles.';

  @override
  String get capVideoHint => 'Create short videos from a description.';

  @override
  String get capLive => 'Live voice';

  @override
  String get capLiveHint =>
      'Talk in real time: the model listens and answers with its own voice.';

  @override
  String get capModerationHint =>
      'Fast decision models such as Jev: they classify, check and decide in a split second instead of writing long answers.';

  @override
  String get capOtherHint =>
      'Specialised models such as translation or document parsing.';

  @override
  String capComingSoon(String count) {
    return 'NeoRouter already found $count of these models in your connections and will route them in a coming update.';
  }

  @override
  String get capSoon => 'Soon';

  @override
  String greetMorning(String name) {
    return 'Good morning, $name';
  }

  @override
  String greetAfternoon(String name) {
    return 'Good afternoon, $name';
  }

  @override
  String greetEvening(String name) {
    return 'Good evening, $name';
  }

  @override
  String homeStatusOk(String count) {
    return 'Everything is running. $count connections are working.';
  }

  @override
  String get homeStatusIssue =>
      '1 connection needs your attention. Requests use the others meanwhile.';

  @override
  String homeStatusIssues(String count) {
    return '$count connections need your attention. Requests use the others meanwhile.';
  }

  @override
  String get homeStatusEmpty => 'Connect an AI provider to get started.';

  @override
  String get homeLast7Days => 'Last 7 days';

  @override
  String get metricRequests => 'Requests';

  @override
  String get metricAnswered => 'Answered';

  @override
  String get metricSpent => 'Spent';

  @override
  String metricFreeShare(String percent) {
    return '$percent % free';
  }

  @override
  String get metricResponse => 'Avg. response time';

  @override
  String get homeSeeAll => 'See all';

  @override
  String get homeRecentActivity => 'Recent activity';

  @override
  String homeModelsLine(String total, String free) {
    return '$total models · $free free';
  }

  @override
  String get homeUseTitle => 'Use NeoRouter in your apps';

  @override
  String get homeUseBody =>
      'Paste this address and one of your API keys into any app that works with OpenAI or Claude.';

  @override
  String get homeGetKey => 'Get an API key';

  @override
  String get homeShowExamples => 'Show code examples';

  @override
  String get homeHideExamples => 'Hide code examples';

  @override
  String get setupTitle => 'Finish setting up';

  @override
  String setupProgress(String done, String total) {
    return '$done of $total done';
  }

  @override
  String get setupStep1Title => 'Connect an AI provider';

  @override
  String get setupStep1Body =>
      'Add a key from Groq, Google, OpenRouter or another provider. NeoRouter finds all its models.';

  @override
  String get setupStep2Title => 'Create an API key';

  @override
  String get setupStep2Body =>
      'One key for your apps, optionally limited to free models or a budget.';

  @override
  String get setupStep3Title => 'Send your first message';

  @override
  String get setupStep3Body => 'Try it in the Playground.';

  @override
  String get setupStart => 'Start';

  @override
  String problemTitle(String name) {
    return '$name needs attention';
  }

  @override
  String problemFailingTitle(String name) {
    return '$name is not answering';
  }

  @override
  String problemFailing(String successes, String attempts) {
    return '$successes of $attempts attempts worked in the last day.';
  }

  @override
  String get problemCapacityTitle => 'Many requests go unanswered';

  @override
  String problemCapacity(String failed, String requests) {
    return '$failed of $requests failed in the last day. Your connections cannot keep up: connect more, or send less.';
  }

  @override
  String get problemKeyRejected =>
      'The provider rejected the key. Update it to use this connection again.';

  @override
  String requestFailed(String reason) {
    return 'Failed: $reason';
  }

  @override
  String get agoNow => 'just now';

  @override
  String agoMinutes(String count) {
    return '$count min ago';
  }

  @override
  String agoHours(String count) {
    return '$count h ago';
  }

  @override
  String get activityDescription =>
      'What your apps asked for and how NeoRouter answered. Only metadata is kept – never your messages.';

  @override
  String get tabOverview => 'Overview';

  @override
  String get tabRequests => 'Requests';

  @override
  String get keyMaxPriceTitle => 'Max price per million tokens';

  @override
  String get keyMaxPricePerMillion => 'per million tokens';

  @override
  String get tabLearned => 'Learned';

  @override
  String get learnedEmptyTitle => 'Nothing learned yet';

  @override
  String get learnedEmptyMessage =>
      'NeoRouter learns from every answer. Send a few requests and watch this fill up.';

  @override
  String get learnedExperience => 'Experience';

  @override
  String get learnedExperienceCaption => 'recent answers';

  @override
  String get learnedKnowHow => 'Kinds of work';

  @override
  String learnedKnowHowCaption(String count) {
    return '$count models compared';
  }

  @override
  String get learnedRescued => 'Rescued';

  @override
  String get learnedRescuedCaption => 'by a backup, 30 days';

  @override
  String get learnedFirstTry => 'First choice answered';

  @override
  String get learnedFirstTryCaption => 'when a model was free';

  @override
  String learnedUpFrom(String value) {
    return 'up from $value';
  }

  @override
  String learnedWas(String value) {
    return 'was $value';
  }

  @override
  String get learnedCurveTitle => 'How often its first choice answers';

  @override
  String learnedNoCapacity(String count) {
    return '$count requests found no model free in 30 days';
  }

  @override
  String get learnedMapTitle => 'What works for what';

  @override
  String get learnedMapHelp =>
      'Every model you can use right now, scored out of 100 for each kind of work: benchmarks first, then your ratings, measured speed and how reliably it answered. Move the slider to weigh them differently. Price is not part of it.';

  @override
  String get learnedSources =>
      'Benchmarks: Artificial Analysis; OpenRouter (openrouter.ai), CC BY 4.0.';

  @override
  String get learnedNotTried => 'Not tried yet: benchmarks only';

  @override
  String learnedBestLineNew(String score) {
    return '$score of 100 · not tried yet, benchmarks only';
  }

  @override
  String get learnedTuneTitle => 'Best for what you need';

  @override
  String get learnedTuneFast => 'Speed';

  @override
  String get learnedTuneBalanced => 'Balanced';

  @override
  String get learnedTuneSmart => 'Quality';

  @override
  String get learnedTuneFree => 'Free only';

  @override
  String get learnedTuneNoFree => 'No free model has answered yet.';

  @override
  String get learnedLegendWorse => 'Lower';

  @override
  String get learnedLegendBetter => 'Higher';

  @override
  String get learnedLegendBest => 'Best';

  @override
  String get learnedLegendEstimated => '~ partly estimated, no benchmark';

  @override
  String get learnedLegendFails => 'Often fails for you';

  @override
  String learnedCellScore(String value) {
    return 'Score: $value of 100';
  }

  @override
  String learnedCellBenchmark(String value) {
    return 'Benchmarks and ratings: $value';
  }

  @override
  String learnedCellEstimate(String value) {
    return 'Estimated quality: $value, no benchmark yet';
  }

  @override
  String learnedCellSpeed(String value) {
    return 'Speed: $value';
  }

  @override
  String learnedBestLine(String score, String rate, String answers) {
    return '$score of 100 · $rate worked · $answers answers';
  }

  @override
  String learnedCellLine(String rate, String answers) {
    return '$rate worked · $answers answers';
  }

  @override
  String learnedCellVotes(String liked, String disliked) {
    return 'Rated $liked up, $disliked down';
  }

  @override
  String get learnedBestTitle => 'Best for each kind of work';

  @override
  String get learnedFastestTitle => 'Fastest it has measured';

  @override
  String learnedWorked(String rate) {
    return '$rate worked';
  }

  @override
  String get learnedFoundTitle => 'Found out on its own';

  @override
  String get learnedRhythmTitle => 'Your weekly rhythm';

  @override
  String get learnedRhythmHelp =>
      'When you send requests, learned from the last two weeks. Free limits are paced so they last through your busy hours.';

  @override
  String learnedRhythmPeak(String when) {
    return 'Busiest: $when';
  }

  @override
  String learnedRhythmCell(String when, String share) {
    return '$when: $share of your requests';
  }

  @override
  String get learnedRhythmQuiet => 'Quiet';

  @override
  String get learnedRhythmBusy => 'Busy';

  @override
  String get learnedRhythmNow => 'Now';

  @override
  String get learnedRaceTitle => 'How long an answer takes';

  @override
  String get learnedRaceHelp =>
      'A typical request of yours, timed from what each model measured while streaming: the wait for the first word, then the writing. Routing prefers models that finish sooner.';

  @override
  String get learnedRaceTypical => 'Typical';

  @override
  String learnedRaceTokens(String tokens) {
    return 'About $tokens tokens of answer';
  }

  @override
  String get learnedRaceGuess =>
      'Too little history yet, so this uses a general answer length.';

  @override
  String get learnedRaceReplay => 'Replay';

  @override
  String get learnedRaceFirstWord => 'Waiting for the first word';

  @override
  String get learnedRaceWriting => 'Writing';

  @override
  String learnedRaceDetail(String first, String tps, String sure) {
    return '$first until the first word, then $tps tokens a second · $sure sure';
  }

  @override
  String get learnedRaceEmpty =>
      'Streamed answers teach it how fast each model writes. Nothing measured yet.';

  @override
  String get learnedMemoryTitle => 'How it forgets';

  @override
  String learnedMemoryHelp(String hours) {
    return 'Recent answers count most. After $hours hours an answer counts half, so a model that failed yesterday can earn its way back.';
  }

  @override
  String get learnedMemoryAge => 'Since its last answer';

  @override
  String get learnedMemoryWeight => 'Still counts';

  @override
  String learnedMemoryDot(String name, String ago, String weight) {
    return '$name: last answer $ago, counts $weight';
  }

  @override
  String learnedMemoryHours(String hours) {
    return '$hours h';
  }

  @override
  String get learnedAdvancedTitle => 'Advanced';

  @override
  String get learnedAdvancedHint => 'The raw numbers behind the charts';

  @override
  String get learnedSpeedMapTitle => 'Speed map';

  @override
  String get learnedSpeedMapHelp =>
      'Each dot is a model. Further left starts sooner, higher writes faster. Bigger dots have more measurements, faint ones are few or old.';

  @override
  String get learnedSpeedMapX => 'Time to first token';

  @override
  String get learnedSpeedMapY => 'Tokens per second';

  @override
  String get learnedForecastTitle => 'Expected answer length';

  @override
  String get learnedForecastHelp =>
      'Tokens of answer it expects, by kind of work and prompt length. Faint cells rest on few answers and lean on the broader estimate.';

  @override
  String get learnedForecastAny => 'Any kind';

  @override
  String learnedForecastUpTo(String tokens) {
    return '≤ $tokens';
  }

  @override
  String get learnedForecastPrompt => 'Prompt tokens';

  @override
  String learnedForecastFooter(String samples, String sure) {
    return '$samples weighted answers · $sure confident';
  }

  @override
  String learnedForecastCell(String tokens, String samples) {
    return '$tokens tokens from $samples weighted answers';
  }

  @override
  String get learnedTableTitle => 'Per model';

  @override
  String get learnedColModel => 'Model';

  @override
  String get learnedColWorked => 'Worked';

  @override
  String get learnedColAnswers => 'Answers';

  @override
  String get learnedColLatency => 'Latency';

  @override
  String get learnedColFirst => 'First token';

  @override
  String get learnedColTps => 'Tokens/s';

  @override
  String get learnedColSure => 'Confidence';

  @override
  String get learnedColLast => 'Last seen';

  @override
  String get learnedTableHint => 'Answers are weighted: older ones count less.';

  @override
  String get learnedSettingsTitle => 'Memory';

  @override
  String get learnedSetOutcome => 'An answer counts half after';

  @override
  String get learnedSetPenalty => 'A short outage fades by half after';

  @override
  String get learnedSetWindow => 'Rhythm and answer lengths come from the last';

  @override
  String get learnedSetDemandHalf => 'Older requests count half after';

  @override
  String get learnedSetPrior =>
      'Answers before its own numbers outweigh the general guess';

  @override
  String get learnedSetMin => 'Answers before it forecasts at all';

  @override
  String get learnedSetBlend => 'Weight of your rhythm against an even week';

  @override
  String learnedMinutes(String minutes) {
    return '$minutes min';
  }

  @override
  String learnedDays(String days) {
    return '$days days';
  }

  @override
  String get learnedHoursTitle => 'When models are fastest';

  @override
  String get learnedHoursHelp =>
      'Speed at each hour of your day against the model\'s own average. When routing picks a model now, it expects this pattern.';

  @override
  String get learnedHoursFaster => 'Faster than usual';

  @override
  String get learnedHoursSlower => 'Slower than usual';

  @override
  String get learnedHoursNow => 'now';

  @override
  String learnedHoursCell(String model, String hour, String change) {
    return '$model at $hour: $change';
  }

  @override
  String learnedHoursFasterBy(String percent) {
    return '$percent faster than usual';
  }

  @override
  String learnedHoursSlowerBy(String percent) {
    return '$percent slower than usual';
  }

  @override
  String get learnedHoursUsual => 'as fast as usual';

  @override
  String get learnedValueTitle => 'Worth the price';

  @override
  String get learnedValueHelp =>
      'A pricier model has to be clearly better to be picked over a cheaper one. The bigger the price gap, the bigger the lead it needs.';

  @override
  String learnedValuePrice(String ratio) {
    return '$ratio× the price';
  }

  @override
  String get learnedValueFree => 'Paid instead of free';

  @override
  String learnedValueNeeds(String percent) {
    return '$percent better';
  }

  @override
  String get learnedValueStyle =>
      'On Smartest a smaller lead is enough. On easy prompts it has to be bigger.';

  @override
  String get learnedSetHourHalf => 'Speed-by-hour half-life';

  @override
  String learnedLimitRpm(String name, String value) {
    return '$name allows $value requests a minute';
  }

  @override
  String learnedLimitRpd(String name, String value) {
    return '$name allows $value requests a day';
  }

  @override
  String learnedLimitTpm(String name, String value) {
    return '$name allows $value tokens a minute';
  }

  @override
  String learnedLimitTpd(String name, String value) {
    return '$name allows $value tokens a day';
  }

  @override
  String learnedRoom(String name, String value) {
    return '$name needs room for $value tokens to finish';
  }

  @override
  String learnedResting(String name, String time) {
    return '$name is resting until $time';
  }

  @override
  String get learnedReasonLimit => 'It reached its limit';

  @override
  String get learnedReasonAccount => 'The account needs attention';

  @override
  String get learnedReasonMissing => 'It isn\'t available right now';

  @override
  String get learnedReasonIncompatible => 'It can\'t handle these requests';

  @override
  String get learnedReasonFailing => 'It kept failing';

  @override
  String metricTokens(String count) {
    return '$count tokens';
  }

  @override
  String get metricTypicalResponse => 'Typical response';

  @override
  String metricSlowest(String value) {
    return 'slowest 5 %: $value';
  }

  @override
  String get chartResponseTime => 'Response time';

  @override
  String get chartTypical => 'Typical';

  @override
  String get chartSlowest => 'Slowest 5 %';

  @override
  String get topModelsTitle => 'Most used models';

  @override
  String get keySectionRouting => 'Routing';

  @override
  String get proxyCheckNow => 'Check all now';

  @override
  String proxyLastCheck(String ago, String ok, String count) {
    return 'Checked $ago · $ok of $count working · every hour';
  }

  @override
  String get proxyNotChecked => 'Checked automatically every hour';

  @override
  String get proxySelectAll => 'Select all';

  @override
  String proxySelected(String count) {
    return '$count selected';
  }

  @override
  String get proxyEnableAction => 'Enable';

  @override
  String get proxyDisableAction => 'Disable';

  @override
  String proxyDeleteSelected(String count) {
    return 'Delete $count proxies? This cannot be undone.';
  }

  @override
  String get proxyHealthy => 'Ready';

  @override
  String get proxyResting => 'Resting';

  @override
  String get proxyOff => 'Off';

  @override
  String get proxyLatencyChart => 'Fastest proxies';

  @override
  String get discoveryBenchmarks => 'Benchmarks';

  @override
  String get discoveryBenchHint =>
      'Measured model performance, brought together. Explore the evidence and compare two models side by side.';

  @override
  String get discoveryMeasuredModels => 'Measured models';

  @override
  String get discoveryMethod => 'How scores are combined';

  @override
  String get discoveryMethodHint =>
      'Raw scores stay on their original scales. Each test becomes a percentile among models measured by that source, within the same model kind. Test percentiles are averaged per source, then sources receive equal weight. Missing tests are excluded, never scored as zero. Coverage differs: compare shared tests for a fairer view. This is a relative ranking, not an accuracy percentage.';

  @override
  String get discoverySources => 'Sources';

  @override
  String get discoverySourceHint =>
      'Uses the latest successfully collected data. Refresh reloads this view; source collection follows the instance sync schedule.';

  @override
  String get discoveryNotSynced => 'Not collected yet';

  @override
  String discoveryUpdated(String date) {
    return 'Updated $date';
  }

  @override
  String discoveryCoverage(String sources, String tests) {
    return '$sources sources · $tests tests';
  }

  @override
  String get discoveryScore => 'Combined score';

  @override
  String get discoverySourceFilter => 'Benchmark source';

  @override
  String get discoveryAllSources => 'All sources';

  @override
  String get discoveryKind => 'Model kind';

  @override
  String get discoveryFreeHint =>
      'Verified zero-price OpenRouter listings. Provider free tiers depend on your connected accounts.';

  @override
  String get discoveryFreeOnly => 'Confirmed free only';

  @override
  String get discoveryFree => 'Free listing';

  @override
  String get discoverySearchModels => 'Search models';

  @override
  String get discoveryCompare => 'Compare two models';

  @override
  String get discoveryCompareHint =>
      'Choose up to two models from the ranking. They must be the same kind.';

  @override
  String discoverySelectCompare(String name) {
    return 'Compare $name';
  }

  @override
  String discoveryRemoveCompare(String name) {
    return 'Remove $name from comparison';
  }

  @override
  String get discoveryCompareLimit =>
      'Remove a selection first, or choose the same model kind.';

  @override
  String get discoveryChartScore => 'Score';

  @override
  String get discoveryChartValue => 'Score vs price';

  @override
  String get discoveryPriceAxis => 'Price per 1M tokens (log)';

  @override
  String get discoveryNoPrices => 'No prices known for these models.';

  @override
  String discoveryShared(String count) {
    return '$count shared tests';
  }

  @override
  String get discoveryBreakdown => 'Benchmark breakdown';

  @override
  String get discoveryNoShared =>
      'These models have no shared tests in the collected data. Their overall rankings use different evidence.';

  @override
  String discoveryTestScale(String count) {
    return 'Raw score · percentile bar · $count measured peers';
  }

  @override
  String get discoveryEmpty => 'No measured results yet';

  @override
  String get discoveryEmptyHint =>
      'Results appear after metadata sources have been collected. Try a different search or filter if sources are already available.';

  @override
  String get discoveryPrevious => 'Previous page';

  @override
  String get discoveryNext => 'Next page';

  @override
  String discoveryPage(String page, String count) {
    return 'Page $page · $count models';
  }

  @override
  String get mostUsedProviders => 'Most used providers';

  @override
  String get providerUsageTotal => 'Total';

  @override
  String get providerUsageAverage => 'Average per key';

  @override
  String get providerUsageAverageHint =>
      'Requests divided by provider keys used in this period and filter. Unused keys are excluded.';

  @override
  String get providerUsageUnavailable =>
      'Average unavailable: missing connection history';

  @override
  String providerUsageAverageLine(String requests, String keys) {
    return '$requests / key · keys: $keys';
  }

  @override
  String get byConnection => 'By connection';

  @override
  String get byKey => 'By API key';

  @override
  String rankingLine(String count, String latency) {
    return '$count · $latency';
  }

  @override
  String tooltipRequests(String count, String errors) {
    return '$count requests · $errors failed';
  }

  @override
  String get filterAnswered => 'Answered';

  @override
  String get filterFailed => 'Failed';

  @override
  String get logsPrivacyHint =>
      'NeoRouter never stores what you or the model wrote – only which model answered, how fast and what it cost.';

  @override
  String get detailRequested => 'Asked for';

  @override
  String get detailKey => 'API key';

  @override
  String get detailResponse => 'Response time';

  @override
  String get detailFirstToken => 'First words after';

  @override
  String get detailTokens => 'Tokens';

  @override
  String get detailCost => 'Cost';

  @override
  String get detailFormat => 'Interface';

  @override
  String get detailTime => 'Time';

  @override
  String get detailRoute => 'Route';

  @override
  String get outcomeAnswered => 'answered';

  @override
  String get outcomeSlower => 'was slower – cancelled';

  @override
  String get outcomeBusy => 'was busy – skipped';

  @override
  String outcomeFailed(String reason) {
    return 'failed ($reason)';
  }

  @override
  String get tabConnected => 'Connected';

  @override
  String get tabLimits => 'Usage limits';

  @override
  String get accountFreePlan => 'Free plan';

  @override
  String get accountPaidPlan => 'Paid account';

  @override
  String accountPaidWithFree(String count) {
    return 'Paid account · $count free models';
  }

  @override
  String get accountFreeModelsOnly => 'Free models only';

  @override
  String get accountFreeVerified => 'Free plan, verified';

  @override
  String get accountBillingActive =>
      'Billing is active – nothing counts as free';

  @override
  String get accountNotVerified => 'Free plan, not verified yet';

  @override
  String get moreActions => 'More actions';

  @override
  String get chooseProviderHint =>
      'Pick the service you have a key for. Providers marked \"Free models\" can be used without paying.';

  @override
  String getKeyAt(String name) {
    return 'Get a key at $name';
  }

  @override
  String get billingOptionFree => 'Free tier';

  @override
  String get billingOptionFreeModels => 'Free models only';

  @override
  String get billingOptionFreeModelsHint =>
      'No credits on this account. NeoRouter uses only its free models and skips the rest.';

  @override
  String get billingOptionFreeHint =>
      'No payment method on file. NeoRouter only uses the free models.';

  @override
  String get billingOptionPlan => 'Prepaid plan';

  @override
  String get billingOptionPlanHint =>
      'A subscription with an included allowance. Used first while there is room; stops when it is used up.';

  @override
  String get billingOptionPlanPaid => 'Plan, then pay per use';

  @override
  String get billingOptionPlanPaidHint =>
      'The allowance first; after that requests are billed and count against key budgets.';

  @override
  String get billingOptionPaid => 'Pay per use';

  @override
  String get billingOptionPaidHint =>
      'Every request to a paid model is billed and counts against your API keys\' budgets.';

  @override
  String get accountPrepaidPlan => 'Prepaid plan';

  @override
  String get accountPlanThenPaid => 'Plan, then pay per use';

  @override
  String get includedInPlan => 'Included in plan';

  @override
  String get metricPlanRequests => 'Plan requests';

  @override
  String get metricPlan5h => 'Plan, 5-hour window';

  @override
  String get metricPlanWeek => 'Plan, this week';

  @override
  String get metricPlanMonth => 'Plan, this month';

  @override
  String get billingPaidHint =>
      'Requests to paid models are billed by the provider and count against your API keys\' budgets.';

  @override
  String get testConnection => 'Test connection';

  @override
  String probeOk(String count) {
    return 'The key works – $count models found.';
  }

  @override
  String get limitsDescription =>
      'Each provider\'s limits and what is left of today\'s allowance. To change a limit, open the connection’s menu on the Providers tab.';

  @override
  String get limitRenewed => 'renewed, counts again from the next request';

  @override
  String limitResets(String time) {
    return 'resets $time';
  }

  @override
  String get limitConcurrent => 'Requests at once';

  @override
  String limitConcurrentValue(String count) {
    return 'up to $count, learned from its answers';
  }

  @override
  String limitConcurrentDocumented(String count) {
    return 'up to $count';
  }

  @override
  String get limitsSectionTitle => 'Limits';

  @override
  String get limitsInvalid => 'Enter a whole number, 1 or more.';

  @override
  String keyInvalidMoneyLimit(String field) {
    return '$field: Enter a number of 0 or more without thousands separators. Leave blank only for no limit.';
  }

  @override
  String get providerLimitsChooseConnection =>
      'Choose which connection to edit.';

  @override
  String get trafficLimitsTitle => 'Traffic limits';

  @override
  String get providerTrafficLimitsHint =>
      'Applies to all models on this connection. Enter a limit to override NeoRouter’s estimate, or leave it blank for automatic limits. Provider restrictions still apply.';

  @override
  String get keyTrafficLimitsHint =>
      'Applies only to this key. Leave a field blank to use the connections’ limits.';

  @override
  String get limitAutomatic => 'automatic';

  @override
  String limitSharedValue(String value) {
    return '$value for all models';
  }

  @override
  String limitPerModelValue(String value) {
    return '$value per model';
  }

  @override
  String get limitSourceCurated => 'documented';

  @override
  String get limitSourceHeader => 'reported by the provider';

  @override
  String get limitSourceLearned => 'learned from its answers';

  @override
  String get limitSourceManual => 'set by you';

  @override
  String limitsPerModelTitle(String count) {
    return 'Limits per model ($count)';
  }

  @override
  String limitShortRpm(String value) {
    return '$value/min';
  }

  @override
  String limitShortRpd(String value) {
    return '$value/day';
  }

  @override
  String limitShortTpm(String value) {
    return '$value tokens/min';
  }

  @override
  String limitShortTpd(String value) {
    return '$value tokens/day';
  }

  @override
  String get addAnotherAccount => 'Add another account';

  @override
  String limitsModelsRoom(String room, String total) {
    return '$room of $total models have room today';
  }

  @override
  String get filterProvider => 'Filter by connection';

  @override
  String get allConnections => 'All connections';

  @override
  String showMore(String count) {
    return 'Show more ($count left)';
  }

  @override
  String get factWhyFree => 'Free or paid';

  @override
  String get factContext => 'Context';

  @override
  String get factMeasured => 'Measured';

  @override
  String get keyAccessTitle => 'What can this key use?';

  @override
  String get keyBudgetTitle => 'Spending limit';

  @override
  String get keyNameHint => 'e.g. Laptop or Home Assistant';

  @override
  String get keySecretDone => 'Done';

  @override
  String keyUsed(String time) {
    return 'used $time';
  }

  @override
  String get keyNeverUsed => 'not used yet';

  @override
  String revokedKeys(String count) {
    return 'Revoked keys ($count)';
  }

  @override
  String get keysFooter =>
      'Each app should get its own key. If a key leaks, revoke it – your other apps keep working.';

  @override
  String get presetBalancedHint =>
      'A good mix of quality, speed, reliability and cost. Used when nothing else is set.';

  @override
  String get presetFastHint =>
      'The shortest wait for an answer, from models that rarely fail.';

  @override
  String get presetSmartHint =>
      'The most capable models, even if they take longer.';

  @override
  String get presetCheaperNote =>
      'Whatever the profile, of two models with similar quality the cheaper one is used.';

  @override
  String get autoKeyDefault => 'Auto (key default)';

  @override
  String get autoFree => 'Auto (free only)';

  @override
  String get autoFreePool => 'Auto (free and pooled)';

  @override
  String get autoPool => 'Auto (pooled only)';

  @override
  String get autoPlan => 'Auto (plan only)';

  @override
  String get autoPaid => 'Auto (paid only)';

  @override
  String get presetBalancedDefault => 'Balanced (default)';

  @override
  String get stylesTitle => 'Routing styles';

  @override
  String get stylesHint =>
      'Use a style by asking for its model name, e.g. \"auto:fast\", or choose one per API key.';

  @override
  String get customStylesTitle => 'Your own styles';

  @override
  String get customStylesHint =>
      'Decide yourself how much quality, speed, reliability and cost matter.';

  @override
  String get createStyle => 'New style';

  @override
  String get editStyle => 'Edit style';

  @override
  String get weightsTitle => 'What matters';

  @override
  String get previewDefaultPrompt => 'Explain quicksort in two sentences.';

  @override
  String get previewNone =>
      'No model fits right now. Connect a provider or turn off \"free models only\".';

  @override
  String previewSkipped(String count) {
    return '$count models skipped';
  }

  @override
  String get previewMostLikely => 'most likely';

  @override
  String get playgroundEmptyTitle => 'What would you like to try?';

  @override
  String get playgroundEmptyHint =>
      'Messages go through the real router with your key, so you see which model answers and how fast.';

  @override
  String get suggestion1 => 'Explain how a rainbow forms in two sentences';

  @override
  String get suggestion2 => 'Write a friendly reminder for a team meeting';

  @override
  String get suggestion3 => 'Give me three dinner ideas with chickpeas';

  @override
  String get newChat => 'New chat';

  @override
  String get modelPicker => 'Model';

  @override
  String get modelSpecific => 'Specific model…';

  @override
  String get modelSpecificHint => 'e.g. groq/openai/gpt-oss-120b';

  @override
  String get systemPromptTitle => 'Instructions';

  @override
  String get systemPromptHint =>
      'Optional: how the assistant should behave, e.g. \"Answer briefly and in German.\"';

  @override
  String get thinking => 'Thinking…';

  @override
  String get enterToSend => 'Enter to send · Shift+Enter for a new line';

  @override
  String get groupAccess => 'Access';

  @override
  String capComingSoonTitle(String kind) {
    return '$kind – coming soon';
  }

  @override
  String get capRouter => 'Other routers';

  @override
  String get capRouterHint =>
      'Services such as OpenRouter Auto or Jev Router that pick a model themselves. NeoRouter does the routing for you, so they are only listed.';

  @override
  String get metricSaved => 'Saved with free models';

  @override
  String metricSavedCaption(String spent, String percent) {
    return '$spent spent · $percent % free';
  }

  @override
  String get styleBuiltIn => 'Built-in styles';

  @override
  String get styleUseTitle => 'Use this style';

  @override
  String get styleUseHint =>
      'Ask for this model name in any app, or choose the style for an API key.';

  @override
  String get styleUseRow => 'Model name for your apps';

  @override
  String get styleWeightsHint =>
      'How much each quality counts when NeoRouter compares models. A model also has to be decent on everything that matters.';

  @override
  String get freeMode => 'Free only';

  @override
  String get freeModeOnHint =>
      'Only free models answer. Turn off to let NeoRouter also use paid models this key may use.';

  @override
  String get freeModeOffHint =>
      'Paid models may answer too, within this key\'s budget.';

  @override
  String get freeModeLocked => 'This API key only uses free models.';

  @override
  String get freeModeLockedExplain =>
      'This API key is set to \"Only free models\", so it always stays free. To allow paid models, pick another key or change this one under API keys.';

  @override
  String get navProcessing => 'Privacy & compression';

  @override
  String get privacyShield => 'Privacy shield';

  @override
  String get compressionTitle => 'Compression';

  @override
  String get privacyHiddenValues => 'Values hidden';

  @override
  String get privacyProtectedRequests => 'Protected requests';

  @override
  String get last30Days => 'last 30 days';

  @override
  String ofRequests(String count) {
    return 'of $count requests';
  }

  @override
  String get privacyHowItWorks =>
      'Private values are swapped for placeholders like [EMAIL_1] before a request leaves your server. The AI only ever sees the placeholder, and NeoRouter puts the real value back into its answer.';

  @override
  String get privacyWhatToHide => 'What to hide';

  @override
  String get privacyModesHint =>
      '\"Hide & restore\" puts the value back into the answer. \"Hide only\" keeps it hidden for good – best for passwords and card numbers.';

  @override
  String get modeOff => 'Off';

  @override
  String get modeRestore => 'Hide & restore';

  @override
  String get modeHide => 'Hide only';

  @override
  String get catEmail => 'Email addresses';

  @override
  String get catEmailHint => 'anna@example.com';

  @override
  String get catPhone => 'Phone numbers';

  @override
  String get catPhoneHint => 'International and local formats.';

  @override
  String get catIban => 'Bank accounts';

  @override
  String get catIbanHint =>
      'IBAN (checked with its checksum), BIC, and account numbers named as such.';

  @override
  String get catCard => 'Payment cards';

  @override
  String get catCardHint =>
      'Real card numbers (issuer and checksum match), and security codes and expiry dates next to them.';

  @override
  String get catIp => 'Network addresses';

  @override
  String get catIpHint => 'IPv4, IPv6 and MAC addresses, except localhost.';

  @override
  String get catSecret => 'Passwords & API keys';

  @override
  String get catSecretHint =>
      'More than 250 key formats, private keys, \"password: …\", passwords in links, cookies, webhook links, one-time codes and wallet recovery phrases.';

  @override
  String get catBirthdate => 'Dates of birth';

  @override
  String get catBirthdateHint =>
      'Dates next to words like \"born\" or \"geb.\".';

  @override
  String get catCrypto => 'Crypto wallets';

  @override
  String get catCryptoHint =>
      'Bitcoin, Ethereum, Litecoin, Tron, Monero and Solana addresses.';

  @override
  String get catLocation => 'Locations';

  @override
  String get catLocationHint => 'GPS coordinates and Plus Codes.';

  @override
  String get catVehicle => 'Vehicles';

  @override
  String get catVehicleHint =>
      'Number plates and vehicle identification numbers.';

  @override
  String get catCustom => 'Your private terms';

  @override
  String get catCustomHint => 'The words you list below.';

  @override
  String get catPerson => 'Last names';

  @override
  String get catPersonHint =>
      'First names stay, last names are hidden: \"Anna [LASTNAME_1]\".';

  @override
  String get catAddress => 'Postal addresses';

  @override
  String get catAddressHint => 'Street and number, postcode and town.';

  @override
  String get catOrganization => 'Organizations';

  @override
  String get catOrganizationHint =>
      'Employers, clinics, schools – found by AI detection.';

  @override
  String get catId => 'ID, tax and insurance numbers';

  @override
  String get catIdHint =>
      'Steuer-ID, VAT IDs, ID cards, passports, social security and health insurance numbers from Germany, Europe, the UK and the US.';

  @override
  String get privacyTermsTitle => 'Your private terms';

  @override
  String get privacyTermsHint =>
      'Names, your company, your street – anything that should never reach a provider. One per line.';

  @override
  String get privacyTermsPlaceholder =>
      'Anna Schmidt\nAcme Holding\nHauptstraße 5';

  @override
  String get privacyAllowTitle => 'Never hide';

  @override
  String get privacyAllowHint =>
      'Values that may always go out, one per line. Start with @ to allow a whole mail domain, e.g. your company\'s.';

  @override
  String get privacyAllowPlaceholder => '@acme.example\nsupport@acme.example';

  @override
  String get privacyAiTitle => 'AI detection';

  @override
  String get privacyAiHint =>
      'Everything above is found on your server in about a millisecond, without AI. OpenAI\'s privacy filter, also running on this server, can read each new message to find names, addresses and what the rules miss.';

  @override
  String get privacyAiEnable => 'Also look with AI';

  @override
  String get privacyAiEnableHint =>
      'Runs on this server, so no provider sees the text. Adds a fraction of a second to new messages; the first one after a quiet while waits for the model to load.';

  @override
  String get privacyTryHint =>
      'Paste a text to see exactly what a provider would receive. Nothing is sent to a model (except AI detection, if it is on).';

  @override
  String get privacyTrySample =>
      'Hi, I am Anna Schmidt, born 14.07.1988, living at Lindenstraße 12, 50674 Köln. Please send the invoice to anna.schmidt@example.de and call me at +49 170 1234567. My IBAN is DE89 3704 0044 0532 0130 00, my tax ID 86 095 742 719, the server password: hunter2pw.';

  @override
  String privacyTryResult(String count) {
    return '$count values hidden';
  }

  @override
  String privacyTryFoundBy(String list) {
    return 'Found by: $list';
  }

  @override
  String get privacyFootnote =>
      'Hidden values never leave your server and are never written to disk; the mapping lives only for the duration of one request. Detection is a strong safety net, not a guarantee – keep very sensitive data out of prompts.';

  @override
  String get compressionSaved => 'Tokens saved';

  @override
  String get compressionRequests => 'Compressed requests';

  @override
  String get compressionLevel => 'Level';

  @override
  String get compressionLevelHint =>
      'Smaller prompts are cheaper, faster and fit more models. Higher levels save more but drop older details.';

  @override
  String get levelLossless => 'Lossless';

  @override
  String get levelLosslessHint =>
      'Removes extra whitespace, minifies JSON and drops duplicate blocks. The meaning never changes; code is left untouched.';

  @override
  String get levelBalanced => 'Balanced';

  @override
  String get levelBalancedHint =>
      'Lossless, plus: repeated log lines are collapsed, JSON lists become compact tables and very long tool outputs keep their start and end. Recommended for agents.';

  @override
  String get levelAggressive => 'Aggressive';

  @override
  String get levelAggressiveHint =>
      'Balanced, plus: older tool outputs are hidden and older long messages are shortened. Research shows this keeps agents about as accurate at half the cost. Your latest message is never cut.';

  @override
  String get compressionEngines => 'Steps';

  @override
  String get compressionEnginesHint =>
      'Each step only applies when it actually makes the request smaller.';

  @override
  String get compressionLimits => 'When to compress';

  @override
  String get compressionMinTokens => 'Start lossy steps from (tokens)';

  @override
  String get compressionMinTokensHint =>
      'Shorter requests only get lossless clean-up.';

  @override
  String get compressionKeepRecent => 'Recent messages kept whole';

  @override
  String get compressionKeepRecentHint =>
      'Older messages may be shortened, these never.';

  @override
  String get compressionTarget => 'Token target (optional)';

  @override
  String get compressionTargetHint =>
      'If a request is still larger, the oldest messages are left out until it fits.';

  @override
  String get engWhitespace => 'Clean up whitespace';

  @override
  String get engWhitespaceHint =>
      'Trailing spaces and runs of empty lines, outside code.';

  @override
  String get engJsonMinify => 'Minify JSON';

  @override
  String get engJsonMinifyHint => 'Same data without indentation.';

  @override
  String get engDedupe => 'Drop duplicate blocks';

  @override
  String get engDedupeHint =>
      'Large texts sent twice are kept once (the newest).';

  @override
  String get engRepeatedLines => 'Collapse repeated lines';

  @override
  String get engRepeatedLinesHint =>
      '\"line repeated 40 more times\" instead of 40 identical log lines.';

  @override
  String get engJsonTables => 'JSON lists as tables';

  @override
  String get engJsonTablesHint =>
      'Lists of objects with the same fields list each field name once.';

  @override
  String get engTrimToolOutput => 'Trim long tool output';

  @override
  String get engTrimToolOutputHint =>
      'Keeps the beginning and end, where results and errors usually are.';

  @override
  String get engMaskOldToolOutput => 'Hide older tool output';

  @override
  String get engMaskOldToolOutputHint =>
      'Only the last three tool results stay complete.';

  @override
  String get engCondenseHistory => 'Shorten older messages';

  @override
  String get engCondenseHistoryHint =>
      'Long older messages keep their start and end.';

  @override
  String get engTokenTarget => 'Enforce the token target';

  @override
  String get engTokenTargetHint => 'Leaves out the oldest messages if needed.';

  @override
  String get compressionTryHint =>
      'Paste a long text or log to see how much the current level saves.';

  @override
  String compressionTryResult(String before, String after) {
    return '$before → $after tokens';
  }

  @override
  String get tryItTitle => 'Try it';

  @override
  String get tryItRun => 'Show result';

  @override
  String get tryItSent => 'What a provider would receive';

  @override
  String get pgEmbedHint =>
      'One text per line. NeoRouter turns each into a vector and shows how similar they are.';

  @override
  String get pgEmbedRun => 'Create vectors';

  @override
  String pgEmbedResult(String count, String dims) {
    return '$count vectors with $dims numbers each';
  }

  @override
  String get pgSimilarity => 'Similarity';

  @override
  String pgPinned(String model) {
    return 'This key now always uses $model for embeddings, so your vectors stay comparable.';
  }

  @override
  String get pgImageHint => 'Describe the picture you want.';

  @override
  String get pgImageRun => 'Create image';

  @override
  String get pgSize => 'Size';

  @override
  String get pgSpeechHint => 'Type what should be read aloud.';

  @override
  String get pgSpeechRun => 'Read aloud';

  @override
  String get pgVoice => 'Voice';

  @override
  String get pgVoiceDefault => 'Default voice';

  @override
  String get pgPlay => 'Play';

  @override
  String get pgStop => 'Stop';

  @override
  String get pgDownload => 'Download';

  @override
  String get pgTranscribeHint =>
      'Choose a recording (up to 25 MB) and NeoRouter turns it into text.';

  @override
  String get pgChooseFile => 'Choose audio file';

  @override
  String get pgUseSpeech => 'Use the spoken text';

  @override
  String get pgTranscribeRun => 'Transcribe';

  @override
  String get pgTranslate => 'Translate to English';

  @override
  String get pgCheckHint =>
      'Paste a message. A System One model decides in a split second whether it is safe.';

  @override
  String get pgCheckRun => 'Check';

  @override
  String get pgSafe => 'Looks safe';

  @override
  String get pgCheckSafety => 'Harmful content';

  @override
  String get pgCheckInjection => 'Prompt attacks';

  @override
  String get pgFlagged => 'Flagged';

  @override
  String get pgVideoHint =>
      'Describe a short scene. Videos take a few minutes and are never free.';

  @override
  String get pgVideoRun => 'Create video';

  @override
  String pgSeconds(String count) {
    return '$count seconds';
  }

  @override
  String pgVideoStatus(String status) {
    return 'Status: $status';
  }

  @override
  String get pgNoModels =>
      'None of your connections offers this kind of model yet.';

  @override
  String get pgAddProvider => 'Add a provider';

  @override
  String get unitPrice => 'Price per unit (USD)';

  @override
  String get unitImage => 'per image';

  @override
  String get unitSecond => 'per second';

  @override
  String get unitMinute => 'per minute of audio';

  @override
  String get unitMchar => 'per million characters';

  @override
  String get unitSearch => 'per search';

  @override
  String get pgSearchHint =>
      'Search the web through your search engines. Chat models use the same engines when a request turns web search on.';

  @override
  String get pgSearchRun => 'Search';

  @override
  String get pgNoResults => 'No results.';

  @override
  String get activityKind => 'Kind';

  @override
  String unitPriceLabel(String price, String unit) {
    return '$price $unit';
  }

  @override
  String get unitKind => 'Billed';

  @override
  String get navTeam => 'Network';

  @override
  String get teamTitle => 'Network';

  @override
  String get teamDescription =>
      'Let other people help manage your NeoRouter. You decide per person what they may see and change. Everything they create stays yours.';

  @override
  String get inviteSomeone => 'Invite someone';

  @override
  String get teamMembersTitle => 'People in your team';

  @override
  String get teamMembersHint =>
      'They work in your space with the rights you gave them.';

  @override
  String get noMembersTitle => 'Nobody here yet';

  @override
  String get noMembersMessage =>
      'Create an invite link and send it to the person. They need an account on this server.';

  @override
  String get inviteLinksTitle => 'Open invite links';

  @override
  String get inviteLinksHint =>
      'Anyone with an open link can join. Revoke links you no longer need.';

  @override
  String get joinTeamTitle => 'Someone else\'s team';

  @override
  String get joinTeamLabel => 'Got an invite link?';

  @override
  String get joinTeamHint =>
      'Join to help manage that person\'s NeoRouter. Your own space stays as it is.';

  @override
  String get useInviteLink => 'Use invite link';

  @override
  String memberOfTitle(String name) {
    return 'You are in $name\'s team';
  }

  @override
  String get memberOfHint => 'Switch spaces in the sidebar to work there.';

  @override
  String get youMay => 'You may';

  @override
  String openSpaceOf(String name) {
    return 'Open $name\'s space';
  }

  @override
  String get leaveTeam => 'Leave team';

  @override
  String leaveTeamConfirm(String name) {
    return 'Leave $name\'s team? You lose access until they invite you again. What you created there stays.';
  }

  @override
  String get editPermissions => 'Change rights';

  @override
  String permissionsFor(String name) {
    return 'What $name may do';
  }

  @override
  String get removeMember => 'Remove from team';

  @override
  String removeMemberConfirm(String name) {
    return 'Remove $name? They lose access right away. Keys and providers they created stay.';
  }

  @override
  String get noPermissions => 'Nothing yet';

  @override
  String permissionCount(String count) {
    return '$count rights';
  }

  @override
  String get permView => 'See';

  @override
  String get permCreate => 'Create';

  @override
  String get permEdit => 'Change';

  @override
  String get permDelete => 'Delete';

  @override
  String get permActivityView => 'See activity and costs';

  @override
  String get permPlaygroundUse => 'Use the playground';

  @override
  String get permProvidersManage => 'Add and change';

  @override
  String get permModelsManage => 'Turn models on or off';

  @override
  String get presetView => 'Only look';

  @override
  String get presetKeys => 'Manage API keys';

  @override
  String get presetFull => 'Everything';

  @override
  String get inviteLabel => 'Name';

  @override
  String get inviteLabelHint => 'Who is this link for?';

  @override
  String get inviteExpiry => 'Link works for';

  @override
  String get expiry24h => '24 hours';

  @override
  String get expiry7d => '7 days';

  @override
  String get expiry30d => '30 days';

  @override
  String get expiryNever => 'Until revoked';

  @override
  String get inviteSingleUseLabel => 'One person only';

  @override
  String get inviteSingleUseHint =>
      'The link stops working once someone joins.';

  @override
  String get invitePermissionsLabel => 'What they may do';

  @override
  String get createInviteLink => 'Create link';

  @override
  String get inviteLinkTitle => 'Invite link ready';

  @override
  String get inviteLinkBody =>
      'Send this link to the person. It is shown only now; you can revoke it any time.';

  @override
  String get inviteUntitled => 'Invite link';

  @override
  String get inviteSingleUse => 'One person';

  @override
  String inviteReusable(String count) {
    return 'Reusable · used $count×';
  }

  @override
  String get inviteNoExpiry => 'No expiry';

  @override
  String inviteExpires(String date) {
    return 'Until $date';
  }

  @override
  String get inviteLinkField => 'Invite link';

  @override
  String get inviteLinkFieldHint => 'Paste the link you got';

  @override
  String get inviteCheck => 'Check link';

  @override
  String invitePreview(String name) {
    return 'Join $name\'s team?';
  }

  @override
  String get invitePreviewHint =>
      'You can then work in their space with these rights:';

  @override
  String get joinTeam => 'Join team';

  @override
  String get spaceLabel => 'Space';

  @override
  String get mySpace => 'My space';

  @override
  String spaceOf(String name) {
    return '$name\'s space';
  }

  @override
  String get switchSpace => 'Switch space';

  @override
  String createdBy(String name) {
    return 'Created by $name';
  }

  @override
  String get formerMember => 'a former member';

  @override
  String inTeamOf(String name) {
    return 'in $name\'s team';
  }

  @override
  String get teamActivityTitle => 'Team activity';

  @override
  String get teamActivityHint =>
      'Invites, joins and changed rights across the server.';

  @override
  String get teamActivityEmpty => 'Nothing has happened yet.';

  @override
  String get teamTabPeople => 'Team';

  @override
  String get teamTabPool => 'Pools';

  @override
  String get poolDescription =>
      'Share free capacity with friends who run their own NeoRouter. Nobody hands out keys: each request runs on the server of whoever shares it.';

  @override
  String get poolEmptyTitle => 'Not in a pool yet';

  @override
  String get poolEmptyMessage =>
      'Start one and invite others, or join with a link someone sent you.';

  @override
  String get poolCreate => 'Start a pool';

  @override
  String get poolJoin => 'Join with a link';

  @override
  String get poolTrustNotice =>
      'Requests through the pool run on a partner\'s server. NeoRouter keeps no content there and hides secrets first, but whoever runs that server could technically see what is sent. Only share with people you trust.';

  @override
  String get poolTosNotice =>
      'Some providers do not allow sharing free access with others. Check their terms before you share a connection.';

  @override
  String get poolInvite => 'Invite';

  @override
  String get poolInviteTitle => 'Pool invite link';

  @override
  String get poolInviteBody =>
      'Send this link, or the ready-made text below, to someone with their own NeoRouter. The link opens a page that takes them to their own NeoRouter to join. It works once and expires in 7 days.';

  @override
  String get poolStateOnline => 'Online';

  @override
  String get poolStateOffline => 'Not reachable';

  @override
  String get poolStateConnecting => 'Connecting';

  @override
  String get poolStatePaused => 'Paused';

  @override
  String get poolBalanceNew => 'New';

  @override
  String get poolBalanceBalanced => 'Balanced';

  @override
  String get poolBalanceGiving => 'You give more';

  @override
  String get poolBalanceTaking => 'You take more';

  @override
  String get poolPausePartner => 'Pause this partner';

  @override
  String get poolResumePartner => 'Resume this partner';

  @override
  String get poolRemoveMember => 'Remove from pool';

  @override
  String poolRemoveConfirm(String name) {
    return '$name loses access to the pool right away.';
  }

  @override
  String get poolShareTitle => 'What you share';

  @override
  String get poolShareHint =>
      'Free models from the connections you pick; with ⋯ you choose for each one whether its subscription or paid models are shared too. Your own requests always come first.';

  @override
  String get classificationTitle => 'Free or paid';

  @override
  String get classificationAuto => 'Automatic';

  @override
  String get classificationFree => 'All free';

  @override
  String get classificationPaid => 'All paid';

  @override
  String get classificationHint =>
      'Automatic uses what NeoRouter worked out for each model. Set it yourself if that is wrong; a choice on a single model still wins.';

  @override
  String get classificationFreeWarning =>
      'Only if this connection never charges you: every model is then treated as free, including for keys that may only use free models.';

  @override
  String get poolActivityGiven => 'What partners used of yours';

  @override
  String get poolActivityTaken => 'What you used of partners';

  @override
  String get poolActivityGivenMetric => 'Given';

  @override
  String get poolActivityTakenMetric => 'Taken';

  @override
  String get poolActivityCost => 'Cost to you';

  @override
  String get poolActivityCostCaption => 'from paid models you share';

  @override
  String get poolActivityByPartner => 'By partner';

  @override
  String get poolActivityEmptyTitle => 'Nothing shared yet';

  @override
  String get poolActivityEmpty =>
      'Once partners use your connections, or you theirs, it shows up here. Only counts are kept, never content.';

  @override
  String poolRankingLine(String requests, String tokens) {
    return '$requests · $tokens tokens';
  }

  @override
  String get poolKindsMenu => 'Choose what to share';

  @override
  String poolKindsTitle(String name) {
    return 'What $name shares';
  }

  @override
  String get poolKindsHint =>
      'Partners use free models first, then subscription, then paid ones.';

  @override
  String get poolKindFreeHint => 'Never cost you anything.';

  @override
  String get poolKindPlanHint =>
      'Use up your subscription’s limits. Many subscriptions do not allow sharing.';

  @override
  String get poolKindPaidBilled => 'Billed to you per use.';

  @override
  String get poolKindPaidBalance => 'Spend your prepaid balance.';

  @override
  String get poolKindNone => 'This connection has none.';

  @override
  String get poolKindsApply => 'Apply';

  @override
  String poolPlanModels(String count) {
    return '$count subscription models';
  }

  @override
  String poolPaidModels(String count) {
    return '$count paid models';
  }

  @override
  String poolPlanConfirmTitle(String name) {
    return 'Share the subscription of $name?';
  }

  @override
  String poolPlanConfirmBody(String pool) {
    return 'Partners in $pool can then also use this subscription when no free model can serve them. That uses up your plan’s limits, and many subscriptions do not allow sharing. Your daily limits for partners still apply.';
  }

  @override
  String get poolPlanConfirm => 'Share subscription';

  @override
  String get filterPool => 'Pool';

  @override
  String get modelsPoolHint =>
      'What your pool partners share with you. Only keys with pool access use these, and it costs you nothing.';

  @override
  String poolViaPartner(String name) {
    return 'via $name';
  }

  @override
  String poolPaidConfirmTitle(String name) {
    return 'Share paid models of $name?';
  }

  @override
  String poolPaidConfirmBilled(String pool) {
    return 'Partners in $pool can then use this connection’s paid models. That costs you real money, billed by the provider. Your daily limits for partners still apply.';
  }

  @override
  String poolPaidConfirmPrepaid(String pool) {
    return 'Partners in $pool can then use this connection’s paid models. That spends your prepaid balance. Your daily limits for partners still apply.';
  }

  @override
  String get poolPaidConfirm => 'Share paid models';

  @override
  String get poolShareNone => 'None of your connections has free models yet.';

  @override
  String poolFreeModels(String count) {
    return '$count free models';
  }

  @override
  String get poolLimitsTitle => 'Share per partner';

  @override
  String get poolLimitsAutoHint =>
      'Automatic and fair: every partner gets the same share; one who gives you more gets up to three times as much, one who only takes half. Of each connection you keep what you usually still need that day, judged from your last week; partners use the rest.';

  @override
  String poolPartnerCaps(String requests, String tokens, String concurrent) {
    return 'Today: $requests requests · $tokens tokens · $concurrent at once';
  }

  @override
  String get poolLimitsNoPartners => 'Limits show up here once someone joins.';

  @override
  String get poolUnlimited => 'Share without limits';

  @override
  String get poolUnlimitedHint =>
      'Partners can use your shared connections as much as they like. Your own requests still go first.';

  @override
  String get poolUnlimitedOnHint =>
      'No daily share and nothing kept back for you: partners use whatever your shared connections give.';

  @override
  String get poolUnlimitedConfirmTitle => 'Share without limits?';

  @override
  String poolUnlimitedConfirmBody(String pool) {
    return 'Partners in $pool can then use your shared connections as much as they like. The fair daily share and the part kept for you are switched off, so a busy partner can use up a connection’s free limits. Your own requests still go first, and you can switch this off at any time.';
  }

  @override
  String get poolUnlimitedConfirm => 'Share without limits';

  @override
  String get graphNoLimit => 'No limit';

  @override
  String get poolLimitsAdvanced => 'Fixed limits (advanced)';

  @override
  String get poolLimitsAdvancedHint =>
      'Leave a field empty to keep it automatic. A value you set applies to every partner in this pool, whatever they give.';

  @override
  String get poolLimitAutomatic => 'Automatic';

  @override
  String get poolLimitRequests => 'Requests per day';

  @override
  String get poolLimitTokens => 'Tokens per day';

  @override
  String get poolLimitConcurrent => 'Requests at once';

  @override
  String get poolLimitReserve => 'Kept for you (%)';

  @override
  String get poolLimitReserveHint =>
      'Empty: as much as you usually still need today, from your last week. A number keeps that share of every allowance.';

  @override
  String get poolLeave => 'Leave pool';

  @override
  String get poolClose => 'Close pool';

  @override
  String poolLeaveConfirm(String name) {
    return 'Leave $name? Partners lose access to your connections at once, and you to theirs.';
  }

  @override
  String poolCloseConfirm(String name) {
    return 'Close $name? As its host, leaving ends the pool for everyone.';
  }

  @override
  String get poolCreateTitle => 'Start a pool';

  @override
  String get poolNameLabel => 'Pool name';

  @override
  String get poolSelfNameLabel => 'Your name in the pool';

  @override
  String get poolSelfNameHint => 'Partners see this name.';

  @override
  String get poolJoinTitle => 'Join a pool';

  @override
  String get poolLinkLabel => 'Invite link';

  @override
  String get poolCheckLink => 'Check link';

  @override
  String poolJoinPreview(String name) {
    return 'Join $name?';
  }

  @override
  String poolJoinMembers(String host, String count) {
    return 'Hosted by $host · $count members';
  }

  @override
  String get poolInfoTooltip => 'About the pool';

  @override
  String get keyPoolLabel => 'Use the pool';

  @override
  String get keyPoolHint =>
      'Also uses partners\' free models, mostly when yours are busy.';

  @override
  String get keyPoolChip => 'Pool';

  @override
  String get poolKeysWithoutPoolOne =>
      '1 API key uses only your own connections, so it never reaches the pool.';

  @override
  String poolKeysWithoutPool(String count) {
    return '$count API keys use only your own connections, so they never reach the pool.';
  }

  @override
  String get poolKeysUsePool => 'Use the pool on all';

  @override
  String get poolKeysUsePoolDone => 'All keys now use the pool.';

  @override
  String get settingsPoolTitle => 'Pool';

  @override
  String get settingsKeepSensitive =>
      'Keep very sensitive requests off the pool';

  @override
  String get settingsKeepSensitiveHint =>
      'Requests with passwords, keys, card or ID numbers, or many people\'s personal data stay on your own connections. Clear cases are caught, not every secret.';

  @override
  String get homePoolPaused => 'Paused for now: you neither use nor give.';

  @override
  String get keptPrivateTag => 'Kept private';

  @override
  String get poolHostYou => 'you host it';

  @override
  String poolPartnersCount(String count, String online) {
    return '$count partners · $online online';
  }

  @override
  String get poolNoPartnersShort => 'No partners yet';

  @override
  String get poolTabSharing => 'Sharing';

  @override
  String get poolTabSettings => 'Settings';

  @override
  String pickerSelected(String selected, String total) {
    return '$selected of $total selected';
  }

  @override
  String get pickerAll => 'All';

  @override
  String get pickerNone => 'None';

  @override
  String get pickerSearch => 'Find a connection';

  @override
  String get poolDiscard => 'Discard';

  @override
  String get poolAgreeCreate => 'Understood, start pool';

  @override
  String get poolAgreeJoin => 'Understood, join';

  @override
  String poolShareDialogTitle(String name) {
    return 'Share $name in';
  }

  @override
  String get poolShareInPools => 'Share in pools…';

  @override
  String get homePoolsTitle => 'Pools';

  @override
  String poolInviteText(String host, String pool, String link) {
    return 'Hi! $host is inviting you to the NeoRouter pool \"$pool\", where our NeoRouters share AI capacity. Open this link and enter the address of your own NeoRouter: $link\n(It works once and expires in 7 days.)';
  }

  @override
  String get poolInviteCopyText => 'Copy invite text';

  @override
  String get poolInviteTextLanguage => 'Language of the text';

  @override
  String get galleryFilterAll => 'All';

  @override
  String get galleryFilterFree => 'Free';

  @override
  String get galleryFilterPlans => 'Subscriptions';

  @override
  String get galleryFilterPayg => 'Pay as you go';

  @override
  String get galleryFilterTools => 'Search & weather';

  @override
  String get galleryFilterOwn => 'Local & custom';

  @override
  String galleryCount(String count) {
    return '$count providers';
  }

  @override
  String get galleryNoMatch =>
      'No provider matches. A custom OpenAI-compatible endpoint works with almost any service.';

  @override
  String get costTagFree => 'Free';

  @override
  String get costTagFreeModels => 'Free models';

  @override
  String get costTagPlan => 'Subscription';

  @override
  String get costTagPayg => 'Pay as you go';

  @override
  String get costTagConnected => 'Connected';

  @override
  String get costSummaryFree => 'Free tier without a card';

  @override
  String get costSummaryFreeModels => 'Some models are free';

  @override
  String get costSummaryPlan => 'A subscription you already pay for';

  @override
  String get costSummaryPayg => 'You pay for what you use';

  @override
  String costChecked(String date) {
    return 'Checked $date';
  }

  @override
  String get costSource => 'Source';

  @override
  String get providerWebsite => 'Website';

  @override
  String get providerGetKey => 'Get a key';

  @override
  String get statSuccessRate => 'Success rate';

  @override
  String get statCost => 'Spent';

  @override
  String get statTokens => 'Tokens';

  @override
  String get statFreeShare => 'Served free';

  @override
  String get statLatency => 'Avg. latency';

  @override
  String get statFallbacks => 'With fallback';

  @override
  String statInOut(String input, String output) {
    return '$input in · $output out';
  }

  @override
  String get poolAlreadyMember => 'You are already in this pool.';

  @override
  String get poolLoadFailed => 'Pools could not be loaded.';

  @override
  String get networkDescription =>
      'Share free capacity with other NeoRouters, and let people help you manage this one.';

  @override
  String get statBalance => 'Your balance';

  @override
  String get statModels => 'Shared models';

  @override
  String statOnlineValue(String online, String total) {
    return '$online of $total';
  }

  @override
  String get statOnline => 'Members online';

  @override
  String get balanceTheyTake => 'Takes more';

  @override
  String get balanceTheyGive => 'Gives more';

  @override
  String get panelEditSharing => 'Change what you share';

  @override
  String get panelBalance => 'Balance this week';

  @override
  String panelRequests(String count) {
    return '$count requests';
  }

  @override
  String get panelTook => 'Took today';

  @override
  String get panelGave => 'Gave today';

  @override
  String panelSharesPartner(String models, String percent) {
    return 'Shares $models models with you, free for you, $percent % of the models in this pool.';
  }

  @override
  String panelSharesYou(String connections, String models, String percent) {
    return 'You share $connections connections with $models models, $percent % of the models in this pool.';
  }

  @override
  String memberCaptionPartner(String models) {
    return '$models models';
  }

  @override
  String memberCaptionYou(String connections, String models) {
    return '$connections conn. · $models models';
  }

  @override
  String poolMemberYou(String name) {
    return '$name (you)';
  }

  @override
  String get legendRing => 'ring: share of the shared models';

  @override
  String get legendOffline => 'not reachable';

  @override
  String get legendTakes => 'takes from the pool';

  @override
  String get legendGives => 'gives to the pool';

  @override
  String graphRequestsToday(String count) {
    return '$count requests today';
  }

  @override
  String graphShareUsed(String used, String total) {
    return '$used of $total requests used';
  }

  @override
  String get graphFreeToday => 'FREE TODAY';

  @override
  String get poolTabOverview => 'Overview';

  @override
  String get poolViaHost => 'Via the host';

  @override
  String get poolRelayDown =>
      'Not connected to the host right now; it reconnects by itself.';

  @override
  String get poolRelayLabel => 'Connect partners through me';

  @override
  String get poolRelayHint =>
      'Members without a public address take part through your NeoRouter. Their requests pass through your internet connection, sealed end to end, so you cannot read them.';

  @override
  String get poolRelaySelfLabel => 'How you take part';

  @override
  String get poolRelaySelfVia =>
      'Through the host: your NeoRouter needs no public address. Requests pass through the host sealed, so the host cannot read them.';

  @override
  String get poolRelaySelfDirect =>
      'Directly, at your NeoRouter’s own address.';

  @override
  String get poolLeaveHint =>
      'Partners lose access to your connections at once, and you to theirs.';

  @override
  String get poolCloseHint => 'Ends the pool for every partner.';

  @override
  String teamEventInviteCreate(String actor) {
    return '$actor created an invite link';
  }

  @override
  String teamEventInviteRevoke(String actor) {
    return '$actor revoked an invite link';
  }

  @override
  String teamEventJoin(String actor, String subject) {
    return '$actor joined $subject\'s team';
  }

  @override
  String teamEventPermissions(String actor, String subject) {
    return '$actor changed what $subject may do';
  }

  @override
  String teamEventRelease(String actor, String subject) {
    return '$actor removed $subject from the team';
  }

  @override
  String teamEventLeave(String actor, String subject) {
    return '$actor left $subject\'s team';
  }

  @override
  String get taskChat => 'Small talk';

  @override
  String get taskCoding => 'Coding';

  @override
  String get taskMath => 'Math';

  @override
  String get taskReasoning => 'Reasoning';

  @override
  String get taskWriting => 'Writing';

  @override
  String get taskTranslation => 'Translation';

  @override
  String get taskSummarization => 'Summarizing';

  @override
  String get taskExtraction => 'Extracting data';

  @override
  String get taskTerminal => 'Terminal work';

  @override
  String get taskBrowser => 'Browser and screen use';

  @override
  String get taskAgent => 'Agent work with tools';

  @override
  String get taskVision => 'Images';

  @override
  String get taskLongContext => 'Long documents';

  @override
  String get taskKnowledge => 'Knowledge question';

  @override
  String get taskGeneral => 'General';

  @override
  String get taskEasy => 'easy';

  @override
  String get taskMedium => 'medium';

  @override
  String get taskHard => 'hard';

  @override
  String taskRecognised(String task, String difficulty) {
    return 'Recognised as $task · $difficulty';
  }

  @override
  String get previewPromptLabel => 'Try a prompt';

  @override
  String get previewPromptHint =>
      'NeoRouter reads what a prompt asks for and how hard it is, then weighs each model\'s benchmarks and track record for that kind of task.';

  @override
  String get previewPromptTry => 'Try';

  @override
  String get detailTask => 'Task';

  @override
  String get homeCapacityTitle => 'Around the clock';

  @override
  String homeCapacityValue(String count) {
    return '$count tokens a day';
  }

  @override
  String homeCapacityCaption(String hour, String providers) {
    return 'What your free models could handle if used non-stop: about $hour tokens an hour, from the usage limits of $providers providers.';
  }

  @override
  String homeCapacityPerMinute(String count) {
    return 'Plus up to $count tokens a minute from providers that only publish a per-minute limit.';
  }

  @override
  String homeCapacityUnknown(String models) {
    return '$models more free models publish no limit and are not counted.';
  }

  @override
  String homeCapacityObserved(String best, String average) {
    return 'Actually used: $best on your busiest free day, $average on an average day (last 30 days).';
  }

  @override
  String get homeCapacityNone =>
      'None of your free models has a known daily limit yet, so there is no daily total.';

  @override
  String get keyLimitsTitle => 'Limits';

  @override
  String get keyNoLimitHint => 'Leave a field empty for no limit.';

  @override
  String get keyRateLimit => 'Rate limit';

  @override
  String get keyRequestsPerMinute => 'requests per minute';

  @override
  String get keyTokenLimit => 'Token limit';

  @override
  String get keyTokensPer => 'tokens per';

  @override
  String get keyTokenHint =>
      'Counts the tokens used on free and subscription models. Once reached, the key waits until it resets.';

  @override
  String get keyTokenFallsBack =>
      'Counts the tokens used on free and subscription models. Once reached, paid models take over within the budget.';

  @override
  String tokensUsedOf(String used, String limit) {
    return '$used of $limit tokens';
  }

  @override
  String get styleKindsTitle => 'Which models';

  @override
  String get styleKindsHint =>
      '\"If needed\" models step in only when the preferred ones cannot answer.';

  @override
  String get styleKindPrefer => 'Prefer';

  @override
  String get styleKindIfNeeded => 'If needed';

  @override
  String get styleKindNever => 'Never';

  @override
  String get stylePrioritiesTitle => 'What matters most';

  @override
  String get stylePriorityQuality => 'Quality';

  @override
  String get stylePriorityQualityHint => 'Smarter, more capable answers';

  @override
  String get stylePrioritySpeed => 'Speed';

  @override
  String get stylePrioritySpeedHint => 'Answers start sooner and finish faster';

  @override
  String get stylePriorityReliability => 'Reliability';

  @override
  String get stylePriorityReliabilityHint =>
      'Models that rarely fail or time out';

  @override
  String get stylePriorityCost => 'Saving money';

  @override
  String get stylePriorityCostHint => 'Cheaper models, free ones first';

  @override
  String get styleLevel0 => 'Not important';

  @override
  String get styleLevel1 => 'A little';

  @override
  String get styleLevel2 => 'Important';

  @override
  String get styleLevel3 => 'Very important';

  @override
  String get styleMoreTitle => 'Fine-tuning';

  @override
  String get styleQualityFloor => 'Lowest quality allowed';

  @override
  String get styleQualityAny => 'Any model';

  @override
  String get styleQualityDecent => 'Decent and up';

  @override
  String get styleQualityGood => 'Good and up';

  @override
  String get styleQualityTop => 'Top models only';

  @override
  String get stylePriceCap => 'Price limit for paid models';

  @override
  String get stylePriceAny => 'Any price';

  @override
  String get stylePricePremium => 'Up to premium models';

  @override
  String get stylePriceMid => 'Mid-priced and below';

  @override
  String get stylePriceCheap => 'Cheap models only';

  @override
  String get stylePriceVeryCheap => 'Very cheap only';

  @override
  String stylePriceDetail(String price) {
    return 'Answers cost at most $price per 750,000 words';
  }

  @override
  String get styleVariety => 'Variety';

  @override
  String get styleVarietyLow => 'Stick to the best model';

  @override
  String get styleVarietyMid => 'Spread over a few good models';

  @override
  String get styleVarietyHigh => 'Spread widely';

  @override
  String get styleAdaptive => 'Stronger models for hard requests';

  @override
  String get styleAdaptiveHint =>
      'Long, code-heavy or tool requests lean towards smarter models.';

  @override
  String get styleSkipProviders => 'Leave out';

  @override
  String get styleSkipProvidersHint => 'Connections this style never uses.';

  @override
  String connectTitle(String name) {
    return 'Connect $name?';
  }

  @override
  String connectSubtitle(String name) {
    return '$name wants its own key for your NeoRouter. You choose what it may use and can disconnect it any time under API keys.';
  }

  @override
  String connectSendsTo(String host) {
    return 'The key goes to $host';
  }

  @override
  String get connectInsecure =>
      'This address is not encrypted. Only continue if it is your own device or network.';

  @override
  String get connectDeviceHint =>
      'The app is waiting on another device and picks up the key by itself.';

  @override
  String get connectWantsToUse => 'It says it will use';

  @override
  String connectInSpace(String name) {
    return 'The key is created in $name.';
  }

  @override
  String get connectApprove => 'Connect';

  @override
  String get connectDeny => 'Decline';

  @override
  String get connectCodeTitle => 'Connect an app';

  @override
  String get connectCodeSubtitle => 'Enter the code the app shows you.';

  @override
  String get connectCodeField => 'Code';

  @override
  String get connectCodeContinue => 'Continue';

  @override
  String connectDoneTitle(String name) {
    return '$name is connected';
  }

  @override
  String get connectDoneBody =>
      'You can go back to the app. To disconnect it later, revoke its key under API keys.';

  @override
  String get connectDeniedTitle => 'Declined';

  @override
  String connectDeniedBody(String name) {
    return '$name did not get a key.';
  }

  @override
  String get connectFailedTitle => 'This connection did not work';

  @override
  String get connectOpenNeoRouter => 'Open NeoRouter';

  @override
  String get connectNoPermission =>
      'The team owner has not allowed you to create keys here. Switch to your own space to connect the app.';

  @override
  String get connectedAppsTitle => 'Connected apps';

  @override
  String get connectedAppsHint =>
      'Apps that signed in with NeoRouter. Revoke one to disconnect it.';

  @override
  String connectedVia(String host) {
    return 'Connected · $host';
  }

  @override
  String get connectedApp => 'Connected app';

  @override
  String get keyKindsHint =>
      'Switch off what this key should never use, e.g. text models for a voice app.';

  @override
  String get keyKindsNone => 'Pick at least one kind.';

  @override
  String get pickModelAllKinds => 'All kinds';

  @override
  String get liveNow => 'Live';

  @override
  String get liveQuiet => 'No traffic right now';

  @override
  String get liveWaiting => 'Waiting for the first request';

  @override
  String get liveWaitingChip => 'waiting for a free model';

  @override
  String liveQueued(String count) {
    return '$count waiting for a free model';
  }

  @override
  String get liveLoading => 'Loading…';

  @override
  String get liveLoadingTraffic => 'loading your traffic…';

  @override
  String get liveOther => 'Others';

  @override
  String get liveYourApp => 'Your app';

  @override
  String get liveAddProvider => 'Add a connection';

  @override
  String get liveListening => 'listening';

  @override
  String get liveRouting => 'routing';

  @override
  String liveScoring(String count) {
    return 'scoring $count';
  }

  @override
  String liveInFlight(String count) {
    return '$count in flight';
  }

  @override
  String liveRequests(String count) {
    return '$count requests';
  }

  @override
  String liveSummary(String count, String free, String caught, String ms) {
    return 'Last $count: $free% free · $caught rescued · $ms ms avg';
  }

  @override
  String get liveLegendRequest => 'request';

  @override
  String get liveLegendAnswer => 'answer';

  @override
  String get liveLegendFailure => 'failed attempt';

  @override
  String get liveMore => 'Details';

  @override
  String get homeTokens => 'Tokens';

  @override
  String homeTokensCaption(String count) {
    return '$count requests';
  }

  @override
  String get activityAllKeys => 'All API keys';

  @override
  String activityKeysCount(String count) {
    return '$count keys';
  }

  @override
  String get activityRevoked => 'revoked';

  @override
  String providerAccountsCount(String count) {
    return '$count accounts';
  }

  @override
  String providerAccountsWorking(String count) {
    return '$count working';
  }

  @override
  String providerAccountsProblems(String count) {
    return '$count need attention';
  }

  @override
  String get providerShowAccounts => 'Show accounts';

  @override
  String get providerHideAccounts => 'Hide accounts';

  @override
  String get pgMode => 'Mode';

  @override
  String get pgGroupText => 'Text';

  @override
  String get pgGroupCreate => 'Create';

  @override
  String get pgGroupListen => 'Listen';

  @override
  String get pgGroupLookup => 'Look up';

  @override
  String get pgGroupOther => 'More';

  @override
  String get pgGroupServices => 'Services';

  @override
  String get capEmail => 'Email';

  @override
  String get capEmailHint =>
      'Read, search and send email from your mailboxes, exactly as the chosen key may.';

  @override
  String get pgMailNoAccessTitle => 'This key can\'t use email yet';

  @override
  String get pgMailNoAccessBody =>
      'Allow it to use a mailbox under Email access in the key\'s settings, then try it here.';

  @override
  String get pgMailNoMailboxTitle => 'No mailbox for this key';

  @override
  String get pgMailNoMailboxBody =>
      'Connect a mailbox, then allow this key to use it.';

  @override
  String get pgMailKeySettings => 'Key settings';

  @override
  String get pgMailAsKey => 'As key';

  @override
  String get pgMailCompose => 'Write';

  @override
  String get pgMailSearchHint => 'Search mail';

  @override
  String get pgMailUnreadOnly => 'Unread';

  @override
  String get pgMailEmptyFolder => 'Nothing here.';

  @override
  String get pgMailNoResults => 'No email matches your search.';

  @override
  String get pgMailPickMessage => 'Choose an email to read it.';

  @override
  String get pgMailLoadMore => 'Show more';

  @override
  String get pgMailNoSubject => '(no subject)';

  @override
  String get pgMailTo => 'To';

  @override
  String get pgMailCc => 'Cc';

  @override
  String get pgMailSubject => 'Subject';

  @override
  String get pgMailBody => 'Message';

  @override
  String get pgMailSend => 'Send';

  @override
  String get pgMailSent => 'Sent.';

  @override
  String get pgMailDiscard => 'Discard';

  @override
  String get pgMailReply => 'Reply';

  @override
  String get pgMailReplyAll => 'Reply all';

  @override
  String pgMailReplyTo(String name) {
    return 'Reply to $name';
  }

  @override
  String get pgMailMarkRead => 'Mark as read';

  @override
  String get pgMailMarkUnread => 'Mark as unread';

  @override
  String get pgMailFlag => 'Flag';

  @override
  String get pgMailUnflag => 'Remove flag';

  @override
  String get pgMailDelete => 'Move to trash';

  @override
  String get pgMailDeleted => 'Moved to trash.';

  @override
  String get pgMailBack => 'Back to the list';

  @override
  String get pgMailToHint => 'name@example.com, several separated by commas';

  @override
  String get pgMailNeedRecipient => 'Add at least one recipient.';

  @override
  String get pgMailNeedBody => 'Write a message first.';

  @override
  String get pgMailTruncated =>
      'This email is long; only its beginning is shown.';

  @override
  String pgMailAttachments(String count) {
    return '$count attachments';
  }

  @override
  String get pgMailToday => 'Today';

  @override
  String get pickModel => 'Choose a model';

  @override
  String get mascotIdle => 'Ready for requests';

  @override
  String get mascotAsleep => 'Resting: no requests for a while';

  @override
  String mascotWorking(String count) {
    return 'Routing $count requests';
  }

  @override
  String mascotStressed(String count) {
    return 'Very busy: $count requests at once';
  }

  @override
  String get presetsTitle => 'Presets';

  @override
  String get presetSave => 'Save as preset';

  @override
  String get presetName => 'Preset name';

  @override
  String get presetNameHint => 'e.g. Smart models';

  @override
  String presetDelete(String name) {
    return 'Delete preset \"$name\"?';
  }

  @override
  String get presetApplyHint => 'Tap to add, long-press to delete';

  @override
  String get modelsAny => 'Any model. Choose some to limit this to them.';

  @override
  String get modelsClear => 'Clear';

  @override
  String get pickModels => 'Choose models';

  @override
  String get pickModelNone => 'No model matches.';

  @override
  String pickModelsCount(String count) {
    return '$count chosen';
  }

  @override
  String pickModelContext(String tokens) {
    return '$tokens context';
  }

  @override
  String get pickModelReasoning => 'Thinks before answering';

  @override
  String get done => 'Done';

  @override
  String get privacyModelTitle => 'AI privacy filter';

  @override
  String get privacyModelHint =>
      'OpenAI\'s open privacy filter runs on this server and finds names, addresses, account numbers and more that rules miss. No provider sees the text. Offering it downloads about 1 GB once; it loads when used and frees its memory (about 2 GB) after 15 minutes without requests.';

  @override
  String privacyModelDownloading(String percent) {
    return 'Downloading … $percent %';
  }

  @override
  String get privacyModelLoading => 'Loading …';

  @override
  String get privacyModelReady => 'Ready and loaded.';

  @override
  String get privacyModelIdle => 'Ready. Loads when the next message needs it.';

  @override
  String privacyModelError(String error) {
    return 'Couldn\'t load: $error';
  }

  @override
  String get pgVoiceLoading => 'Loading voices…';

  @override
  String get pgSetUp => 'Set up';

  @override
  String pgNotSetUpTitle(String kind) {
    return '$kind isn\'t set up yet';
  }

  @override
  String get pgConnectOpenMeteo => 'Connect Open-Meteo';

  @override
  String get pgConnectOpenMeteoHint =>
      'Free and no key needed. It takes a second.';

  @override
  String get pgOtherProviders => 'Other weather services';

  @override
  String get pgNoFreeModels =>
      'You have no free model for this, so Free only finds nothing here.';

  @override
  String get pgNoFreeModelsLocked =>
      'You have no free model for this, and this key only allows free models.';

  @override
  String get pgAllowPaid => 'Allow paid models';

  @override
  String get pgUseAuto => 'Use auto';

  @override
  String get pgProblemNoFreeTitle => 'No free model could take this';

  @override
  String get pgProblemNoFreeBody =>
      'Your free models for this are busy, past their limits or missing. Allow paid models, or try again in a minute.';

  @override
  String get pgProblemNoFreeBodyLocked =>
      'This key only allows free models, and none could take this right now. Connect a free provider for it, or use a key that may use paid models.';

  @override
  String get pgProblemNoModelTitle => 'No model can take this right now';

  @override
  String get pgProblemFailedTitle => 'Every model that tried failed';

  @override
  String get pgProblemNotAllowedTitle => 'This key can\'t use that model';

  @override
  String get pgProblemLimitTitle => 'This key reached a limit';

  @override
  String get pgProblemTitle => 'That didn\'t work';

  @override
  String get pgCheckTopic => 'Off-topic';

  @override
  String get pgTopicPolicy => 'Allowed topics';

  @override
  String get pgTopicPolicyHint =>
      'e.g. Only questions about our product and orders.';

  @override
  String get pgDecide => 'Decide';

  @override
  String get pgDecideHint =>
      'Describe a situation, ask a question and list the options. A System One model picks one in a split second and says how sure it is.';

  @override
  String get pgDecideRun => 'Decide';

  @override
  String get pgYes => 'Yes';

  @override
  String get pgNo => 'No';

  @override
  String get pgDecideQuestion => 'Question';

  @override
  String get pgDecideQuestionHint => 'e.g. What does the customer want?';

  @override
  String get pgDecideOptions => 'Options, one per line';

  @override
  String get pgDecideOptionsHint => 'Leave empty for a yes-or-no question.';

  @override
  String get categoryWeather => 'Weather';

  @override
  String get capWeather => 'Weather';

  @override
  String get capWeatherHint =>
      'Current weather and forecasts for any place, from the weather services you connect.';

  @override
  String get unitCall => 'per call';

  @override
  String get pgWeatherHint =>
      'Look up the weather for a place name or coordinates such as 52.52, 13.41. The answer has the same shape whichever service replies.';

  @override
  String get pgWeatherRun => 'Get weather';

  @override
  String get pgWeatherMetric => '°C, km/h';

  @override
  String get pgWeatherImperial => '°F, mph';

  @override
  String get pgWeatherHourly => 'Next hours';

  @override
  String pgWeatherNow(String feels, String humidity, String wind) {
    return 'Feels like $feels · humidity $humidity% · wind $wind';
  }

  @override
  String get priorityTitle => 'Priority';

  @override
  String get priorityMenuHeading => 'When your models are busy';

  @override
  String get priorityHigh => 'High';

  @override
  String get priorityNormal => 'Normal';

  @override
  String get priorityLow => 'Low';

  @override
  String get priorityHighHint => 'Goes first.';

  @override
  String get priorityNormalHint => 'Takes its turn. The default.';

  @override
  String get priorityLowHint => 'Lets the others go first.';

  @override
  String get priorityHighLabel => 'High priority';

  @override
  String get priorityNormalLabel => 'Normal priority';

  @override
  String get priorityLowLabel => 'Low priority';

  @override
  String get routingGroups => 'Routing groups';

  @override
  String get createRoutingGroup => 'Create group';

  @override
  String get routingGroupName => 'Name';

  @override
  String get routingGroupAccounts => 'Connections';

  @override
  String get routingGroupFallback => 'Fallback group';

  @override
  String get routingGroupNoKeyDefault => 'None: the key routes normally';

  @override
  String get routingGroupDefault => 'Default routing group';

  @override
  String get navGroups => 'Routing groups';

  @override
  String get routingGroupsDescription =>
      'Use one model name across your subscriptions.';

  @override
  String routingGroupOptionHelp(String option) {
    return 'About $option';
  }

  @override
  String get routingGroupFallbackHelp =>
      'Choose a backup group. If none of the models in this group can take a request, NeoRouter can try the backup group.';

  @override
  String get routingGroupOutsideHelp =>
      'Turn this on to let NeoRouter try connections outside your selected groups when it has run out of options. Your key’s permissions and spending settings still apply.';

  @override
  String get routingGroupsHelpSwitch =>
      'For example, choose two subscriptions and pick one under “Use first”. NeoRouter can use the other if the first is busy or has reached its limit.';

  @override
  String get routingGroupsHelpSubagents =>
      'Choose “Same group” to share these connections, or pick another group for your app’s helpers. Your app needs to send subagent requests separately. See “Use in app” after saving.';

  @override
  String get routingGroupsEmptyTitle => 'No routing groups yet';

  @override
  String routingGroupUsesStyle(String name) {
    return 'Style: $name';
  }

  @override
  String routingGroupAtLeast(String percent) {
    return 'At least $percent % intelligence';
  }

  @override
  String routingGroupFallsBackTo(String name) {
    return 'Then $name';
  }

  @override
  String routingGroupPlanUsed(String percent) {
    return '$percent % used';
  }

  @override
  String get routingGroupAccountsHint =>
      'Choose the subscriptions and connections this group can use.';

  @override
  String get routingGroupOtherAccounts => 'Other accounts';

  @override
  String get routingGroupSearchAccounts => 'Search accounts';

  @override
  String get routingGroupNoAccounts => 'No matching accounts.';

  @override
  String get routingGroupModelsTitle => 'Models';

  @override
  String get routingGroupModelsHint =>
      'Single models from any account, or auto tiers such as auto-free or auto-free-pool. A pattern with * takes several, e.g. groq/*.';

  @override
  String get routingGroupPickModels => 'Choose models';

  @override
  String get routingGroupPatternHint => 'or type a pattern, e.g. groq/*';

  @override
  String get routingGroupAddPattern => 'Add pattern';

  @override
  String get routingGroupOptions => 'Options';

  @override
  String get routingGroupOptionsHint =>
      'How the group picks among its models, and where requests go when it is full.';

  @override
  String get routingGroupMinimumTitle => 'Minimum intelligence';

  @override
  String get routingGroupMinimumOff => 'Any model in the group may answer.';

  @override
  String get routingGroupStyle => 'Routing style';

  @override
  String get routingGroupStyleHint =>
      'What counts most when the group picks a model.';

  @override
  String get routingGroupStyleKey => 'The key\'s own style';

  @override
  String get routingGroupFallbackHint =>
      'Used when every model in this group is busy or failing.';

  @override
  String get routingGroupNoFallback => 'None: wait, then any model';

  @override
  String get routingGroupsEmpty =>
      'No groups yet. A group sends one kind of work, such as an agent\'s helpers, to the plans you choose.';

  @override
  String get routingGroupNameHint =>
      'Lowercase letters, digits, - and _. Cannot be changed later.';

  @override
  String get routingGroupNameInvalid =>
      'Use lowercase letters, digits, - and _ only, starting with a letter or digit.';

  @override
  String get routingGroupMembersMissing =>
      'Choose at least one account or model pattern.';

  @override
  String get routingGroupDeleteTitle => 'Delete this group?';

  @override
  String routingGroupDeleteMessage(String name) {
    return 'Keys and apps that use pool:$name will route normally again.';
  }

  @override
  String get routingGroupPrefer => 'Use first';

  @override
  String get routingGroupPreferHint =>
      'Switches when this connection can’t take a request.';

  @override
  String get routingGroupAutomatic => 'Automatic';

  @override
  String get routingGroupMore => 'More options';

  @override
  String get routingGroupSubagents => 'Subagent requests';

  @override
  String get routingGroupSameGroup => 'Same group';

  @override
  String get routingGroupSubagentHint =>
      'App setup required for separate routing.';

  @override
  String get routingGroupCreateSubagent => 'Create subagent group';

  @override
  String get routingGroupAllowOutside =>
      'Try other connections as a last resort';

  @override
  String get routingGroupAllowMetered => 'Allow per-use charges';

  @override
  String get routingGroupMeteredHint =>
      'Includes connections set up to charge after an allowance runs out.';

  @override
  String get routingGroupUseInApp => 'Use in app';

  @override
  String get routingGroupAppModel => 'Enter this as the model in your app.';

  @override
  String get routingGroupAppSubagent =>
      'If your app has a separate subagent model, use this:';

  @override
  String get routingGroupAppSubagentHeader =>
      'To keep one model name, send X-NeoRouter-Workload: subagent on child requests.';

  @override
  String get routingGroupPreviewSubagent => 'Preview a subagent request';

  @override
  String get routingGroupPreviewHint =>
      'Uses current limits with a sample request. No provider call.';

  @override
  String get routingGroupPreview => 'Preview route';

  @override
  String get routingGroupPreviewUnavailable =>
      'No model can take this request right now.';

  @override
  String routingGroupPreviewModel(String model) {
    return 'Would use $model';
  }

  @override
  String routingGroupPrefers(String name) {
    return 'Prefers $name';
  }

  @override
  String routingGroupUsesSubagent(String name) {
    return 'Subagents use $name';
  }

  @override
  String get routingGroupReasonSame =>
      'Kept the conversation on the same model and connection.';

  @override
  String get routingGroupReasonPreferred => 'Used the preferred connection.';

  @override
  String get routingGroupReasonBusy => 'The preferred connection was busy.';

  @override
  String get routingGroupReasonAllowance =>
      'The preferred connection reached a limit.';

  @override
  String get routingGroupReasonUnavailable =>
      'The preferred connection couldn’t take this request.';

  @override
  String get cachedInputTokens => 'Cached input tokens';

  @override
  String get cacheHitRate => 'Cache hit rate';

  @override
  String get planUsageUnknown => 'Plan usage unknown';

  @override
  String get planUsage => 'Plan usage';

  @override
  String get flatRateBilling => 'Flat rate / concurrency slots';

  @override
  String get flatRateHint =>
      'A paid subscription with no incremental charge. Fill available slots before using other sources.';

  @override
  String get slotPlan => 'Subscription plan';

  @override
  String get slotOverflowPolicy => 'When slots are busy';

  @override
  String get slotOverflowAuto =>
      'Automatic: overflow to a comparable free source, otherwise wait';

  @override
  String get slotOverflowNow => 'Overflow immediately';

  @override
  String get slotOverflowQueue => 'Wait for a slot first';

  @override
  String get slotMaxWait => 'Maximum slot wait (seconds)';

  @override
  String get slotCurrent => 'Busy slots now';

  @override
  String get slotAverage => 'Average busy slots';

  @override
  String get slotPeak => 'Peak busy slots';

  @override
  String get slotIdle => 'Idle capacity';

  @override
  String get slotObserved => 'Observed slot usage over the last 24 hours';

  @override
  String get allowancePace =>
      'Allowance pace (above 1 means ahead of schedule)';

  @override
  String get keyExpiryTitle => 'Expiration';

  @override
  String get keyExpiryHint =>
      'This key stops accepting new requests at the selected time. Times are shown in your local time zone.';

  @override
  String get keyExpiryNever => 'No expiration';

  @override
  String keyExpiryDays(String days) {
    return '$days days from now';
  }

  @override
  String get keyExpiryCustom => 'Custom date and time';

  @override
  String get keyExpiryChange => 'Change date and time';

  @override
  String keyExpiryAt(String date) {
    return 'Expires $date';
  }

  @override
  String keyExpiredAt(String date) {
    return 'Expired $date';
  }

  @override
  String get keyExpired => 'Expired';

  @override
  String get keyExpiringSoon => 'Expires soon';

  @override
  String get keyExpiryInvalid => 'Choose a date and time in the future.';

  @override
  String get keyExpiryRenewHint =>
      'Choose a future expiry or no expiration to use this key again. Its secret stays the same.';

  @override
  String get keyExpiryRenewSave =>
      'Saving this change reactivates the existing key.';

  @override
  String expiredKeys(String count) {
    return 'Expired keys ($count)';
  }

  @override
  String get keyRenewEdit => 'Renew / edit';

  @override
  String get noActiveKeysTitle => 'No active API keys';

  @override
  String get noActiveKeysHint => 'Create a key or renew an expired key below.';

  @override
  String get proxyChooseFile => 'Load text or CSV file';

  @override
  String get proxyFileError => 'Choose a UTF-8 text file smaller than 1 MB.';

  @override
  String proxyDeleteConfirm(String endpoint) {
    return 'Delete $endpoint? Import it again to restore it.';
  }

  @override
  String proxyActivity(String active, String served) {
    return 'Active requests: $active · assigned: $served';
  }

  @override
  String get proxyPrevious => 'Previous proxies';

  @override
  String get proxyNext => 'Next proxies';

  @override
  String proxyPage(String page, String pages, String count) {
    return '$page / $pages · $count proxies';
  }

  @override
  String get proxyTitle => 'Outbound proxies';

  @override
  String get proxyHint =>
      'Optional proxy rotation for public provider HTTP requests, including streams. Local/private destinations and relayed or WebSocket traffic keep their existing transport. Credentials are encrypted and never shown back.';

  @override
  String get proxyEnable => 'Use outbound proxies';

  @override
  String get proxyDirect => 'Allow direct fallback';

  @override
  String get proxyDirectHint =>
      'If proxies cannot connect, requests may use your server’s direct connection. Turn off to require a proxy for public provider HTTP requests.';

  @override
  String get proxyImport => 'Import proxies';

  @override
  String get proxyFormats =>
      'Paste one proxy per line: scheme://user:password@host:port, user:password@host:port, host:port, or host:port:user:password. CSV/tab-separated host, port, user, password also works. Use URL-encoding for special characters in URL credentials. Duplicate entries are skipped.';

  @override
  String get proxyProtocol => 'Default protocol for entries without a scheme';

  @override
  String get proxyPaste => 'Proxy list';

  @override
  String proxyImportResult(String added, String duplicates, String lines) {
    return 'Added $added; duplicates $duplicates; invalid lines: $lines (kept below for correction)';
  }

  @override
  String get proxyList => 'Configured proxies';

  @override
  String get proxyTestUrl => 'Public test URL';

  @override
  String get proxyTestHint =>
      'Tests send a GET without provider credentials. Any origin HTTP response proves connectivity.';

  @override
  String get proxyEmpty =>
      'No proxies configured. Import a list to get started.';

  @override
  String get proxyCooling => 'Cooling down after a connection failure';

  @override
  String get proxyUnmeasured => 'Not measured yet';

  @override
  String proxyLatency(String ms) {
    return 'Measured latency: $ms ms';
  }

  @override
  String get proxyTest => 'Test connection';

  @override
  String get proxyTestOk => 'Proxy connection succeeded.';

  @override
  String get proxyTestFailed => 'Proxy connection failed; it is cooling down.';

  @override
  String get permMailManage => 'Add and change';

  @override
  String get mailTitle => 'Email';

  @override
  String get mailAdd => 'Add mailbox';

  @override
  String get mailEmptyTitle => 'No mailboxes yet';

  @override
  String get mailEmptyMessage =>
      'Add a mailbox with its address and an app password. Gmail, Outlook, iCloud and others are set up for you.';

  @override
  String get mailKeysHint =>
      'Keys can\'t use a mailbox until you allow it under Email access in the key\'s settings.';

  @override
  String get mailOpenKeys => 'Open API keys';

  @override
  String get mailboxesHeading => 'Your mailboxes';

  @override
  String get extMailSummary =>
      'Let your API keys read, send and sort mail in mailboxes you connect.';

  @override
  String get extMailStatusNone => 'No mailbox yet';

  @override
  String get extMailStatusOne => '1 mailbox';

  @override
  String extMailStatusMany(String count) {
    return '$count mailboxes';
  }

  @override
  String get extSubnauticaVoiceTitle => 'Subnautica PDA Voice';

  @override
  String get extSubnauticaVoiceSummary =>
      'Offline Subnautica PDA text-to-speech in English and German, running locally on this server.';

  @override
  String get extSubnauticaVoiceStatusNone => 'No voice installed';

  @override
  String get extSubnauticaVoiceStatusOne => '1 voice installed';

  @override
  String extSubnauticaVoiceStatusMany(String count) {
    return '$count voices installed';
  }

  @override
  String get extSubnauticaVoiceStatusDownloading => 'Downloading…';

  @override
  String get extSubnauticaVoiceInstall => 'Install';

  @override
  String get extSubnauticaVoiceRemove => 'Remove';

  @override
  String extSubnauticaVoiceRemoveTitle(String voice) {
    return 'Remove $voice?';
  }

  @override
  String get extSubnauticaVoiceRemoveMessage =>
      'This deletes the downloaded voice files from this server. You can install it again any time.';

  @override
  String get extSubnauticaVoicePreview => 'Preview';

  @override
  String get extSubnauticaVoiceReady => 'Ready';

  @override
  String get extSubnauticaVoiceLoaded => 'Loaded';

  @override
  String get extSubnauticaVoiceNotInstalled => 'Not installed';

  @override
  String extSubnauticaVoiceDownloading(String percent) {
    return 'Downloading $percent%';
  }

  @override
  String get extSubnauticaVoiceEmptyAdmin =>
      'Install English or German above to expose local speech models in /v1/audio/speech and the Playground.';

  @override
  String get extSubnauticaVoiceEmptyUser =>
      'No voices are installed on this server yet. Ask your admin to install one.';

  @override
  String get navExtensions => 'Extensions';

  @override
  String get extensionsTitle => 'Extensions';

  @override
  String get extensionsDescription =>
      'Extra features you turn on when you need them. Everything about one is set up right here, so the rest of NeoRouter stays simple.';

  @override
  String get extensionsAdminHint =>
      'As an admin you also decide, in each extension, who on this server may use it.';

  @override
  String get extensionsEmptyTitle => 'No extensions here';

  @override
  String get extensionsEmptyMessage =>
      'This server offers no extensions right now. Ask your admin if you are missing one.';

  @override
  String get extensionCategoryRequests => 'Your requests';

  @override
  String get extensionCategoryServices => 'Features';

  @override
  String get extensionCategoryLocalModels => 'Local models';

  @override
  String get extensionOn => 'On';

  @override
  String get extensionTurnOn => 'Turn on';

  @override
  String get extensionTurnOff => 'Turn off';

  @override
  String extensionTurnOffTitle(String name) {
    return 'Turn off $name?';
  }

  @override
  String get extensionTurnOffMessage =>
      'It stops working for your account and its API key access pauses. Nothing is deleted: when you turn it on again, everything is back as it was.';

  @override
  String extensionAvailabilityOffTitle(String name) {
    return 'Turn off $name for everyone?';
  }

  @override
  String get extensionAvailabilityOffMessage =>
      'Nobody on this server can use it any more, and it disappears for everyone but admins. What people set up stays stored and comes back if you allow it again.';

  @override
  String get extensionAvailabilityOffConfirm => 'Turn off for everyone';

  @override
  String get extensionGone => 'This extension is no longer available.';

  @override
  String get extensionScopePersonal => 'For you';

  @override
  String get extensionScopeServer => 'For everyone on this server';

  @override
  String get extensionForYou => 'For you';

  @override
  String extensionForSpace(String name) {
    return 'For $name';
  }

  @override
  String get extensionForEveryone => 'For everyone on this server';

  @override
  String get extensionOnlyAdminsSee => 'Only admins see this';

  @override
  String get extensionTurnOnHint =>
      'It is only turned on for your account. You set it up here, and you can turn it off again at any time.';

  @override
  String get extensionOwnerTurnsOn =>
      'This extension is off here. Only the owner of this space can turn it on.';

  @override
  String get extensionOnForYou => 'Turned on for your account';

  @override
  String get extensionPauseHint =>
      'Turning it off pauses it. Your settings and the access of your API keys stay stored.';

  @override
  String get extensionUnavailableForYou =>
      'It is turned off on this server right now. Allow it below under \"For everyone on this server\" to use it.';

  @override
  String get extensionWhoMayUse => 'Who may use it';

  @override
  String get extensionAvailabilityEveryone => 'Everyone';

  @override
  String get extensionAvailabilityAdmins => 'Only admins';

  @override
  String get extensionAvailabilityOff => 'Nobody';

  @override
  String get extensionAvailabilityEveryoneShort => 'Allowed for everyone';

  @override
  String get extensionAvailabilityAdminsShort => 'Only for admins';

  @override
  String get extensionAvailabilityOffShort => 'Off for everyone';

  @override
  String get extensionAvailabilityEveryoneHint =>
      'Everyone on this server sees it and can turn it on for their own account.';

  @override
  String get extensionAvailabilityEveryoneServerHint =>
      'Everyone on this server can use it.';

  @override
  String get extensionAvailabilityAdminsHint =>
      'Only admins see it and can use it. For everyone else it does not exist.';

  @override
  String get extensionAvailabilityOffHint =>
      'Nobody can use it, and only admins see it here. What people set up stays stored.';

  @override
  String get extensionServerTurnOnHint =>
      'It is turned off for your account. Turn it on to use what your admin set up.';

  @override
  String get extensionServerUseForYou => 'Use for your account';

  @override
  String get extensionServerPauseHint =>
      'Turned off, your requests no longer use it. Nothing changes for anyone else.';

  @override
  String get modelSharedByAdmin => 'shared by your admin';

  @override
  String get adminExtensionsTitle => 'Extensions';

  @override
  String get adminExtensionsHint =>
      'Who may use an extension is set in the extension itself, on the Extensions page.';

  @override
  String get adminExtensionsOpen => 'Open Extensions';

  @override
  String get mailTest => 'Test connection';

  @override
  String get mailTestOk => 'Receiving and sending both work.';

  @override
  String get mailRemove => 'Remove mailbox';

  @override
  String mailRemoveConfirm(String email) {
    return 'Remove $email? Keys that use it lose access. Nothing in the mailbox itself is deleted.';
  }

  @override
  String mailTestReceiveFailed(String error) {
    return 'Receiving failed: $error';
  }

  @override
  String mailTestSendFailed(String error) {
    return 'Sending failed: $error';
  }

  @override
  String get mailStatusOk => 'Connected';

  @override
  String get mailStatusFailing => 'Not working';

  @override
  String get mailStatusUnchecked => 'Not checked yet';

  @override
  String get mailEmailInvalid => 'Enter the mailbox\'s email address.';

  @override
  String get mailPasswordRequired => 'Enter the password or app password.';

  @override
  String get mailServersRequired =>
      'Enter the incoming and outgoing servers under Advanced.';

  @override
  String mailAdded(String email) {
    return '$email was added.';
  }

  @override
  String get mailFormSubtitle => 'IMAP for reading, SMTP for sending.';

  @override
  String get mailEmail => 'Email address';

  @override
  String get mailProvider => 'Provider';

  @override
  String get mailProviderOther => 'Other (enter servers)';

  @override
  String get mailPassword => 'Password';

  @override
  String get mailPasswordKeep => 'Password (leave empty to keep it)';

  @override
  String mailAppPasswordHint(String provider) {
    return '$provider needs an app password, not your normal one.';
  }

  @override
  String get mailAppPasswordLink => 'How to get one';

  @override
  String get mailDisplayName => 'Your name';

  @override
  String get mailDisplayNameHint => 'Shown to people you send mail to.';

  @override
  String get mailName => 'Name in NeoRouter';

  @override
  String get mailIncoming => 'Incoming mail (IMAP)';

  @override
  String get mailOutgoing => 'Outgoing mail (SMTP)';

  @override
  String get mailUsername => 'Username';

  @override
  String get mailSmtpUsername => 'Username for sending';

  @override
  String get mailSmtpUsernameHint => 'Only if it differs from the one above.';

  @override
  String get mailFoldersHint =>
      'Folders are found on their own. Set them only if the wrong ones are used.';

  @override
  String get mailSentFolder => 'Sent';

  @override
  String get mailDraftsFolder => 'Drafts';

  @override
  String get mailTrashFolder => 'Trash';

  @override
  String get mailServer => 'Server';

  @override
  String get mailPort => 'Port';

  @override
  String get mailSecurity => 'Security';

  @override
  String get mailSecurityTls => 'SSL/TLS';

  @override
  String get mailSecurityStartTls => 'STARTTLS';

  @override
  String get mailSecurityNone => 'None';

  @override
  String get mailReceiving => 'Receiving';

  @override
  String get mailSending => 'Sending';

  @override
  String mailTestHalfOk(String part) {
    return '$part works.';
  }

  @override
  String mailTestHalfFailed(String part, String error) {
    return '$part failed: $error';
  }

  @override
  String get mailPermRead => 'Read';

  @override
  String get mailPermSend => 'Send';

  @override
  String get mailPermOrganize => 'Organize';

  @override
  String get mailPermDelete => 'Delete';

  @override
  String get mailKeySection => 'Email access';

  @override
  String get mailKeyNone => 'None';

  @override
  String get mailKeyAll => 'All mailboxes';

  @override
  String get mailKeySome => 'Only some';

  @override
  String get mailKeyNoneHint => 'This key can\'t reach any mailbox.';

  @override
  String get mailKeyPermissionsHint =>
      'Read lists, searches and opens mail. Send sends and replies. Organize marks, moves and saves drafts. Delete moves mail to Trash or removes it.';

  @override
  String get mailKeyNoMailboxes =>
      'Add a mailbox under Email to let keys read and send mail.';

  @override
  String get privacyScore => 'Privacy score';

  @override
  String get privacyUnknown => 'Unknown';

  @override
  String get privacyBreakdownTitle => 'Privacy classification';

  @override
  String get privacyGateLocal => 'Runs locally';

  @override
  String get privacyGateTraining => 'Training on prompts';

  @override
  String get privacyGateNoTraining => 'Does not train';

  @override
  String get privacyGateMayTrain => 'May train on prompts';

  @override
  String get privacyGateRetention => 'Data retention';

  @override
  String get privacyRetentionZero => 'Zero data retention (ZDR)';

  @override
  String get privacyRetentionSafety => 'Safety retention only (abuse)';

  @override
  String get privacyRetentionBounded => 'Bounded retention';

  @override
  String privacyRetentionDays(String days) {
    return 'Retained up to $days days';
  }

  @override
  String get privacyRetentionUnknown => 'Unknown retention period';

  @override
  String get privacyGateRoute => 'Routing path';

  @override
  String get privacyRouteDirect => 'Direct to provider';

  @override
  String get privacyRouteIntermediary => 'Via aggregator or relay';

  @override
  String get privacyGateCompliance => 'Compliance';

  @override
  String get privacyGateSource => 'Source';

  @override
  String get privacySourceLocal => 'Local runtime';

  @override
  String get privacySourceManual => 'Manual model override';

  @override
  String get privacySourceAccountOverride => 'Provider setting';

  @override
  String get privacySourceOpenRouterZdr => 'OpenRouter ZDR API';

  @override
  String get privacySourceProviderPolicy => 'Provider policy';

  @override
  String get privacySourcePool => 'Pool partner';

  @override
  String get privacySourceUnknown => 'Unverified';

  @override
  String get privacyModelLabel => 'Privacy model';

  @override
  String get privacyModelAuto => 'Auto (provider default)';

  @override
  String get privacyModelLocal => 'Local / Self-hosted (10/10)';

  @override
  String get privacyModelZdr => 'Zero Data Retention (8–9/10)';

  @override
  String get privacyModelBounded => 'No training, bounded retention (5–6/10)';

  @override
  String get privacyModelNoTraining =>
      'No training, unknown retention (3–4/10)';

  @override
  String get privacyModelTrains => 'May train on prompts (0/10)';

  @override
  String get privacyModelUnknown => 'Unknown / Unverified (—)';

  @override
  String get privacyScoreOverride => 'Privacy score override (0–10)';

  @override
  String get keyMinPrivacyTitle => 'Minimum privacy score';

  @override
  String get keyMinPrivacyAny => 'Any (no minimum)';

  @override
  String keyMinPrivacyBadge(String score) {
    return 'Privacy ≥ $score/10';
  }

  @override
  String get reasonBelowMinPrivacy => 'Below key minimum privacy score';

  @override
  String get censorshipTitle => 'Censorship';

  @override
  String get censorshipStrict => 'Strict';

  @override
  String get censorshipStandard => 'Standard';

  @override
  String get censorshipRelaxed => 'Relaxed';

  @override
  String get censorshipUncensored => 'Uncensored';

  @override
  String censorshipGuess(String level) {
    return '$level (a guess: nothing rated this model)';
  }

  @override
  String censorshipFromName(String level) {
    return '$level (from the model name)';
  }

  @override
  String censorshipFromListing(String level) {
    return '$level (from the provider)';
  }

  @override
  String censorshipFromManual(String level) {
    return '$level (set by you)';
  }

  @override
  String get censorshipOverride => 'Censorship';

  @override
  String get censorshipOverrideAuto => 'Automatic';

  @override
  String get keyCensorshipMin => 'Censorship at least';

  @override
  String get keyCensorshipMax => 'Censorship at most';

  @override
  String get keyCensorshipAny => 'Any';

  @override
  String get keyCensorshipHint =>
      'Strict models refuse the most, uncensored ones almost nothing. Models nobody rated count as standard.';

  @override
  String get reasonCensorship => 'Outside the key\'s censorship range';

  @override
  String get privacyViewPolicy => 'View privacy policy';

  @override
  String get privacyTapForDetails => 'Tap for breakdown';

  @override
  String get privacyModelCustomHint =>
      'Custom endpoints default to Unknown (0/10) until you pick their privacy model.';

  @override
  String get keyMinPrivacyHintBasic =>
      'Blocks models that train on prompts or have an unknown policy.';

  @override
  String get keyMinPrivacyHintNoTrain =>
      'Blocks training/unknown models and enforces OpenRouter no-data-collection.';

  @override
  String get keyMinPrivacyHintZdr =>
      'Requires Zero Data Retention (ZDR) or equivalent. Enforces OpenRouter ZDR.';

  @override
  String get keyMinPrivacyHintLocal =>
      'Allows only local / self-hosted models (10/10).';

  @override
  String get privacyPerModel => 'Per model';

  @override
  String get privacySourceProviderApi => 'Provider API';

  @override
  String get privacySourcePerModel => 'Varies per model';

  @override
  String get privacyLabelShort => 'Privacy';

  @override
  String get privacyCensorshipLabelShort => 'Privacy | Censorship';

  @override
  String get navSandboxes => 'Sandboxes';

  @override
  String get categorySandbox => 'Sandboxes';

  @override
  String get permSandboxesManage => 'Stop sandboxes and edit rules';

  @override
  String get keySandboxesLabel => 'Sandboxes';

  @override
  String get keySandboxesHint =>
      'Let this key start cloud sandboxes, run commands and read or write files over HTTP and MCP.';

  @override
  String get sandboxesTitle => 'Sandboxes';

  @override
  String get sandboxesDescription =>
      'Route isolated cloud sandboxes across your providers with one key and automatic idle cleanup.';

  @override
  String get sandboxesConnectProvider => 'Connect provider';

  @override
  String get sandboxesEmptyTitle => 'No sandbox providers connected';

  @override
  String get sandboxesEmptyMessage =>
      'Connect Freestyle or Daytona under Providers to start routing cloud sandboxes across your allowances.';

  @override
  String get sandboxesNextLabel => 'Next sandbox runs on';

  @override
  String get sandboxesNoReadyProvider => 'No provider ready';

  @override
  String get sandboxesNoReadyProviderHint =>
      'Connected providers are disabled or out of allowance.';

  @override
  String get sandboxesActiveSlots => 'Running';

  @override
  String get sandboxesProvidersTitle => 'Providers & allowances';

  @override
  String get sandboxesRunningTitle => 'Running sandboxes';

  @override
  String get sandboxesNoneRunning => 'No sandboxes are running right now.';

  @override
  String get sandboxesRulesTitle => 'Safety rules';

  @override
  String get sandboxesPeriodMonthly => 'Resets monthly';

  @override
  String get sandboxesPeriodOneTime => 'One-time credit';

  @override
  String sandboxesLeftVcpuHours(String remaining, String total) {
    return '$remaining / $total vCPU-h left';
  }

  @override
  String sandboxesLeftCreditUsd(String remaining, String total) {
    return '$remaining / $total left';
  }

  @override
  String sandboxesLeftBalance(String remaining) {
    return '$remaining left';
  }

  @override
  String sandboxesReportedBy(String provider, String when) {
    return 'Reported by $provider, $when';
  }

  @override
  String get sandboxesEstimated => 'Estimated from the sandboxes started here';

  @override
  String sandboxesStopsInMinutes(String minutes) {
    return 'Auto-stops in ${minutes}m';
  }

  @override
  String get sandboxesStop => 'Stop';

  @override
  String get sandboxesStopped => 'Sandbox stopped.';

  @override
  String get sandboxesStopConfirmTitle => 'Stop sandbox?';

  @override
  String sandboxesStopConfirmBody(String provider) {
    return 'This stops and deletes the running sandbox on $provider. Unsaved files inside it will be lost.';
  }

  @override
  String get sandboxesIdleTimeoutLabel => 'Automatic idle cleanup';

  @override
  String get sandboxesIdleTimeoutHint =>
      'Unused sandboxes stop automatically after this much inactivity.';

  @override
  String sandboxesMinutesShort(String minutes) {
    return '$minutes min';
  }

  @override
  String get sandboxesMaxConcurrentLabel => 'Max running at once';

  @override
  String get sandboxesMaxConcurrentHint =>
      'Total active sandboxes allowed across all router keys.';

  @override
  String get sandboxesRulesSaved => 'Sandbox rules saved.';

  @override
  String get sandboxesIncreaseLimit => 'Increase limit';

  @override
  String get sandboxesDecreaseLimit => 'Decrease limit';

  @override
  String get sandboxesSmartTitle => 'Smart auto-stop';

  @override
  String get sandboxesSmartSubtitle =>
      'Learns each key’s pause cadence to stop idle sandboxes early without cutting active agents short.';

  @override
  String get sandboxesModeSmart => 'Smart (learning)';

  @override
  String get sandboxesModeFixed => 'Fixed timer';

  @override
  String get sandboxesCeilingLabel => 'Safety ceiling';

  @override
  String get sandboxesCeilingHint =>
      'Smart auto-stop never waits longer than this.';

  @override
  String sandboxesLearnedBadge(String duration) {
    return 'Learned · $duration';
  }

  @override
  String get sandboxesWarmingBadge => 'Learning cadence';

  @override
  String sandboxesSavedHours(String hours) {
    return '$hours vCPU-h saved';
  }

  @override
  String sandboxesPausesObserved(String count) {
    return '$count pauses observed';
  }

  @override
  String get sandboxesCardRequired => 'Card required';

  @override
  String get sandboxesNoCard => 'No card';

  @override
  String get galleryFilterSandboxes => 'Sandboxes';

  @override
  String get gallerySandboxAll => 'All sandboxes';

  @override
  String get gallerySandboxNoCard => 'No card';

  @override
  String get gallerySandboxPaid => 'Paid / self-hosted';

  @override
  String get keyPresetsTitle => 'Quick presets';

  @override
  String get keyPresetFreeChat => 'Free chat';

  @override
  String get keyPresetCodingAgent => 'Coding agent';

  @override
  String get keyPresetAssistant => 'Assistant';

  @override
  String get keyPresetFullAccess => 'Full access';

  @override
  String get keySectionServices => 'Services & billing';

  @override
  String get keyServiceLlm => 'LLM models';

  @override
  String get keyServiceLlmHint => 'Chat completions and embeddings.';

  @override
  String get keyServiceMedia => 'Media';

  @override
  String get keyServiceMediaHint => 'Images, speech, transcription and video.';

  @override
  String get keyServiceSearch => 'Web search';

  @override
  String get keyServiceSearchHint =>
      'Live web search results for models and agents.';

  @override
  String get keyServiceWeather => 'Weather';

  @override
  String get keyServiceWeatherHint => 'Current weather and forecasts.';

  @override
  String get keyServiceOff => 'Off';

  @override
  String get keyPickOneService => 'Turn on at least one service.';

  @override
  String get keyServiceNeedsTier =>
      'Pick at least one tier (Free, Prepaid or Paid) for every enabled service.';

  @override
  String get assistTitle => 'Assistant';

  @override
  String get assistSubtitle => '/ neorouter';

  @override
  String get assistMorning => 'Good morning';

  @override
  String get assistAfternoon => 'Good afternoon';

  @override
  String get assistEvening => 'Good evening';

  @override
  String get assistIntro =>
      'Ask about NeoRouter or your setup. I can also set things up for you: every change waits for your OK.';

  @override
  String get assistPlaceholder => 'Ask or tell me what to set up…';

  @override
  String get assistStatus => 'auto:smart · changes need your OK';

  @override
  String get assistSendHint => '↵ to send';

  @override
  String get assistOpen => 'Assistant';

  @override
  String get assistNewChat => 'New chat';

  @override
  String get assistThinking => 'Thinking…';

  @override
  String assistSteps(String count) {
    return '$count steps';
  }

  @override
  String get assistWaiting => 'Waiting for your OK:';

  @override
  String get assistAllow => 'Allow once';

  @override
  String get assistNotNow => 'Not now';

  @override
  String get assistCopied => 'Copied';

  @override
  String get assistFailed => 'Something went wrong. Please try again.';

  @override
  String get assistMessage => 'Message';

  @override
  String get assistSend => 'Send';

  @override
  String get assistShownOnce =>
      'Shown once and no longer visible. Create a new key if you lost it.';

  @override
  String get assistStepDone => 'Done';

  @override
  String get assistStepRunning => 'Running';

  @override
  String get assistStepFailed => 'Failed';

  @override
  String get assistStepNeedsOk => 'Needs OK';

  @override
  String get assistApproved => 'Approved';

  @override
  String get assistDeclined => 'Declined';

  @override
  String get assistStopped => 'Stopped.';

  @override
  String get assistLimit =>
      'That took too many steps. Ask again in smaller parts.';

  @override
  String get keyAssistant => 'Used by the assistant';

  @override
  String get assistStartProvider => 'Which providers should I add?';

  @override
  String get assistStartProviderHint =>
      'Free, private or fast: based on what you have';

  @override
  String get assistStartKey => 'Make a key for an app';

  @override
  String get assistStartKeyHint => 'Cursor, Open WebUI, your scripts';

  @override
  String get assistStartBest => 'Which models work best for me?';

  @override
  String get assistStartBestHint => 'From your own usage data';

  @override
  String get assistStartFailed => 'Why did requests fail?';

  @override
  String get assistStartFailedHint => 'Errors grouped by cause';

  @override
  String get festiveThemesTitle => 'Festive themes';

  @override
  String get festiveThemesHint =>
      'Show subtle seasonal effects during holidays and winter.';

  @override
  String get navServices => 'Services';

  @override
  String get serviceModelsHint => 'Chat, images, speech, video and embeddings';

  @override
  String get serviceSearchHint => 'Finds current pages for you and your models';

  @override
  String get serviceWeatherHint =>
      'Current weather and forecasts for any place';

  @override
  String get serviceFilterHint => 'Search…';

  @override
  String get modelsTabAll => 'All models';

  @override
  String get connectionsAddAnother => 'Add another';

  @override
  String get connectionsSeeAll => 'See all providers';

  @override
  String connectionsConnectNamed(String name) {
    return 'Connect $name';
  }

  @override
  String get connectionsNoneHere => 'Nothing connected here yet.';

  @override
  String get keyUseTitle => 'What this key may use';

  @override
  String get keyCostTitle => 'What it may cost';

  @override
  String get keyCostHint =>
      'Counts for everything this key uses, not only models.';

  @override
  String get extShieldSummary =>
      'Hides private data such as email addresses, card numbers and passwords before a request leaves your server.';

  @override
  String get extCompressionSummary =>
      'Makes prompts smaller before they are sent, so requests use fewer tokens.';

  @override
  String get extWeatherSummary =>
      'Current weather and forecasts for your API keys and the Playground.';

  @override
  String get extWeatherConnect => 'Weather services';

  @override
  String get extWeatherConnectHint =>
      'Connect one to get answers. Open-Meteo needs no key.';

  @override
  String get extBenchmarksSummary =>
      'Measured model performance, with two models side by side.';

  @override
  String get extBenchmarksOpen => 'Open Benchmarks';

  @override
  String get extPrivacyFilterSummary =>
      'Finds names, addresses and account numbers on this server, so the privacy shield can hide them too.';

  @override
  String get extPrivacyFilterUse => 'Used by the privacy shield';

  @override
  String get extPrivacyFilterUseHint => 'Turn on AI detection there.';

  @override
  String get extSandboxesSummary =>
      'Route isolated cloud sandboxes across your providers over HTTP and MCP with Smart Auto-Stop.';

  @override
  String get extSandboxesOpen => 'Open Sandboxes';

  @override
  String extSandboxesRunning(String count) {
    return '$count running';
  }

  @override
  String get capSandbox => 'Sandboxes';

  @override
  String get capSandboxHint =>
      'Start a cloud sandbox as one of your keys, run shell commands and inspect files.';

  @override
  String get pgSandboxStart => 'Start sandbox';

  @override
  String get pgSandboxStarting => 'Starting…';

  @override
  String get pgSandboxProviderAuto => 'Auto (best allowance)';

  @override
  String get pgSandboxNoAccessTitle => 'This key cannot use sandboxes';

  @override
  String get pgSandboxNoAccessMessage =>
      'Turn on Sandboxes for this key under API keys, or pick another key above.';

  @override
  String get pgSandboxCommandHint => 'Run a shell command (e.g. uname -a)…';

  @override
  String get pgSandboxRun => 'Run';

  @override
  String get pgSandboxTerminal => 'Terminal';

  @override
  String get pgSandboxFiles => 'Files';

  @override
  String get pgSandboxFilePath => 'File path';

  @override
  String get pgSandboxFileContent => 'File contents';

  @override
  String get pgSandboxRead => 'Read';

  @override
  String get pgSandboxWrite => 'Write';

  @override
  String pgSandboxFileWritten(String path) {
    return 'Saved $path';
  }

  @override
  String get pgSandboxEmptyOutput => '(no output)';

  @override
  String pgSandboxStarted(String provider) {
    return 'Sandbox ready on $provider';
  }

  @override
  String get pgSandboxClear => 'Clear';
}
