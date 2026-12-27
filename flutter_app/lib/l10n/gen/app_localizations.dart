import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:material_ui/material_ui.dart' show GlobalMaterialLocalizations;
import 'package:intl/intl.dart' as intl;

import 'app_localizations_de.dart';
import 'app_localizations_en.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of AppL10n
/// returned by `AppL10n.of(context)`.
///
/// Applications need to include `AppL10n.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'gen/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: AppL10n.localizationsDelegates,
///   supportedLocales: AppL10n.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the AppL10n.supportedLocales
/// property.
abstract class AppL10n {
  AppL10n(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static AppL10n of(BuildContext context) {
    return Localizations.of<AppL10n>(context, AppL10n)!;
  }

  static const LocalizationsDelegate<AppL10n> delegate = _AppL10nDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegates.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        ...GlobalMaterialLocalizations.delegates,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('de'),
    Locale('en'),
  ];

  /// No description provided for @appName.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter'**
  String get appName;

  /// No description provided for @brandTagline.
  ///
  /// In en, this message translates to:
  /// **'AI ROUTER'**
  String get brandTagline;

  /// No description provided for @cancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get cancel;

  /// No description provided for @save.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get save;

  /// No description provided for @delete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get delete;

  /// No description provided for @close.
  ///
  /// In en, this message translates to:
  /// **'Close'**
  String get close;

  /// No description provided for @create.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get create;

  /// No description provided for @edit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get edit;

  /// No description provided for @retry.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get retry;

  /// No description provided for @refresh.
  ///
  /// In en, this message translates to:
  /// **'Refresh'**
  String get refresh;

  /// No description provided for @copy.
  ///
  /// In en, this message translates to:
  /// **'Copy'**
  String get copy;

  /// No description provided for @copied.
  ///
  /// In en, this message translates to:
  /// **'Copied to clipboard.'**
  String get copied;

  /// No description provided for @saved.
  ///
  /// In en, this message translates to:
  /// **'Saved.'**
  String get saved;

  /// No description provided for @enabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get enabled;

  /// No description provided for @disabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get disabled;

  /// No description provided for @never.
  ///
  /// In en, this message translates to:
  /// **'never'**
  String get never;

  /// No description provided for @unlimited.
  ///
  /// In en, this message translates to:
  /// **'Unlimited'**
  String get unlimited;

  /// No description provided for @search.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get search;

  /// No description provided for @free.
  ///
  /// In en, this message translates to:
  /// **'Free'**
  String get free;

  /// No description provided for @paid.
  ///
  /// In en, this message translates to:
  /// **'Paid'**
  String get paid;

  /// No description provided for @unknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get unknown;

  /// No description provided for @logout.
  ///
  /// In en, this message translates to:
  /// **'Sign out'**
  String get logout;

  /// No description provided for @serverUnreachable.
  ///
  /// In en, this message translates to:
  /// **'The server could not be reached.'**
  String get serverUnreachable;

  /// No description provided for @groupOverview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get groupOverview;

  /// No description provided for @groupSetup.
  ///
  /// In en, this message translates to:
  /// **'Setup'**
  String get groupSetup;

  /// No description provided for @groupRouting.
  ///
  /// In en, this message translates to:
  /// **'Routing'**
  String get groupRouting;

  /// No description provided for @navDashboard.
  ///
  /// In en, this message translates to:
  /// **'Dashboard'**
  String get navDashboard;

  /// No description provided for @navProviders.
  ///
  /// In en, this message translates to:
  /// **'Connections'**
  String get navProviders;

  /// No description provided for @navModels.
  ///
  /// In en, this message translates to:
  /// **'Models'**
  String get navModels;

  /// No description provided for @navKeys.
  ///
  /// In en, this message translates to:
  /// **'API keys'**
  String get navKeys;

  /// No description provided for @navRouting.
  ///
  /// In en, this message translates to:
  /// **'Smart routing'**
  String get navRouting;

  /// No description provided for @navQuotas.
  ///
  /// In en, this message translates to:
  /// **'Free quotas'**
  String get navQuotas;

  /// No description provided for @navLogs.
  ///
  /// In en, this message translates to:
  /// **'Request log'**
  String get navLogs;

  /// No description provided for @navPlayground.
  ///
  /// In en, this message translates to:
  /// **'Playground'**
  String get navPlayground;

  /// No description provided for @navSettings.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get navSettings;

  /// No description provided for @authWelcome.
  ///
  /// In en, this message translates to:
  /// **'Welcome back'**
  String get authWelcome;

  /// No description provided for @authCreate.
  ///
  /// In en, this message translates to:
  /// **'Create your account'**
  String get authCreate;

  /// No description provided for @authBootstrapTitle.
  ///
  /// In en, this message translates to:
  /// **'Set up NeoRouter'**
  String get authBootstrapTitle;

  /// No description provided for @authLoginSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Sign in to continue.'**
  String get authLoginSubtitle;

  /// No description provided for @authRegisterSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Self-hosted. Your provider keys stay on your server.'**
  String get authRegisterSubtitle;

  /// No description provided for @authBootstrapSubtitle.
  ///
  /// In en, this message translates to:
  /// **'The first account becomes the administrator.'**
  String get authBootstrapSubtitle;

  /// No description provided for @username.
  ///
  /// In en, this message translates to:
  /// **'Username'**
  String get username;

  /// No description provided for @usernameOrEmail.
  ///
  /// In en, this message translates to:
  /// **'Username or email'**
  String get usernameOrEmail;

  /// No description provided for @email.
  ///
  /// In en, this message translates to:
  /// **'Email'**
  String get email;

  /// No description provided for @password.
  ///
  /// In en, this message translates to:
  /// **'Password'**
  String get password;

  /// No description provided for @confirmPassword.
  ///
  /// In en, this message translates to:
  /// **'Confirm password'**
  String get confirmPassword;

  /// No description provided for @signIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in'**
  String get signIn;

  /// No description provided for @createAccount.
  ///
  /// In en, this message translates to:
  /// **'Create account'**
  String get createAccount;

  /// No description provided for @toRegister.
  ///
  /// In en, this message translates to:
  /// **'Don\'t have an account? Register'**
  String get toRegister;

  /// No description provided for @toLogin.
  ///
  /// In en, this message translates to:
  /// **'Already have an account? Sign in'**
  String get toLogin;

  /// No description provided for @forgotPassword.
  ///
  /// In en, this message translates to:
  /// **'Forgot password?'**
  String get forgotPassword;

  /// No description provided for @forgotPasswordTitle.
  ///
  /// In en, this message translates to:
  /// **'Reset password'**
  String get forgotPasswordTitle;

  /// No description provided for @forgotPasswordDescription.
  ///
  /// In en, this message translates to:
  /// **'Enter your username or email. If the account exists, we send it a link to set a new password.'**
  String get forgotPasswordDescription;

  /// No description provided for @forgotPasswordMissing.
  ///
  /// In en, this message translates to:
  /// **'Enter your username or email.'**
  String get forgotPasswordMissing;

  /// No description provided for @forgotPasswordSubmit.
  ///
  /// In en, this message translates to:
  /// **'Send link'**
  String get forgotPasswordSubmit;

  /// No description provided for @forgotPasswordSent.
  ///
  /// In en, this message translates to:
  /// **'If the account exists, a reset link is on its way.'**
  String get forgotPasswordSent;

  /// No description provided for @showPassword.
  ///
  /// In en, this message translates to:
  /// **'Show password'**
  String get showPassword;

  /// No description provided for @hidePassword.
  ///
  /// In en, this message translates to:
  /// **'Hide password'**
  String get hidePassword;

  /// No description provided for @passwordRules.
  ///
  /// In en, this message translates to:
  /// **'At least 12 characters. Avoid your name or email, common words and sequences like 1234.'**
  String get passwordRules;

  /// No description provided for @passkeySignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in with a security key'**
  String get passkeySignIn;

  /// No description provided for @passkeysTitle.
  ///
  /// In en, this message translates to:
  /// **'Security keys'**
  String get passkeysTitle;

  /// No description provided for @passkeysHint.
  ///
  /// In en, this message translates to:
  /// **'Sign in with your fingerprint, face or a security key instead of your password.'**
  String get passkeysHint;

  /// No description provided for @passkeysUnsupported.
  ///
  /// In en, this message translates to:
  /// **'Adding a security key needs a browser that supports it, over HTTPS or on localhost.'**
  String get passkeysUnsupported;

  /// No description provided for @passkeyAdd.
  ///
  /// In en, this message translates to:
  /// **'Add security key'**
  String get passkeyAdd;

  /// No description provided for @passkeyName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get passkeyName;

  /// No description provided for @passkeyRename.
  ///
  /// In en, this message translates to:
  /// **'Rename'**
  String get passkeyRename;

  /// No description provided for @passkeyRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete security key'**
  String get passkeyRemoveTitle;

  /// No description provided for @passkeyRemoveConfirm.
  ///
  /// In en, this message translates to:
  /// **'“{name}” can no longer be used to sign in.'**
  String passkeyRemoveConfirm(String name);

  /// No description provided for @passkeyNeverUsed.
  ///
  /// In en, this message translates to:
  /// **'Not used yet'**
  String get passkeyNeverUsed;

  /// No description provided for @passkeyLastUsed.
  ///
  /// In en, this message translates to:
  /// **'Last used {date}'**
  String passkeyLastUsed(String date);

  /// No description provided for @qrSignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in with your phone'**
  String get qrSignIn;

  /// No description provided for @qrSignInHint.
  ///
  /// In en, this message translates to:
  /// **'Scan with a phone that is signed in to this NeoRouter, then approve there.'**
  String get qrSignInHint;

  /// No description provided for @qrSignInScanned.
  ///
  /// In en, this message translates to:
  /// **'Scanned. Confirm on {device}.'**
  String qrSignInScanned(String device);

  /// No description provided for @qrSignInDeclined.
  ///
  /// In en, this message translates to:
  /// **'The sign-in was declined.'**
  String get qrSignInDeclined;

  /// No description provided for @qrSignInNewCode.
  ///
  /// In en, this message translates to:
  /// **'New code'**
  String get qrSignInNewCode;

  /// No description provided for @qrShowCode.
  ///
  /// In en, this message translates to:
  /// **'Show the code'**
  String get qrShowCode;

  /// No description provided for @qrWaitingForCode.
  ///
  /// In en, this message translates to:
  /// **'Getting a code…'**
  String get qrWaitingForCode;

  /// No description provided for @qrRefreshesIn.
  ///
  /// In en, this message translates to:
  /// **'New code in {seconds} s'**
  String qrRefreshesIn(String seconds);

  /// No description provided for @orUsePassword.
  ///
  /// In en, this message translates to:
  /// **'or use your password'**
  String get orUsePassword;

  /// No description provided for @qrApproveTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign in this device?'**
  String get qrApproveTitle;

  /// No description provided for @qrApproveWarning.
  ///
  /// In en, this message translates to:
  /// **'It gets full access to your account “{username}”. Only approve if you started this yourself.'**
  String qrApproveWarning(String username);

  /// No description provided for @qrApproveAction.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get qrApproveAction;

  /// No description provided for @qrApproveDone.
  ///
  /// In en, this message translates to:
  /// **'Approved. The other device is signing in.'**
  String get qrApproveDone;

  /// No description provided for @qrApproveDeclined.
  ///
  /// In en, this message translates to:
  /// **'Declined. Nothing was signed in.'**
  String get qrApproveDeclined;

  /// No description provided for @logoutAll.
  ///
  /// In en, this message translates to:
  /// **'Sign out everywhere'**
  String get logoutAll;

  /// No description provided for @logoutAllHint.
  ///
  /// In en, this message translates to:
  /// **'Ends every session of your account, including this one.'**
  String get logoutAllHint;

  /// No description provided for @passwordsDontMatch.
  ///
  /// In en, this message translates to:
  /// **'Passwords do not match.'**
  String get passwordsDontMatch;

  /// No description provided for @passwordTooShort.
  ///
  /// In en, this message translates to:
  /// **'Use a password with at least 12 characters.'**
  String get passwordTooShort;

  /// No description provided for @registrationClosed.
  ///
  /// In en, this message translates to:
  /// **'Registration is closed. Ask an administrator to open it.'**
  String get registrationClosed;

  /// No description provided for @dashboardEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get dashboardEyebrow;

  /// No description provided for @dashboardTitle.
  ///
  /// In en, this message translates to:
  /// **'Dashboard'**
  String get dashboardTitle;

  /// No description provided for @dashboardDescription.
  ///
  /// In en, this message translates to:
  /// **'Traffic, cost and health across every provider you connected.'**
  String get dashboardDescription;

  /// No description provided for @range24h.
  ///
  /// In en, this message translates to:
  /// **'24 h'**
  String get range24h;

  /// No description provided for @range7d.
  ///
  /// In en, this message translates to:
  /// **'7 days'**
  String get range7d;

  /// No description provided for @range30d.
  ///
  /// In en, this message translates to:
  /// **'30 days'**
  String get range30d;

  /// No description provided for @statRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests today'**
  String get statRequests;

  /// No description provided for @topModels.
  ///
  /// In en, this message translates to:
  /// **'Top models'**
  String get topModels;

  /// No description provided for @requestsShort.
  ///
  /// In en, this message translates to:
  /// **'{count} req.'**
  String requestsShort(String count);

  /// No description provided for @trafficTitle.
  ///
  /// In en, this message translates to:
  /// **'Traffic'**
  String get trafficTitle;

  /// No description provided for @errorsTitle.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get errorsTitle;

  /// No description provided for @noTrafficTitle.
  ///
  /// In en, this message translates to:
  /// **'Nothing here yet'**
  String get noTrafficTitle;

  /// No description provided for @noTrafficMessage.
  ///
  /// In en, this message translates to:
  /// **'Once your apps send requests, you will see how much, how fast and which models answered.'**
  String get noTrafficMessage;

  /// No description provided for @endpointTitle.
  ///
  /// In en, this message translates to:
  /// **'Your endpoint'**
  String get endpointTitle;

  /// No description provided for @endpointHint.
  ///
  /// In en, this message translates to:
  /// **'OpenAI-, Anthropic- and Responses-compatible. Authenticate with a router key.'**
  String get endpointHint;

  /// No description provided for @quickStartTitle.
  ///
  /// In en, this message translates to:
  /// **'Get started'**
  String get quickStartTitle;

  /// No description provided for @quickStartProviders.
  ///
  /// In en, this message translates to:
  /// **'Add a provider – the key is checked and all models are imported.'**
  String get quickStartProviders;

  /// No description provided for @quickStartKeys.
  ///
  /// In en, this message translates to:
  /// **'Create a router key with a budget or free-only mode.'**
  String get quickStartKeys;

  /// No description provided for @quickStartUse.
  ///
  /// In en, this message translates to:
  /// **'Use model \"auto\" or \"provider/model\" from any OpenAI or Anthropic SDK.'**
  String get quickStartUse;

  /// No description provided for @homeAllGood.
  ///
  /// In en, this message translates to:
  /// **'Everything is routing smoothly'**
  String get homeAllGood;

  /// No description provided for @homeNeedsAttention.
  ///
  /// In en, this message translates to:
  /// **'A provider needs your attention'**
  String get homeNeedsAttention;

  /// No description provided for @homeHealthyOf.
  ///
  /// In en, this message translates to:
  /// **'{healthy} of {total} providers healthy'**
  String homeHealthyOf(String healthy, String total);

  /// No description provided for @homeOpenPlayground.
  ///
  /// In en, this message translates to:
  /// **'Open Playground'**
  String get homeOpenPlayground;

  /// No description provided for @homeProblemHint.
  ///
  /// In en, this message translates to:
  /// **'Requests skip it until this is fixed.'**
  String get homeProblemHint;

  /// No description provided for @homeFix.
  ///
  /// In en, this message translates to:
  /// **'Fix'**
  String get homeFix;

  /// No description provided for @homeAttentionTitle.
  ///
  /// In en, this message translates to:
  /// **'Needs your attention'**
  String get homeAttentionTitle;

  /// No description provided for @homeAttentionHint.
  ///
  /// In en, this message translates to:
  /// **'These connections are giving trouble. Requests use the others meanwhile.'**
  String get homeAttentionHint;

  /// No description provided for @homeAttentionOpen.
  ///
  /// In en, this message translates to:
  /// **'Go to connections'**
  String get homeAttentionOpen;

  /// No description provided for @homeConnectTitle.
  ///
  /// In en, this message translates to:
  /// **'Connect your app'**
  String get homeConnectTitle;

  /// No description provided for @homeConnectHint.
  ///
  /// In en, this message translates to:
  /// **'Works with any OpenAI or Anthropic SDK. Ask for \"auto\" and NeoRouter picks the model.'**
  String get homeConnectHint;

  /// No description provided for @homeKeyHint.
  ///
  /// In en, this message translates to:
  /// **'Use a router key, e.g. {name} ({prefix}…).'**
  String homeKeyHint(String name, String prefix);

  /// No description provided for @homeManage.
  ///
  /// In en, this message translates to:
  /// **'Manage'**
  String get homeManage;

  /// No description provided for @homeRecent.
  ///
  /// In en, this message translates to:
  /// **'Recent requests'**
  String get homeRecent;

  /// No description provided for @homeAllActivity.
  ///
  /// In en, this message translates to:
  /// **'All activity'**
  String get homeAllActivity;

  /// No description provided for @homeNoRequests.
  ///
  /// In en, this message translates to:
  /// **'No requests yet. Send your first message in the Playground.'**
  String get homeNoRequests;

  /// No description provided for @homeQuotaLeft.
  ///
  /// In en, this message translates to:
  /// **'{percent} % quota left'**
  String homeQuotaLeft(String percent);

  /// No description provided for @homeResetsIn.
  ///
  /// In en, this message translates to:
  /// **'resets in {time}'**
  String homeResetsIn(String time);

  /// No description provided for @homeOk.
  ///
  /// In en, this message translates to:
  /// **'OK'**
  String get homeOk;

  /// No description provided for @homeRetried.
  ///
  /// In en, this message translates to:
  /// **'Retried'**
  String get homeRetried;

  /// No description provided for @providersEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Setup'**
  String get providersEyebrow;

  /// No description provided for @providersTitle.
  ///
  /// In en, this message translates to:
  /// **'Connections'**
  String get providersTitle;

  /// No description provided for @providersDescription.
  ///
  /// In en, this message translates to:
  /// **'Connect a provider once. NeoRouter checks the key, stores it encrypted and uses it for everything the provider offers.'**
  String get providersDescription;

  /// No description provided for @addProvider.
  ///
  /// In en, this message translates to:
  /// **'Add connection'**
  String get addProvider;

  /// No description provided for @chooseProvider.
  ///
  /// In en, this message translates to:
  /// **'Add a connection'**
  String get chooseProvider;

  /// No description provided for @searchProviders.
  ///
  /// In en, this message translates to:
  /// **'Search providers…'**
  String get searchProviders;

  /// No description provided for @categoryFree.
  ///
  /// In en, this message translates to:
  /// **'Free to start'**
  String get categoryFree;

  /// No description provided for @categoryAggregator.
  ///
  /// In en, this message translates to:
  /// **'Aggregators'**
  String get categoryAggregator;

  /// No description provided for @categoryPaid.
  ///
  /// In en, this message translates to:
  /// **'Paid APIs'**
  String get categoryPaid;

  /// No description provided for @categoryLocal.
  ///
  /// In en, this message translates to:
  /// **'Local'**
  String get categoryLocal;

  /// No description provided for @categoryCustom.
  ///
  /// In en, this message translates to:
  /// **'Custom'**
  String get categoryCustom;

  /// No description provided for @categorySearch.
  ///
  /// In en, this message translates to:
  /// **'Web search'**
  String get categorySearch;

  /// No description provided for @categoryPlan.
  ///
  /// In en, this message translates to:
  /// **'Subscriptions'**
  String get categoryPlan;

  /// No description provided for @kindFree.
  ///
  /// In en, this message translates to:
  /// **'Free models'**
  String get kindFree;

  /// No description provided for @kindFreeHint.
  ///
  /// In en, this message translates to:
  /// **'Never cost anything.'**
  String get kindFreeHint;

  /// No description provided for @kindPlan.
  ///
  /// In en, this message translates to:
  /// **'Prepaid plans'**
  String get kindPlan;

  /// No description provided for @kindPlanHint.
  ///
  /// In en, this message translates to:
  /// **'Use the allowance of plans you already pay for, like ChatGPT.'**
  String get kindPlanHint;

  /// No description provided for @kindPaid.
  ///
  /// In en, this message translates to:
  /// **'Paid models'**
  String get kindPaid;

  /// No description provided for @kindPaidHint.
  ///
  /// In en, this message translates to:
  /// **'Billed per use, within the spending limit below.'**
  String get kindPaidHint;

  /// No description provided for @kindFreeShort.
  ///
  /// In en, this message translates to:
  /// **'Free'**
  String get kindFreeShort;

  /// No description provided for @kindPlanShort.
  ///
  /// In en, this message translates to:
  /// **'Plans'**
  String get kindPlanShort;

  /// No description provided for @kindPaidShort.
  ///
  /// In en, this message translates to:
  /// **'Paid'**
  String get kindPaidShort;

  /// No description provided for @pickOneKind.
  ///
  /// In en, this message translates to:
  /// **'Pick at least one kind of model.'**
  String get pickOneKind;

  /// No description provided for @spendingLimitPer.
  ///
  /// In en, this message translates to:
  /// **'per'**
  String get spendingLimitPer;

  /// No description provided for @budgetFallsBack.
  ///
  /// In en, this message translates to:
  /// **'Empty means no limit. Once it is used up, the key keeps going with free models and plans.'**
  String get budgetFallsBack;

  /// No description provided for @budgetStops.
  ///
  /// In en, this message translates to:
  /// **'Empty means no limit. Once it is used up, the key stops until the reset.'**
  String get budgetStops;

  /// No description provided for @chatgptSignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in with ChatGPT'**
  String get chatgptSignIn;

  /// No description provided for @chatgptSignInAgain.
  ///
  /// In en, this message translates to:
  /// **'Sign in again'**
  String get chatgptSignInAgain;

  /// No description provided for @chatgptSignInHint.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter shows a code. Enter it on the OpenAI page with the account that has your ChatGPT plan.'**
  String get chatgptSignInHint;

  /// No description provided for @chatgptEnterCode.
  ///
  /// In en, this message translates to:
  /// **'Enter this code at OpenAI'**
  String get chatgptEnterCode;

  /// No description provided for @chatgptOpenPage.
  ///
  /// In en, this message translates to:
  /// **'Open the OpenAI page'**
  String get chatgptOpenPage;

  /// No description provided for @chatgptWaiting.
  ///
  /// In en, this message translates to:
  /// **'Waiting for you to confirm…'**
  String get chatgptWaiting;

  /// No description provided for @chatgptExpired.
  ///
  /// In en, this message translates to:
  /// **'The code expired. Start again.'**
  String get chatgptExpired;

  /// No description provided for @chatgptConnected.
  ///
  /// In en, this message translates to:
  /// **'ChatGPT connected'**
  String get chatgptConnected;

  /// No description provided for @nousSignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in with Nous Portal'**
  String get nousSignIn;

  /// No description provided for @nousSignInAgain.
  ///
  /// In en, this message translates to:
  /// **'Sign in again'**
  String get nousSignInAgain;

  /// No description provided for @nousSignInHint.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter shows a code. Enter it in Nous Portal to let it use your subscription and credits.'**
  String get nousSignInHint;

  /// No description provided for @nousEnterCode.
  ///
  /// In en, this message translates to:
  /// **'Enter this code in Nous Portal'**
  String get nousEnterCode;

  /// No description provided for @nousOpenPage.
  ///
  /// In en, this message translates to:
  /// **'Open Nous Portal'**
  String get nousOpenPage;

  /// No description provided for @nousWaiting.
  ///
  /// In en, this message translates to:
  /// **'Waiting for you to confirm…'**
  String get nousWaiting;

  /// No description provided for @nousExpired.
  ///
  /// In en, this message translates to:
  /// **'The code expired. Start again.'**
  String get nousExpired;

  /// No description provided for @nousConnected.
  ///
  /// In en, this message translates to:
  /// **'Nous Portal connected'**
  String get nousConnected;

  /// No description provided for @nousSignedInAs.
  ///
  /// In en, this message translates to:
  /// **'Signed in as {email}'**
  String nousSignedInAs(String email);

  /// No description provided for @apiKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get apiKey;

  /// No description provided for @apiKeyOptional.
  ///
  /// In en, this message translates to:
  /// **'API key (optional)'**
  String get apiKeyOptional;

  /// No description provided for @apiKeyKeep.
  ///
  /// In en, this message translates to:
  /// **'API key (leave empty to keep the current one)'**
  String get apiKeyKeep;

  /// No description provided for @secretKeep.
  ///
  /// In en, this message translates to:
  /// **'{name} (leave empty to keep the current one)'**
  String secretKeep(String name);

  /// No description provided for @baseUrl.
  ///
  /// In en, this message translates to:
  /// **'Base URL'**
  String get baseUrl;

  /// No description provided for @displayNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Display name'**
  String get displayNameLabel;

  /// No description provided for @slugLabel.
  ///
  /// In en, this message translates to:
  /// **'Name in model ids'**
  String get slugLabel;

  /// No description provided for @slugHint.
  ///
  /// In en, this message translates to:
  /// **'Models are addressed as {slug}/<model>.'**
  String slugHint(String slug);

  /// No description provided for @billingMode.
  ///
  /// In en, this message translates to:
  /// **'Billing'**
  String get billingMode;

  /// No description provided for @billingFree.
  ///
  /// In en, this message translates to:
  /// **'Free tier – no payment method'**
  String get billingFree;

  /// No description provided for @billingPaid.
  ///
  /// In en, this message translates to:
  /// **'Paid account'**
  String get billingPaid;

  /// No description provided for @billingFreeWarning.
  ///
  /// In en, this message translates to:
  /// **'Choose the free plan only if no payment method is on file with this provider. NeoRouter double-checks where it can.'**
  String get billingFreeWarning;

  /// No description provided for @billingAlwaysFreeNote.
  ///
  /// In en, this message translates to:
  /// **'Some models of this provider are always free, independent of billing.'**
  String get billingAlwaysFreeNote;

  /// No description provided for @getKey.
  ///
  /// In en, this message translates to:
  /// **'Get a key'**
  String get getKey;

  /// No description provided for @checkAndAdd.
  ///
  /// In en, this message translates to:
  /// **'Connect'**
  String get checkAndAdd;

  /// No description provided for @providerAdded.
  ///
  /// In en, this message translates to:
  /// **'Key verified – {count} models imported.'**
  String providerAdded(String count);

  /// No description provided for @providerAddedUnverified.
  ///
  /// In en, this message translates to:
  /// **'Saved. The key could not be verified yet: {message}'**
  String providerAddedUnverified(String message);

  /// No description provided for @statusHealthy.
  ///
  /// In en, this message translates to:
  /// **'Working'**
  String get statusHealthy;

  /// No description provided for @statusInvalid.
  ///
  /// In en, this message translates to:
  /// **'Key rejected'**
  String get statusInvalid;

  /// No description provided for @statusError.
  ///
  /// In en, this message translates to:
  /// **'Not reachable'**
  String get statusError;

  /// No description provided for @statusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Not checked'**
  String get statusUnknown;

  /// No description provided for @statusDisabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get statusDisabled;

  /// No description provided for @modelsCount.
  ///
  /// In en, this message translates to:
  /// **'{count} chosen'**
  String modelsCount(String count);

  /// No description provided for @revalidate.
  ///
  /// In en, this message translates to:
  /// **'Check key'**
  String get revalidate;

  /// No description provided for @syncModels.
  ///
  /// In en, this message translates to:
  /// **'Refresh models'**
  String get syncModels;

  /// No description provided for @probeQuota.
  ///
  /// In en, this message translates to:
  /// **'Check balance'**
  String get probeQuota;

  /// No description provided for @markFixed.
  ///
  /// In en, this message translates to:
  /// **'Mark as fixed'**
  String get markFixed;

  /// No description provided for @markFixedDone.
  ///
  /// In en, this message translates to:
  /// **'Fresh start: NeoRouter forgot the cooldowns and used-up limits, read the limits again and will try this connection again.'**
  String get markFixedDone;

  /// No description provided for @markFixedStillFailing.
  ///
  /// In en, this message translates to:
  /// **'Fresh start, but the key check says: {message}'**
  String markFixedStillFailing(String message);

  /// No description provided for @removeProvider.
  ///
  /// In en, this message translates to:
  /// **'Remove connection'**
  String get removeProvider;

  /// No description provided for @removeProviderConfirm.
  ///
  /// In en, this message translates to:
  /// **'Remove {name}? Its models are no longer used. You can add it again at any time.'**
  String removeProviderConfirm(String name);

  /// No description provided for @editProvider.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get editProvider;

  /// No description provided for @lastChecked.
  ///
  /// In en, this message translates to:
  /// **'Checked {time}'**
  String lastChecked(String time);

  /// No description provided for @syncedModels.
  ///
  /// In en, this message translates to:
  /// **'{count} models synced.'**
  String syncedModels(String count);

  /// No description provided for @noProvidersTitle.
  ///
  /// In en, this message translates to:
  /// **'No connections yet'**
  String get noProvidersTitle;

  /// No description provided for @noProvidersMessage.
  ///
  /// In en, this message translates to:
  /// **'Connect an AI provider and NeoRouter imports all of its models.'**
  String get noProvidersMessage;

  /// No description provided for @quotaProbeResult.
  ///
  /// In en, this message translates to:
  /// **'{metric}: {remaining}'**
  String quotaProbeResult(String metric, String remaining);

  /// No description provided for @quotaProbeEmpty.
  ///
  /// In en, this message translates to:
  /// **'This provider does not report a balance.'**
  String get quotaProbeEmpty;

  /// No description provided for @modelsEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Catalog'**
  String get modelsEyebrow;

  /// No description provided for @modelsTitle.
  ///
  /// In en, this message translates to:
  /// **'Models and routings'**
  String get modelsTitle;

  /// No description provided for @modelsDescription.
  ///
  /// In en, this message translates to:
  /// **'Everything your connections offer. NeoRouter learns how smart, fast and reliable each model is and picks the best one for you.'**
  String get modelsDescription;

  /// No description provided for @searchModels.
  ///
  /// In en, this message translates to:
  /// **'Search models…'**
  String get searchModels;

  /// No description provided for @pickerFullCatalog.
  ///
  /// In en, this message translates to:
  /// **'Show full catalog'**
  String get pickerFullCatalog;

  /// No description provided for @pickerPin.
  ///
  /// In en, this message translates to:
  /// **'Pin to short list'**
  String get pickerPin;

  /// No description provided for @pickerUnpin.
  ///
  /// In en, this message translates to:
  /// **'Unpin from short list'**
  String get pickerUnpin;

  /// No description provided for @filterAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get filterAll;

  /// No description provided for @filterFree.
  ///
  /// In en, this message translates to:
  /// **'Free'**
  String get filterFree;

  /// No description provided for @filterEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get filterEnabled;

  /// No description provided for @filterTools.
  ///
  /// In en, this message translates to:
  /// **'Tools'**
  String get filterTools;

  /// No description provided for @filterVision.
  ///
  /// In en, this message translates to:
  /// **'Vision'**
  String get filterVision;

  /// No description provided for @filterIssues.
  ///
  /// In en, this message translates to:
  /// **'Problems'**
  String get filterIssues;

  /// No description provided for @intelligence.
  ///
  /// In en, this message translates to:
  /// **'Smart'**
  String get intelligence;

  /// No description provided for @speed.
  ///
  /// In en, this message translates to:
  /// **'Fast'**
  String get speed;

  /// No description provided for @reliability.
  ///
  /// In en, this message translates to:
  /// **'Reliable'**
  String get reliability;

  /// No description provided for @cost.
  ///
  /// In en, this message translates to:
  /// **'Cheap'**
  String get cost;

  /// No description provided for @price.
  ///
  /// In en, this message translates to:
  /// **'Price'**
  String get price;

  /// No description provided for @pricePerMillion.
  ///
  /// In en, this message translates to:
  /// **'{input} / {output} per 1M tokens'**
  String pricePerMillion(String input, String output);

  /// No description provided for @priceUnknown.
  ///
  /// In en, this message translates to:
  /// **'Price unknown'**
  String get priceUnknown;

  /// No description provided for @contextWindow.
  ///
  /// In en, this message translates to:
  /// **'{tokens} context'**
  String contextWindow(String tokens);

  /// No description provided for @tools.
  ///
  /// In en, this message translates to:
  /// **'Tools'**
  String get tools;

  /// No description provided for @vision.
  ///
  /// In en, this message translates to:
  /// **'Vision'**
  String get vision;

  /// No description provided for @reasoning.
  ///
  /// In en, this message translates to:
  /// **'Reasoning'**
  String get reasoning;

  /// No description provided for @freeReasonManualFree.
  ///
  /// In en, this message translates to:
  /// **'Marked free by you'**
  String get freeReasonManualFree;

  /// No description provided for @freeReasonManualPaid.
  ///
  /// In en, this message translates to:
  /// **'Marked paid by you'**
  String get freeReasonManualPaid;

  /// No description provided for @freeReasonProviderFreeModel.
  ///
  /// In en, this message translates to:
  /// **'Free model of this provider'**
  String get freeReasonProviderFreeModel;

  /// No description provided for @freeReasonListedZeroPrice.
  ///
  /// In en, this message translates to:
  /// **'Provider lists a price of 0'**
  String get freeReasonListedZeroPrice;

  /// No description provided for @freeReasonFreeTierAccount.
  ///
  /// In en, this message translates to:
  /// **'Free-tier account'**
  String get freeReasonFreeTierAccount;

  /// No description provided for @freeReasonPaid.
  ///
  /// In en, this message translates to:
  /// **'Paid'**
  String get freeReasonPaid;

  /// No description provided for @freeReasonPriceUnknown.
  ///
  /// In en, this message translates to:
  /// **'Price unknown – not counted as free'**
  String get freeReasonPriceUnknown;

  /// No description provided for @freeReasonBilledObserved.
  ///
  /// In en, this message translates to:
  /// **'Paid: the provider reported a charge for it'**
  String get freeReasonBilledObserved;

  /// No description provided for @freeReasonNoFreeTier.
  ///
  /// In en, this message translates to:
  /// **'Paid: no free quota on this account'**
  String get freeReasonNoFreeTier;

  /// No description provided for @freeReasonNotInFreeTier.
  ///
  /// In en, this message translates to:
  /// **'Paid: not part of the free tier'**
  String get freeReasonNotInFreeTier;

  /// No description provided for @freeReasonBillingActive.
  ///
  /// In en, this message translates to:
  /// **'Paid: billing is active on this account'**
  String get freeReasonBillingActive;

  /// No description provided for @freeReasonBillingUnverified.
  ///
  /// In en, this message translates to:
  /// **'Not free until the free plan is verified'**
  String get freeReasonBillingUnverified;

  /// No description provided for @billingVerifiedFree.
  ///
  /// In en, this message translates to:
  /// **'Free plan verified'**
  String get billingVerifiedFree;

  /// No description provided for @billingDetectedPaid.
  ///
  /// In en, this message translates to:
  /// **'Billing active'**
  String get billingDetectedPaid;

  /// No description provided for @billingUnverified.
  ///
  /// In en, this message translates to:
  /// **'Free plan not verified'**
  String get billingUnverified;

  /// No description provided for @modelSettings.
  ///
  /// In en, this message translates to:
  /// **'Model settings'**
  String get modelSettings;

  /// No description provided for @overrideFree.
  ///
  /// In en, this message translates to:
  /// **'Free or paid'**
  String get overrideFree;

  /// No description provided for @overrideAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get overrideAuto;

  /// No description provided for @overrideForceFree.
  ///
  /// In en, this message translates to:
  /// **'Always free'**
  String get overrideForceFree;

  /// No description provided for @overrideForcePaid.
  ///
  /// In en, this message translates to:
  /// **'Always paid'**
  String get overrideForcePaid;

  /// No description provided for @inputPrice.
  ///
  /// In en, this message translates to:
  /// **'Input USD / 1M'**
  String get inputPrice;

  /// No description provided for @outputPrice.
  ///
  /// In en, this message translates to:
  /// **'Output USD / 1M'**
  String get outputPrice;

  /// No description provided for @intelligenceOverride.
  ///
  /// In en, this message translates to:
  /// **'Intelligence override (0–1, empty = automatic)'**
  String get intelligenceOverride;

  /// No description provided for @intelligenceSource.
  ///
  /// In en, this message translates to:
  /// **'Source: {source}'**
  String intelligenceSource(String source);

  /// No description provided for @resetHealth.
  ///
  /// In en, this message translates to:
  /// **'Reset health'**
  String get resetHealth;

  /// No description provided for @healthReset.
  ///
  /// In en, this message translates to:
  /// **'Penalties and cooldowns cleared.'**
  String get healthReset;

  /// No description provided for @enableAll.
  ///
  /// In en, this message translates to:
  /// **'Turn all on'**
  String get enableAll;

  /// No description provided for @disableAll.
  ///
  /// In en, this message translates to:
  /// **'Turn all off'**
  String get disableAll;

  /// No description provided for @enableFreeOnly.
  ///
  /// In en, this message translates to:
  /// **'Use only free models'**
  String get enableFreeOnly;

  /// No description provided for @measured.
  ///
  /// In en, this message translates to:
  /// **'{latency} · {tps} tokens/s · {samples} requests'**
  String measured(String latency, String tps, String samples);

  /// No description provided for @notMeasured.
  ///
  /// In en, this message translates to:
  /// **'Not used yet'**
  String get notMeasured;

  /// No description provided for @penaltyLabel.
  ///
  /// In en, this message translates to:
  /// **'Penalty {value}'**
  String penaltyLabel(String value);

  /// No description provided for @unavailableUntil.
  ///
  /// In en, this message translates to:
  /// **'{reason} until {time}'**
  String unavailableUntil(String reason, String time);

  /// No description provided for @noModelsTitle.
  ///
  /// In en, this message translates to:
  /// **'No models found'**
  String get noModelsTitle;

  /// No description provided for @noModelsMessage.
  ///
  /// In en, this message translates to:
  /// **'Try another filter or connect another provider.'**
  String get noModelsMessage;

  /// No description provided for @modelsShown.
  ///
  /// In en, this message translates to:
  /// **'{count} models'**
  String modelsShown(String count);

  /// No description provided for @keysEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Access'**
  String get keysEyebrow;

  /// No description provided for @keysTitle.
  ///
  /// In en, this message translates to:
  /// **'API keys'**
  String get keysTitle;

  /// No description provided for @keysDescription.
  ///
  /// In en, this message translates to:
  /// **'Keys let your apps use NeoRouter. Decide per key whether it may use paid models and how much it may spend.'**
  String get keysDescription;

  /// No description provided for @createKey.
  ///
  /// In en, this message translates to:
  /// **'Create key'**
  String get createKey;

  /// No description provided for @editKey.
  ///
  /// In en, this message translates to:
  /// **'Edit key'**
  String get editKey;

  /// No description provided for @keyName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get keyName;

  /// No description provided for @keyMode.
  ///
  /// In en, this message translates to:
  /// **'Model access'**
  String get keyMode;

  /// No description provided for @budget.
  ///
  /// In en, this message translates to:
  /// **'Limit in USD (empty = no limit)'**
  String get budget;

  /// No description provided for @budgetPeriod.
  ///
  /// In en, this message translates to:
  /// **'Budget period'**
  String get budgetPeriod;

  /// No description provided for @periodTotal.
  ///
  /// In en, this message translates to:
  /// **'one-time'**
  String get periodTotal;

  /// No description provided for @periodMonthly.
  ///
  /// In en, this message translates to:
  /// **'month'**
  String get periodMonthly;

  /// No description provided for @periodDaily.
  ///
  /// In en, this message translates to:
  /// **'day'**
  String get periodDaily;

  /// No description provided for @budgetResets.
  ///
  /// In en, this message translates to:
  /// **'Budget applies'**
  String get budgetResets;

  /// No description provided for @budgetResetsHint.
  ///
  /// In en, this message translates to:
  /// **'A one-time budget does not refill.'**
  String get budgetResetsHint;

  /// No description provided for @paceAhead.
  ///
  /// In en, this message translates to:
  /// **'Plenty left: better models are allowed'**
  String get paceAhead;

  /// No description provided for @paceOnTrack.
  ///
  /// In en, this message translates to:
  /// **'On track for the period'**
  String get paceOnTrack;

  /// No description provided for @paceTight.
  ///
  /// In en, this message translates to:
  /// **'At this pace about {forecast} by the reset: NeoRouter prefers cheaper models'**
  String paceTight(String forecast);

  /// No description provided for @paceOver.
  ///
  /// In en, this message translates to:
  /// **'Used up until the reset'**
  String get paceOver;

  /// No description provided for @rpmLimit.
  ///
  /// In en, this message translates to:
  /// **'Requests per minute (empty = no limit)'**
  String get rpmLimit;

  /// No description provided for @allowedModels.
  ///
  /// In en, this message translates to:
  /// **'Allowed models and routings – one per line, * as wildcard (empty = all)'**
  String get allowedModels;

  /// No description provided for @defaultProfile.
  ///
  /// In en, this message translates to:
  /// **'Routing style for \"auto\"'**
  String get defaultProfile;

  /// No description provided for @keySecretTitle.
  ///
  /// In en, this message translates to:
  /// **'Copy your new key'**
  String get keySecretTitle;

  /// No description provided for @keySecretBody.
  ///
  /// In en, this message translates to:
  /// **'For your security it is shown only once. Paste it into your app where it asks for an API key.'**
  String get keySecretBody;

  /// No description provided for @revoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get revoke;

  /// No description provided for @revokeConfirm.
  ///
  /// In en, this message translates to:
  /// **'Revoke {name}? Apps using it stop working immediately.'**
  String revokeConfirm(String name);

  /// No description provided for @revoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get revoked;

  /// No description provided for @spentOf.
  ///
  /// In en, this message translates to:
  /// **'{spent} of {budget} spent'**
  String spentOf(String spent, String budget);

  /// No description provided for @spentNoBudget.
  ///
  /// In en, this message translates to:
  /// **'{spent} spent'**
  String spentNoBudget(String spent);

  /// No description provided for @resetsAt.
  ///
  /// In en, this message translates to:
  /// **'resets {time}'**
  String resetsAt(String time);

  /// No description provided for @lastUsed.
  ///
  /// In en, this message translates to:
  /// **'Last used {time}'**
  String lastUsed(String time);

  /// No description provided for @noKeysTitle.
  ///
  /// In en, this message translates to:
  /// **'No API keys yet'**
  String get noKeysTitle;

  /// No description provided for @noKeysMessage.
  ///
  /// In en, this message translates to:
  /// **'Create a key and paste it into any app that works with OpenAI or Claude.'**
  String get noKeysMessage;

  /// No description provided for @deleteKeyConfirm.
  ///
  /// In en, this message translates to:
  /// **'Delete {name} permanently?'**
  String deleteKeyConfirm(String name);

  /// No description provided for @routingEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Auto router'**
  String get routingEyebrow;

  /// No description provided for @routingDescription.
  ///
  /// In en, this message translates to:
  /// **'When an app asks for \"auto\", NeoRouter picks the model for each request. Choose what matters most to you.'**
  String get routingDescription;

  /// No description provided for @presetBalanced.
  ///
  /// In en, this message translates to:
  /// **'Balanced'**
  String get presetBalanced;

  /// No description provided for @presetFast.
  ///
  /// In en, this message translates to:
  /// **'Fastest'**
  String get presetFast;

  /// No description provided for @presetSmart.
  ///
  /// In en, this message translates to:
  /// **'Smartest'**
  String get presetSmart;

  /// No description provided for @presetCustom.
  ///
  /// In en, this message translates to:
  /// **'My style'**
  String get presetCustom;

  /// No description provided for @presetSlider.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get presetSlider;

  /// No description provided for @weights.
  ///
  /// In en, this message translates to:
  /// **'Weights'**
  String get weights;

  /// No description provided for @constraints.
  ///
  /// In en, this message translates to:
  /// **'Constraints'**
  String get constraints;

  /// No description provided for @customProfiles.
  ///
  /// In en, this message translates to:
  /// **'Custom profiles'**
  String get customProfiles;

  /// No description provided for @profileName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get profileName;

  /// No description provided for @saveProfile.
  ///
  /// In en, this message translates to:
  /// **'Save as profile'**
  String get saveProfile;

  /// No description provided for @updateProfile.
  ///
  /// In en, this message translates to:
  /// **'Update profile'**
  String get updateProfile;

  /// No description provided for @profileUsage.
  ///
  /// In en, this message translates to:
  /// **'Use it as model \"auto:{id}\" or set it as a key default.'**
  String profileUsage(String id);

  /// No description provided for @previewTitle.
  ///
  /// In en, this message translates to:
  /// **'Right now it would choose'**
  String get previewTitle;

  /// No description provided for @previewHint.
  ///
  /// In en, this message translates to:
  /// **'Which models \"{style}\" would choose right now – nothing is sent.'**
  String previewHint(String style);

  /// No description provided for @previewPrompt.
  ///
  /// In en, this message translates to:
  /// **'Test prompt'**
  String get previewPrompt;

  /// No description provided for @previewFreeOnly.
  ///
  /// In en, this message translates to:
  /// **'Only free models'**
  String get previewFreeOnly;

  /// No description provided for @previewTools.
  ///
  /// In en, this message translates to:
  /// **'Needs tools'**
  String get previewTools;

  /// No description provided for @previewVision.
  ///
  /// In en, this message translates to:
  /// **'Needs vision'**
  String get previewVision;

  /// No description provided for @runPreview.
  ///
  /// In en, this message translates to:
  /// **'Check'**
  String get runPreview;

  /// No description provided for @score.
  ///
  /// In en, this message translates to:
  /// **'Score'**
  String get score;

  /// No description provided for @excluded.
  ///
  /// In en, this message translates to:
  /// **'Excluded: {reason}'**
  String excluded(String reason);

  /// No description provided for @reasonNotFree.
  ///
  /// In en, this message translates to:
  /// **'not free'**
  String get reasonNotFree;

  /// No description provided for @reasonNoTools.
  ///
  /// In en, this message translates to:
  /// **'no tool support'**
  String get reasonNoTools;

  /// No description provided for @reasonNoVision.
  ///
  /// In en, this message translates to:
  /// **'no vision'**
  String get reasonNoVision;

  /// No description provided for @reasonContext.
  ///
  /// In en, this message translates to:
  /// **'context too small'**
  String get reasonContext;

  /// No description provided for @reasonCooldown.
  ///
  /// In en, this message translates to:
  /// **'cooling down'**
  String get reasonCooldown;

  /// No description provided for @reasonCircuit.
  ///
  /// In en, this message translates to:
  /// **'paused after errors'**
  String get reasonCircuit;

  /// No description provided for @reasonRateLimited.
  ///
  /// In en, this message translates to:
  /// **'rate limited'**
  String get reasonRateLimited;

  /// No description provided for @reasonQuota.
  ///
  /// In en, this message translates to:
  /// **'quota used up'**
  String get reasonQuota;

  /// No description provided for @reasonBudget.
  ///
  /// In en, this message translates to:
  /// **'over budget'**
  String get reasonBudget;

  /// No description provided for @reasonPriceUnknown.
  ///
  /// In en, this message translates to:
  /// **'price unknown'**
  String get reasonPriceUnknown;

  /// No description provided for @reasonDisabled.
  ///
  /// In en, this message translates to:
  /// **'disabled'**
  String get reasonDisabled;

  /// No description provided for @reasonAccount.
  ///
  /// In en, this message translates to:
  /// **'provider unavailable'**
  String get reasonAccount;

  /// No description provided for @reasonAuth.
  ///
  /// In en, this message translates to:
  /// **'key rejected'**
  String get reasonAuth;

  /// No description provided for @reasonNotAvailable.
  ///
  /// In en, this message translates to:
  /// **'not available'**
  String get reasonNotAvailable;

  /// No description provided for @reasonPayment.
  ///
  /// In en, this message translates to:
  /// **'payment required'**
  String get reasonPayment;

  /// No description provided for @reasonNoFreeQuota.
  ///
  /// In en, this message translates to:
  /// **'no free quota on this account'**
  String get reasonNoFreeQuota;

  /// No description provided for @quotasEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Limits'**
  String get quotasEyebrow;

  /// No description provided for @quotasTitle.
  ///
  /// In en, this message translates to:
  /// **'Free quotas'**
  String get quotasTitle;

  /// No description provided for @quotasDescription.
  ///
  /// In en, this message translates to:
  /// **'Usage against each provider’s limits. Limits come from provider headers, documented free tiers or are learned from errors.'**
  String get quotasDescription;

  /// No description provided for @sharedLimits.
  ///
  /// In en, this message translates to:
  /// **'Shared account limits'**
  String get sharedLimits;

  /// No description provided for @perModelLimits.
  ///
  /// In en, this message translates to:
  /// **'Per model'**
  String get perModelLimits;

  /// No description provided for @metricRpm.
  ///
  /// In en, this message translates to:
  /// **'Requests per minute'**
  String get metricRpm;

  /// No description provided for @metricRpd.
  ///
  /// In en, this message translates to:
  /// **'Requests per day'**
  String get metricRpd;

  /// No description provided for @metricTpm.
  ///
  /// In en, this message translates to:
  /// **'Tokens per minute'**
  String get metricTpm;

  /// No description provided for @metricTpd.
  ///
  /// In en, this message translates to:
  /// **'Tokens per day'**
  String get metricTpd;

  /// No description provided for @usedOf.
  ///
  /// In en, this message translates to:
  /// **'{used} of {limit}'**
  String usedOf(String used, String limit);

  /// No description provided for @sourceHeader.
  ///
  /// In en, this message translates to:
  /// **'from provider'**
  String get sourceHeader;

  /// No description provided for @sourceCurated.
  ///
  /// In en, this message translates to:
  /// **'documented'**
  String get sourceCurated;

  /// No description provided for @sourceLearned.
  ///
  /// In en, this message translates to:
  /// **'learned'**
  String get sourceLearned;

  /// No description provided for @sourceManual.
  ///
  /// In en, this message translates to:
  /// **'manual'**
  String get sourceManual;

  /// No description provided for @sourceError.
  ///
  /// In en, this message translates to:
  /// **'observed'**
  String get sourceError;

  /// No description provided for @balance.
  ///
  /// In en, this message translates to:
  /// **'Balance'**
  String get balance;

  /// No description provided for @noQuotaData.
  ///
  /// In en, this message translates to:
  /// **'No limits reported yet. They appear after the first requests.'**
  String get noQuotaData;

  /// No description provided for @onlyFreeModels.
  ///
  /// In en, this message translates to:
  /// **'Free models without known limits: {count}'**
  String onlyFreeModels(String count);

  /// No description provided for @logsEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Insights'**
  String get logsEyebrow;

  /// No description provided for @logsTitle.
  ///
  /// In en, this message translates to:
  /// **'Request log'**
  String get logsTitle;

  /// No description provided for @logsDescription.
  ///
  /// In en, this message translates to:
  /// **'Metadata only – prompts and answers are never stored.'**
  String get logsDescription;

  /// No description provided for @filterErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get filterErrors;

  /// No description provided for @filterSuccess.
  ///
  /// In en, this message translates to:
  /// **'Successful'**
  String get filterSuccess;

  /// No description provided for @fallbackTrail.
  ///
  /// In en, this message translates to:
  /// **'Fallback trail'**
  String get fallbackTrail;

  /// No description provided for @attempts.
  ///
  /// In en, this message translates to:
  /// **'{count} attempts'**
  String attempts(String count);

  /// No description provided for @tokensInOut.
  ///
  /// In en, this message translates to:
  /// **'{input} → {output} tokens'**
  String tokensInOut(String input, String output);

  /// No description provided for @ttft.
  ///
  /// In en, this message translates to:
  /// **'TTFT {value}'**
  String ttft(String value);

  /// No description provided for @noLogsTitle.
  ///
  /// In en, this message translates to:
  /// **'No requests yet'**
  String get noLogsTitle;

  /// No description provided for @noLogsMessage.
  ///
  /// In en, this message translates to:
  /// **'Requests appear here as soon as your apps call the endpoint.'**
  String get noLogsMessage;

  /// No description provided for @playgroundEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Test'**
  String get playgroundEyebrow;

  /// No description provided for @playgroundTitle.
  ///
  /// In en, this message translates to:
  /// **'Playground'**
  String get playgroundTitle;

  /// No description provided for @playgroundDescription.
  ///
  /// In en, this message translates to:
  /// **'Chat through the real router with one of your keys.'**
  String get playgroundDescription;

  /// No description provided for @selectKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get selectKey;

  /// No description provided for @modelField.
  ///
  /// In en, this message translates to:
  /// **'Model (auto, auto:fast, provider/model)'**
  String get modelField;

  /// No description provided for @systemPrompt.
  ///
  /// In en, this message translates to:
  /// **'System prompt (optional)'**
  String get systemPrompt;

  /// No description provided for @messageHint.
  ///
  /// In en, this message translates to:
  /// **'Message NeoRouter…'**
  String get messageHint;

  /// No description provided for @send.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get send;

  /// No description provided for @clearChat.
  ///
  /// In en, this message translates to:
  /// **'Clear'**
  String get clearChat;

  /// No description provided for @routedTo.
  ///
  /// In en, this message translates to:
  /// **'{model} · {latency}'**
  String routedTo(String model, String latency);

  /// No description provided for @playgroundNeedsKey.
  ///
  /// In en, this message translates to:
  /// **'Create an API key first – the Playground uses it just like your apps do.'**
  String get playgroundNeedsKey;

  /// No description provided for @settingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get settingsTitle;

  /// No description provided for @settingsScopeYou.
  ///
  /// In en, this message translates to:
  /// **'You'**
  String get settingsScopeYou;

  /// No description provided for @settingsScopeServer.
  ///
  /// In en, this message translates to:
  /// **'This server'**
  String get settingsScopeServer;

  /// No description provided for @settingsAccountDescription.
  ///
  /// In en, this message translates to:
  /// **'Your name, email and password.'**
  String get settingsAccountDescription;

  /// No description provided for @settingsAppearanceDescription.
  ///
  /// In en, this message translates to:
  /// **'Theme and language of this dashboard.'**
  String get settingsAppearanceDescription;

  /// No description provided for @settingsUsage.
  ///
  /// In en, this message translates to:
  /// **'Usage'**
  String get settingsUsage;

  /// No description provided for @settingsUsageDescription.
  ///
  /// In en, this message translates to:
  /// **'Spread free and plan limits evenly until they reset.'**
  String get settingsUsageDescription;

  /// No description provided for @smoothTitle.
  ///
  /// In en, this message translates to:
  /// **'Even out usage'**
  String get smoothTitle;

  /// No description provided for @smoothHint.
  ///
  /// In en, this message translates to:
  /// **'Free and metered plan allowances follow observed balances, reset times and your learned demand. When every eligible source needs to save allowance, requests wait or return a retry time.'**
  String get smoothHint;

  /// No description provided for @smoothSwitch.
  ///
  /// In en, this message translates to:
  /// **'Spread limits until they reset'**
  String get smoothSwitch;

  /// No description provided for @smoothOn.
  ///
  /// In en, this message translates to:
  /// **'On. Limits are spread over their whole period.'**
  String get smoothOn;

  /// No description provided for @smoothOff.
  ///
  /// In en, this message translates to:
  /// **'Off. Requests use limits as fast as they come.'**
  String get smoothOff;

  /// No description provided for @smoothLearning.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter is still learning how you use it. This unlocks by itself once there is enough to go by.'**
  String get smoothLearning;

  /// No description provided for @smoothPausedLearning.
  ///
  /// In en, this message translates to:
  /// **'On, but paused until there is enough data again.'**
  String get smoothPausedLearning;

  /// No description provided for @smoothHomeNote.
  ///
  /// In en, this message translates to:
  /// **'Limits are being spread until they reset. Keys with a high priority are not held back.'**
  String get smoothHomeNote;

  /// No description provided for @smoothStatusActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get smoothStatusActive;

  /// No description provided for @smoothStatusOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get smoothStatusOff;

  /// No description provided for @smoothStatusLearning.
  ///
  /// In en, this message translates to:
  /// **'Learning'**
  String get smoothStatusLearning;

  /// No description provided for @smoothNeedDays.
  ///
  /// In en, this message translates to:
  /// **'Days of history'**
  String get smoothNeedDays;

  /// No description provided for @smoothNeedActiveDays.
  ///
  /// In en, this message translates to:
  /// **'Days with requests (last 14)'**
  String get smoothNeedActiveDays;

  /// No description provided for @smoothNeedRequests.
  ///
  /// In en, this message translates to:
  /// **'Answered requests (last 14 days)'**
  String get smoothNeedRequests;

  /// No description provided for @smoothNeedCoverage.
  ///
  /// In en, this message translates to:
  /// **'Free and plan requests on connections with known limits (last 7 days)'**
  String get smoothNeedCoverage;

  /// No description provided for @smoothProgress.
  ///
  /// In en, this message translates to:
  /// **'{have} of {need}'**
  String smoothProgress(String have, String need);

  /// No description provided for @smoothHowTitle.
  ///
  /// In en, this message translates to:
  /// **'How it works'**
  String get smoothHowTitle;

  /// No description provided for @smoothHowDaily.
  ///
  /// In en, this message translates to:
  /// **'Daily limits: track the remaining balance and real reset time, reserving room for the hours when you usually need it. Token estimates include learned output sizes.'**
  String get smoothHowDaily;

  /// No description provided for @smoothHowPlans.
  ///
  /// In en, this message translates to:
  /// **'Metered plans: learn how much requests spend and reserve that allowance between provider updates. Paid concurrency slots have no allowance to spread.'**
  String get smoothHowPlans;

  /// No description provided for @smoothHowPriority.
  ///
  /// In en, this message translates to:
  /// **'High-priority keys bypass pacing. Pay-per-use models and flat-rate slots are unaffected; provider limits and key budgets still apply.'**
  String get smoothHowPriority;

  /// No description provided for @caIntro.
  ///
  /// In en, this message translates to:
  /// **'Pick your app and NeoRouter gives you exactly what to paste, then checks that it works.'**
  String get caIntro;

  /// No description provided for @caStepApp.
  ///
  /// In en, this message translates to:
  /// **'App'**
  String get caStepApp;

  /// No description provided for @caStepPlace.
  ///
  /// In en, this message translates to:
  /// **'Where it runs'**
  String get caStepPlace;

  /// No description provided for @caStepSetup.
  ///
  /// In en, this message translates to:
  /// **'Set up'**
  String get caStepSetup;

  /// No description provided for @caSearch.
  ///
  /// In en, this message translates to:
  /// **'Search apps'**
  String get caSearch;

  /// No description provided for @caGroupAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get caGroupAll;

  /// No description provided for @caGroupCoding.
  ///
  /// In en, this message translates to:
  /// **'Coding'**
  String get caGroupCoding;

  /// No description provided for @caGroupChat.
  ///
  /// In en, this message translates to:
  /// **'Chat'**
  String get caGroupChat;

  /// No description provided for @caGroupAutomation.
  ///
  /// In en, this message translates to:
  /// **'Automation'**
  String get caGroupAutomation;

  /// No description provided for @caGroupDeveloper.
  ///
  /// In en, this message translates to:
  /// **'Your own code'**
  String get caGroupDeveloper;

  /// No description provided for @caNoApps.
  ///
  /// In en, this message translates to:
  /// **'No app matches. \"Other app (OpenAI-compatible)\" works with almost any app.'**
  String get caNoApps;

  /// No description provided for @caWhereTitle.
  ///
  /// In en, this message translates to:
  /// **'Where does {app} run?'**
  String caWhereTitle(String app);

  /// No description provided for @caPlaceLocal.
  ///
  /// In en, this message translates to:
  /// **'On this computer'**
  String get caPlaceLocal;

  /// No description provided for @caPlaceLocalHint.
  ///
  /// In en, this message translates to:
  /// **'Installed on the same computer as NeoRouter.'**
  String get caPlaceLocalHint;

  /// No description provided for @caPlaceDocker.
  ///
  /// In en, this message translates to:
  /// **'In Docker on this computer'**
  String get caPlaceDocker;

  /// No description provided for @caPlaceDockerHint.
  ///
  /// In en, this message translates to:
  /// **'In a container on the same computer as NeoRouter.'**
  String get caPlaceDockerHint;

  /// No description provided for @caPlaceNetwork.
  ///
  /// In en, this message translates to:
  /// **'On another device at home'**
  String get caPlaceNetwork;

  /// No description provided for @caPlaceNetworkHint.
  ///
  /// In en, this message translates to:
  /// **'Another computer, phone or server in the same network.'**
  String get caPlaceNetworkHint;

  /// No description provided for @caPlaceInternet.
  ///
  /// In en, this message translates to:
  /// **'Somewhere on the internet'**
  String get caPlaceInternet;

  /// No description provided for @caPlaceInternetHint.
  ///
  /// In en, this message translates to:
  /// **'A cloud service, or an app that calls through its own servers.'**
  String get caPlaceInternetHint;

  /// No description provided for @caUsual.
  ///
  /// In en, this message translates to:
  /// **'Usual for this app'**
  String get caUsual;

  /// No description provided for @caReachable.
  ///
  /// In en, this message translates to:
  /// **'Works'**
  String get caReachable;

  /// No description provided for @caNotReachable.
  ///
  /// In en, this message translates to:
  /// **'Not reachable yet'**
  String get caNotReachable;

  /// No description provided for @caCloudOnly.
  ///
  /// In en, this message translates to:
  /// **'{app} sends requests through its own servers, so only an internet address works.'**
  String caCloudOnly(String app);

  /// No description provided for @caOpenTitle.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter only lets this computer in'**
  String get caOpenTitle;

  /// No description provided for @caOpenHint.
  ///
  /// In en, this message translates to:
  /// **'Containers and other devices cannot reach it yet. Opening it lets them in; every request still needs a NeoRouter key.'**
  String get caOpenHint;

  /// No description provided for @caOpenButton.
  ///
  /// In en, this message translates to:
  /// **'Let containers and devices in'**
  String get caOpenButton;

  /// No description provided for @caOpenAskAdmin.
  ///
  /// In en, this message translates to:
  /// **'Ask an admin of this NeoRouter to let containers and devices in (Settings → Connect your apps).'**
  String get caOpenAskAdmin;

  /// No description provided for @caRestarting.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter is restarting to apply this …'**
  String get caRestarting;

  /// No description provided for @caRestartBack.
  ///
  /// In en, this message translates to:
  /// **'Done: containers and devices can reach NeoRouter now.'**
  String get caRestartBack;

  /// No description provided for @caRestartManual.
  ///
  /// In en, this message translates to:
  /// **'Saved. Restart NeoRouter once to apply it:'**
  String get caRestartManual;

  /// No description provided for @caPublicUrlHint.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter has no internet address yet. Put it behind a domain (for example with a reverse proxy or a tunnel) and set NEOROUTER_PUBLIC_URL to it.'**
  String get caPublicUrlHint;

  /// No description provided for @caDockerLinuxHint.
  ///
  /// In en, this message translates to:
  /// **'On Linux, the app’s container also needs this, so the address works:'**
  String get caDockerLinuxHint;

  /// No description provided for @caNoLanAddress.
  ///
  /// In en, this message translates to:
  /// **'No network address found on this computer.'**
  String get caNoLanAddress;

  /// No description provided for @caContinue.
  ///
  /// In en, this message translates to:
  /// **'Continue'**
  String get caContinue;

  /// No description provided for @caBack.
  ///
  /// In en, this message translates to:
  /// **'Back'**
  String get caBack;

  /// No description provided for @caKeyTitle.
  ///
  /// In en, this message translates to:
  /// **'Key for {app}'**
  String caKeyTitle(String app);

  /// No description provided for @caKeyCreate.
  ///
  /// In en, this message translates to:
  /// **'Create a key for {app}'**
  String caKeyCreate(String app);

  /// No description provided for @caKeyCreateHint.
  ///
  /// In en, this message translates to:
  /// **'Its own key, so you can see its usage and switch it off on its own.'**
  String get caKeyCreateHint;

  /// No description provided for @caKeyCreated.
  ///
  /// In en, this message translates to:
  /// **'Created. It is shown only now; it is already filled in below.'**
  String get caKeyCreated;

  /// No description provided for @caKeyExisting.
  ///
  /// In en, this message translates to:
  /// **'Use a key I already have'**
  String get caKeyExisting;

  /// No description provided for @caKeyExistingHint.
  ///
  /// In en, this message translates to:
  /// **'Put your nrt_ key where it says nrt_… below.'**
  String get caKeyExistingHint;

  /// No description provided for @caModelTitle.
  ///
  /// In en, this message translates to:
  /// **'Model'**
  String get caModelTitle;

  /// No description provided for @caModelAuto.
  ///
  /// In en, this message translates to:
  /// **'auto: NeoRouter picks the best model for each request'**
  String get caModelAuto;

  /// No description provided for @caModelChange.
  ///
  /// In en, this message translates to:
  /// **'Change'**
  String get caModelChange;

  /// No description provided for @caModelAutoRoute.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get caModelAutoRoute;

  /// No description provided for @caInApp.
  ///
  /// In en, this message translates to:
  /// **'In {app}'**
  String caInApp(String app);

  /// No description provided for @caDownload.
  ///
  /// In en, this message translates to:
  /// **'Download'**
  String get caDownload;

  /// No description provided for @caWaiting.
  ///
  /// In en, this message translates to:
  /// **'Waiting for the first request from {app} …'**
  String caWaiting(String app);

  /// No description provided for @caWaitingHint.
  ///
  /// In en, this message translates to:
  /// **'Send a message in {app}; this updates by itself.'**
  String caWaitingHint(String app);

  /// No description provided for @caConnected.
  ///
  /// In en, this message translates to:
  /// **'{app} is connected'**
  String caConnected(String app);

  /// No description provided for @caConnectedDetail.
  ///
  /// In en, this message translates to:
  /// **'Last answer from {model}{time}.'**
  String caConnectedDetail(String model, String time);

  /// No description provided for @caSeen.
  ///
  /// In en, this message translates to:
  /// **'{app} reached NeoRouter'**
  String caSeen(String app);

  /// No description provided for @caSeenHint.
  ///
  /// In en, this message translates to:
  /// **'The key works. Send a message in {app} to try a real answer.'**
  String caSeenHint(String app);

  /// No description provided for @caFailed.
  ///
  /// In en, this message translates to:
  /// **'{app} got through, but the request failed'**
  String caFailed(String app);

  /// No description provided for @caUnknownModel.
  ///
  /// In en, this message translates to:
  /// **'{app} asked for the model \"{model}\", which does not exist here.'**
  String caUnknownModel(String app, String model);

  /// No description provided for @caDidYouMean.
  ///
  /// In en, this message translates to:
  /// **'Did you mean one of these? Copy it into {app}, or use \"auto\".'**
  String caDidYouMean(String app);

  /// No description provided for @caNothingYet.
  ///
  /// In en, this message translates to:
  /// **'Nothing has arrived yet. Check that:'**
  String get caNothingYet;

  /// No description provided for @caCheckAddress.
  ///
  /// In en, this message translates to:
  /// **'the address is exactly the one above, including /v1'**
  String get caCheckAddress;

  /// No description provided for @caCheckKey.
  ///
  /// In en, this message translates to:
  /// **'the key was copied completely (it starts with nrt_)'**
  String get caCheckKey;

  /// No description provided for @caCheckDocker.
  ///
  /// In en, this message translates to:
  /// **'if {app} runs in Docker, you picked \"In Docker on this computer\"'**
  String caCheckDocker(String app);

  /// No description provided for @caAnother.
  ///
  /// In en, this message translates to:
  /// **'Connect another app'**
  String get caAnother;

  /// No description provided for @settingsConnectDescription.
  ///
  /// In en, this message translates to:
  /// **'Connect any app step by step, with a check that it works.'**
  String get settingsConnectDescription;

  /// No description provided for @settingsServerDescription.
  ///
  /// In en, this message translates to:
  /// **'Sign-ups, people and model metadata. Only admins see this page.'**
  String get settingsServerDescription;

  /// No description provided for @settingsAppliesInstantly.
  ///
  /// In en, this message translates to:
  /// **'Changes apply instantly'**
  String get settingsAppliesInstantly;

  /// No description provided for @serverTitle.
  ///
  /// In en, this message translates to:
  /// **'Server'**
  String get serverTitle;

  /// No description provided for @profileTitle.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get profileTitle;

  /// No description provided for @themeLabel.
  ///
  /// In en, this message translates to:
  /// **'Theme'**
  String get themeLabel;

  /// No description provided for @themeHint.
  ///
  /// In en, this message translates to:
  /// **'Follows your device unless you pick one.'**
  String get themeHint;

  /// No description provided for @languageHint.
  ///
  /// In en, this message translates to:
  /// **'Only the dashboard. The gateway is language-neutral.'**
  String get languageHint;

  /// No description provided for @passwordHint.
  ///
  /// In en, this message translates to:
  /// **'At least 12 characters, without your name, common words or sequences. You will be signed out afterwards.'**
  String get passwordHint;

  /// No description provided for @signOutHint.
  ///
  /// In en, this message translates to:
  /// **'Sign out of NeoRouter in this browser.'**
  String get signOutHint;

  /// No description provided for @appearance.
  ///
  /// In en, this message translates to:
  /// **'Appearance'**
  String get appearance;

  /// No description provided for @themeSystem.
  ///
  /// In en, this message translates to:
  /// **'System'**
  String get themeSystem;

  /// No description provided for @themeLight.
  ///
  /// In en, this message translates to:
  /// **'Light'**
  String get themeLight;

  /// No description provided for @themeDark.
  ///
  /// In en, this message translates to:
  /// **'Dark'**
  String get themeDark;

  /// No description provided for @language.
  ///
  /// In en, this message translates to:
  /// **'Language'**
  String get language;

  /// No description provided for @languageSystem.
  ///
  /// In en, this message translates to:
  /// **'System'**
  String get languageSystem;

  /// No description provided for @account.
  ///
  /// In en, this message translates to:
  /// **'Account'**
  String get account;

  /// No description provided for @displayName.
  ///
  /// In en, this message translates to:
  /// **'Display name'**
  String get displayName;

  /// No description provided for @saveProfileButton.
  ///
  /// In en, this message translates to:
  /// **'Save profile'**
  String get saveProfileButton;

  /// No description provided for @changePassword.
  ///
  /// In en, this message translates to:
  /// **'Change password'**
  String get changePassword;

  /// No description provided for @securityTitle.
  ///
  /// In en, this message translates to:
  /// **'Security'**
  String get securityTitle;

  /// No description provided for @accountDataTitle.
  ///
  /// In en, this message translates to:
  /// **'Your data'**
  String get accountDataTitle;

  /// No description provided for @accountExportTitle.
  ///
  /// In en, this message translates to:
  /// **'Export account data'**
  String get accountExportTitle;

  /// No description provided for @accountExportHint.
  ///
  /// In en, this message translates to:
  /// **'Your profile, connections, settings, pools and usage history as one file. Passwords and API keys are not included.'**
  String get accountExportHint;

  /// No description provided for @accountExport.
  ///
  /// In en, this message translates to:
  /// **'Export'**
  String get accountExport;

  /// No description provided for @accountKeysTitle.
  ///
  /// In en, this message translates to:
  /// **'Export saved API keys'**
  String get accountKeysTitle;

  /// No description provided for @accountKeysHint.
  ///
  /// In en, this message translates to:
  /// **'The keys of your connections in plain text, as a separate file. Needs two-factor authentication.'**
  String get accountKeysHint;

  /// No description provided for @accountKeysNeedTwoFactor.
  ///
  /// In en, this message translates to:
  /// **'Turn on two-factor authentication under Security first. The keys leave the server in plain text, so this needs more than your password.'**
  String get accountKeysNeedTwoFactor;

  /// No description provided for @accountKeysWarning.
  ///
  /// In en, this message translates to:
  /// **'Anyone with this file can use your providers on your bill. Keep it somewhere safe and delete it when you no longer need it.'**
  String get accountKeysWarning;

  /// No description provided for @accountImportTitle.
  ///
  /// In en, this message translates to:
  /// **'Import API keys'**
  String get accountImportTitle;

  /// No description provided for @accountImportHint.
  ///
  /// In en, this message translates to:
  /// **'Adds the connections from a key file exported from NeoRouter. Each key is checked with its provider; keys you already have are skipped.'**
  String get accountImportHint;

  /// No description provided for @accountImport.
  ///
  /// In en, this message translates to:
  /// **'Import'**
  String get accountImport;

  /// No description provided for @accountImportConfirm.
  ///
  /// In en, this message translates to:
  /// **'{count} keys found: {names}'**
  String accountImportConfirm(String count, String names);

  /// No description provided for @accountImportNotAFile.
  ///
  /// In en, this message translates to:
  /// **'This is not a NeoRouter key file.'**
  String get accountImportNotAFile;

  /// No description provided for @accountImportWorking.
  ///
  /// In en, this message translates to:
  /// **'Checking the keys with their providers …'**
  String get accountImportWorking;

  /// No description provided for @accountImportDone.
  ///
  /// In en, this message translates to:
  /// **'Import finished'**
  String get accountImportDone;

  /// No description provided for @accountImportImported.
  ///
  /// In en, this message translates to:
  /// **'Added: {names}'**
  String accountImportImported(String names);

  /// No description provided for @accountImportSkipped.
  ///
  /// In en, this message translates to:
  /// **'Already there: {names}'**
  String accountImportSkipped(String names);

  /// No description provided for @accountImportFailed.
  ///
  /// In en, this message translates to:
  /// **'Not added:'**
  String get accountImportFailed;

  /// No description provided for @accountImportNothing.
  ///
  /// In en, this message translates to:
  /// **'Nothing was added.'**
  String get accountImportNothing;

  /// No description provided for @accountDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete account'**
  String get accountDeleteTitle;

  /// No description provided for @accountDeleteHint.
  ///
  /// In en, this message translates to:
  /// **'Deletes your account with all connections, keys, settings and history. Your pools are told you left. This cannot be undone.'**
  String get accountDeleteHint;

  /// No description provided for @accountDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete account'**
  String get accountDelete;

  /// No description provided for @accountDeleteConfirm.
  ///
  /// In en, this message translates to:
  /// **'Everything in this account is deleted for good. Export your data first if you want to keep it.'**
  String get accountDeleteConfirm;

  /// No description provided for @accountDeleted.
  ///
  /// In en, this message translates to:
  /// **'Your account was deleted.'**
  String get accountDeleted;

  /// No description provided for @accountExported.
  ///
  /// In en, this message translates to:
  /// **'Downloaded.'**
  String get accountExported;

  /// No description provided for @accountLastAdmin.
  ///
  /// In en, this message translates to:
  /// **'You are the only admin. Make someone else an admin first.'**
  String get accountLastAdmin;

  /// No description provided for @accountWrongPassword.
  ///
  /// In en, this message translates to:
  /// **'The password is not correct.'**
  String get accountWrongPassword;

  /// No description provided for @accountTooManyTries.
  ///
  /// In en, this message translates to:
  /// **'Too many wrong tries. Wait a few minutes and try again.'**
  String get accountTooManyTries;

  /// No description provided for @accountTypeToConfirm.
  ///
  /// In en, this message translates to:
  /// **'Type {name} to confirm'**
  String accountTypeToConfirm(String name);

  /// No description provided for @accountKeysGroupTitle.
  ///
  /// In en, this message translates to:
  /// **'Saved API keys'**
  String get accountKeysGroupTitle;

  /// No description provided for @sessionsTitle.
  ///
  /// In en, this message translates to:
  /// **'Signed-in devices'**
  String get sessionsTitle;

  /// No description provided for @sessionsHint.
  ///
  /// In en, this message translates to:
  /// **'Sign a device out if you no longer use it or do not recognise it.'**
  String get sessionsHint;

  /// No description provided for @sessionsCurrent.
  ///
  /// In en, this message translates to:
  /// **'This device'**
  String get sessionsCurrent;

  /// No description provided for @sessionsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No signed-in devices.'**
  String get sessionsEmpty;

  /// No description provided for @sessionsUnknownDevice.
  ///
  /// In en, this message translates to:
  /// **'Unknown device'**
  String get sessionsUnknownDevice;

  /// No description provided for @sessionsSignedIn.
  ///
  /// In en, this message translates to:
  /// **'Signed in {date}'**
  String sessionsSignedIn(String date);

  /// No description provided for @emailChangeTitle.
  ///
  /// In en, this message translates to:
  /// **'Change email'**
  String get emailChangeTitle;

  /// No description provided for @emailChangeMessage.
  ///
  /// In en, this message translates to:
  /// **'Confirm with your password to use {email}.'**
  String emailChangeMessage(String email);

  /// No description provided for @emailPending.
  ///
  /// In en, this message translates to:
  /// **'{email} is waiting for confirmation. Open the link sent there.'**
  String emailPending(String email);

  /// No description provided for @emailUnconfirmed.
  ///
  /// In en, this message translates to:
  /// **'This address is not confirmed yet.'**
  String get emailUnconfirmed;

  /// No description provided for @emailResend.
  ///
  /// In en, this message translates to:
  /// **'Send link again'**
  String get emailResend;

  /// No description provided for @emailLinkSent.
  ///
  /// In en, this message translates to:
  /// **'Confirmation link sent.'**
  String get emailLinkSent;

  /// No description provided for @accountWrongCode.
  ///
  /// In en, this message translates to:
  /// **'That code did not work. A code works once, so wait for the next one.'**
  String get accountWrongCode;

  /// No description provided for @twoFactorTitle.
  ///
  /// In en, this message translates to:
  /// **'Two-factor authentication'**
  String get twoFactorTitle;

  /// No description provided for @twoFactorOn.
  ///
  /// In en, this message translates to:
  /// **'2FA on'**
  String get twoFactorOn;

  /// No description provided for @twoFactorOff.
  ///
  /// In en, this message translates to:
  /// **'2FA off'**
  String get twoFactorOff;

  /// No description provided for @twoFactorDisabledHint.
  ///
  /// In en, this message translates to:
  /// **'Ask for a code from an authenticator app at every sign-in.'**
  String get twoFactorDisabledHint;

  /// No description provided for @twoFactorEnabledHint.
  ///
  /// In en, this message translates to:
  /// **'Sign-in asks for an authenticator code. {count} recovery codes left.'**
  String twoFactorEnabledHint(String count);

  /// No description provided for @twoFactorEnable.
  ///
  /// In en, this message translates to:
  /// **'Turn on'**
  String get twoFactorEnable;

  /// No description provided for @twoFactorDisable.
  ///
  /// In en, this message translates to:
  /// **'Turn off'**
  String get twoFactorDisable;

  /// No description provided for @twoFactorNewCodes.
  ///
  /// In en, this message translates to:
  /// **'New recovery codes'**
  String get twoFactorNewCodes;

  /// No description provided for @twoFactorPasswordPrompt.
  ///
  /// In en, this message translates to:
  /// **'Confirm your password to set up two-factor authentication.'**
  String get twoFactorPasswordPrompt;

  /// No description provided for @twoFactorContinue.
  ///
  /// In en, this message translates to:
  /// **'Continue'**
  String get twoFactorContinue;

  /// No description provided for @twoFactorScanHint.
  ///
  /// In en, this message translates to:
  /// **'Scan the QR code with an authenticator app (1Password, Google Authenticator, Authy, …) or enter the key by hand. Then type the 6-digit code it shows.'**
  String get twoFactorScanHint;

  /// No description provided for @twoFactorManualKey.
  ///
  /// In en, this message translates to:
  /// **'Setup key'**
  String get twoFactorManualKey;

  /// No description provided for @twoFactorCode.
  ///
  /// In en, this message translates to:
  /// **'Authenticator code'**
  String get twoFactorCode;

  /// No description provided for @twoFactorCodeHint.
  ///
  /// In en, this message translates to:
  /// **'6-digit code or a recovery code'**
  String get twoFactorCodeHint;

  /// No description provided for @twoFactorCodeOrRecovery.
  ///
  /// In en, this message translates to:
  /// **'Authenticator or recovery code'**
  String get twoFactorCodeOrRecovery;

  /// No description provided for @twoFactorVerify.
  ///
  /// In en, this message translates to:
  /// **'Verify'**
  String get twoFactorVerify;

  /// No description provided for @twoFactorCodesHint.
  ///
  /// In en, this message translates to:
  /// **'Store these recovery codes somewhere safe. Each one works once if you lose your authenticator. They are shown only now.'**
  String get twoFactorCodesHint;

  /// No description provided for @twoFactorCodesSaved.
  ///
  /// In en, this message translates to:
  /// **'I saved them'**
  String get twoFactorCodesSaved;

  /// No description provided for @twoFactorDisablePrompt.
  ///
  /// In en, this message translates to:
  /// **'Enter your password and a current code to turn off two-factor authentication.'**
  String get twoFactorDisablePrompt;

  /// No description provided for @twoFactorNewCodesPrompt.
  ///
  /// In en, this message translates to:
  /// **'New codes replace all old ones. Enter your password and a current code.'**
  String get twoFactorNewCodesPrompt;

  /// No description provided for @twoFactorDisabledNotice.
  ///
  /// In en, this message translates to:
  /// **'Two-factor authentication is off.'**
  String get twoFactorDisabledNotice;

  /// No description provided for @twoFactorBack.
  ///
  /// In en, this message translates to:
  /// **'Use a different account'**
  String get twoFactorBack;

  /// No description provided for @twoFactorLoginTitle.
  ///
  /// In en, this message translates to:
  /// **'Two-step sign-in'**
  String get twoFactorLoginTitle;

  /// No description provided for @twoFactorLoginSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Enter the code from your authenticator app.'**
  String get twoFactorLoginSubtitle;

  /// No description provided for @currentPassword.
  ///
  /// In en, this message translates to:
  /// **'Current password'**
  String get currentPassword;

  /// No description provided for @newPassword.
  ///
  /// In en, this message translates to:
  /// **'New password'**
  String get newPassword;

  /// No description provided for @passwordChanged.
  ///
  /// In en, this message translates to:
  /// **'Password changed. Sign in again.'**
  String get passwordChanged;

  /// No description provided for @connectApps.
  ///
  /// In en, this message translates to:
  /// **'Connect your apps'**
  String get connectApps;

  /// No description provided for @connectAppsHint.
  ///
  /// In en, this message translates to:
  /// **'Replace nrt_… with one of your router keys.'**
  String get connectAppsHint;

  /// No description provided for @registrationOpenLabel.
  ///
  /// In en, this message translates to:
  /// **'Allow new registrations'**
  String get registrationOpenLabel;

  /// No description provided for @registrationOpenHint.
  ///
  /// In en, this message translates to:
  /// **'When off, only existing accounts can sign in.'**
  String get registrationOpenHint;

  /// No description provided for @users.
  ///
  /// In en, this message translates to:
  /// **'Users'**
  String get users;

  /// No description provided for @roleAdmin.
  ///
  /// In en, this message translates to:
  /// **'Admin'**
  String get roleAdmin;

  /// No description provided for @roleUser.
  ///
  /// In en, this message translates to:
  /// **'User'**
  String get roleUser;

  /// No description provided for @you.
  ///
  /// In en, this message translates to:
  /// **'you'**
  String get you;

  /// No description provided for @disableUser.
  ///
  /// In en, this message translates to:
  /// **'Disable'**
  String get disableUser;

  /// No description provided for @enableUser.
  ///
  /// In en, this message translates to:
  /// **'Enable'**
  String get enableUser;

  /// No description provided for @makeAdmin.
  ///
  /// In en, this message translates to:
  /// **'Make admin'**
  String get makeAdmin;

  /// No description provided for @makeUser.
  ///
  /// In en, this message translates to:
  /// **'Make user'**
  String get makeUser;

  /// No description provided for @deleteUserConfirm.
  ///
  /// In en, this message translates to:
  /// **'Delete {name} with all providers, keys and logs?'**
  String deleteUserConfirm(String name);

  /// No description provided for @metadataSources.
  ///
  /// In en, this message translates to:
  /// **'Model metadata'**
  String get metadataSources;

  /// No description provided for @metadataHint.
  ///
  /// In en, this message translates to:
  /// **'Prices, context sizes and intelligence estimates come from models.dev and OpenRouter. An Artificial Analysis key adds benchmark-based intelligence scores.'**
  String get metadataHint;

  /// No description provided for @aaKey.
  ///
  /// In en, this message translates to:
  /// **'Artificial Analysis API key (optional)'**
  String get aaKey;

  /// No description provided for @aaConfigured.
  ///
  /// In en, this message translates to:
  /// **'Artificial Analysis key is configured.'**
  String get aaConfigured;

  /// No description provided for @refreshMetadata.
  ///
  /// In en, this message translates to:
  /// **'Refresh metadata now'**
  String get refreshMetadata;

  /// No description provided for @metadataRefreshed.
  ///
  /// In en, this message translates to:
  /// **'Metadata refreshed.'**
  String get metadataRefreshed;

  /// No description provided for @lastFetched.
  ///
  /// In en, this message translates to:
  /// **'{source}: {time}'**
  String lastFetched(String source, String time);

  /// No description provided for @notFetched.
  ///
  /// In en, this message translates to:
  /// **'not fetched yet'**
  String get notFetched;

  /// No description provided for @navAnalytics.
  ///
  /// In en, this message translates to:
  /// **'Analytics'**
  String get navAnalytics;

  /// No description provided for @analyticsEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Insights'**
  String get analyticsEyebrow;

  /// No description provided for @analyticsTitle.
  ///
  /// In en, this message translates to:
  /// **'Analytics'**
  String get analyticsTitle;

  /// No description provided for @analyticsDescription.
  ///
  /// In en, this message translates to:
  /// **'How your traffic, latency, cost and providers behave over time.'**
  String get analyticsDescription;

  /// No description provided for @chartRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests'**
  String get chartRequests;

  /// No description provided for @chartSuccess.
  ///
  /// In en, this message translates to:
  /// **'Successful'**
  String get chartSuccess;

  /// No description provided for @chartErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get chartErrors;

  /// No description provided for @chartLatency.
  ///
  /// In en, this message translates to:
  /// **'Latency'**
  String get chartLatency;

  /// No description provided for @chartP50.
  ///
  /// In en, this message translates to:
  /// **'p50'**
  String get chartP50;

  /// No description provided for @chartP95.
  ///
  /// In en, this message translates to:
  /// **'p95'**
  String get chartP95;

  /// No description provided for @chartTokens.
  ///
  /// In en, this message translates to:
  /// **'Tokens'**
  String get chartTokens;

  /// No description provided for @chartInput.
  ///
  /// In en, this message translates to:
  /// **'Input'**
  String get chartInput;

  /// No description provided for @chartOutput.
  ///
  /// In en, this message translates to:
  /// **'Output'**
  String get chartOutput;

  /// No description provided for @chartCost.
  ///
  /// In en, this message translates to:
  /// **'Cost (USD)'**
  String get chartCost;

  /// No description provided for @chartFreeShare.
  ///
  /// In en, this message translates to:
  /// **'Served free'**
  String get chartFreeShare;

  /// No description provided for @providerShare.
  ///
  /// In en, this message translates to:
  /// **'Traffic by provider'**
  String get providerShare;

  /// No description provided for @modelTable.
  ///
  /// In en, this message translates to:
  /// **'Models'**
  String get modelTable;

  /// No description provided for @keyUsage.
  ///
  /// In en, this message translates to:
  /// **'Router keys'**
  String get keyUsage;

  /// No description provided for @apiFormats.
  ///
  /// In en, this message translates to:
  /// **'API formats'**
  String get apiFormats;

  /// No description provided for @attemptOutcomes.
  ///
  /// In en, this message translates to:
  /// **'Attempt outcomes'**
  String get attemptOutcomes;

  /// No description provided for @attemptOutcomesHint.
  ///
  /// In en, this message translates to:
  /// **'Every upstream attempt, including fallbacks and hedges.'**
  String get attemptOutcomesHint;

  /// No description provided for @latencyDistribution.
  ///
  /// In en, this message translates to:
  /// **'Latency distribution'**
  String get latencyDistribution;

  /// No description provided for @colRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests'**
  String get colRequests;

  /// No description provided for @colSuccess.
  ///
  /// In en, this message translates to:
  /// **'Success'**
  String get colSuccess;

  /// No description provided for @colLatency.
  ///
  /// In en, this message translates to:
  /// **'p50 / p95'**
  String get colLatency;

  /// No description provided for @colTokens.
  ///
  /// In en, this message translates to:
  /// **'Tokens'**
  String get colTokens;

  /// No description provided for @colCost.
  ///
  /// In en, this message translates to:
  /// **'Cost'**
  String get colCost;

  /// No description provided for @upTo.
  ///
  /// In en, this message translates to:
  /// **'≤ {value}'**
  String upTo(String value);

  /// No description provided for @over.
  ///
  /// In en, this message translates to:
  /// **'> {value}'**
  String over(String value);

  /// No description provided for @fetchModels.
  ///
  /// In en, this message translates to:
  /// **'Fetch models'**
  String get fetchModels;

  /// No description provided for @modelsFound.
  ///
  /// In en, this message translates to:
  /// **'{count} models found'**
  String modelsFound(String count);

  /// No description provided for @modelsFetchFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not list models: {message}'**
  String modelsFetchFailed(String message);

  /// No description provided for @manualModels.
  ///
  /// In en, this message translates to:
  /// **'Additional model ids (one per line)'**
  String get manualModels;

  /// No description provided for @manualModelsHint.
  ///
  /// In en, this message translates to:
  /// **'Used when the endpoint has no /models list or misses some models.'**
  String get manualModelsHint;

  /// No description provided for @authHeaderLabel.
  ///
  /// In en, this message translates to:
  /// **'Key header (empty = Authorization: Bearer)'**
  String get authHeaderLabel;

  /// No description provided for @customHeaders.
  ///
  /// In en, this message translates to:
  /// **'Extra headers (Name: value, one per line)'**
  String get customHeaders;

  /// No description provided for @modelsPathLabel.
  ///
  /// In en, this message translates to:
  /// **'Models path (empty = /models)'**
  String get modelsPathLabel;

  /// No description provided for @advancedOptions.
  ///
  /// In en, this message translates to:
  /// **'Advanced'**
  String get advancedOptions;

  /// No description provided for @keyStatus.
  ///
  /// In en, this message translates to:
  /// **'Key: {status}'**
  String keyStatus(String status);

  /// No description provided for @connectOpenRouter.
  ///
  /// In en, this message translates to:
  /// **'Connect with OpenRouter'**
  String get connectOpenRouter;

  /// No description provided for @connectOpenRouterHint.
  ///
  /// In en, this message translates to:
  /// **'One click: sign in at OpenRouter and the key is created and stored automatically.'**
  String get connectOpenRouterHint;

  /// No description provided for @orManualKey.
  ///
  /// In en, this message translates to:
  /// **'or paste a key'**
  String get orManualKey;

  /// No description provided for @openRouterConnected.
  ///
  /// In en, this message translates to:
  /// **'OpenRouter connected – models imported.'**
  String get openRouterConnected;

  /// No description provided for @openRouterFailed.
  ///
  /// In en, this message translates to:
  /// **'OpenRouter connection failed: {message}'**
  String openRouterFailed(String message);

  /// No description provided for @navAdmin.
  ///
  /// In en, this message translates to:
  /// **'Admin'**
  String get navAdmin;

  /// No description provided for @adminDescription.
  ///
  /// In en, this message translates to:
  /// **'Run this server: accounts, sign-ups, server details, local models and model metadata.'**
  String get adminDescription;

  /// No description provided for @adminSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search admin settings, e.g. registration'**
  String get adminSearchHint;

  /// No description provided for @nothingMatches.
  ///
  /// In en, this message translates to:
  /// **'Nothing matches'**
  String get nothingMatches;

  /// No description provided for @registrationTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign-ups'**
  String get registrationTitle;

  /// No description provided for @usersCount.
  ///
  /// In en, this message translates to:
  /// **'{count} accounts on this server.'**
  String usersCount(String count);

  /// No description provided for @updatesTitle.
  ///
  /// In en, this message translates to:
  /// **'Updates'**
  String get updatesTitle;

  /// No description provided for @updatesHint.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter updates itself from GitHub. Your settings, keys and usage are kept.'**
  String get updatesHint;

  /// No description provided for @updateChannel.
  ///
  /// In en, this message translates to:
  /// **'Channel'**
  String get updateChannel;

  /// No description provided for @updateChannelHint.
  ///
  /// In en, this message translates to:
  /// **'Stable follows main. Beta gets new features first.'**
  String get updateChannelHint;

  /// No description provided for @channelStable.
  ///
  /// In en, this message translates to:
  /// **'Stable'**
  String get channelStable;

  /// No description provided for @channelBeta.
  ///
  /// In en, this message translates to:
  /// **'Beta'**
  String get channelBeta;

  /// No description provided for @updateCheckNow.
  ///
  /// In en, this message translates to:
  /// **'Check now'**
  String get updateCheckNow;

  /// No description provided for @updateNeverChecked.
  ///
  /// In en, this message translates to:
  /// **'Not checked yet'**
  String get updateNeverChecked;

  /// No description provided for @updateUpToDate.
  ///
  /// In en, this message translates to:
  /// **'You have the latest version'**
  String get updateUpToDate;

  /// No description provided for @updateCheckFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t reach GitHub. Showing the last result.'**
  String get updateCheckFailed;

  /// No description provided for @updateContainerTitle.
  ///
  /// In en, this message translates to:
  /// **'Runs from a container image'**
  String get updateContainerTitle;

  /// No description provided for @updateContainerHint.
  ///
  /// In en, this message translates to:
  /// **'Update the image instead of the code inside it. Data on the volume is kept.'**
  String get updateContainerHint;

  /// No description provided for @updateNotGitTitle.
  ///
  /// In en, this message translates to:
  /// **'Can\'t update itself'**
  String get updateNotGitTitle;

  /// No description provided for @updateNotGitHint.
  ///
  /// In en, this message translates to:
  /// **'This install did not come from Git. Run neorouter update in a terminal.'**
  String get updateNotGitHint;

  /// No description provided for @updateDetails.
  ///
  /// In en, this message translates to:
  /// **'Details of the last update'**
  String get updateDetails;

  /// No description provided for @updateReadyTitle.
  ///
  /// In en, this message translates to:
  /// **'Version {version} is ready'**
  String updateReadyTitle(String version);

  /// No description provided for @updateReadySubtitle.
  ///
  /// In en, this message translates to:
  /// **'You have {current} · {channel} channel'**
  String updateReadySubtitle(String current, String channel);

  /// No description provided for @updateNow.
  ///
  /// In en, this message translates to:
  /// **'Update now'**
  String get updateNow;

  /// No description provided for @updateWhatsNew.
  ///
  /// In en, this message translates to:
  /// **'What\'s new'**
  String get updateWhatsNew;

  /// No description provided for @updateConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Update to {version}?'**
  String updateConfirmTitle(String version);

  /// No description provided for @updateConfirmMessage.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter saves a backup, installs the new version and restarts. This takes a few minutes. If anything fails, it goes back to the current version.'**
  String get updateConfirmMessage;

  /// No description provided for @updatingTitle.
  ///
  /// In en, this message translates to:
  /// **'Updating NeoRouter'**
  String get updatingTitle;

  /// No description provided for @updatingToTitle.
  ///
  /// In en, this message translates to:
  /// **'Updating to {version}'**
  String updatingToTitle(String version);

  /// No description provided for @updateReconnecting.
  ///
  /// In en, this message translates to:
  /// **'Restarting NeoRouter…'**
  String get updateReconnecting;

  /// No description provided for @updateHandsOff.
  ///
  /// In en, this message translates to:
  /// **'Nothing to do here. This page reconnects by itself when NeoRouter is back.'**
  String get updateHandsOff;

  /// No description provided for @updateDoneTitle.
  ///
  /// In en, this message translates to:
  /// **'Updated to {version}'**
  String updateDoneTitle(String version);

  /// No description provided for @updateDoneReloading.
  ///
  /// In en, this message translates to:
  /// **'Reloading the app to load the new version…'**
  String get updateDoneReloading;

  /// No description provided for @updateReload.
  ///
  /// In en, this message translates to:
  /// **'Reload'**
  String get updateReload;

  /// No description provided for @updateFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'The update did not finish'**
  String get updateFailedTitle;

  /// No description provided for @serverInfoHint.
  ///
  /// In en, this message translates to:
  /// **'What this NeoRouter instance runs and where apps reach it.'**
  String get serverInfoHint;

  /// No description provided for @versionLabel.
  ///
  /// In en, this message translates to:
  /// **'Version'**
  String get versionLabel;

  /// No description provided for @capabilitiesLabel.
  ///
  /// In en, this message translates to:
  /// **'Capabilities'**
  String get capabilitiesLabel;

  /// No description provided for @settingsSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search settings'**
  String get settingsSearchHint;

  /// No description provided for @settingsScopeApp.
  ///
  /// In en, this message translates to:
  /// **'This app'**
  String get settingsScopeApp;

  /// No description provided for @settingsScopeAppHint.
  ///
  /// In en, this message translates to:
  /// **'Applies to this browser'**
  String get settingsScopeAppHint;

  /// No description provided for @settingsScopeYouHint.
  ///
  /// In en, this message translates to:
  /// **'Saved to your account'**
  String get settingsScopeYouHint;

  /// No description provided for @settingsSavedOnSubmit.
  ///
  /// In en, this message translates to:
  /// **'Saved when you press Save'**
  String get settingsSavedOnSubmit;

  /// No description provided for @navHome.
  ///
  /// In en, this message translates to:
  /// **'Home'**
  String get navHome;

  /// No description provided for @navActivity.
  ///
  /// In en, this message translates to:
  /// **'Activity'**
  String get navActivity;

  /// No description provided for @navSectionServer.
  ///
  /// In en, this message translates to:
  /// **'Server'**
  String get navSectionServer;

  /// No description provided for @capChat.
  ///
  /// In en, this message translates to:
  /// **'Chat'**
  String get capChat;

  /// No description provided for @capEmbedding.
  ///
  /// In en, this message translates to:
  /// **'Embeddings'**
  String get capEmbedding;

  /// No description provided for @capRerank.
  ///
  /// In en, this message translates to:
  /// **'Ranking'**
  String get capRerank;

  /// No description provided for @capImage.
  ///
  /// In en, this message translates to:
  /// **'Images'**
  String get capImage;

  /// No description provided for @capAudio.
  ///
  /// In en, this message translates to:
  /// **'Audio'**
  String get capAudio;

  /// No description provided for @capSpeech.
  ///
  /// In en, this message translates to:
  /// **'Speech'**
  String get capSpeech;

  /// No description provided for @capSearch.
  ///
  /// In en, this message translates to:
  /// **'Web search'**
  String get capSearch;

  /// No description provided for @capTranscription.
  ///
  /// In en, this message translates to:
  /// **'Transcription'**
  String get capTranscription;

  /// No description provided for @capVideo.
  ///
  /// In en, this message translates to:
  /// **'Video'**
  String get capVideo;

  /// No description provided for @capModeration.
  ///
  /// In en, this message translates to:
  /// **'System One models'**
  String get capModeration;

  /// No description provided for @capOther.
  ///
  /// In en, this message translates to:
  /// **'Other'**
  String get capOther;

  /// No description provided for @capChatHint.
  ///
  /// In en, this message translates to:
  /// **'Text and vision models that answer messages.'**
  String get capChatHint;

  /// No description provided for @capEmbeddingHint.
  ///
  /// In en, this message translates to:
  /// **'Turn text into vectors for search and memory.'**
  String get capEmbeddingHint;

  /// No description provided for @capRerankHint.
  ///
  /// In en, this message translates to:
  /// **'Sort search results by relevance.'**
  String get capRerankHint;

  /// No description provided for @capImageHint.
  ///
  /// In en, this message translates to:
  /// **'Create and edit images.'**
  String get capImageHint;

  /// No description provided for @capAudioHint.
  ///
  /// In en, this message translates to:
  /// **'Speech to text, text to speech and music.'**
  String get capAudioHint;

  /// No description provided for @capSpeechHint.
  ///
  /// In en, this message translates to:
  /// **'Read text aloud in a natural voice.'**
  String get capSpeechHint;

  /// No description provided for @capSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Find current pages on the web, for you and as a tool for chat models.'**
  String get capSearchHint;

  /// No description provided for @capTranscriptionHint.
  ///
  /// In en, this message translates to:
  /// **'Turn recordings into text and subtitles.'**
  String get capTranscriptionHint;

  /// No description provided for @capVideoHint.
  ///
  /// In en, this message translates to:
  /// **'Create short videos from a description.'**
  String get capVideoHint;

  /// No description provided for @capLive.
  ///
  /// In en, this message translates to:
  /// **'Live voice'**
  String get capLive;

  /// No description provided for @capLiveHint.
  ///
  /// In en, this message translates to:
  /// **'Talk in real time: the model listens and answers with its own voice.'**
  String get capLiveHint;

  /// No description provided for @capModerationHint.
  ///
  /// In en, this message translates to:
  /// **'Fast decision models such as Jev: they classify, check and decide in a split second instead of writing long answers.'**
  String get capModerationHint;

  /// No description provided for @capOtherHint.
  ///
  /// In en, this message translates to:
  /// **'Specialised models such as translation or document parsing.'**
  String get capOtherHint;

  /// No description provided for @capComingSoon.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter already found {count} of these models in your connections and will route them in a coming update.'**
  String capComingSoon(String count);

  /// No description provided for @capSoon.
  ///
  /// In en, this message translates to:
  /// **'Soon'**
  String get capSoon;

  /// No description provided for @greetMorning.
  ///
  /// In en, this message translates to:
  /// **'Good morning, {name}'**
  String greetMorning(String name);

  /// No description provided for @greetAfternoon.
  ///
  /// In en, this message translates to:
  /// **'Good afternoon, {name}'**
  String greetAfternoon(String name);

  /// No description provided for @greetEvening.
  ///
  /// In en, this message translates to:
  /// **'Good evening, {name}'**
  String greetEvening(String name);

  /// No description provided for @homeStatusOk.
  ///
  /// In en, this message translates to:
  /// **'Everything is running. {count} connections are working.'**
  String homeStatusOk(String count);

  /// No description provided for @homeStatusIssue.
  ///
  /// In en, this message translates to:
  /// **'1 connection needs your attention. Requests use the others meanwhile.'**
  String get homeStatusIssue;

  /// No description provided for @homeStatusIssues.
  ///
  /// In en, this message translates to:
  /// **'{count} connections need your attention. Requests use the others meanwhile.'**
  String homeStatusIssues(String count);

  /// No description provided for @homeStatusEmpty.
  ///
  /// In en, this message translates to:
  /// **'Connect an AI provider to get started.'**
  String get homeStatusEmpty;

  /// No description provided for @homeLast7Days.
  ///
  /// In en, this message translates to:
  /// **'Last 7 days'**
  String get homeLast7Days;

  /// No description provided for @metricRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests'**
  String get metricRequests;

  /// No description provided for @metricAnswered.
  ///
  /// In en, this message translates to:
  /// **'Answered'**
  String get metricAnswered;

  /// No description provided for @metricSpent.
  ///
  /// In en, this message translates to:
  /// **'Spent'**
  String get metricSpent;

  /// No description provided for @metricFreeShare.
  ///
  /// In en, this message translates to:
  /// **'{percent} % free'**
  String metricFreeShare(String percent);

  /// No description provided for @metricResponse.
  ///
  /// In en, this message translates to:
  /// **'Avg. response time'**
  String get metricResponse;

  /// No description provided for @homeSeeAll.
  ///
  /// In en, this message translates to:
  /// **'See all'**
  String get homeSeeAll;

  /// No description provided for @homeRecentActivity.
  ///
  /// In en, this message translates to:
  /// **'Recent activity'**
  String get homeRecentActivity;

  /// No description provided for @homeModelsLine.
  ///
  /// In en, this message translates to:
  /// **'{total} models · {free} free'**
  String homeModelsLine(String total, String free);

  /// No description provided for @homeUseTitle.
  ///
  /// In en, this message translates to:
  /// **'Use NeoRouter in your apps'**
  String get homeUseTitle;

  /// No description provided for @homeUseBody.
  ///
  /// In en, this message translates to:
  /// **'Paste this address and one of your API keys into any app that works with OpenAI or Claude.'**
  String get homeUseBody;

  /// No description provided for @homeGetKey.
  ///
  /// In en, this message translates to:
  /// **'Get an API key'**
  String get homeGetKey;

  /// No description provided for @homeShowExamples.
  ///
  /// In en, this message translates to:
  /// **'Show code examples'**
  String get homeShowExamples;

  /// No description provided for @homeHideExamples.
  ///
  /// In en, this message translates to:
  /// **'Hide code examples'**
  String get homeHideExamples;

  /// No description provided for @setupTitle.
  ///
  /// In en, this message translates to:
  /// **'Finish setting up'**
  String get setupTitle;

  /// No description provided for @setupProgress.
  ///
  /// In en, this message translates to:
  /// **'{done} of {total} done'**
  String setupProgress(String done, String total);

  /// No description provided for @setupStep1Title.
  ///
  /// In en, this message translates to:
  /// **'Connect an AI provider'**
  String get setupStep1Title;

  /// No description provided for @setupStep1Body.
  ///
  /// In en, this message translates to:
  /// **'Add a key from Groq, Google, OpenRouter or another provider. NeoRouter finds all its models.'**
  String get setupStep1Body;

  /// No description provided for @setupStep2Title.
  ///
  /// In en, this message translates to:
  /// **'Create an API key'**
  String get setupStep2Title;

  /// No description provided for @setupStep2Body.
  ///
  /// In en, this message translates to:
  /// **'One key for your apps, optionally limited to free models or a budget.'**
  String get setupStep2Body;

  /// No description provided for @setupStep3Title.
  ///
  /// In en, this message translates to:
  /// **'Send your first message'**
  String get setupStep3Title;

  /// No description provided for @setupStep3Body.
  ///
  /// In en, this message translates to:
  /// **'Try it in the Playground.'**
  String get setupStep3Body;

  /// No description provided for @setupStart.
  ///
  /// In en, this message translates to:
  /// **'Start'**
  String get setupStart;

  /// No description provided for @problemTitle.
  ///
  /// In en, this message translates to:
  /// **'{name} needs attention'**
  String problemTitle(String name);

  /// No description provided for @problemFailingTitle.
  ///
  /// In en, this message translates to:
  /// **'{name} is not answering'**
  String problemFailingTitle(String name);

  /// No description provided for @problemFailing.
  ///
  /// In en, this message translates to:
  /// **'{successes} of {attempts} attempts worked in the last day.'**
  String problemFailing(String successes, String attempts);

  /// No description provided for @problemCapacityTitle.
  ///
  /// In en, this message translates to:
  /// **'Many requests go unanswered'**
  String get problemCapacityTitle;

  /// No description provided for @problemCapacity.
  ///
  /// In en, this message translates to:
  /// **'{failed} of {requests} failed in the last day. Your connections cannot keep up: connect more, or send less.'**
  String problemCapacity(String failed, String requests);

  /// No description provided for @problemKeyRejected.
  ///
  /// In en, this message translates to:
  /// **'The provider rejected the key. Update it to use this connection again.'**
  String get problemKeyRejected;

  /// No description provided for @requestFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed: {reason}'**
  String requestFailed(String reason);

  /// No description provided for @agoNow.
  ///
  /// In en, this message translates to:
  /// **'just now'**
  String get agoNow;

  /// No description provided for @agoMinutes.
  ///
  /// In en, this message translates to:
  /// **'{count} min ago'**
  String agoMinutes(String count);

  /// No description provided for @agoHours.
  ///
  /// In en, this message translates to:
  /// **'{count} h ago'**
  String agoHours(String count);

  /// No description provided for @activityDescription.
  ///
  /// In en, this message translates to:
  /// **'What your apps asked for and how NeoRouter answered. Only metadata is kept – never your messages.'**
  String get activityDescription;

  /// No description provided for @tabOverview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get tabOverview;

  /// No description provided for @tabRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests'**
  String get tabRequests;

  /// No description provided for @keyMaxPriceTitle.
  ///
  /// In en, this message translates to:
  /// **'Max price per million tokens'**
  String get keyMaxPriceTitle;

  /// No description provided for @keyMaxPricePerMillion.
  ///
  /// In en, this message translates to:
  /// **'per million tokens'**
  String get keyMaxPricePerMillion;

  /// No description provided for @tabLearned.
  ///
  /// In en, this message translates to:
  /// **'Learned'**
  String get tabLearned;

  /// No description provided for @learnedEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'Nothing learned yet'**
  String get learnedEmptyTitle;

  /// No description provided for @learnedEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter learns from every answer. Send a few requests and watch this fill up.'**
  String get learnedEmptyMessage;

  /// No description provided for @learnedExperience.
  ///
  /// In en, this message translates to:
  /// **'Experience'**
  String get learnedExperience;

  /// No description provided for @learnedExperienceCaption.
  ///
  /// In en, this message translates to:
  /// **'recent answers'**
  String get learnedExperienceCaption;

  /// No description provided for @learnedKnowHow.
  ///
  /// In en, this message translates to:
  /// **'Kinds of work'**
  String get learnedKnowHow;

  /// No description provided for @learnedKnowHowCaption.
  ///
  /// In en, this message translates to:
  /// **'{count} models compared'**
  String learnedKnowHowCaption(String count);

  /// No description provided for @learnedRescued.
  ///
  /// In en, this message translates to:
  /// **'Rescued'**
  String get learnedRescued;

  /// No description provided for @learnedRescuedCaption.
  ///
  /// In en, this message translates to:
  /// **'by a backup, 30 days'**
  String get learnedRescuedCaption;

  /// No description provided for @learnedFirstTry.
  ///
  /// In en, this message translates to:
  /// **'First choice answered'**
  String get learnedFirstTry;

  /// No description provided for @learnedFirstTryCaption.
  ///
  /// In en, this message translates to:
  /// **'when a model was free'**
  String get learnedFirstTryCaption;

  /// No description provided for @learnedUpFrom.
  ///
  /// In en, this message translates to:
  /// **'up from {value}'**
  String learnedUpFrom(String value);

  /// No description provided for @learnedWas.
  ///
  /// In en, this message translates to:
  /// **'was {value}'**
  String learnedWas(String value);

  /// No description provided for @learnedCurveTitle.
  ///
  /// In en, this message translates to:
  /// **'How often its first choice answers'**
  String get learnedCurveTitle;

  /// No description provided for @learnedNoCapacity.
  ///
  /// In en, this message translates to:
  /// **'{count} requests found no model free in 30 days'**
  String learnedNoCapacity(String count);

  /// No description provided for @learnedMapTitle.
  ///
  /// In en, this message translates to:
  /// **'What works for what'**
  String get learnedMapTitle;

  /// No description provided for @learnedMapHelp.
  ///
  /// In en, this message translates to:
  /// **'Every model you can use right now, scored out of 100 for each kind of work: benchmarks first, then your ratings, measured speed and how reliably it answered. Move the slider to weigh them differently. Price is not part of it.'**
  String get learnedMapHelp;

  /// No description provided for @learnedSources.
  ///
  /// In en, this message translates to:
  /// **'Benchmarks: Artificial Analysis; OpenRouter (openrouter.ai), CC BY 4.0.'**
  String get learnedSources;

  /// No description provided for @learnedNotTried.
  ///
  /// In en, this message translates to:
  /// **'Not tried yet: benchmarks only'**
  String get learnedNotTried;

  /// No description provided for @learnedBestLineNew.
  ///
  /// In en, this message translates to:
  /// **'{score} of 100 · not tried yet, benchmarks only'**
  String learnedBestLineNew(String score);

  /// No description provided for @learnedTuneTitle.
  ///
  /// In en, this message translates to:
  /// **'Best for what you need'**
  String get learnedTuneTitle;

  /// No description provided for @learnedTuneFast.
  ///
  /// In en, this message translates to:
  /// **'Speed'**
  String get learnedTuneFast;

  /// No description provided for @learnedTuneBalanced.
  ///
  /// In en, this message translates to:
  /// **'Balanced'**
  String get learnedTuneBalanced;

  /// No description provided for @learnedTuneSmart.
  ///
  /// In en, this message translates to:
  /// **'Quality'**
  String get learnedTuneSmart;

  /// No description provided for @learnedTuneFree.
  ///
  /// In en, this message translates to:
  /// **'Free only'**
  String get learnedTuneFree;

  /// No description provided for @learnedTuneNoFree.
  ///
  /// In en, this message translates to:
  /// **'No free model has answered yet.'**
  String get learnedTuneNoFree;

  /// No description provided for @learnedLegendWorse.
  ///
  /// In en, this message translates to:
  /// **'Lower'**
  String get learnedLegendWorse;

  /// No description provided for @learnedLegendBetter.
  ///
  /// In en, this message translates to:
  /// **'Higher'**
  String get learnedLegendBetter;

  /// No description provided for @learnedLegendBest.
  ///
  /// In en, this message translates to:
  /// **'Best'**
  String get learnedLegendBest;

  /// No description provided for @learnedLegendEstimated.
  ///
  /// In en, this message translates to:
  /// **'~ partly estimated, no benchmark'**
  String get learnedLegendEstimated;

  /// No description provided for @learnedLegendFails.
  ///
  /// In en, this message translates to:
  /// **'Often fails for you'**
  String get learnedLegendFails;

  /// No description provided for @learnedCellScore.
  ///
  /// In en, this message translates to:
  /// **'Score: {value} of 100'**
  String learnedCellScore(String value);

  /// No description provided for @learnedCellBenchmark.
  ///
  /// In en, this message translates to:
  /// **'Benchmarks and ratings: {value}'**
  String learnedCellBenchmark(String value);

  /// No description provided for @learnedCellEstimate.
  ///
  /// In en, this message translates to:
  /// **'Estimated quality: {value}, no benchmark yet'**
  String learnedCellEstimate(String value);

  /// No description provided for @learnedCellSpeed.
  ///
  /// In en, this message translates to:
  /// **'Speed: {value}'**
  String learnedCellSpeed(String value);

  /// No description provided for @learnedBestLine.
  ///
  /// In en, this message translates to:
  /// **'{score} of 100 · {rate} worked · {answers} answers'**
  String learnedBestLine(String score, String rate, String answers);

  /// No description provided for @learnedCellLine.
  ///
  /// In en, this message translates to:
  /// **'{rate} worked · {answers} answers'**
  String learnedCellLine(String rate, String answers);

  /// No description provided for @learnedCellVotes.
  ///
  /// In en, this message translates to:
  /// **'Rated {liked} up, {disliked} down'**
  String learnedCellVotes(String liked, String disliked);

  /// No description provided for @learnedBestTitle.
  ///
  /// In en, this message translates to:
  /// **'Best for each kind of work'**
  String get learnedBestTitle;

  /// No description provided for @learnedFastestTitle.
  ///
  /// In en, this message translates to:
  /// **'Fastest it has measured'**
  String get learnedFastestTitle;

  /// No description provided for @learnedWorked.
  ///
  /// In en, this message translates to:
  /// **'{rate} worked'**
  String learnedWorked(String rate);

  /// No description provided for @learnedFoundTitle.
  ///
  /// In en, this message translates to:
  /// **'Found out on its own'**
  String get learnedFoundTitle;

  /// No description provided for @learnedRhythmTitle.
  ///
  /// In en, this message translates to:
  /// **'Your weekly rhythm'**
  String get learnedRhythmTitle;

  /// No description provided for @learnedRhythmHelp.
  ///
  /// In en, this message translates to:
  /// **'When you send requests, learned from the last two weeks. Free limits are paced so they last through your busy hours.'**
  String get learnedRhythmHelp;

  /// No description provided for @learnedRhythmPeak.
  ///
  /// In en, this message translates to:
  /// **'Busiest: {when}'**
  String learnedRhythmPeak(String when);

  /// No description provided for @learnedRhythmCell.
  ///
  /// In en, this message translates to:
  /// **'{when}: {share} of your requests'**
  String learnedRhythmCell(String when, String share);

  /// No description provided for @learnedRhythmQuiet.
  ///
  /// In en, this message translates to:
  /// **'Quiet'**
  String get learnedRhythmQuiet;

  /// No description provided for @learnedRhythmBusy.
  ///
  /// In en, this message translates to:
  /// **'Busy'**
  String get learnedRhythmBusy;

  /// No description provided for @learnedRhythmNow.
  ///
  /// In en, this message translates to:
  /// **'Now'**
  String get learnedRhythmNow;

  /// No description provided for @learnedRaceTitle.
  ///
  /// In en, this message translates to:
  /// **'How long an answer takes'**
  String get learnedRaceTitle;

  /// No description provided for @learnedRaceHelp.
  ///
  /// In en, this message translates to:
  /// **'A typical request of yours, timed from what each model measured while streaming: the wait for the first word, then the writing. Routing prefers models that finish sooner.'**
  String get learnedRaceHelp;

  /// No description provided for @learnedRaceTypical.
  ///
  /// In en, this message translates to:
  /// **'Typical'**
  String get learnedRaceTypical;

  /// No description provided for @learnedRaceTokens.
  ///
  /// In en, this message translates to:
  /// **'About {tokens} tokens of answer'**
  String learnedRaceTokens(String tokens);

  /// No description provided for @learnedRaceGuess.
  ///
  /// In en, this message translates to:
  /// **'Too little history yet, so this uses a general answer length.'**
  String get learnedRaceGuess;

  /// No description provided for @learnedRaceReplay.
  ///
  /// In en, this message translates to:
  /// **'Replay'**
  String get learnedRaceReplay;

  /// No description provided for @learnedRaceFirstWord.
  ///
  /// In en, this message translates to:
  /// **'Waiting for the first word'**
  String get learnedRaceFirstWord;

  /// No description provided for @learnedRaceWriting.
  ///
  /// In en, this message translates to:
  /// **'Writing'**
  String get learnedRaceWriting;

  /// No description provided for @learnedRaceDetail.
  ///
  /// In en, this message translates to:
  /// **'{first} until the first word, then {tps} tokens a second · {sure} sure'**
  String learnedRaceDetail(String first, String tps, String sure);

  /// No description provided for @learnedRaceEmpty.
  ///
  /// In en, this message translates to:
  /// **'Streamed answers teach it how fast each model writes. Nothing measured yet.'**
  String get learnedRaceEmpty;

  /// No description provided for @learnedMemoryTitle.
  ///
  /// In en, this message translates to:
  /// **'How it forgets'**
  String get learnedMemoryTitle;

  /// No description provided for @learnedMemoryHelp.
  ///
  /// In en, this message translates to:
  /// **'Recent answers count most. After {hours} hours an answer counts half, so a model that failed yesterday can earn its way back.'**
  String learnedMemoryHelp(String hours);

  /// No description provided for @learnedMemoryAge.
  ///
  /// In en, this message translates to:
  /// **'Since its last answer'**
  String get learnedMemoryAge;

  /// No description provided for @learnedMemoryWeight.
  ///
  /// In en, this message translates to:
  /// **'Still counts'**
  String get learnedMemoryWeight;

  /// No description provided for @learnedMemoryDot.
  ///
  /// In en, this message translates to:
  /// **'{name}: last answer {ago}, counts {weight}'**
  String learnedMemoryDot(String name, String ago, String weight);

  /// No description provided for @learnedMemoryHours.
  ///
  /// In en, this message translates to:
  /// **'{hours} h'**
  String learnedMemoryHours(String hours);

  /// No description provided for @learnedAdvancedTitle.
  ///
  /// In en, this message translates to:
  /// **'Advanced'**
  String get learnedAdvancedTitle;

  /// No description provided for @learnedAdvancedHint.
  ///
  /// In en, this message translates to:
  /// **'The raw numbers behind the charts'**
  String get learnedAdvancedHint;

  /// No description provided for @learnedSpeedMapTitle.
  ///
  /// In en, this message translates to:
  /// **'Speed map'**
  String get learnedSpeedMapTitle;

  /// No description provided for @learnedSpeedMapHelp.
  ///
  /// In en, this message translates to:
  /// **'Each dot is a model. Further left starts sooner, higher writes faster. Bigger dots have more measurements, faint ones are few or old.'**
  String get learnedSpeedMapHelp;

  /// No description provided for @learnedSpeedMapX.
  ///
  /// In en, this message translates to:
  /// **'Time to first token'**
  String get learnedSpeedMapX;

  /// No description provided for @learnedSpeedMapY.
  ///
  /// In en, this message translates to:
  /// **'Tokens per second'**
  String get learnedSpeedMapY;

  /// No description provided for @learnedForecastTitle.
  ///
  /// In en, this message translates to:
  /// **'Expected answer length'**
  String get learnedForecastTitle;

  /// No description provided for @learnedForecastHelp.
  ///
  /// In en, this message translates to:
  /// **'Tokens of answer it expects, by kind of work and prompt length. Faint cells rest on few answers and lean on the broader estimate.'**
  String get learnedForecastHelp;

  /// No description provided for @learnedForecastAny.
  ///
  /// In en, this message translates to:
  /// **'Any kind'**
  String get learnedForecastAny;

  /// No description provided for @learnedForecastUpTo.
  ///
  /// In en, this message translates to:
  /// **'≤ {tokens}'**
  String learnedForecastUpTo(String tokens);

  /// No description provided for @learnedForecastPrompt.
  ///
  /// In en, this message translates to:
  /// **'Prompt tokens'**
  String get learnedForecastPrompt;

  /// No description provided for @learnedForecastFooter.
  ///
  /// In en, this message translates to:
  /// **'{samples} weighted answers · {sure} confident'**
  String learnedForecastFooter(String samples, String sure);

  /// No description provided for @learnedForecastCell.
  ///
  /// In en, this message translates to:
  /// **'{tokens} tokens from {samples} weighted answers'**
  String learnedForecastCell(String tokens, String samples);

  /// No description provided for @learnedTableTitle.
  ///
  /// In en, this message translates to:
  /// **'Per model'**
  String get learnedTableTitle;

  /// No description provided for @learnedColModel.
  ///
  /// In en, this message translates to:
  /// **'Model'**
  String get learnedColModel;

  /// No description provided for @learnedColWorked.
  ///
  /// In en, this message translates to:
  /// **'Worked'**
  String get learnedColWorked;

  /// No description provided for @learnedColAnswers.
  ///
  /// In en, this message translates to:
  /// **'Answers'**
  String get learnedColAnswers;

  /// No description provided for @learnedColLatency.
  ///
  /// In en, this message translates to:
  /// **'Latency'**
  String get learnedColLatency;

  /// No description provided for @learnedColFirst.
  ///
  /// In en, this message translates to:
  /// **'First token'**
  String get learnedColFirst;

  /// No description provided for @learnedColTps.
  ///
  /// In en, this message translates to:
  /// **'Tokens/s'**
  String get learnedColTps;

  /// No description provided for @learnedColSure.
  ///
  /// In en, this message translates to:
  /// **'Confidence'**
  String get learnedColSure;

  /// No description provided for @learnedColLast.
  ///
  /// In en, this message translates to:
  /// **'Last seen'**
  String get learnedColLast;

  /// No description provided for @learnedTableHint.
  ///
  /// In en, this message translates to:
  /// **'Answers are weighted: older ones count less.'**
  String get learnedTableHint;

  /// No description provided for @learnedSettingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get learnedSettingsTitle;

  /// No description provided for @learnedSetOutcome.
  ///
  /// In en, this message translates to:
  /// **'An answer counts half after'**
  String get learnedSetOutcome;

  /// No description provided for @learnedSetPenalty.
  ///
  /// In en, this message translates to:
  /// **'A short outage fades by half after'**
  String get learnedSetPenalty;

  /// No description provided for @learnedSetWindow.
  ///
  /// In en, this message translates to:
  /// **'Rhythm and answer lengths come from the last'**
  String get learnedSetWindow;

  /// No description provided for @learnedSetDemandHalf.
  ///
  /// In en, this message translates to:
  /// **'Older requests count half after'**
  String get learnedSetDemandHalf;

  /// No description provided for @learnedSetPrior.
  ///
  /// In en, this message translates to:
  /// **'Answers before its own numbers outweigh the general guess'**
  String get learnedSetPrior;

  /// No description provided for @learnedSetMin.
  ///
  /// In en, this message translates to:
  /// **'Answers before it forecasts at all'**
  String get learnedSetMin;

  /// No description provided for @learnedSetBlend.
  ///
  /// In en, this message translates to:
  /// **'Weight of your rhythm against an even week'**
  String get learnedSetBlend;

  /// No description provided for @learnedMinutes.
  ///
  /// In en, this message translates to:
  /// **'{minutes} min'**
  String learnedMinutes(String minutes);

  /// No description provided for @learnedDays.
  ///
  /// In en, this message translates to:
  /// **'{days} days'**
  String learnedDays(String days);

  /// No description provided for @learnedHoursTitle.
  ///
  /// In en, this message translates to:
  /// **'When models are fastest'**
  String get learnedHoursTitle;

  /// No description provided for @learnedHoursHelp.
  ///
  /// In en, this message translates to:
  /// **'Speed at each hour of your day against the model\'s own average. When routing picks a model now, it expects this pattern.'**
  String get learnedHoursHelp;

  /// No description provided for @learnedHoursFaster.
  ///
  /// In en, this message translates to:
  /// **'Faster than usual'**
  String get learnedHoursFaster;

  /// No description provided for @learnedHoursSlower.
  ///
  /// In en, this message translates to:
  /// **'Slower than usual'**
  String get learnedHoursSlower;

  /// No description provided for @learnedHoursNow.
  ///
  /// In en, this message translates to:
  /// **'now'**
  String get learnedHoursNow;

  /// No description provided for @learnedHoursCell.
  ///
  /// In en, this message translates to:
  /// **'{model} at {hour}: {change}'**
  String learnedHoursCell(String model, String hour, String change);

  /// No description provided for @learnedHoursFasterBy.
  ///
  /// In en, this message translates to:
  /// **'{percent} faster than usual'**
  String learnedHoursFasterBy(String percent);

  /// No description provided for @learnedHoursSlowerBy.
  ///
  /// In en, this message translates to:
  /// **'{percent} slower than usual'**
  String learnedHoursSlowerBy(String percent);

  /// No description provided for @learnedHoursUsual.
  ///
  /// In en, this message translates to:
  /// **'as fast as usual'**
  String get learnedHoursUsual;

  /// No description provided for @learnedValueTitle.
  ///
  /// In en, this message translates to:
  /// **'Worth the price'**
  String get learnedValueTitle;

  /// No description provided for @learnedValueHelp.
  ///
  /// In en, this message translates to:
  /// **'A pricier model has to be clearly better to be picked over a cheaper one. The bigger the price gap, the bigger the lead it needs.'**
  String get learnedValueHelp;

  /// No description provided for @learnedValuePrice.
  ///
  /// In en, this message translates to:
  /// **'{ratio}× the price'**
  String learnedValuePrice(String ratio);

  /// No description provided for @learnedValueFree.
  ///
  /// In en, this message translates to:
  /// **'Paid instead of free'**
  String get learnedValueFree;

  /// No description provided for @learnedValueNeeds.
  ///
  /// In en, this message translates to:
  /// **'{percent} better'**
  String learnedValueNeeds(String percent);

  /// No description provided for @learnedValueStyle.
  ///
  /// In en, this message translates to:
  /// **'On Smartest a smaller lead is enough. On easy prompts it has to be bigger.'**
  String get learnedValueStyle;

  /// No description provided for @learnedSetHourHalf.
  ///
  /// In en, this message translates to:
  /// **'Speed-by-hour half-life'**
  String get learnedSetHourHalf;

  /// No description provided for @learnedLimitRpm.
  ///
  /// In en, this message translates to:
  /// **'{name} allows {value} requests a minute'**
  String learnedLimitRpm(String name, String value);

  /// No description provided for @learnedLimitRpd.
  ///
  /// In en, this message translates to:
  /// **'{name} allows {value} requests a day'**
  String learnedLimitRpd(String name, String value);

  /// No description provided for @learnedLimitTpm.
  ///
  /// In en, this message translates to:
  /// **'{name} allows {value} tokens a minute'**
  String learnedLimitTpm(String name, String value);

  /// No description provided for @learnedLimitTpd.
  ///
  /// In en, this message translates to:
  /// **'{name} allows {value} tokens a day'**
  String learnedLimitTpd(String name, String value);

  /// No description provided for @learnedRoom.
  ///
  /// In en, this message translates to:
  /// **'{name} needs room for {value} tokens to finish'**
  String learnedRoom(String name, String value);

  /// No description provided for @learnedResting.
  ///
  /// In en, this message translates to:
  /// **'{name} is resting until {time}'**
  String learnedResting(String name, String time);

  /// No description provided for @learnedReasonLimit.
  ///
  /// In en, this message translates to:
  /// **'It reached its limit'**
  String get learnedReasonLimit;

  /// No description provided for @learnedReasonAccount.
  ///
  /// In en, this message translates to:
  /// **'The account needs attention'**
  String get learnedReasonAccount;

  /// No description provided for @learnedReasonMissing.
  ///
  /// In en, this message translates to:
  /// **'It isn\'t available right now'**
  String get learnedReasonMissing;

  /// No description provided for @learnedReasonIncompatible.
  ///
  /// In en, this message translates to:
  /// **'It can\'t handle these requests'**
  String get learnedReasonIncompatible;

  /// No description provided for @learnedReasonFailing.
  ///
  /// In en, this message translates to:
  /// **'It kept failing'**
  String get learnedReasonFailing;

  /// No description provided for @metricTokens.
  ///
  /// In en, this message translates to:
  /// **'{count} tokens'**
  String metricTokens(String count);

  /// No description provided for @metricTypicalResponse.
  ///
  /// In en, this message translates to:
  /// **'Typical response'**
  String get metricTypicalResponse;

  /// No description provided for @metricSlowest.
  ///
  /// In en, this message translates to:
  /// **'slowest 5 %: {value}'**
  String metricSlowest(String value);

  /// No description provided for @chartResponseTime.
  ///
  /// In en, this message translates to:
  /// **'Response time'**
  String get chartResponseTime;

  /// No description provided for @chartTypical.
  ///
  /// In en, this message translates to:
  /// **'Typical'**
  String get chartTypical;

  /// No description provided for @chartSlowest.
  ///
  /// In en, this message translates to:
  /// **'Slowest 5 %'**
  String get chartSlowest;

  /// No description provided for @topModelsTitle.
  ///
  /// In en, this message translates to:
  /// **'Most used models'**
  String get topModelsTitle;

  /// No description provided for @keySectionRouting.
  ///
  /// In en, this message translates to:
  /// **'Routing'**
  String get keySectionRouting;

  /// No description provided for @proxyCheckNow.
  ///
  /// In en, this message translates to:
  /// **'Check all now'**
  String get proxyCheckNow;

  /// No description provided for @proxyLastCheck.
  ///
  /// In en, this message translates to:
  /// **'Checked {ago} · {ok} of {count} working · every hour'**
  String proxyLastCheck(String ago, String ok, String count);

  /// No description provided for @proxyNotChecked.
  ///
  /// In en, this message translates to:
  /// **'Checked automatically every hour'**
  String get proxyNotChecked;

  /// No description provided for @proxySelectAll.
  ///
  /// In en, this message translates to:
  /// **'Select all'**
  String get proxySelectAll;

  /// No description provided for @proxySelected.
  ///
  /// In en, this message translates to:
  /// **'{count} selected'**
  String proxySelected(String count);

  /// No description provided for @proxyEnableAction.
  ///
  /// In en, this message translates to:
  /// **'Enable'**
  String get proxyEnableAction;

  /// No description provided for @proxyDisableAction.
  ///
  /// In en, this message translates to:
  /// **'Disable'**
  String get proxyDisableAction;

  /// No description provided for @proxyDeleteSelected.
  ///
  /// In en, this message translates to:
  /// **'Delete {count} proxies? This cannot be undone.'**
  String proxyDeleteSelected(String count);

  /// No description provided for @proxyHealthy.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get proxyHealthy;

  /// No description provided for @proxyResting.
  ///
  /// In en, this message translates to:
  /// **'Resting'**
  String get proxyResting;

  /// No description provided for @proxyOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get proxyOff;

  /// No description provided for @proxyLatencyChart.
  ///
  /// In en, this message translates to:
  /// **'Fastest proxies'**
  String get proxyLatencyChart;

  /// No description provided for @discoveryBenchmarks.
  ///
  /// In en, this message translates to:
  /// **'Benchmarks'**
  String get discoveryBenchmarks;

  /// No description provided for @discoveryBenchHint.
  ///
  /// In en, this message translates to:
  /// **'Measured model performance, brought together. Explore the evidence and compare two models side by side.'**
  String get discoveryBenchHint;

  /// No description provided for @discoveryMeasuredModels.
  ///
  /// In en, this message translates to:
  /// **'Measured models'**
  String get discoveryMeasuredModels;

  /// No description provided for @discoveryMethod.
  ///
  /// In en, this message translates to:
  /// **'How scores are combined'**
  String get discoveryMethod;

  /// No description provided for @discoveryMethodHint.
  ///
  /// In en, this message translates to:
  /// **'Raw scores stay on their original scales. Each test becomes a percentile among models measured by that source, within the same model kind. Test percentiles are averaged per source, then sources receive equal weight. Missing tests are excluded, never scored as zero. Coverage differs: compare shared tests for a fairer view. This is a relative ranking, not an accuracy percentage.'**
  String get discoveryMethodHint;

  /// No description provided for @discoverySources.
  ///
  /// In en, this message translates to:
  /// **'Sources'**
  String get discoverySources;

  /// No description provided for @discoverySourceHint.
  ///
  /// In en, this message translates to:
  /// **'Uses the latest successfully collected data. Refresh reloads this view; source collection follows the instance sync schedule.'**
  String get discoverySourceHint;

  /// No description provided for @discoveryNotSynced.
  ///
  /// In en, this message translates to:
  /// **'Not collected yet'**
  String get discoveryNotSynced;

  /// No description provided for @discoveryUpdated.
  ///
  /// In en, this message translates to:
  /// **'Updated {date}'**
  String discoveryUpdated(String date);

  /// No description provided for @discoveryCoverage.
  ///
  /// In en, this message translates to:
  /// **'{sources} sources · {tests} tests'**
  String discoveryCoverage(String sources, String tests);

  /// No description provided for @discoveryScore.
  ///
  /// In en, this message translates to:
  /// **'Combined score'**
  String get discoveryScore;

  /// No description provided for @discoverySourceFilter.
  ///
  /// In en, this message translates to:
  /// **'Benchmark source'**
  String get discoverySourceFilter;

  /// No description provided for @discoveryAllSources.
  ///
  /// In en, this message translates to:
  /// **'All sources'**
  String get discoveryAllSources;

  /// No description provided for @discoveryKind.
  ///
  /// In en, this message translates to:
  /// **'Model kind'**
  String get discoveryKind;

  /// No description provided for @discoveryFreeHint.
  ///
  /// In en, this message translates to:
  /// **'Verified zero-price OpenRouter listings. Provider free tiers depend on your connected accounts.'**
  String get discoveryFreeHint;

  /// No description provided for @discoveryFreeOnly.
  ///
  /// In en, this message translates to:
  /// **'Confirmed free only'**
  String get discoveryFreeOnly;

  /// No description provided for @discoveryFree.
  ///
  /// In en, this message translates to:
  /// **'Free listing'**
  String get discoveryFree;

  /// No description provided for @discoverySearchModels.
  ///
  /// In en, this message translates to:
  /// **'Search models'**
  String get discoverySearchModels;

  /// No description provided for @discoveryCompare.
  ///
  /// In en, this message translates to:
  /// **'Compare two models'**
  String get discoveryCompare;

  /// No description provided for @discoveryCompareHint.
  ///
  /// In en, this message translates to:
  /// **'Choose up to two models from the ranking. They must be the same kind.'**
  String get discoveryCompareHint;

  /// No description provided for @discoverySelectCompare.
  ///
  /// In en, this message translates to:
  /// **'Compare {name}'**
  String discoverySelectCompare(String name);

  /// No description provided for @discoveryRemoveCompare.
  ///
  /// In en, this message translates to:
  /// **'Remove {name} from comparison'**
  String discoveryRemoveCompare(String name);

  /// No description provided for @discoveryCompareLimit.
  ///
  /// In en, this message translates to:
  /// **'Remove a selection first, or choose the same model kind.'**
  String get discoveryCompareLimit;

  /// No description provided for @discoveryChartScore.
  ///
  /// In en, this message translates to:
  /// **'Score'**
  String get discoveryChartScore;

  /// No description provided for @discoveryChartValue.
  ///
  /// In en, this message translates to:
  /// **'Score vs price'**
  String get discoveryChartValue;

  /// No description provided for @discoveryPriceAxis.
  ///
  /// In en, this message translates to:
  /// **'Price per 1M tokens (log)'**
  String get discoveryPriceAxis;

  /// No description provided for @discoveryNoPrices.
  ///
  /// In en, this message translates to:
  /// **'No prices known for these models.'**
  String get discoveryNoPrices;

  /// No description provided for @discoveryShared.
  ///
  /// In en, this message translates to:
  /// **'{count} shared tests'**
  String discoveryShared(String count);

  /// No description provided for @discoveryBreakdown.
  ///
  /// In en, this message translates to:
  /// **'Benchmark breakdown'**
  String get discoveryBreakdown;

  /// No description provided for @discoveryNoShared.
  ///
  /// In en, this message translates to:
  /// **'These models have no shared tests in the collected data. Their overall rankings use different evidence.'**
  String get discoveryNoShared;

  /// No description provided for @discoveryTestScale.
  ///
  /// In en, this message translates to:
  /// **'Raw score · percentile bar · {count} measured peers'**
  String discoveryTestScale(String count);

  /// No description provided for @discoveryEmpty.
  ///
  /// In en, this message translates to:
  /// **'No measured results yet'**
  String get discoveryEmpty;

  /// No description provided for @discoveryEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Results appear after metadata sources have been collected. Try a different search or filter if sources are already available.'**
  String get discoveryEmptyHint;

  /// No description provided for @discoveryPrevious.
  ///
  /// In en, this message translates to:
  /// **'Previous page'**
  String get discoveryPrevious;

  /// No description provided for @discoveryNext.
  ///
  /// In en, this message translates to:
  /// **'Next page'**
  String get discoveryNext;

  /// No description provided for @discoveryPage.
  ///
  /// In en, this message translates to:
  /// **'Page {page} · {count} models'**
  String discoveryPage(String page, String count);

  /// No description provided for @mostUsedProviders.
  ///
  /// In en, this message translates to:
  /// **'Most used providers'**
  String get mostUsedProviders;

  /// No description provided for @providerUsageTotal.
  ///
  /// In en, this message translates to:
  /// **'Total'**
  String get providerUsageTotal;

  /// No description provided for @providerUsageAverage.
  ///
  /// In en, this message translates to:
  /// **'Average per key'**
  String get providerUsageAverage;

  /// No description provided for @providerUsageAverageHint.
  ///
  /// In en, this message translates to:
  /// **'Requests divided by provider keys used in this period and filter. Unused keys are excluded.'**
  String get providerUsageAverageHint;

  /// No description provided for @providerUsageUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Average unavailable: missing connection history'**
  String get providerUsageUnavailable;

  /// No description provided for @providerUsageAverageLine.
  ///
  /// In en, this message translates to:
  /// **'{requests} / key · keys: {keys}'**
  String providerUsageAverageLine(String requests, String keys);

  /// No description provided for @byConnection.
  ///
  /// In en, this message translates to:
  /// **'By connection'**
  String get byConnection;

  /// No description provided for @byKey.
  ///
  /// In en, this message translates to:
  /// **'By API key'**
  String get byKey;

  /// No description provided for @rankingLine.
  ///
  /// In en, this message translates to:
  /// **'{count} · {latency}'**
  String rankingLine(String count, String latency);

  /// No description provided for @tooltipRequests.
  ///
  /// In en, this message translates to:
  /// **'{count} requests · {errors} failed'**
  String tooltipRequests(String count, String errors);

  /// No description provided for @filterAnswered.
  ///
  /// In en, this message translates to:
  /// **'Answered'**
  String get filterAnswered;

  /// No description provided for @filterFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get filterFailed;

  /// No description provided for @logsPrivacyHint.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter never stores what you or the model wrote – only which model answered, how fast and what it cost.'**
  String get logsPrivacyHint;

  /// No description provided for @detailRequested.
  ///
  /// In en, this message translates to:
  /// **'Asked for'**
  String get detailRequested;

  /// No description provided for @detailKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get detailKey;

  /// No description provided for @detailResponse.
  ///
  /// In en, this message translates to:
  /// **'Response time'**
  String get detailResponse;

  /// No description provided for @detailFirstToken.
  ///
  /// In en, this message translates to:
  /// **'First words after'**
  String get detailFirstToken;

  /// No description provided for @detailTokens.
  ///
  /// In en, this message translates to:
  /// **'Tokens'**
  String get detailTokens;

  /// No description provided for @detailCost.
  ///
  /// In en, this message translates to:
  /// **'Cost'**
  String get detailCost;

  /// No description provided for @detailFormat.
  ///
  /// In en, this message translates to:
  /// **'Interface'**
  String get detailFormat;

  /// No description provided for @detailTime.
  ///
  /// In en, this message translates to:
  /// **'Time'**
  String get detailTime;

  /// No description provided for @detailRoute.
  ///
  /// In en, this message translates to:
  /// **'Route'**
  String get detailRoute;

  /// No description provided for @outcomeAnswered.
  ///
  /// In en, this message translates to:
  /// **'answered'**
  String get outcomeAnswered;

  /// No description provided for @outcomeSlower.
  ///
  /// In en, this message translates to:
  /// **'was slower – cancelled'**
  String get outcomeSlower;

  /// No description provided for @outcomeBusy.
  ///
  /// In en, this message translates to:
  /// **'was busy – skipped'**
  String get outcomeBusy;

  /// No description provided for @outcomeFailed.
  ///
  /// In en, this message translates to:
  /// **'failed ({reason})'**
  String outcomeFailed(String reason);

  /// No description provided for @tabConnected.
  ///
  /// In en, this message translates to:
  /// **'Connected'**
  String get tabConnected;

  /// No description provided for @tabLimits.
  ///
  /// In en, this message translates to:
  /// **'Usage limits'**
  String get tabLimits;

  /// No description provided for @accountFreePlan.
  ///
  /// In en, this message translates to:
  /// **'Free plan'**
  String get accountFreePlan;

  /// No description provided for @accountPaidPlan.
  ///
  /// In en, this message translates to:
  /// **'Paid account'**
  String get accountPaidPlan;

  /// No description provided for @accountPaidWithFree.
  ///
  /// In en, this message translates to:
  /// **'Paid account · {count} free models'**
  String accountPaidWithFree(String count);

  /// No description provided for @accountFreeModelsOnly.
  ///
  /// In en, this message translates to:
  /// **'Free models only'**
  String get accountFreeModelsOnly;

  /// No description provided for @accountFreeVerified.
  ///
  /// In en, this message translates to:
  /// **'Free plan, verified'**
  String get accountFreeVerified;

  /// No description provided for @accountBillingActive.
  ///
  /// In en, this message translates to:
  /// **'Billing is active – nothing counts as free'**
  String get accountBillingActive;

  /// No description provided for @accountNotVerified.
  ///
  /// In en, this message translates to:
  /// **'Free plan, not verified yet'**
  String get accountNotVerified;

  /// No description provided for @moreActions.
  ///
  /// In en, this message translates to:
  /// **'More actions'**
  String get moreActions;

  /// No description provided for @chooseProviderHint.
  ///
  /// In en, this message translates to:
  /// **'Pick the service you have a key for. Providers marked \"Free models\" can be used without paying.'**
  String get chooseProviderHint;

  /// No description provided for @getKeyAt.
  ///
  /// In en, this message translates to:
  /// **'Get a key at {name}'**
  String getKeyAt(String name);

  /// No description provided for @billingOptionFree.
  ///
  /// In en, this message translates to:
  /// **'Free tier'**
  String get billingOptionFree;

  /// No description provided for @billingOptionFreeModels.
  ///
  /// In en, this message translates to:
  /// **'Free models only'**
  String get billingOptionFreeModels;

  /// No description provided for @billingOptionFreeModelsHint.
  ///
  /// In en, this message translates to:
  /// **'No credits on this account. NeoRouter uses only its free models and skips the rest.'**
  String get billingOptionFreeModelsHint;

  /// No description provided for @billingOptionFreeHint.
  ///
  /// In en, this message translates to:
  /// **'No payment method on file. NeoRouter only uses the free models.'**
  String get billingOptionFreeHint;

  /// No description provided for @billingOptionPlan.
  ///
  /// In en, this message translates to:
  /// **'Prepaid plan'**
  String get billingOptionPlan;

  /// No description provided for @billingOptionPlanHint.
  ///
  /// In en, this message translates to:
  /// **'A subscription with an included allowance. Used first while there is room; stops when it is used up.'**
  String get billingOptionPlanHint;

  /// No description provided for @billingOptionPlanPaid.
  ///
  /// In en, this message translates to:
  /// **'Plan, then pay per use'**
  String get billingOptionPlanPaid;

  /// No description provided for @billingOptionPlanPaidHint.
  ///
  /// In en, this message translates to:
  /// **'The allowance first; after that requests are billed and count against key budgets.'**
  String get billingOptionPlanPaidHint;

  /// No description provided for @billingOptionPaid.
  ///
  /// In en, this message translates to:
  /// **'Pay per use'**
  String get billingOptionPaid;

  /// No description provided for @billingOptionPaidHint.
  ///
  /// In en, this message translates to:
  /// **'Every request to a paid model is billed and counts against your API keys\' budgets.'**
  String get billingOptionPaidHint;

  /// No description provided for @accountPrepaidPlan.
  ///
  /// In en, this message translates to:
  /// **'Prepaid plan'**
  String get accountPrepaidPlan;

  /// No description provided for @accountPlanThenPaid.
  ///
  /// In en, this message translates to:
  /// **'Plan, then pay per use'**
  String get accountPlanThenPaid;

  /// No description provided for @includedInPlan.
  ///
  /// In en, this message translates to:
  /// **'Included in plan'**
  String get includedInPlan;

  /// No description provided for @metricPlanRequests.
  ///
  /// In en, this message translates to:
  /// **'Plan requests'**
  String get metricPlanRequests;

  /// No description provided for @metricPlan5h.
  ///
  /// In en, this message translates to:
  /// **'Plan, 5-hour window'**
  String get metricPlan5h;

  /// No description provided for @metricPlanWeek.
  ///
  /// In en, this message translates to:
  /// **'Plan, this week'**
  String get metricPlanWeek;

  /// No description provided for @metricPlanMonth.
  ///
  /// In en, this message translates to:
  /// **'Plan, this month'**
  String get metricPlanMonth;

  /// No description provided for @billingPaidHint.
  ///
  /// In en, this message translates to:
  /// **'Requests to paid models are billed by the provider and count against your API keys\' budgets.'**
  String get billingPaidHint;

  /// No description provided for @testConnection.
  ///
  /// In en, this message translates to:
  /// **'Test connection'**
  String get testConnection;

  /// No description provided for @probeOk.
  ///
  /// In en, this message translates to:
  /// **'The key works – {count} models found.'**
  String probeOk(String count);

  /// No description provided for @limitsDescription.
  ///
  /// In en, this message translates to:
  /// **'Each provider\'s limits and what is left of today\'s allowance. To change a limit, open the connection’s menu on the Providers tab.'**
  String get limitsDescription;

  /// No description provided for @limitRenewed.
  ///
  /// In en, this message translates to:
  /// **'renewed, counts again from the next request'**
  String get limitRenewed;

  /// No description provided for @limitResets.
  ///
  /// In en, this message translates to:
  /// **'resets {time}'**
  String limitResets(String time);

  /// No description provided for @limitConcurrent.
  ///
  /// In en, this message translates to:
  /// **'Requests at once'**
  String get limitConcurrent;

  /// No description provided for @limitConcurrentValue.
  ///
  /// In en, this message translates to:
  /// **'up to {count}, learned from its answers'**
  String limitConcurrentValue(String count);

  /// No description provided for @limitConcurrentDocumented.
  ///
  /// In en, this message translates to:
  /// **'up to {count}'**
  String limitConcurrentDocumented(String count);

  /// No description provided for @limitsSectionTitle.
  ///
  /// In en, this message translates to:
  /// **'Limits'**
  String get limitsSectionTitle;

  /// No description provided for @limitsInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a whole number, 1 or more.'**
  String get limitsInvalid;

  /// No description provided for @keyInvalidMoneyLimit.
  ///
  /// In en, this message translates to:
  /// **'{field}: Enter a number of 0 or more without thousands separators. Leave blank only for no limit.'**
  String keyInvalidMoneyLimit(String field);

  /// No description provided for @providerLimitsChooseConnection.
  ///
  /// In en, this message translates to:
  /// **'Choose which connection to edit.'**
  String get providerLimitsChooseConnection;

  /// No description provided for @trafficLimitsTitle.
  ///
  /// In en, this message translates to:
  /// **'Traffic limits'**
  String get trafficLimitsTitle;

  /// No description provided for @providerTrafficLimitsHint.
  ///
  /// In en, this message translates to:
  /// **'Applies to all models on this connection. Enter a limit to override NeoRouter’s estimate, or leave it blank for automatic limits. Provider restrictions still apply.'**
  String get providerTrafficLimitsHint;

  /// No description provided for @keyTrafficLimitsHint.
  ///
  /// In en, this message translates to:
  /// **'Applies only to this key. Leave a field blank to use the connections’ limits.'**
  String get keyTrafficLimitsHint;

  /// No description provided for @limitAutomatic.
  ///
  /// In en, this message translates to:
  /// **'automatic'**
  String get limitAutomatic;

  /// No description provided for @limitSharedValue.
  ///
  /// In en, this message translates to:
  /// **'{value} for all models'**
  String limitSharedValue(String value);

  /// No description provided for @limitPerModelValue.
  ///
  /// In en, this message translates to:
  /// **'{value} per model'**
  String limitPerModelValue(String value);

  /// No description provided for @limitSourceCurated.
  ///
  /// In en, this message translates to:
  /// **'documented'**
  String get limitSourceCurated;

  /// No description provided for @limitSourceHeader.
  ///
  /// In en, this message translates to:
  /// **'reported by the provider'**
  String get limitSourceHeader;

  /// No description provided for @limitSourceLearned.
  ///
  /// In en, this message translates to:
  /// **'learned from its answers'**
  String get limitSourceLearned;

  /// No description provided for @limitSourceManual.
  ///
  /// In en, this message translates to:
  /// **'set by you'**
  String get limitSourceManual;

  /// No description provided for @limitsPerModelTitle.
  ///
  /// In en, this message translates to:
  /// **'Limits per model ({count})'**
  String limitsPerModelTitle(String count);

  /// No description provided for @limitShortRpm.
  ///
  /// In en, this message translates to:
  /// **'{value}/min'**
  String limitShortRpm(String value);

  /// No description provided for @limitShortRpd.
  ///
  /// In en, this message translates to:
  /// **'{value}/day'**
  String limitShortRpd(String value);

  /// No description provided for @limitShortTpm.
  ///
  /// In en, this message translates to:
  /// **'{value} tokens/min'**
  String limitShortTpm(String value);

  /// No description provided for @limitShortTpd.
  ///
  /// In en, this message translates to:
  /// **'{value} tokens/day'**
  String limitShortTpd(String value);

  /// No description provided for @addAnotherAccount.
  ///
  /// In en, this message translates to:
  /// **'Add another account'**
  String get addAnotherAccount;

  /// No description provided for @limitsModelsRoom.
  ///
  /// In en, this message translates to:
  /// **'{room} of {total} models have room today'**
  String limitsModelsRoom(String room, String total);

  /// No description provided for @filterProvider.
  ///
  /// In en, this message translates to:
  /// **'Filter by connection'**
  String get filterProvider;

  /// No description provided for @allConnections.
  ///
  /// In en, this message translates to:
  /// **'All connections'**
  String get allConnections;

  /// No description provided for @showMore.
  ///
  /// In en, this message translates to:
  /// **'Show more ({count} left)'**
  String showMore(String count);

  /// No description provided for @factWhyFree.
  ///
  /// In en, this message translates to:
  /// **'Free or paid'**
  String get factWhyFree;

  /// No description provided for @factContext.
  ///
  /// In en, this message translates to:
  /// **'Context'**
  String get factContext;

  /// No description provided for @factMeasured.
  ///
  /// In en, this message translates to:
  /// **'Measured'**
  String get factMeasured;

  /// No description provided for @keyAccessTitle.
  ///
  /// In en, this message translates to:
  /// **'What can this key use?'**
  String get keyAccessTitle;

  /// No description provided for @keyBudgetTitle.
  ///
  /// In en, this message translates to:
  /// **'Spending limit'**
  String get keyBudgetTitle;

  /// No description provided for @keyNameHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. Laptop or Home Assistant'**
  String get keyNameHint;

  /// No description provided for @keySecretDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get keySecretDone;

  /// No description provided for @keyUsed.
  ///
  /// In en, this message translates to:
  /// **'used {time}'**
  String keyUsed(String time);

  /// No description provided for @keyNeverUsed.
  ///
  /// In en, this message translates to:
  /// **'not used yet'**
  String get keyNeverUsed;

  /// No description provided for @revokedKeys.
  ///
  /// In en, this message translates to:
  /// **'Revoked keys ({count})'**
  String revokedKeys(String count);

  /// No description provided for @keysFooter.
  ///
  /// In en, this message translates to:
  /// **'Each app should get its own key. If a key leaks, revoke it – your other apps keep working.'**
  String get keysFooter;

  /// No description provided for @presetBalancedHint.
  ///
  /// In en, this message translates to:
  /// **'A good mix of quality, speed, reliability and cost. Used when nothing else is set.'**
  String get presetBalancedHint;

  /// No description provided for @presetFastHint.
  ///
  /// In en, this message translates to:
  /// **'The shortest wait for an answer, from models that rarely fail.'**
  String get presetFastHint;

  /// No description provided for @presetSmartHint.
  ///
  /// In en, this message translates to:
  /// **'The most capable models, even if they take longer.'**
  String get presetSmartHint;

  /// No description provided for @presetCheaperNote.
  ///
  /// In en, this message translates to:
  /// **'Whatever the profile, of two models with similar quality the cheaper one is used.'**
  String get presetCheaperNote;

  /// No description provided for @autoKeyDefault.
  ///
  /// In en, this message translates to:
  /// **'Auto (key default)'**
  String get autoKeyDefault;

  /// No description provided for @autoFree.
  ///
  /// In en, this message translates to:
  /// **'Auto (free only)'**
  String get autoFree;

  /// No description provided for @autoFreePool.
  ///
  /// In en, this message translates to:
  /// **'Auto (free and pooled)'**
  String get autoFreePool;

  /// No description provided for @autoPool.
  ///
  /// In en, this message translates to:
  /// **'Auto (pooled only)'**
  String get autoPool;

  /// No description provided for @autoPlan.
  ///
  /// In en, this message translates to:
  /// **'Auto (plan only)'**
  String get autoPlan;

  /// No description provided for @autoPaid.
  ///
  /// In en, this message translates to:
  /// **'Auto (paid only)'**
  String get autoPaid;

  /// No description provided for @presetBalancedDefault.
  ///
  /// In en, this message translates to:
  /// **'Balanced (default)'**
  String get presetBalancedDefault;

  /// No description provided for @stylesTitle.
  ///
  /// In en, this message translates to:
  /// **'Routing styles'**
  String get stylesTitle;

  /// No description provided for @stylesHint.
  ///
  /// In en, this message translates to:
  /// **'Use a style by asking for its model name, e.g. \"auto:fast\", or choose one per API key.'**
  String get stylesHint;

  /// No description provided for @customStylesTitle.
  ///
  /// In en, this message translates to:
  /// **'Your own styles'**
  String get customStylesTitle;

  /// No description provided for @customStylesHint.
  ///
  /// In en, this message translates to:
  /// **'Decide yourself how much quality, speed, reliability and cost matter.'**
  String get customStylesHint;

  /// No description provided for @createStyle.
  ///
  /// In en, this message translates to:
  /// **'New style'**
  String get createStyle;

  /// No description provided for @editStyle.
  ///
  /// In en, this message translates to:
  /// **'Edit style'**
  String get editStyle;

  /// No description provided for @weightsTitle.
  ///
  /// In en, this message translates to:
  /// **'What matters'**
  String get weightsTitle;

  /// No description provided for @previewDefaultPrompt.
  ///
  /// In en, this message translates to:
  /// **'Explain quicksort in two sentences.'**
  String get previewDefaultPrompt;

  /// No description provided for @previewNone.
  ///
  /// In en, this message translates to:
  /// **'No model fits right now. Connect a provider or turn off \"free models only\".'**
  String get previewNone;

  /// No description provided for @previewSkipped.
  ///
  /// In en, this message translates to:
  /// **'{count} models skipped'**
  String previewSkipped(String count);

  /// No description provided for @previewMostLikely.
  ///
  /// In en, this message translates to:
  /// **'most likely'**
  String get previewMostLikely;

  /// No description provided for @playgroundEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'What would you like to try?'**
  String get playgroundEmptyTitle;

  /// No description provided for @playgroundEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Messages go through the real router with your key, so you see which model answers and how fast.'**
  String get playgroundEmptyHint;

  /// No description provided for @suggestion1.
  ///
  /// In en, this message translates to:
  /// **'Explain how a rainbow forms in two sentences'**
  String get suggestion1;

  /// No description provided for @suggestion2.
  ///
  /// In en, this message translates to:
  /// **'Write a friendly reminder for a team meeting'**
  String get suggestion2;

  /// No description provided for @suggestion3.
  ///
  /// In en, this message translates to:
  /// **'Give me three dinner ideas with chickpeas'**
  String get suggestion3;

  /// No description provided for @newChat.
  ///
  /// In en, this message translates to:
  /// **'New chat'**
  String get newChat;

  /// No description provided for @modelPicker.
  ///
  /// In en, this message translates to:
  /// **'Model'**
  String get modelPicker;

  /// No description provided for @modelSpecific.
  ///
  /// In en, this message translates to:
  /// **'Specific model…'**
  String get modelSpecific;

  /// No description provided for @modelSpecificHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. groq/openai/gpt-oss-120b'**
  String get modelSpecificHint;

  /// No description provided for @systemPromptTitle.
  ///
  /// In en, this message translates to:
  /// **'Instructions'**
  String get systemPromptTitle;

  /// No description provided for @systemPromptHint.
  ///
  /// In en, this message translates to:
  /// **'Optional: how the assistant should behave, e.g. \"Answer briefly and in German.\"'**
  String get systemPromptHint;

  /// No description provided for @thinking.
  ///
  /// In en, this message translates to:
  /// **'Thinking…'**
  String get thinking;

  /// No description provided for @enterToSend.
  ///
  /// In en, this message translates to:
  /// **'Enter to send · Shift+Enter for a new line'**
  String get enterToSend;

  /// No description provided for @groupAccess.
  ///
  /// In en, this message translates to:
  /// **'Access'**
  String get groupAccess;

  /// No description provided for @capComingSoonTitle.
  ///
  /// In en, this message translates to:
  /// **'{kind} – coming soon'**
  String capComingSoonTitle(String kind);

  /// No description provided for @capRouter.
  ///
  /// In en, this message translates to:
  /// **'Other routers'**
  String get capRouter;

  /// No description provided for @capRouterHint.
  ///
  /// In en, this message translates to:
  /// **'Services such as OpenRouter Auto or Jev Router that pick a model themselves. NeoRouter does the routing for you, so they are only listed.'**
  String get capRouterHint;

  /// No description provided for @metricSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved with free models'**
  String get metricSaved;

  /// No description provided for @metricSavedCaption.
  ///
  /// In en, this message translates to:
  /// **'{spent} spent · {percent} % free'**
  String metricSavedCaption(String spent, String percent);

  /// No description provided for @styleBuiltIn.
  ///
  /// In en, this message translates to:
  /// **'Built-in styles'**
  String get styleBuiltIn;

  /// No description provided for @styleUseTitle.
  ///
  /// In en, this message translates to:
  /// **'Use this style'**
  String get styleUseTitle;

  /// No description provided for @styleUseHint.
  ///
  /// In en, this message translates to:
  /// **'Ask for this model name in any app, or choose the style for an API key.'**
  String get styleUseHint;

  /// No description provided for @styleUseRow.
  ///
  /// In en, this message translates to:
  /// **'Model name for your apps'**
  String get styleUseRow;

  /// No description provided for @styleWeightsHint.
  ///
  /// In en, this message translates to:
  /// **'How much each quality counts when NeoRouter compares models. A model also has to be decent on everything that matters.'**
  String get styleWeightsHint;

  /// No description provided for @freeMode.
  ///
  /// In en, this message translates to:
  /// **'Free only'**
  String get freeMode;

  /// No description provided for @freeModeOnHint.
  ///
  /// In en, this message translates to:
  /// **'Only free models answer. Turn off to let NeoRouter also use paid models this key may use.'**
  String get freeModeOnHint;

  /// No description provided for @freeModeOffHint.
  ///
  /// In en, this message translates to:
  /// **'Paid models may answer too, within this key\'s budget.'**
  String get freeModeOffHint;

  /// No description provided for @freeModeLocked.
  ///
  /// In en, this message translates to:
  /// **'This API key only uses free models.'**
  String get freeModeLocked;

  /// No description provided for @freeModeLockedExplain.
  ///
  /// In en, this message translates to:
  /// **'This API key is set to \"Only free models\", so it always stays free. To allow paid models, pick another key or change this one under API keys.'**
  String get freeModeLockedExplain;

  /// No description provided for @navProcessing.
  ///
  /// In en, this message translates to:
  /// **'Privacy & compression'**
  String get navProcessing;

  /// No description provided for @privacyShield.
  ///
  /// In en, this message translates to:
  /// **'Privacy shield'**
  String get privacyShield;

  /// No description provided for @compressionTitle.
  ///
  /// In en, this message translates to:
  /// **'Compression'**
  String get compressionTitle;

  /// No description provided for @privacyHiddenValues.
  ///
  /// In en, this message translates to:
  /// **'Values hidden'**
  String get privacyHiddenValues;

  /// No description provided for @privacyProtectedRequests.
  ///
  /// In en, this message translates to:
  /// **'Protected requests'**
  String get privacyProtectedRequests;

  /// No description provided for @last30Days.
  ///
  /// In en, this message translates to:
  /// **'last 30 days'**
  String get last30Days;

  /// No description provided for @ofRequests.
  ///
  /// In en, this message translates to:
  /// **'of {count} requests'**
  String ofRequests(String count);

  /// No description provided for @privacyHowItWorks.
  ///
  /// In en, this message translates to:
  /// **'Private values are swapped for placeholders like [EMAIL_1] before a request leaves your server. The AI only ever sees the placeholder, and NeoRouter puts the real value back into its answer.'**
  String get privacyHowItWorks;

  /// No description provided for @privacyWhatToHide.
  ///
  /// In en, this message translates to:
  /// **'What to hide'**
  String get privacyWhatToHide;

  /// No description provided for @privacyModesHint.
  ///
  /// In en, this message translates to:
  /// **'\"Hide & restore\" puts the value back into the answer. \"Hide only\" keeps it hidden for good – best for passwords and card numbers.'**
  String get privacyModesHint;

  /// No description provided for @modeOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get modeOff;

  /// No description provided for @modeRestore.
  ///
  /// In en, this message translates to:
  /// **'Hide & restore'**
  String get modeRestore;

  /// No description provided for @modeHide.
  ///
  /// In en, this message translates to:
  /// **'Hide only'**
  String get modeHide;

  /// No description provided for @catEmail.
  ///
  /// In en, this message translates to:
  /// **'Email addresses'**
  String get catEmail;

  /// No description provided for @catEmailHint.
  ///
  /// In en, this message translates to:
  /// **'anna@example.com'**
  String get catEmailHint;

  /// No description provided for @catPhone.
  ///
  /// In en, this message translates to:
  /// **'Phone numbers'**
  String get catPhone;

  /// No description provided for @catPhoneHint.
  ///
  /// In en, this message translates to:
  /// **'International and local formats.'**
  String get catPhoneHint;

  /// No description provided for @catIban.
  ///
  /// In en, this message translates to:
  /// **'Bank accounts'**
  String get catIban;

  /// No description provided for @catIbanHint.
  ///
  /// In en, this message translates to:
  /// **'IBAN (checked with its checksum), BIC, and account numbers named as such.'**
  String get catIbanHint;

  /// No description provided for @catCard.
  ///
  /// In en, this message translates to:
  /// **'Payment cards'**
  String get catCard;

  /// No description provided for @catCardHint.
  ///
  /// In en, this message translates to:
  /// **'Real card numbers (issuer and checksum match), and security codes and expiry dates next to them.'**
  String get catCardHint;

  /// No description provided for @catIp.
  ///
  /// In en, this message translates to:
  /// **'Network addresses'**
  String get catIp;

  /// No description provided for @catIpHint.
  ///
  /// In en, this message translates to:
  /// **'IPv4, IPv6 and MAC addresses, except localhost.'**
  String get catIpHint;

  /// No description provided for @catSecret.
  ///
  /// In en, this message translates to:
  /// **'Passwords & API keys'**
  String get catSecret;

  /// No description provided for @catSecretHint.
  ///
  /// In en, this message translates to:
  /// **'More than 250 key formats, private keys, \"password: …\", passwords in links, cookies, webhook links, one-time codes and wallet recovery phrases.'**
  String get catSecretHint;

  /// No description provided for @catBirthdate.
  ///
  /// In en, this message translates to:
  /// **'Dates of birth'**
  String get catBirthdate;

  /// No description provided for @catBirthdateHint.
  ///
  /// In en, this message translates to:
  /// **'Dates next to words like \"born\" or \"geb.\".'**
  String get catBirthdateHint;

  /// No description provided for @catCrypto.
  ///
  /// In en, this message translates to:
  /// **'Crypto wallets'**
  String get catCrypto;

  /// No description provided for @catCryptoHint.
  ///
  /// In en, this message translates to:
  /// **'Bitcoin, Ethereum, Litecoin, Tron, Monero and Solana addresses.'**
  String get catCryptoHint;

  /// No description provided for @catLocation.
  ///
  /// In en, this message translates to:
  /// **'Locations'**
  String get catLocation;

  /// No description provided for @catLocationHint.
  ///
  /// In en, this message translates to:
  /// **'GPS coordinates and Plus Codes.'**
  String get catLocationHint;

  /// No description provided for @catVehicle.
  ///
  /// In en, this message translates to:
  /// **'Vehicles'**
  String get catVehicle;

  /// No description provided for @catVehicleHint.
  ///
  /// In en, this message translates to:
  /// **'Number plates and vehicle identification numbers.'**
  String get catVehicleHint;

  /// No description provided for @catCustom.
  ///
  /// In en, this message translates to:
  /// **'Your private terms'**
  String get catCustom;

  /// No description provided for @catCustomHint.
  ///
  /// In en, this message translates to:
  /// **'The words you list below.'**
  String get catCustomHint;

  /// No description provided for @catPerson.
  ///
  /// In en, this message translates to:
  /// **'Last names'**
  String get catPerson;

  /// No description provided for @catPersonHint.
  ///
  /// In en, this message translates to:
  /// **'First names stay, last names are hidden: \"Anna [LASTNAME_1]\".'**
  String get catPersonHint;

  /// No description provided for @catAddress.
  ///
  /// In en, this message translates to:
  /// **'Postal addresses'**
  String get catAddress;

  /// No description provided for @catAddressHint.
  ///
  /// In en, this message translates to:
  /// **'Street and number, postcode and town.'**
  String get catAddressHint;

  /// No description provided for @catOrganization.
  ///
  /// In en, this message translates to:
  /// **'Organizations'**
  String get catOrganization;

  /// No description provided for @catOrganizationHint.
  ///
  /// In en, this message translates to:
  /// **'Employers, clinics, schools – found by AI detection.'**
  String get catOrganizationHint;

  /// No description provided for @catId.
  ///
  /// In en, this message translates to:
  /// **'ID, tax and insurance numbers'**
  String get catId;

  /// No description provided for @catIdHint.
  ///
  /// In en, this message translates to:
  /// **'Steuer-ID, VAT IDs, ID cards, passports, social security and health insurance numbers from Germany, Europe, the UK and the US.'**
  String get catIdHint;

  /// No description provided for @privacyTermsTitle.
  ///
  /// In en, this message translates to:
  /// **'Your private terms'**
  String get privacyTermsTitle;

  /// No description provided for @privacyTermsHint.
  ///
  /// In en, this message translates to:
  /// **'Names, your company, your street – anything that should never reach a provider. One per line.'**
  String get privacyTermsHint;

  /// No description provided for @privacyTermsPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Anna Schmidt\nAcme Holding\nHauptstraße 5'**
  String get privacyTermsPlaceholder;

  /// No description provided for @privacyAllowTitle.
  ///
  /// In en, this message translates to:
  /// **'Never hide'**
  String get privacyAllowTitle;

  /// No description provided for @privacyAllowHint.
  ///
  /// In en, this message translates to:
  /// **'Values that may always go out, one per line. Start with @ to allow a whole mail domain, e.g. your company\'s.'**
  String get privacyAllowHint;

  /// No description provided for @privacyAllowPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'@acme.example\nsupport@acme.example'**
  String get privacyAllowPlaceholder;

  /// No description provided for @privacyAiTitle.
  ///
  /// In en, this message translates to:
  /// **'AI detection'**
  String get privacyAiTitle;

  /// No description provided for @privacyAiHint.
  ///
  /// In en, this message translates to:
  /// **'Everything above is found on your server in about a millisecond, without AI. OpenAI\'s privacy filter, also running on this server, can read each new message to find names, addresses and what the rules miss.'**
  String get privacyAiHint;

  /// No description provided for @privacyAiEnable.
  ///
  /// In en, this message translates to:
  /// **'Also look with AI'**
  String get privacyAiEnable;

  /// No description provided for @privacyAiEnableHint.
  ///
  /// In en, this message translates to:
  /// **'Runs on this server, so no provider sees the text. Adds a fraction of a second to new messages; the first one after a quiet while waits for the model to load.'**
  String get privacyAiEnableHint;

  /// No description provided for @privacyTryHint.
  ///
  /// In en, this message translates to:
  /// **'Paste a text to see exactly what a provider would receive. Nothing is sent to a model (except AI detection, if it is on).'**
  String get privacyTryHint;

  /// No description provided for @privacyTrySample.
  ///
  /// In en, this message translates to:
  /// **'Hi, I am Anna Schmidt, born 14.07.1988, living at Lindenstraße 12, 50674 Köln. Please send the invoice to anna.schmidt@example.de and call me at +49 170 1234567. My IBAN is DE89 3704 0044 0532 0130 00, my tax ID 86 095 742 719, the server password: hunter2pw.'**
  String get privacyTrySample;

  /// No description provided for @privacyTryResult.
  ///
  /// In en, this message translates to:
  /// **'{count} values hidden'**
  String privacyTryResult(String count);

  /// No description provided for @privacyTryFoundBy.
  ///
  /// In en, this message translates to:
  /// **'Found by: {list}'**
  String privacyTryFoundBy(String list);

  /// No description provided for @privacyFootnote.
  ///
  /// In en, this message translates to:
  /// **'Hidden values never leave your server and are never written to disk; the mapping lives only for the duration of one request. Detection is a strong safety net, not a guarantee – keep very sensitive data out of prompts.'**
  String get privacyFootnote;

  /// No description provided for @compressionSaved.
  ///
  /// In en, this message translates to:
  /// **'Tokens saved'**
  String get compressionSaved;

  /// No description provided for @compressionRequests.
  ///
  /// In en, this message translates to:
  /// **'Compressed requests'**
  String get compressionRequests;

  /// No description provided for @compressionLevel.
  ///
  /// In en, this message translates to:
  /// **'Level'**
  String get compressionLevel;

  /// No description provided for @compressionLevelHint.
  ///
  /// In en, this message translates to:
  /// **'Smaller prompts are cheaper, faster and fit more models. Higher levels save more but drop older details.'**
  String get compressionLevelHint;

  /// No description provided for @levelLossless.
  ///
  /// In en, this message translates to:
  /// **'Lossless'**
  String get levelLossless;

  /// No description provided for @levelLosslessHint.
  ///
  /// In en, this message translates to:
  /// **'Removes extra whitespace, minifies JSON and drops duplicate blocks. The meaning never changes; code is left untouched.'**
  String get levelLosslessHint;

  /// No description provided for @levelBalanced.
  ///
  /// In en, this message translates to:
  /// **'Balanced'**
  String get levelBalanced;

  /// No description provided for @levelBalancedHint.
  ///
  /// In en, this message translates to:
  /// **'Lossless, plus: repeated log lines are collapsed, JSON lists become compact tables and very long tool outputs keep their start and end. Recommended for agents.'**
  String get levelBalancedHint;

  /// No description provided for @levelAggressive.
  ///
  /// In en, this message translates to:
  /// **'Aggressive'**
  String get levelAggressive;

  /// No description provided for @levelAggressiveHint.
  ///
  /// In en, this message translates to:
  /// **'Balanced, plus: older tool outputs are hidden and older long messages are shortened. Research shows this keeps agents about as accurate at half the cost. Your latest message is never cut.'**
  String get levelAggressiveHint;

  /// No description provided for @compressionEngines.
  ///
  /// In en, this message translates to:
  /// **'Steps'**
  String get compressionEngines;

  /// No description provided for @compressionEnginesHint.
  ///
  /// In en, this message translates to:
  /// **'Each step only applies when it actually makes the request smaller.'**
  String get compressionEnginesHint;

  /// No description provided for @compressionLimits.
  ///
  /// In en, this message translates to:
  /// **'When to compress'**
  String get compressionLimits;

  /// No description provided for @compressionMinTokens.
  ///
  /// In en, this message translates to:
  /// **'Start lossy steps from (tokens)'**
  String get compressionMinTokens;

  /// No description provided for @compressionMinTokensHint.
  ///
  /// In en, this message translates to:
  /// **'Shorter requests only get lossless clean-up.'**
  String get compressionMinTokensHint;

  /// No description provided for @compressionKeepRecent.
  ///
  /// In en, this message translates to:
  /// **'Recent messages kept whole'**
  String get compressionKeepRecent;

  /// No description provided for @compressionKeepRecentHint.
  ///
  /// In en, this message translates to:
  /// **'Older messages may be shortened, these never.'**
  String get compressionKeepRecentHint;

  /// No description provided for @compressionTarget.
  ///
  /// In en, this message translates to:
  /// **'Token target (optional)'**
  String get compressionTarget;

  /// No description provided for @compressionTargetHint.
  ///
  /// In en, this message translates to:
  /// **'If a request is still larger, the oldest messages are left out until it fits.'**
  String get compressionTargetHint;

  /// No description provided for @engWhitespace.
  ///
  /// In en, this message translates to:
  /// **'Clean up whitespace'**
  String get engWhitespace;

  /// No description provided for @engWhitespaceHint.
  ///
  /// In en, this message translates to:
  /// **'Trailing spaces and runs of empty lines, outside code.'**
  String get engWhitespaceHint;

  /// No description provided for @engJsonMinify.
  ///
  /// In en, this message translates to:
  /// **'Minify JSON'**
  String get engJsonMinify;

  /// No description provided for @engJsonMinifyHint.
  ///
  /// In en, this message translates to:
  /// **'Same data without indentation.'**
  String get engJsonMinifyHint;

  /// No description provided for @engDedupe.
  ///
  /// In en, this message translates to:
  /// **'Drop duplicate blocks'**
  String get engDedupe;

  /// No description provided for @engDedupeHint.
  ///
  /// In en, this message translates to:
  /// **'Large texts sent twice are kept once (the newest).'**
  String get engDedupeHint;

  /// No description provided for @engRepeatedLines.
  ///
  /// In en, this message translates to:
  /// **'Collapse repeated lines'**
  String get engRepeatedLines;

  /// No description provided for @engRepeatedLinesHint.
  ///
  /// In en, this message translates to:
  /// **'\"line repeated 40 more times\" instead of 40 identical log lines.'**
  String get engRepeatedLinesHint;

  /// No description provided for @engJsonTables.
  ///
  /// In en, this message translates to:
  /// **'JSON lists as tables'**
  String get engJsonTables;

  /// No description provided for @engJsonTablesHint.
  ///
  /// In en, this message translates to:
  /// **'Lists of objects with the same fields list each field name once.'**
  String get engJsonTablesHint;

  /// No description provided for @engTrimToolOutput.
  ///
  /// In en, this message translates to:
  /// **'Trim long tool output'**
  String get engTrimToolOutput;

  /// No description provided for @engTrimToolOutputHint.
  ///
  /// In en, this message translates to:
  /// **'Keeps the beginning and end, where results and errors usually are.'**
  String get engTrimToolOutputHint;

  /// No description provided for @engMaskOldToolOutput.
  ///
  /// In en, this message translates to:
  /// **'Hide older tool output'**
  String get engMaskOldToolOutput;

  /// No description provided for @engMaskOldToolOutputHint.
  ///
  /// In en, this message translates to:
  /// **'Only the last three tool results stay complete.'**
  String get engMaskOldToolOutputHint;

  /// No description provided for @engCondenseHistory.
  ///
  /// In en, this message translates to:
  /// **'Shorten older messages'**
  String get engCondenseHistory;

  /// No description provided for @engCondenseHistoryHint.
  ///
  /// In en, this message translates to:
  /// **'Long older messages keep their start and end.'**
  String get engCondenseHistoryHint;

  /// No description provided for @engTokenTarget.
  ///
  /// In en, this message translates to:
  /// **'Enforce the token target'**
  String get engTokenTarget;

  /// No description provided for @engTokenTargetHint.
  ///
  /// In en, this message translates to:
  /// **'Leaves out the oldest messages if needed.'**
  String get engTokenTargetHint;

  /// No description provided for @compressionTryHint.
  ///
  /// In en, this message translates to:
  /// **'Paste a long text or log to see how much the current level saves.'**
  String get compressionTryHint;

  /// No description provided for @compressionTryResult.
  ///
  /// In en, this message translates to:
  /// **'{before} → {after} tokens'**
  String compressionTryResult(String before, String after);

  /// No description provided for @tryItTitle.
  ///
  /// In en, this message translates to:
  /// **'Try it'**
  String get tryItTitle;

  /// No description provided for @tryItRun.
  ///
  /// In en, this message translates to:
  /// **'Show result'**
  String get tryItRun;

  /// No description provided for @tryItSent.
  ///
  /// In en, this message translates to:
  /// **'What a provider would receive'**
  String get tryItSent;

  /// No description provided for @pgEmbedHint.
  ///
  /// In en, this message translates to:
  /// **'One text per line. NeoRouter turns each into a vector and shows how similar they are.'**
  String get pgEmbedHint;

  /// No description provided for @pgEmbedRun.
  ///
  /// In en, this message translates to:
  /// **'Create vectors'**
  String get pgEmbedRun;

  /// No description provided for @pgEmbedResult.
  ///
  /// In en, this message translates to:
  /// **'{count} vectors with {dims} numbers each'**
  String pgEmbedResult(String count, String dims);

  /// No description provided for @pgSimilarity.
  ///
  /// In en, this message translates to:
  /// **'Similarity'**
  String get pgSimilarity;

  /// No description provided for @pgPinned.
  ///
  /// In en, this message translates to:
  /// **'This key now always uses {model} for embeddings, so your vectors stay comparable.'**
  String pgPinned(String model);

  /// No description provided for @pgImageHint.
  ///
  /// In en, this message translates to:
  /// **'Describe the picture you want.'**
  String get pgImageHint;

  /// No description provided for @pgImageRun.
  ///
  /// In en, this message translates to:
  /// **'Create image'**
  String get pgImageRun;

  /// No description provided for @pgSize.
  ///
  /// In en, this message translates to:
  /// **'Size'**
  String get pgSize;

  /// No description provided for @pgSpeechHint.
  ///
  /// In en, this message translates to:
  /// **'Type what should be read aloud.'**
  String get pgSpeechHint;

  /// No description provided for @pgSpeechRun.
  ///
  /// In en, this message translates to:
  /// **'Read aloud'**
  String get pgSpeechRun;

  /// No description provided for @pgVoice.
  ///
  /// In en, this message translates to:
  /// **'Voice'**
  String get pgVoice;

  /// No description provided for @pgVoiceDefault.
  ///
  /// In en, this message translates to:
  /// **'Default voice'**
  String get pgVoiceDefault;

  /// No description provided for @pgPlay.
  ///
  /// In en, this message translates to:
  /// **'Play'**
  String get pgPlay;

  /// No description provided for @pgStop.
  ///
  /// In en, this message translates to:
  /// **'Stop'**
  String get pgStop;

  /// No description provided for @pgDownload.
  ///
  /// In en, this message translates to:
  /// **'Download'**
  String get pgDownload;

  /// No description provided for @pgTranscribeHint.
  ///
  /// In en, this message translates to:
  /// **'Choose a recording (up to 25 MB) and NeoRouter turns it into text.'**
  String get pgTranscribeHint;

  /// No description provided for @pgChooseFile.
  ///
  /// In en, this message translates to:
  /// **'Choose audio file'**
  String get pgChooseFile;

  /// No description provided for @pgUseSpeech.
  ///
  /// In en, this message translates to:
  /// **'Use the spoken text'**
  String get pgUseSpeech;

  /// No description provided for @pgTranscribeRun.
  ///
  /// In en, this message translates to:
  /// **'Transcribe'**
  String get pgTranscribeRun;

  /// No description provided for @pgTranslate.
  ///
  /// In en, this message translates to:
  /// **'Translate to English'**
  String get pgTranslate;

  /// No description provided for @pgCheckHint.
  ///
  /// In en, this message translates to:
  /// **'Paste a message. A System One model decides in a split second whether it is safe.'**
  String get pgCheckHint;

  /// No description provided for @pgCheckRun.
  ///
  /// In en, this message translates to:
  /// **'Check'**
  String get pgCheckRun;

  /// No description provided for @pgSafe.
  ///
  /// In en, this message translates to:
  /// **'Looks safe'**
  String get pgSafe;

  /// No description provided for @pgCheckSafety.
  ///
  /// In en, this message translates to:
  /// **'Harmful content'**
  String get pgCheckSafety;

  /// No description provided for @pgCheckInjection.
  ///
  /// In en, this message translates to:
  /// **'Prompt attacks'**
  String get pgCheckInjection;

  /// No description provided for @pgFlagged.
  ///
  /// In en, this message translates to:
  /// **'Flagged'**
  String get pgFlagged;

  /// No description provided for @pgVideoHint.
  ///
  /// In en, this message translates to:
  /// **'Describe a short scene. Videos take a few minutes and are never free.'**
  String get pgVideoHint;

  /// No description provided for @pgVideoRun.
  ///
  /// In en, this message translates to:
  /// **'Create video'**
  String get pgVideoRun;

  /// No description provided for @pgSeconds.
  ///
  /// In en, this message translates to:
  /// **'{count} seconds'**
  String pgSeconds(String count);

  /// No description provided for @pgVideoStatus.
  ///
  /// In en, this message translates to:
  /// **'Status: {status}'**
  String pgVideoStatus(String status);

  /// No description provided for @pgNoModels.
  ///
  /// In en, this message translates to:
  /// **'None of your connections offers this kind of model yet.'**
  String get pgNoModels;

  /// No description provided for @pgAddProvider.
  ///
  /// In en, this message translates to:
  /// **'Add a provider'**
  String get pgAddProvider;

  /// No description provided for @unitPrice.
  ///
  /// In en, this message translates to:
  /// **'Price per unit (USD)'**
  String get unitPrice;

  /// No description provided for @unitImage.
  ///
  /// In en, this message translates to:
  /// **'per image'**
  String get unitImage;

  /// No description provided for @unitSecond.
  ///
  /// In en, this message translates to:
  /// **'per second'**
  String get unitSecond;

  /// No description provided for @unitMinute.
  ///
  /// In en, this message translates to:
  /// **'per minute of audio'**
  String get unitMinute;

  /// No description provided for @unitMchar.
  ///
  /// In en, this message translates to:
  /// **'per million characters'**
  String get unitMchar;

  /// No description provided for @unitSearch.
  ///
  /// In en, this message translates to:
  /// **'per search'**
  String get unitSearch;

  /// No description provided for @pgSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search the web through your search engines. Chat models use the same engines when a request turns web search on.'**
  String get pgSearchHint;

  /// No description provided for @pgSearchRun.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get pgSearchRun;

  /// No description provided for @pgNoResults.
  ///
  /// In en, this message translates to:
  /// **'No results.'**
  String get pgNoResults;

  /// No description provided for @activityKind.
  ///
  /// In en, this message translates to:
  /// **'Kind'**
  String get activityKind;

  /// No description provided for @unitPriceLabel.
  ///
  /// In en, this message translates to:
  /// **'{price} {unit}'**
  String unitPriceLabel(String price, String unit);

  /// No description provided for @unitKind.
  ///
  /// In en, this message translates to:
  /// **'Billed'**
  String get unitKind;

  /// No description provided for @navTeam.
  ///
  /// In en, this message translates to:
  /// **'Network'**
  String get navTeam;

  /// No description provided for @teamTitle.
  ///
  /// In en, this message translates to:
  /// **'Network'**
  String get teamTitle;

  /// No description provided for @teamDescription.
  ///
  /// In en, this message translates to:
  /// **'Let other people help manage your NeoRouter. You decide per person what they may see and change. Everything they create stays yours.'**
  String get teamDescription;

  /// No description provided for @inviteSomeone.
  ///
  /// In en, this message translates to:
  /// **'Invite someone'**
  String get inviteSomeone;

  /// No description provided for @teamMembersTitle.
  ///
  /// In en, this message translates to:
  /// **'People in your team'**
  String get teamMembersTitle;

  /// No description provided for @teamMembersHint.
  ///
  /// In en, this message translates to:
  /// **'They work in your space with the rights you gave them.'**
  String get teamMembersHint;

  /// No description provided for @noMembersTitle.
  ///
  /// In en, this message translates to:
  /// **'Nobody here yet'**
  String get noMembersTitle;

  /// No description provided for @noMembersMessage.
  ///
  /// In en, this message translates to:
  /// **'Create an invite link and send it to the person. They need an account on this server.'**
  String get noMembersMessage;

  /// No description provided for @inviteLinksTitle.
  ///
  /// In en, this message translates to:
  /// **'Open invite links'**
  String get inviteLinksTitle;

  /// No description provided for @inviteLinksHint.
  ///
  /// In en, this message translates to:
  /// **'Anyone with an open link can join. Revoke links you no longer need.'**
  String get inviteLinksHint;

  /// No description provided for @joinTeamTitle.
  ///
  /// In en, this message translates to:
  /// **'Someone else\'s team'**
  String get joinTeamTitle;

  /// No description provided for @joinTeamLabel.
  ///
  /// In en, this message translates to:
  /// **'Got an invite link?'**
  String get joinTeamLabel;

  /// No description provided for @joinTeamHint.
  ///
  /// In en, this message translates to:
  /// **'Join to help manage that person\'s NeoRouter. Your own space stays as it is.'**
  String get joinTeamHint;

  /// No description provided for @useInviteLink.
  ///
  /// In en, this message translates to:
  /// **'Use invite link'**
  String get useInviteLink;

  /// No description provided for @memberOfTitle.
  ///
  /// In en, this message translates to:
  /// **'You are in {name}\'s team'**
  String memberOfTitle(String name);

  /// No description provided for @memberOfHint.
  ///
  /// In en, this message translates to:
  /// **'Switch spaces in the sidebar to work there.'**
  String get memberOfHint;

  /// No description provided for @youMay.
  ///
  /// In en, this message translates to:
  /// **'You may'**
  String get youMay;

  /// No description provided for @openSpaceOf.
  ///
  /// In en, this message translates to:
  /// **'Open {name}\'s space'**
  String openSpaceOf(String name);

  /// No description provided for @leaveTeam.
  ///
  /// In en, this message translates to:
  /// **'Leave team'**
  String get leaveTeam;

  /// No description provided for @leaveTeamConfirm.
  ///
  /// In en, this message translates to:
  /// **'Leave {name}\'s team? You lose access until they invite you again. What you created there stays.'**
  String leaveTeamConfirm(String name);

  /// No description provided for @editPermissions.
  ///
  /// In en, this message translates to:
  /// **'Change rights'**
  String get editPermissions;

  /// No description provided for @permissionsFor.
  ///
  /// In en, this message translates to:
  /// **'What {name} may do'**
  String permissionsFor(String name);

  /// No description provided for @removeMember.
  ///
  /// In en, this message translates to:
  /// **'Remove from team'**
  String get removeMember;

  /// No description provided for @removeMemberConfirm.
  ///
  /// In en, this message translates to:
  /// **'Remove {name}? They lose access right away. Keys and providers they created stay.'**
  String removeMemberConfirm(String name);

  /// No description provided for @noPermissions.
  ///
  /// In en, this message translates to:
  /// **'Nothing yet'**
  String get noPermissions;

  /// No description provided for @permissionCount.
  ///
  /// In en, this message translates to:
  /// **'{count} rights'**
  String permissionCount(String count);

  /// No description provided for @permView.
  ///
  /// In en, this message translates to:
  /// **'See'**
  String get permView;

  /// No description provided for @permCreate.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get permCreate;

  /// No description provided for @permEdit.
  ///
  /// In en, this message translates to:
  /// **'Change'**
  String get permEdit;

  /// No description provided for @permDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get permDelete;

  /// No description provided for @permActivityView.
  ///
  /// In en, this message translates to:
  /// **'See activity and costs'**
  String get permActivityView;

  /// No description provided for @permPlaygroundUse.
  ///
  /// In en, this message translates to:
  /// **'Use the playground'**
  String get permPlaygroundUse;

  /// No description provided for @permProvidersManage.
  ///
  /// In en, this message translates to:
  /// **'Add and change'**
  String get permProvidersManage;

  /// No description provided for @permModelsManage.
  ///
  /// In en, this message translates to:
  /// **'Turn models on or off'**
  String get permModelsManage;

  /// No description provided for @presetView.
  ///
  /// In en, this message translates to:
  /// **'Only look'**
  String get presetView;

  /// No description provided for @presetKeys.
  ///
  /// In en, this message translates to:
  /// **'Manage API keys'**
  String get presetKeys;

  /// No description provided for @presetFull.
  ///
  /// In en, this message translates to:
  /// **'Everything'**
  String get presetFull;

  /// No description provided for @inviteLabel.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get inviteLabel;

  /// No description provided for @inviteLabelHint.
  ///
  /// In en, this message translates to:
  /// **'Who is this link for?'**
  String get inviteLabelHint;

  /// No description provided for @inviteExpiry.
  ///
  /// In en, this message translates to:
  /// **'Link works for'**
  String get inviteExpiry;

  /// No description provided for @expiry24h.
  ///
  /// In en, this message translates to:
  /// **'24 hours'**
  String get expiry24h;

  /// No description provided for @expiry7d.
  ///
  /// In en, this message translates to:
  /// **'7 days'**
  String get expiry7d;

  /// No description provided for @expiry30d.
  ///
  /// In en, this message translates to:
  /// **'30 days'**
  String get expiry30d;

  /// No description provided for @expiryNever.
  ///
  /// In en, this message translates to:
  /// **'Until revoked'**
  String get expiryNever;

  /// No description provided for @inviteSingleUseLabel.
  ///
  /// In en, this message translates to:
  /// **'One person only'**
  String get inviteSingleUseLabel;

  /// No description provided for @inviteSingleUseHint.
  ///
  /// In en, this message translates to:
  /// **'The link stops working once someone joins.'**
  String get inviteSingleUseHint;

  /// No description provided for @invitePermissionsLabel.
  ///
  /// In en, this message translates to:
  /// **'What they may do'**
  String get invitePermissionsLabel;

  /// No description provided for @createInviteLink.
  ///
  /// In en, this message translates to:
  /// **'Create link'**
  String get createInviteLink;

  /// No description provided for @inviteLinkTitle.
  ///
  /// In en, this message translates to:
  /// **'Invite link ready'**
  String get inviteLinkTitle;

  /// No description provided for @inviteLinkBody.
  ///
  /// In en, this message translates to:
  /// **'Send this link to the person. It is shown only now; you can revoke it any time.'**
  String get inviteLinkBody;

  /// No description provided for @inviteUntitled.
  ///
  /// In en, this message translates to:
  /// **'Invite link'**
  String get inviteUntitled;

  /// No description provided for @inviteSingleUse.
  ///
  /// In en, this message translates to:
  /// **'One person'**
  String get inviteSingleUse;

  /// No description provided for @inviteReusable.
  ///
  /// In en, this message translates to:
  /// **'Reusable · used {count}×'**
  String inviteReusable(String count);

  /// No description provided for @inviteNoExpiry.
  ///
  /// In en, this message translates to:
  /// **'No expiry'**
  String get inviteNoExpiry;

  /// No description provided for @inviteExpires.
  ///
  /// In en, this message translates to:
  /// **'Until {date}'**
  String inviteExpires(String date);

  /// No description provided for @inviteLinkField.
  ///
  /// In en, this message translates to:
  /// **'Invite link'**
  String get inviteLinkField;

  /// No description provided for @inviteLinkFieldHint.
  ///
  /// In en, this message translates to:
  /// **'Paste the link you got'**
  String get inviteLinkFieldHint;

  /// No description provided for @inviteCheck.
  ///
  /// In en, this message translates to:
  /// **'Check link'**
  String get inviteCheck;

  /// No description provided for @invitePreview.
  ///
  /// In en, this message translates to:
  /// **'Join {name}\'s team?'**
  String invitePreview(String name);

  /// No description provided for @invitePreviewHint.
  ///
  /// In en, this message translates to:
  /// **'You can then work in their space with these rights:'**
  String get invitePreviewHint;

  /// No description provided for @joinTeam.
  ///
  /// In en, this message translates to:
  /// **'Join team'**
  String get joinTeam;

  /// No description provided for @spaceLabel.
  ///
  /// In en, this message translates to:
  /// **'Space'**
  String get spaceLabel;

  /// No description provided for @mySpace.
  ///
  /// In en, this message translates to:
  /// **'My space'**
  String get mySpace;

  /// No description provided for @spaceOf.
  ///
  /// In en, this message translates to:
  /// **'{name}\'s space'**
  String spaceOf(String name);

  /// No description provided for @switchSpace.
  ///
  /// In en, this message translates to:
  /// **'Switch space'**
  String get switchSpace;

  /// No description provided for @createdBy.
  ///
  /// In en, this message translates to:
  /// **'Created by {name}'**
  String createdBy(String name);

  /// No description provided for @formerMember.
  ///
  /// In en, this message translates to:
  /// **'a former member'**
  String get formerMember;

  /// No description provided for @inTeamOf.
  ///
  /// In en, this message translates to:
  /// **'in {name}\'s team'**
  String inTeamOf(String name);

  /// No description provided for @teamActivityTitle.
  ///
  /// In en, this message translates to:
  /// **'Team activity'**
  String get teamActivityTitle;

  /// No description provided for @teamActivityHint.
  ///
  /// In en, this message translates to:
  /// **'Invites, joins and changed rights across the server.'**
  String get teamActivityHint;

  /// No description provided for @teamActivityEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing has happened yet.'**
  String get teamActivityEmpty;

  /// No description provided for @teamTabPeople.
  ///
  /// In en, this message translates to:
  /// **'Team'**
  String get teamTabPeople;

  /// No description provided for @teamTabPool.
  ///
  /// In en, this message translates to:
  /// **'Pools'**
  String get teamTabPool;

  /// No description provided for @poolDescription.
  ///
  /// In en, this message translates to:
  /// **'Share free capacity with friends who run their own NeoRouter. Nobody hands out keys: each request runs on the server of whoever shares it.'**
  String get poolDescription;

  /// No description provided for @poolEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'Not in a pool yet'**
  String get poolEmptyTitle;

  /// No description provided for @poolEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Start one and invite others, or join with a link someone sent you.'**
  String get poolEmptyMessage;

  /// No description provided for @poolCreate.
  ///
  /// In en, this message translates to:
  /// **'Start a pool'**
  String get poolCreate;

  /// No description provided for @poolJoin.
  ///
  /// In en, this message translates to:
  /// **'Join with a link'**
  String get poolJoin;

  /// No description provided for @poolTrustNotice.
  ///
  /// In en, this message translates to:
  /// **'Requests through the pool run on a partner\'s server. NeoRouter keeps no content there and hides secrets first, but whoever runs that server could technically see what is sent. Only share with people you trust.'**
  String get poolTrustNotice;

  /// No description provided for @poolTosNotice.
  ///
  /// In en, this message translates to:
  /// **'Some providers do not allow sharing free access with others. Check their terms before you share a connection.'**
  String get poolTosNotice;

  /// No description provided for @poolInvite.
  ///
  /// In en, this message translates to:
  /// **'Invite'**
  String get poolInvite;

  /// No description provided for @poolInviteTitle.
  ///
  /// In en, this message translates to:
  /// **'Pool invite link'**
  String get poolInviteTitle;

  /// No description provided for @poolInviteBody.
  ///
  /// In en, this message translates to:
  /// **'Send this link, or the ready-made text below, to someone with their own NeoRouter. The link opens a page that takes them to their own NeoRouter to join. It works once and expires in 7 days.'**
  String get poolInviteBody;

  /// No description provided for @poolStateOnline.
  ///
  /// In en, this message translates to:
  /// **'Online'**
  String get poolStateOnline;

  /// No description provided for @poolStateOffline.
  ///
  /// In en, this message translates to:
  /// **'Not reachable'**
  String get poolStateOffline;

  /// No description provided for @poolStateConnecting.
  ///
  /// In en, this message translates to:
  /// **'Connecting'**
  String get poolStateConnecting;

  /// No description provided for @poolStatePaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get poolStatePaused;

  /// No description provided for @poolBalanceNew.
  ///
  /// In en, this message translates to:
  /// **'New'**
  String get poolBalanceNew;

  /// No description provided for @poolBalanceBalanced.
  ///
  /// In en, this message translates to:
  /// **'Balanced'**
  String get poolBalanceBalanced;

  /// No description provided for @poolBalanceGiving.
  ///
  /// In en, this message translates to:
  /// **'You give more'**
  String get poolBalanceGiving;

  /// No description provided for @poolBalanceTaking.
  ///
  /// In en, this message translates to:
  /// **'You take more'**
  String get poolBalanceTaking;

  /// No description provided for @poolPausePartner.
  ///
  /// In en, this message translates to:
  /// **'Pause this partner'**
  String get poolPausePartner;

  /// No description provided for @poolResumePartner.
  ///
  /// In en, this message translates to:
  /// **'Resume this partner'**
  String get poolResumePartner;

  /// No description provided for @poolRemoveMember.
  ///
  /// In en, this message translates to:
  /// **'Remove from pool'**
  String get poolRemoveMember;

  /// No description provided for @poolRemoveConfirm.
  ///
  /// In en, this message translates to:
  /// **'{name} loses access to the pool right away.'**
  String poolRemoveConfirm(String name);

  /// No description provided for @poolShareTitle.
  ///
  /// In en, this message translates to:
  /// **'What you share'**
  String get poolShareTitle;

  /// No description provided for @poolShareHint.
  ///
  /// In en, this message translates to:
  /// **'Free models from the connections you pick; with ⋯ you choose for each one whether its subscription or paid models are shared too. Your own requests always come first.'**
  String get poolShareHint;

  /// No description provided for @classificationTitle.
  ///
  /// In en, this message translates to:
  /// **'Free or paid'**
  String get classificationTitle;

  /// No description provided for @classificationAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get classificationAuto;

  /// No description provided for @classificationFree.
  ///
  /// In en, this message translates to:
  /// **'All free'**
  String get classificationFree;

  /// No description provided for @classificationPaid.
  ///
  /// In en, this message translates to:
  /// **'All paid'**
  String get classificationPaid;

  /// No description provided for @classificationHint.
  ///
  /// In en, this message translates to:
  /// **'Automatic uses what NeoRouter worked out for each model. Set it yourself if that is wrong; a choice on a single model still wins.'**
  String get classificationHint;

  /// No description provided for @classificationFreeWarning.
  ///
  /// In en, this message translates to:
  /// **'Only if this connection never charges you: every model is then treated as free, including for keys that may only use free models.'**
  String get classificationFreeWarning;

  /// No description provided for @poolActivityGiven.
  ///
  /// In en, this message translates to:
  /// **'What partners used of yours'**
  String get poolActivityGiven;

  /// No description provided for @poolActivityTaken.
  ///
  /// In en, this message translates to:
  /// **'What you used of partners'**
  String get poolActivityTaken;

  /// No description provided for @poolActivityGivenMetric.
  ///
  /// In en, this message translates to:
  /// **'Given'**
  String get poolActivityGivenMetric;

  /// No description provided for @poolActivityTakenMetric.
  ///
  /// In en, this message translates to:
  /// **'Taken'**
  String get poolActivityTakenMetric;

  /// No description provided for @poolActivityCost.
  ///
  /// In en, this message translates to:
  /// **'Cost to you'**
  String get poolActivityCost;

  /// No description provided for @poolActivityCostCaption.
  ///
  /// In en, this message translates to:
  /// **'from paid models you share'**
  String get poolActivityCostCaption;

  /// No description provided for @poolActivityByPartner.
  ///
  /// In en, this message translates to:
  /// **'By partner'**
  String get poolActivityByPartner;

  /// No description provided for @poolActivityEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'Nothing shared yet'**
  String get poolActivityEmptyTitle;

  /// No description provided for @poolActivityEmpty.
  ///
  /// In en, this message translates to:
  /// **'Once partners use your connections, or you theirs, it shows up here. Only counts are kept, never content.'**
  String get poolActivityEmpty;

  /// No description provided for @poolRankingLine.
  ///
  /// In en, this message translates to:
  /// **'{requests} · {tokens} tokens'**
  String poolRankingLine(String requests, String tokens);

  /// No description provided for @poolKindsMenu.
  ///
  /// In en, this message translates to:
  /// **'Choose what to share'**
  String get poolKindsMenu;

  /// No description provided for @poolKindsTitle.
  ///
  /// In en, this message translates to:
  /// **'What {name} shares'**
  String poolKindsTitle(String name);

  /// No description provided for @poolKindsHint.
  ///
  /// In en, this message translates to:
  /// **'Partners use free models first, then subscription, then paid ones.'**
  String get poolKindsHint;

  /// No description provided for @poolKindFreeHint.
  ///
  /// In en, this message translates to:
  /// **'Never cost you anything.'**
  String get poolKindFreeHint;

  /// No description provided for @poolKindPlanHint.
  ///
  /// In en, this message translates to:
  /// **'Use up your subscription’s limits. Many subscriptions do not allow sharing.'**
  String get poolKindPlanHint;

  /// No description provided for @poolKindPaidBilled.
  ///
  /// In en, this message translates to:
  /// **'Billed to you per use.'**
  String get poolKindPaidBilled;

  /// No description provided for @poolKindPaidBalance.
  ///
  /// In en, this message translates to:
  /// **'Spend your prepaid balance.'**
  String get poolKindPaidBalance;

  /// No description provided for @poolKindNone.
  ///
  /// In en, this message translates to:
  /// **'This connection has none.'**
  String get poolKindNone;

  /// No description provided for @poolKindsApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get poolKindsApply;

  /// No description provided for @poolPlanModels.
  ///
  /// In en, this message translates to:
  /// **'{count} subscription models'**
  String poolPlanModels(String count);

  /// No description provided for @poolPaidModels.
  ///
  /// In en, this message translates to:
  /// **'{count} paid models'**
  String poolPaidModels(String count);

  /// No description provided for @poolPlanConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Share the subscription of {name}?'**
  String poolPlanConfirmTitle(String name);

  /// No description provided for @poolPlanConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Partners in {pool} can then also use this subscription when no free model can serve them. That uses up your plan’s limits, and many subscriptions do not allow sharing. Your daily limits for partners still apply.'**
  String poolPlanConfirmBody(String pool);

  /// No description provided for @poolPlanConfirm.
  ///
  /// In en, this message translates to:
  /// **'Share subscription'**
  String get poolPlanConfirm;

  /// No description provided for @filterPool.
  ///
  /// In en, this message translates to:
  /// **'Pool'**
  String get filterPool;

  /// No description provided for @modelsPoolHint.
  ///
  /// In en, this message translates to:
  /// **'What your pool partners share with you. Only keys with pool access use these, and it costs you nothing.'**
  String get modelsPoolHint;

  /// No description provided for @poolViaPartner.
  ///
  /// In en, this message translates to:
  /// **'via {name}'**
  String poolViaPartner(String name);

  /// No description provided for @poolPaidConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Share paid models of {name}?'**
  String poolPaidConfirmTitle(String name);

  /// No description provided for @poolPaidConfirmBilled.
  ///
  /// In en, this message translates to:
  /// **'Partners in {pool} can then use this connection’s paid models. That costs you real money, billed by the provider. Your daily limits for partners still apply.'**
  String poolPaidConfirmBilled(String pool);

  /// No description provided for @poolPaidConfirmPrepaid.
  ///
  /// In en, this message translates to:
  /// **'Partners in {pool} can then use this connection’s paid models. That spends your prepaid balance. Your daily limits for partners still apply.'**
  String poolPaidConfirmPrepaid(String pool);

  /// No description provided for @poolPaidConfirm.
  ///
  /// In en, this message translates to:
  /// **'Share paid models'**
  String get poolPaidConfirm;

  /// No description provided for @poolShareNone.
  ///
  /// In en, this message translates to:
  /// **'None of your connections has free models yet.'**
  String get poolShareNone;

  /// No description provided for @poolFreeModels.
  ///
  /// In en, this message translates to:
  /// **'{count} free models'**
  String poolFreeModels(String count);

  /// No description provided for @poolLimitsTitle.
  ///
  /// In en, this message translates to:
  /// **'Share per partner'**
  String get poolLimitsTitle;

  /// No description provided for @poolLimitsAutoHint.
  ///
  /// In en, this message translates to:
  /// **'Automatic and fair: every partner gets the same share; one who gives you more gets up to three times as much, one who only takes half. Of each connection you keep what you usually still need that day, judged from your last week; partners use the rest.'**
  String get poolLimitsAutoHint;

  /// No description provided for @poolPartnerCaps.
  ///
  /// In en, this message translates to:
  /// **'Today: {requests} requests · {tokens} tokens · {concurrent} at once'**
  String poolPartnerCaps(String requests, String tokens, String concurrent);

  /// No description provided for @poolLimitsNoPartners.
  ///
  /// In en, this message translates to:
  /// **'Limits show up here once someone joins.'**
  String get poolLimitsNoPartners;

  /// No description provided for @poolUnlimited.
  ///
  /// In en, this message translates to:
  /// **'Share without limits'**
  String get poolUnlimited;

  /// No description provided for @poolUnlimitedHint.
  ///
  /// In en, this message translates to:
  /// **'Partners can use your shared connections as much as they like. Your own requests still go first.'**
  String get poolUnlimitedHint;

  /// No description provided for @poolUnlimitedOnHint.
  ///
  /// In en, this message translates to:
  /// **'No daily share and nothing kept back for you: partners use whatever your shared connections give.'**
  String get poolUnlimitedOnHint;

  /// No description provided for @poolUnlimitedConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Share without limits?'**
  String get poolUnlimitedConfirmTitle;

  /// No description provided for @poolUnlimitedConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Partners in {pool} can then use your shared connections as much as they like. The fair daily share and the part kept for you are switched off, so a busy partner can use up a connection’s free limits. Your own requests still go first, and you can switch this off at any time.'**
  String poolUnlimitedConfirmBody(String pool);

  /// No description provided for @poolUnlimitedConfirm.
  ///
  /// In en, this message translates to:
  /// **'Share without limits'**
  String get poolUnlimitedConfirm;

  /// No description provided for @graphNoLimit.
  ///
  /// In en, this message translates to:
  /// **'No limit'**
  String get graphNoLimit;

  /// No description provided for @poolLimitsAdvanced.
  ///
  /// In en, this message translates to:
  /// **'Fixed limits (advanced)'**
  String get poolLimitsAdvanced;

  /// No description provided for @poolLimitsAdvancedHint.
  ///
  /// In en, this message translates to:
  /// **'Leave a field empty to keep it automatic. A value you set applies to every partner in this pool, whatever they give.'**
  String get poolLimitsAdvancedHint;

  /// No description provided for @poolLimitAutomatic.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get poolLimitAutomatic;

  /// No description provided for @poolLimitRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests per day'**
  String get poolLimitRequests;

  /// No description provided for @poolLimitTokens.
  ///
  /// In en, this message translates to:
  /// **'Tokens per day'**
  String get poolLimitTokens;

  /// No description provided for @poolLimitConcurrent.
  ///
  /// In en, this message translates to:
  /// **'Requests at once'**
  String get poolLimitConcurrent;

  /// No description provided for @poolLimitReserve.
  ///
  /// In en, this message translates to:
  /// **'Kept for you (%)'**
  String get poolLimitReserve;

  /// No description provided for @poolLimitReserveHint.
  ///
  /// In en, this message translates to:
  /// **'Empty: as much as you usually still need today, from your last week. A number keeps that share of every allowance.'**
  String get poolLimitReserveHint;

  /// No description provided for @poolLeave.
  ///
  /// In en, this message translates to:
  /// **'Leave pool'**
  String get poolLeave;

  /// No description provided for @poolClose.
  ///
  /// In en, this message translates to:
  /// **'Close pool'**
  String get poolClose;

  /// No description provided for @poolLeaveConfirm.
  ///
  /// In en, this message translates to:
  /// **'Leave {name}? Partners lose access to your connections at once, and you to theirs.'**
  String poolLeaveConfirm(String name);

  /// No description provided for @poolCloseConfirm.
  ///
  /// In en, this message translates to:
  /// **'Close {name}? As its host, leaving ends the pool for everyone.'**
  String poolCloseConfirm(String name);

  /// No description provided for @poolCreateTitle.
  ///
  /// In en, this message translates to:
  /// **'Start a pool'**
  String get poolCreateTitle;

  /// No description provided for @poolNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Pool name'**
  String get poolNameLabel;

  /// No description provided for @poolSelfNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Your name in the pool'**
  String get poolSelfNameLabel;

  /// No description provided for @poolSelfNameHint.
  ///
  /// In en, this message translates to:
  /// **'Partners see this name.'**
  String get poolSelfNameHint;

  /// No description provided for @poolJoinTitle.
  ///
  /// In en, this message translates to:
  /// **'Join a pool'**
  String get poolJoinTitle;

  /// No description provided for @poolLinkLabel.
  ///
  /// In en, this message translates to:
  /// **'Invite link'**
  String get poolLinkLabel;

  /// No description provided for @poolCheckLink.
  ///
  /// In en, this message translates to:
  /// **'Check link'**
  String get poolCheckLink;

  /// No description provided for @poolJoinPreview.
  ///
  /// In en, this message translates to:
  /// **'Join {name}?'**
  String poolJoinPreview(String name);

  /// No description provided for @poolJoinMembers.
  ///
  /// In en, this message translates to:
  /// **'Hosted by {host} · {count} members'**
  String poolJoinMembers(String host, String count);

  /// No description provided for @poolInfoTooltip.
  ///
  /// In en, this message translates to:
  /// **'About the pool'**
  String get poolInfoTooltip;

  /// No description provided for @keyPoolLabel.
  ///
  /// In en, this message translates to:
  /// **'Use the pool'**
  String get keyPoolLabel;

  /// No description provided for @keyPoolHint.
  ///
  /// In en, this message translates to:
  /// **'Also uses partners\' free models, mostly when yours are busy.'**
  String get keyPoolHint;

  /// No description provided for @keyPoolChip.
  ///
  /// In en, this message translates to:
  /// **'Pool'**
  String get keyPoolChip;

  /// No description provided for @poolKeysWithoutPoolOne.
  ///
  /// In en, this message translates to:
  /// **'1 API key uses only your own connections, so it never reaches the pool.'**
  String get poolKeysWithoutPoolOne;

  /// No description provided for @poolKeysWithoutPool.
  ///
  /// In en, this message translates to:
  /// **'{count} API keys use only your own connections, so they never reach the pool.'**
  String poolKeysWithoutPool(String count);

  /// No description provided for @poolKeysUsePool.
  ///
  /// In en, this message translates to:
  /// **'Use the pool on all'**
  String get poolKeysUsePool;

  /// No description provided for @poolKeysUsePoolDone.
  ///
  /// In en, this message translates to:
  /// **'All keys now use the pool.'**
  String get poolKeysUsePoolDone;

  /// No description provided for @settingsPoolTitle.
  ///
  /// In en, this message translates to:
  /// **'Pool'**
  String get settingsPoolTitle;

  /// No description provided for @settingsKeepSensitive.
  ///
  /// In en, this message translates to:
  /// **'Keep very sensitive requests off the pool'**
  String get settingsKeepSensitive;

  /// No description provided for @settingsKeepSensitiveHint.
  ///
  /// In en, this message translates to:
  /// **'Requests with passwords, keys, card or ID numbers, or many people\'s personal data stay on your own connections. Clear cases are caught, not every secret.'**
  String get settingsKeepSensitiveHint;

  /// No description provided for @homePoolPaused.
  ///
  /// In en, this message translates to:
  /// **'Paused for now: you neither use nor give.'**
  String get homePoolPaused;

  /// No description provided for @keptPrivateTag.
  ///
  /// In en, this message translates to:
  /// **'Kept private'**
  String get keptPrivateTag;

  /// No description provided for @poolHostYou.
  ///
  /// In en, this message translates to:
  /// **'you host it'**
  String get poolHostYou;

  /// No description provided for @poolPartnersCount.
  ///
  /// In en, this message translates to:
  /// **'{count} partners · {online} online'**
  String poolPartnersCount(String count, String online);

  /// No description provided for @poolNoPartnersShort.
  ///
  /// In en, this message translates to:
  /// **'No partners yet'**
  String get poolNoPartnersShort;

  /// No description provided for @poolTabSharing.
  ///
  /// In en, this message translates to:
  /// **'Sharing'**
  String get poolTabSharing;

  /// No description provided for @poolTabSettings.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get poolTabSettings;

  /// No description provided for @pickerSelected.
  ///
  /// In en, this message translates to:
  /// **'{selected} of {total} selected'**
  String pickerSelected(String selected, String total);

  /// No description provided for @pickerAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get pickerAll;

  /// No description provided for @pickerNone.
  ///
  /// In en, this message translates to:
  /// **'None'**
  String get pickerNone;

  /// No description provided for @pickerSearch.
  ///
  /// In en, this message translates to:
  /// **'Find a connection'**
  String get pickerSearch;

  /// No description provided for @poolDiscard.
  ///
  /// In en, this message translates to:
  /// **'Discard'**
  String get poolDiscard;

  /// No description provided for @poolAgreeCreate.
  ///
  /// In en, this message translates to:
  /// **'Understood, start pool'**
  String get poolAgreeCreate;

  /// No description provided for @poolAgreeJoin.
  ///
  /// In en, this message translates to:
  /// **'Understood, join'**
  String get poolAgreeJoin;

  /// No description provided for @poolShareDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Share {name} in'**
  String poolShareDialogTitle(String name);

  /// No description provided for @poolShareInPools.
  ///
  /// In en, this message translates to:
  /// **'Share in pools…'**
  String get poolShareInPools;

  /// No description provided for @homePoolsTitle.
  ///
  /// In en, this message translates to:
  /// **'Pools'**
  String get homePoolsTitle;

  /// No description provided for @poolInviteText.
  ///
  /// In en, this message translates to:
  /// **'Hi! {host} is inviting you to the NeoRouter pool \"{pool}\", where our NeoRouters share AI capacity. Open this link and enter the address of your own NeoRouter: {link}\n(It works once and expires in 7 days.)'**
  String poolInviteText(String host, String pool, String link);

  /// No description provided for @poolInviteCopyText.
  ///
  /// In en, this message translates to:
  /// **'Copy invite text'**
  String get poolInviteCopyText;

  /// No description provided for @poolInviteTextLanguage.
  ///
  /// In en, this message translates to:
  /// **'Language of the text'**
  String get poolInviteTextLanguage;

  /// No description provided for @galleryFilterAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get galleryFilterAll;

  /// No description provided for @galleryFilterFree.
  ///
  /// In en, this message translates to:
  /// **'Free'**
  String get galleryFilterFree;

  /// No description provided for @galleryFilterPlans.
  ///
  /// In en, this message translates to:
  /// **'Subscriptions'**
  String get galleryFilterPlans;

  /// No description provided for @galleryFilterPayg.
  ///
  /// In en, this message translates to:
  /// **'Pay as you go'**
  String get galleryFilterPayg;

  /// No description provided for @galleryFilterTools.
  ///
  /// In en, this message translates to:
  /// **'Search & weather'**
  String get galleryFilterTools;

  /// No description provided for @galleryFilterOwn.
  ///
  /// In en, this message translates to:
  /// **'Local & custom'**
  String get galleryFilterOwn;

  /// No description provided for @galleryCount.
  ///
  /// In en, this message translates to:
  /// **'{count} providers'**
  String galleryCount(String count);

  /// No description provided for @galleryNoMatch.
  ///
  /// In en, this message translates to:
  /// **'No provider matches. A custom OpenAI-compatible endpoint works with almost any service.'**
  String get galleryNoMatch;

  /// No description provided for @costTagFree.
  ///
  /// In en, this message translates to:
  /// **'Free'**
  String get costTagFree;

  /// No description provided for @costTagFreeModels.
  ///
  /// In en, this message translates to:
  /// **'Free models'**
  String get costTagFreeModels;

  /// No description provided for @costTagPlan.
  ///
  /// In en, this message translates to:
  /// **'Subscription'**
  String get costTagPlan;

  /// No description provided for @costTagPayg.
  ///
  /// In en, this message translates to:
  /// **'Pay as you go'**
  String get costTagPayg;

  /// No description provided for @costTagConnected.
  ///
  /// In en, this message translates to:
  /// **'Connected'**
  String get costTagConnected;

  /// No description provided for @costSummaryFree.
  ///
  /// In en, this message translates to:
  /// **'Free tier without a card'**
  String get costSummaryFree;

  /// No description provided for @costSummaryFreeModels.
  ///
  /// In en, this message translates to:
  /// **'Some models are free'**
  String get costSummaryFreeModels;

  /// No description provided for @costSummaryPlan.
  ///
  /// In en, this message translates to:
  /// **'A subscription you already pay for'**
  String get costSummaryPlan;

  /// No description provided for @costSummaryPayg.
  ///
  /// In en, this message translates to:
  /// **'You pay for what you use'**
  String get costSummaryPayg;

  /// No description provided for @costChecked.
  ///
  /// In en, this message translates to:
  /// **'Checked {date}'**
  String costChecked(String date);

  /// No description provided for @costSource.
  ///
  /// In en, this message translates to:
  /// **'Source'**
  String get costSource;

  /// No description provided for @providerWebsite.
  ///
  /// In en, this message translates to:
  /// **'Website'**
  String get providerWebsite;

  /// No description provided for @providerGetKey.
  ///
  /// In en, this message translates to:
  /// **'Get a key'**
  String get providerGetKey;

  /// No description provided for @statSuccessRate.
  ///
  /// In en, this message translates to:
  /// **'Success rate'**
  String get statSuccessRate;

  /// No description provided for @statCost.
  ///
  /// In en, this message translates to:
  /// **'Spent'**
  String get statCost;

  /// No description provided for @statTokens.
  ///
  /// In en, this message translates to:
  /// **'Tokens'**
  String get statTokens;

  /// No description provided for @statFreeShare.
  ///
  /// In en, this message translates to:
  /// **'Served free'**
  String get statFreeShare;

  /// No description provided for @statLatency.
  ///
  /// In en, this message translates to:
  /// **'Avg. latency'**
  String get statLatency;

  /// No description provided for @statFallbacks.
  ///
  /// In en, this message translates to:
  /// **'With fallback'**
  String get statFallbacks;

  /// No description provided for @statInOut.
  ///
  /// In en, this message translates to:
  /// **'{input} in · {output} out'**
  String statInOut(String input, String output);

  /// No description provided for @poolAlreadyMember.
  ///
  /// In en, this message translates to:
  /// **'You are already in this pool.'**
  String get poolAlreadyMember;

  /// No description provided for @poolLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Pools could not be loaded.'**
  String get poolLoadFailed;

  /// No description provided for @networkDescription.
  ///
  /// In en, this message translates to:
  /// **'Share free capacity with other NeoRouters, and let people help you manage this one.'**
  String get networkDescription;

  /// No description provided for @statBalance.
  ///
  /// In en, this message translates to:
  /// **'Your balance'**
  String get statBalance;

  /// No description provided for @statModels.
  ///
  /// In en, this message translates to:
  /// **'Shared models'**
  String get statModels;

  /// No description provided for @statOnlineValue.
  ///
  /// In en, this message translates to:
  /// **'{online} of {total}'**
  String statOnlineValue(String online, String total);

  /// No description provided for @statOnline.
  ///
  /// In en, this message translates to:
  /// **'Members online'**
  String get statOnline;

  /// No description provided for @balanceTheyTake.
  ///
  /// In en, this message translates to:
  /// **'Takes more'**
  String get balanceTheyTake;

  /// No description provided for @balanceTheyGive.
  ///
  /// In en, this message translates to:
  /// **'Gives more'**
  String get balanceTheyGive;

  /// No description provided for @panelEditSharing.
  ///
  /// In en, this message translates to:
  /// **'Change what you share'**
  String get panelEditSharing;

  /// No description provided for @panelBalance.
  ///
  /// In en, this message translates to:
  /// **'Balance this week'**
  String get panelBalance;

  /// No description provided for @panelRequests.
  ///
  /// In en, this message translates to:
  /// **'{count} requests'**
  String panelRequests(String count);

  /// No description provided for @panelTook.
  ///
  /// In en, this message translates to:
  /// **'Took today'**
  String get panelTook;

  /// No description provided for @panelGave.
  ///
  /// In en, this message translates to:
  /// **'Gave today'**
  String get panelGave;

  /// No description provided for @panelSharesPartner.
  ///
  /// In en, this message translates to:
  /// **'Shares {models} models with you, free for you, {percent} % of the models in this pool.'**
  String panelSharesPartner(String models, String percent);

  /// No description provided for @panelSharesYou.
  ///
  /// In en, this message translates to:
  /// **'You share {connections} connections with {models} models, {percent} % of the models in this pool.'**
  String panelSharesYou(String connections, String models, String percent);

  /// No description provided for @memberCaptionPartner.
  ///
  /// In en, this message translates to:
  /// **'{models} models'**
  String memberCaptionPartner(String models);

  /// No description provided for @memberCaptionYou.
  ///
  /// In en, this message translates to:
  /// **'{connections} conn. · {models} models'**
  String memberCaptionYou(String connections, String models);

  /// No description provided for @poolMemberYou.
  ///
  /// In en, this message translates to:
  /// **'{name} (you)'**
  String poolMemberYou(String name);

  /// No description provided for @legendRing.
  ///
  /// In en, this message translates to:
  /// **'ring: share of the shared models'**
  String get legendRing;

  /// No description provided for @legendOffline.
  ///
  /// In en, this message translates to:
  /// **'not reachable'**
  String get legendOffline;

  /// No description provided for @legendTakes.
  ///
  /// In en, this message translates to:
  /// **'takes from the pool'**
  String get legendTakes;

  /// No description provided for @legendGives.
  ///
  /// In en, this message translates to:
  /// **'gives to the pool'**
  String get legendGives;

  /// No description provided for @graphRequestsToday.
  ///
  /// In en, this message translates to:
  /// **'{count} requests today'**
  String graphRequestsToday(String count);

  /// No description provided for @graphShareUsed.
  ///
  /// In en, this message translates to:
  /// **'{used} of {total} requests used'**
  String graphShareUsed(String used, String total);

  /// No description provided for @graphFreeToday.
  ///
  /// In en, this message translates to:
  /// **'FREE TODAY'**
  String get graphFreeToday;

  /// No description provided for @poolTabOverview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get poolTabOverview;

  /// No description provided for @poolViaHost.
  ///
  /// In en, this message translates to:
  /// **'Via the host'**
  String get poolViaHost;

  /// No description provided for @poolRelayDown.
  ///
  /// In en, this message translates to:
  /// **'Not connected to the host right now; it reconnects by itself.'**
  String get poolRelayDown;

  /// No description provided for @poolRelayLabel.
  ///
  /// In en, this message translates to:
  /// **'Connect partners through me'**
  String get poolRelayLabel;

  /// No description provided for @poolRelayHint.
  ///
  /// In en, this message translates to:
  /// **'Members without a public address take part through your NeoRouter. Their requests pass through your internet connection, sealed end to end, so you cannot read them.'**
  String get poolRelayHint;

  /// No description provided for @poolRelaySelfLabel.
  ///
  /// In en, this message translates to:
  /// **'How you take part'**
  String get poolRelaySelfLabel;

  /// No description provided for @poolRelaySelfVia.
  ///
  /// In en, this message translates to:
  /// **'Through the host: your NeoRouter needs no public address. Requests pass through the host sealed, so the host cannot read them.'**
  String get poolRelaySelfVia;

  /// No description provided for @poolRelaySelfDirect.
  ///
  /// In en, this message translates to:
  /// **'Directly, at your NeoRouter’s own address.'**
  String get poolRelaySelfDirect;

  /// No description provided for @poolLeaveHint.
  ///
  /// In en, this message translates to:
  /// **'Partners lose access to your connections at once, and you to theirs.'**
  String get poolLeaveHint;

  /// No description provided for @poolCloseHint.
  ///
  /// In en, this message translates to:
  /// **'Ends the pool for every partner.'**
  String get poolCloseHint;

  /// No description provided for @teamEventInviteCreate.
  ///
  /// In en, this message translates to:
  /// **'{actor} created an invite link'**
  String teamEventInviteCreate(String actor);

  /// No description provided for @teamEventInviteRevoke.
  ///
  /// In en, this message translates to:
  /// **'{actor} revoked an invite link'**
  String teamEventInviteRevoke(String actor);

  /// No description provided for @teamEventJoin.
  ///
  /// In en, this message translates to:
  /// **'{actor} joined {subject}\'s team'**
  String teamEventJoin(String actor, String subject);

  /// No description provided for @teamEventPermissions.
  ///
  /// In en, this message translates to:
  /// **'{actor} changed what {subject} may do'**
  String teamEventPermissions(String actor, String subject);

  /// No description provided for @teamEventRelease.
  ///
  /// In en, this message translates to:
  /// **'{actor} removed {subject} from the team'**
  String teamEventRelease(String actor, String subject);

  /// No description provided for @teamEventLeave.
  ///
  /// In en, this message translates to:
  /// **'{actor} left {subject}\'s team'**
  String teamEventLeave(String actor, String subject);

  /// No description provided for @taskChat.
  ///
  /// In en, this message translates to:
  /// **'Small talk'**
  String get taskChat;

  /// No description provided for @taskCoding.
  ///
  /// In en, this message translates to:
  /// **'Coding'**
  String get taskCoding;

  /// No description provided for @taskMath.
  ///
  /// In en, this message translates to:
  /// **'Math'**
  String get taskMath;

  /// No description provided for @taskReasoning.
  ///
  /// In en, this message translates to:
  /// **'Reasoning'**
  String get taskReasoning;

  /// No description provided for @taskWriting.
  ///
  /// In en, this message translates to:
  /// **'Writing'**
  String get taskWriting;

  /// No description provided for @taskTranslation.
  ///
  /// In en, this message translates to:
  /// **'Translation'**
  String get taskTranslation;

  /// No description provided for @taskSummarization.
  ///
  /// In en, this message translates to:
  /// **'Summarizing'**
  String get taskSummarization;

  /// No description provided for @taskExtraction.
  ///
  /// In en, this message translates to:
  /// **'Extracting data'**
  String get taskExtraction;

  /// No description provided for @taskTerminal.
  ///
  /// In en, this message translates to:
  /// **'Terminal work'**
  String get taskTerminal;

  /// No description provided for @taskBrowser.
  ///
  /// In en, this message translates to:
  /// **'Browser and screen use'**
  String get taskBrowser;

  /// No description provided for @taskAgent.
  ///
  /// In en, this message translates to:
  /// **'Agent work with tools'**
  String get taskAgent;

  /// No description provided for @taskVision.
  ///
  /// In en, this message translates to:
  /// **'Images'**
  String get taskVision;

  /// No description provided for @taskLongContext.
  ///
  /// In en, this message translates to:
  /// **'Long documents'**
  String get taskLongContext;

  /// No description provided for @taskKnowledge.
  ///
  /// In en, this message translates to:
  /// **'Knowledge question'**
  String get taskKnowledge;

  /// No description provided for @taskGeneral.
  ///
  /// In en, this message translates to:
  /// **'General'**
  String get taskGeneral;

  /// No description provided for @taskEasy.
  ///
  /// In en, this message translates to:
  /// **'easy'**
  String get taskEasy;

  /// No description provided for @taskMedium.
  ///
  /// In en, this message translates to:
  /// **'medium'**
  String get taskMedium;

  /// No description provided for @taskHard.
  ///
  /// In en, this message translates to:
  /// **'hard'**
  String get taskHard;

  /// No description provided for @taskRecognised.
  ///
  /// In en, this message translates to:
  /// **'Recognised as {task} · {difficulty}'**
  String taskRecognised(String task, String difficulty);

  /// No description provided for @previewPromptLabel.
  ///
  /// In en, this message translates to:
  /// **'Try a prompt'**
  String get previewPromptLabel;

  /// No description provided for @previewPromptHint.
  ///
  /// In en, this message translates to:
  /// **'NeoRouter reads what a prompt asks for and how hard it is, then weighs each model\'s benchmarks and track record for that kind of task.'**
  String get previewPromptHint;

  /// No description provided for @previewPromptTry.
  ///
  /// In en, this message translates to:
  /// **'Try'**
  String get previewPromptTry;

  /// No description provided for @detailTask.
  ///
  /// In en, this message translates to:
  /// **'Task'**
  String get detailTask;

  /// No description provided for @homeCapacityTitle.
  ///
  /// In en, this message translates to:
  /// **'Around the clock'**
  String get homeCapacityTitle;

  /// No description provided for @homeCapacityValue.
  ///
  /// In en, this message translates to:
  /// **'{count} tokens a day'**
  String homeCapacityValue(String count);

  /// No description provided for @homeCapacityCaption.
  ///
  /// In en, this message translates to:
  /// **'What your free models could handle if used non-stop: about {hour} tokens an hour, from the usage limits of {providers} providers.'**
  String homeCapacityCaption(String hour, String providers);

  /// No description provided for @homeCapacityPerMinute.
  ///
  /// In en, this message translates to:
  /// **'Plus up to {count} tokens a minute from providers that only publish a per-minute limit.'**
  String homeCapacityPerMinute(String count);

  /// No description provided for @homeCapacityUnknown.
  ///
  /// In en, this message translates to:
  /// **'{models} more free models publish no limit and are not counted.'**
  String homeCapacityUnknown(String models);

  /// No description provided for @homeCapacityObserved.
  ///
  /// In en, this message translates to:
  /// **'Actually used: {best} on your busiest free day, {average} on an average day (last 30 days).'**
  String homeCapacityObserved(String best, String average);

  /// No description provided for @homeCapacityNone.
  ///
  /// In en, this message translates to:
  /// **'None of your free models has a known daily limit yet, so there is no daily total.'**
  String get homeCapacityNone;

  /// No description provided for @keyLimitsTitle.
  ///
  /// In en, this message translates to:
  /// **'Limits'**
  String get keyLimitsTitle;

  /// No description provided for @keyNoLimitHint.
  ///
  /// In en, this message translates to:
  /// **'Leave a field empty for no limit.'**
  String get keyNoLimitHint;

  /// No description provided for @keyRateLimit.
  ///
  /// In en, this message translates to:
  /// **'Rate limit'**
  String get keyRateLimit;

  /// No description provided for @keyRequestsPerMinute.
  ///
  /// In en, this message translates to:
  /// **'requests per minute'**
  String get keyRequestsPerMinute;

  /// No description provided for @keyTokenLimit.
  ///
  /// In en, this message translates to:
  /// **'Token limit'**
  String get keyTokenLimit;

  /// No description provided for @keyTokensPer.
  ///
  /// In en, this message translates to:
  /// **'tokens per'**
  String get keyTokensPer;

  /// No description provided for @keyTokenHint.
  ///
  /// In en, this message translates to:
  /// **'Counts the tokens used on free and subscription models. Once reached, the key waits until it resets.'**
  String get keyTokenHint;

  /// No description provided for @keyTokenFallsBack.
  ///
  /// In en, this message translates to:
  /// **'Counts the tokens used on free and subscription models. Once reached, paid models take over within the budget.'**
  String get keyTokenFallsBack;

  /// No description provided for @tokensUsedOf.
  ///
  /// In en, this message translates to:
  /// **'{used} of {limit} tokens'**
  String tokensUsedOf(String used, String limit);

  /// No description provided for @styleKindsTitle.
  ///
  /// In en, this message translates to:
  /// **'Which models'**
  String get styleKindsTitle;

  /// No description provided for @styleKindsHint.
  ///
  /// In en, this message translates to:
  /// **'\"If needed\" models step in only when the preferred ones cannot answer.'**
  String get styleKindsHint;

  /// No description provided for @styleKindPrefer.
  ///
  /// In en, this message translates to:
  /// **'Prefer'**
  String get styleKindPrefer;

  /// No description provided for @styleKindIfNeeded.
  ///
  /// In en, this message translates to:
  /// **'If needed'**
  String get styleKindIfNeeded;

  /// No description provided for @styleKindNever.
  ///
  /// In en, this message translates to:
  /// **'Never'**
  String get styleKindNever;

  /// No description provided for @stylePrioritiesTitle.
  ///
  /// In en, this message translates to:
  /// **'What matters most'**
  String get stylePrioritiesTitle;

  /// No description provided for @stylePriorityQuality.
  ///
  /// In en, this message translates to:
  /// **'Quality'**
  String get stylePriorityQuality;

  /// No description provided for @stylePriorityQualityHint.
  ///
  /// In en, this message translates to:
  /// **'Smarter, more capable answers'**
  String get stylePriorityQualityHint;

  /// No description provided for @stylePrioritySpeed.
  ///
  /// In en, this message translates to:
  /// **'Speed'**
  String get stylePrioritySpeed;

  /// No description provided for @stylePrioritySpeedHint.
  ///
  /// In en, this message translates to:
  /// **'Answers start sooner and finish faster'**
  String get stylePrioritySpeedHint;

  /// No description provided for @stylePriorityReliability.
  ///
  /// In en, this message translates to:
  /// **'Reliability'**
  String get stylePriorityReliability;

  /// No description provided for @stylePriorityReliabilityHint.
  ///
  /// In en, this message translates to:
  /// **'Models that rarely fail or time out'**
  String get stylePriorityReliabilityHint;

  /// No description provided for @stylePriorityCost.
  ///
  /// In en, this message translates to:
  /// **'Saving money'**
  String get stylePriorityCost;

  /// No description provided for @stylePriorityCostHint.
  ///
  /// In en, this message translates to:
  /// **'Cheaper models, free ones first'**
  String get stylePriorityCostHint;

  /// No description provided for @styleLevel0.
  ///
  /// In en, this message translates to:
  /// **'Not important'**
  String get styleLevel0;

  /// No description provided for @styleLevel1.
  ///
  /// In en, this message translates to:
  /// **'A little'**
  String get styleLevel1;

  /// No description provided for @styleLevel2.
  ///
  /// In en, this message translates to:
  /// **'Important'**
  String get styleLevel2;

  /// No description provided for @styleLevel3.
  ///
  /// In en, this message translates to:
  /// **'Very important'**
  String get styleLevel3;

  /// No description provided for @styleMoreTitle.
  ///
  /// In en, this message translates to:
  /// **'Fine-tuning'**
  String get styleMoreTitle;

  /// No description provided for @styleQualityFloor.
  ///
  /// In en, this message translates to:
  /// **'Lowest quality allowed'**
  String get styleQualityFloor;

  /// No description provided for @styleQualityAny.
  ///
  /// In en, this message translates to:
  /// **'Any model'**
  String get styleQualityAny;

  /// No description provided for @styleQualityDecent.
  ///
  /// In en, this message translates to:
  /// **'Decent and up'**
  String get styleQualityDecent;

  /// No description provided for @styleQualityGood.
  ///
  /// In en, this message translates to:
  /// **'Good and up'**
  String get styleQualityGood;

  /// No description provided for @styleQualityTop.
  ///
  /// In en, this message translates to:
  /// **'Top models only'**
  String get styleQualityTop;

  /// No description provided for @stylePriceCap.
  ///
  /// In en, this message translates to:
  /// **'Price limit for paid models'**
  String get stylePriceCap;

  /// No description provided for @stylePriceAny.
  ///
  /// In en, this message translates to:
  /// **'Any price'**
  String get stylePriceAny;

  /// No description provided for @stylePricePremium.
  ///
  /// In en, this message translates to:
  /// **'Up to premium models'**
  String get stylePricePremium;

  /// No description provided for @stylePriceMid.
  ///
  /// In en, this message translates to:
  /// **'Mid-priced and below'**
  String get stylePriceMid;

  /// No description provided for @stylePriceCheap.
  ///
  /// In en, this message translates to:
  /// **'Cheap models only'**
  String get stylePriceCheap;

  /// No description provided for @stylePriceVeryCheap.
  ///
  /// In en, this message translates to:
  /// **'Very cheap only'**
  String get stylePriceVeryCheap;

  /// No description provided for @stylePriceDetail.
  ///
  /// In en, this message translates to:
  /// **'Answers cost at most {price} per 750,000 words'**
  String stylePriceDetail(String price);

  /// No description provided for @styleVariety.
  ///
  /// In en, this message translates to:
  /// **'Variety'**
  String get styleVariety;

  /// No description provided for @styleVarietyLow.
  ///
  /// In en, this message translates to:
  /// **'Stick to the best model'**
  String get styleVarietyLow;

  /// No description provided for @styleVarietyMid.
  ///
  /// In en, this message translates to:
  /// **'Spread over a few good models'**
  String get styleVarietyMid;

  /// No description provided for @styleVarietyHigh.
  ///
  /// In en, this message translates to:
  /// **'Spread widely'**
  String get styleVarietyHigh;

  /// No description provided for @styleAdaptive.
  ///
  /// In en, this message translates to:
  /// **'Stronger models for hard requests'**
  String get styleAdaptive;

  /// No description provided for @styleAdaptiveHint.
  ///
  /// In en, this message translates to:
  /// **'Long, code-heavy or tool requests lean towards smarter models.'**
  String get styleAdaptiveHint;

  /// No description provided for @styleSkipProviders.
  ///
  /// In en, this message translates to:
  /// **'Leave out'**
  String get styleSkipProviders;

  /// No description provided for @styleSkipProvidersHint.
  ///
  /// In en, this message translates to:
  /// **'Connections this style never uses.'**
  String get styleSkipProvidersHint;

  /// No description provided for @connectTitle.
  ///
  /// In en, this message translates to:
  /// **'Connect {name}?'**
  String connectTitle(String name);

  /// No description provided for @connectSubtitle.
  ///
  /// In en, this message translates to:
  /// **'{name} wants its own key for your NeoRouter. You choose what it may use and can disconnect it any time under API keys.'**
  String connectSubtitle(String name);

  /// No description provided for @connectSendsTo.
  ///
  /// In en, this message translates to:
  /// **'The key goes to {host}'**
  String connectSendsTo(String host);

  /// No description provided for @connectInsecure.
  ///
  /// In en, this message translates to:
  /// **'This address is not encrypted. Only continue if it is your own device or network.'**
  String get connectInsecure;

  /// No description provided for @connectDeviceHint.
  ///
  /// In en, this message translates to:
  /// **'The app is waiting on another device and picks up the key by itself.'**
  String get connectDeviceHint;

  /// No description provided for @connectWantsToUse.
  ///
  /// In en, this message translates to:
  /// **'It says it will use'**
  String get connectWantsToUse;

  /// No description provided for @connectInSpace.
  ///
  /// In en, this message translates to:
  /// **'The key is created in {name}.'**
  String connectInSpace(String name);

  /// No description provided for @connectApprove.
  ///
  /// In en, this message translates to:
  /// **'Connect'**
  String get connectApprove;

  /// No description provided for @connectDeny.
  ///
  /// In en, this message translates to:
  /// **'Decline'**
  String get connectDeny;

  /// No description provided for @connectCodeTitle.
  ///
  /// In en, this message translates to:
  /// **'Connect an app'**
  String get connectCodeTitle;

  /// No description provided for @connectCodeSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Enter the code the app shows you.'**
  String get connectCodeSubtitle;

  /// No description provided for @connectCodeField.
  ///
  /// In en, this message translates to:
  /// **'Code'**
  String get connectCodeField;

  /// No description provided for @connectCodeContinue.
  ///
  /// In en, this message translates to:
  /// **'Continue'**
  String get connectCodeContinue;

  /// No description provided for @connectDoneTitle.
  ///
  /// In en, this message translates to:
  /// **'{name} is connected'**
  String connectDoneTitle(String name);

  /// No description provided for @connectDoneBody.
  ///
  /// In en, this message translates to:
  /// **'You can go back to the app. To disconnect it later, revoke its key under API keys.'**
  String get connectDoneBody;

  /// No description provided for @connectDeniedTitle.
  ///
  /// In en, this message translates to:
  /// **'Declined'**
  String get connectDeniedTitle;

  /// No description provided for @connectDeniedBody.
  ///
  /// In en, this message translates to:
  /// **'{name} did not get a key.'**
  String connectDeniedBody(String name);

  /// No description provided for @connectFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'This connection did not work'**
  String get connectFailedTitle;

  /// No description provided for @connectOpenNeoRouter.
  ///
  /// In en, this message translates to:
  /// **'Open NeoRouter'**
  String get connectOpenNeoRouter;

  /// No description provided for @connectNoPermission.
  ///
  /// In en, this message translates to:
  /// **'The team owner has not allowed you to create keys here. Switch to your own space to connect the app.'**
  String get connectNoPermission;

  /// No description provided for @connectedAppsTitle.
  ///
  /// In en, this message translates to:
  /// **'Connected apps'**
  String get connectedAppsTitle;

  /// No description provided for @connectedAppsHint.
  ///
  /// In en, this message translates to:
  /// **'Apps that signed in with NeoRouter. Revoke one to disconnect it.'**
  String get connectedAppsHint;

  /// No description provided for @connectedVia.
  ///
  /// In en, this message translates to:
  /// **'Connected · {host}'**
  String connectedVia(String host);

  /// No description provided for @connectedApp.
  ///
  /// In en, this message translates to:
  /// **'Connected app'**
  String get connectedApp;

  /// No description provided for @keyKindsHint.
  ///
  /// In en, this message translates to:
  /// **'Switch off what this key should never use, e.g. text models for a voice app.'**
  String get keyKindsHint;

  /// No description provided for @keyKindsNone.
  ///
  /// In en, this message translates to:
  /// **'Pick at least one kind.'**
  String get keyKindsNone;

  /// No description provided for @pickModelAllKinds.
  ///
  /// In en, this message translates to:
  /// **'All kinds'**
  String get pickModelAllKinds;

  /// No description provided for @liveNow.
  ///
  /// In en, this message translates to:
  /// **'Live'**
  String get liveNow;

  /// No description provided for @liveQuiet.
  ///
  /// In en, this message translates to:
  /// **'No traffic right now'**
  String get liveQuiet;

  /// No description provided for @liveWaiting.
  ///
  /// In en, this message translates to:
  /// **'Waiting for the first request'**
  String get liveWaiting;

  /// No description provided for @liveWaitingChip.
  ///
  /// In en, this message translates to:
  /// **'waiting for a free model'**
  String get liveWaitingChip;

  /// No description provided for @liveQueued.
  ///
  /// In en, this message translates to:
  /// **'{count} waiting for a free model'**
  String liveQueued(String count);

  /// No description provided for @liveLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading…'**
  String get liveLoading;

  /// No description provided for @liveLoadingTraffic.
  ///
  /// In en, this message translates to:
  /// **'loading your traffic…'**
  String get liveLoadingTraffic;

  /// No description provided for @liveOther.
  ///
  /// In en, this message translates to:
  /// **'Others'**
  String get liveOther;

  /// No description provided for @liveYourApp.
  ///
  /// In en, this message translates to:
  /// **'Your app'**
  String get liveYourApp;

  /// No description provided for @liveAddProvider.
  ///
  /// In en, this message translates to:
  /// **'Add a connection'**
  String get liveAddProvider;

  /// No description provided for @liveListening.
  ///
  /// In en, this message translates to:
  /// **'listening'**
  String get liveListening;

  /// No description provided for @liveRouting.
  ///
  /// In en, this message translates to:
  /// **'routing'**
  String get liveRouting;

  /// No description provided for @liveScoring.
  ///
  /// In en, this message translates to:
  /// **'scoring {count}'**
  String liveScoring(String count);

  /// No description provided for @liveInFlight.
  ///
  /// In en, this message translates to:
  /// **'{count} in flight'**
  String liveInFlight(String count);

  /// No description provided for @liveRequests.
  ///
  /// In en, this message translates to:
  /// **'{count} requests'**
  String liveRequests(String count);

  /// No description provided for @liveSummary.
  ///
  /// In en, this message translates to:
  /// **'Last {count}: {free}% free · {caught} rescued · {ms} ms avg'**
  String liveSummary(String count, String free, String caught, String ms);

  /// No description provided for @liveLegendRequest.
  ///
  /// In en, this message translates to:
  /// **'request'**
  String get liveLegendRequest;

  /// No description provided for @liveLegendAnswer.
  ///
  /// In en, this message translates to:
  /// **'answer'**
  String get liveLegendAnswer;

  /// No description provided for @liveLegendFailure.
  ///
  /// In en, this message translates to:
  /// **'failed attempt'**
  String get liveLegendFailure;

  /// No description provided for @liveMore.
  ///
  /// In en, this message translates to:
  /// **'Details'**
  String get liveMore;

  /// No description provided for @homeTokens.
  ///
  /// In en, this message translates to:
  /// **'Tokens'**
  String get homeTokens;

  /// No description provided for @homeTokensCaption.
  ///
  /// In en, this message translates to:
  /// **'{count} requests'**
  String homeTokensCaption(String count);

  /// No description provided for @activityAllKeys.
  ///
  /// In en, this message translates to:
  /// **'All API keys'**
  String get activityAllKeys;

  /// No description provided for @activityKeysCount.
  ///
  /// In en, this message translates to:
  /// **'{count} keys'**
  String activityKeysCount(String count);

  /// No description provided for @activityRevoked.
  ///
  /// In en, this message translates to:
  /// **'revoked'**
  String get activityRevoked;

  /// No description provided for @providerAccountsCount.
  ///
  /// In en, this message translates to:
  /// **'{count} accounts'**
  String providerAccountsCount(String count);

  /// No description provided for @providerAccountsWorking.
  ///
  /// In en, this message translates to:
  /// **'{count} working'**
  String providerAccountsWorking(String count);

  /// No description provided for @providerAccountsProblems.
  ///
  /// In en, this message translates to:
  /// **'{count} need attention'**
  String providerAccountsProblems(String count);

  /// No description provided for @providerShowAccounts.
  ///
  /// In en, this message translates to:
  /// **'Show accounts'**
  String get providerShowAccounts;

  /// No description provided for @providerHideAccounts.
  ///
  /// In en, this message translates to:
  /// **'Hide accounts'**
  String get providerHideAccounts;

  /// No description provided for @pgMode.
  ///
  /// In en, this message translates to:
  /// **'Mode'**
  String get pgMode;

  /// No description provided for @pgGroupText.
  ///
  /// In en, this message translates to:
  /// **'Text'**
  String get pgGroupText;

  /// No description provided for @pgGroupCreate.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get pgGroupCreate;

  /// No description provided for @pgGroupListen.
  ///
  /// In en, this message translates to:
  /// **'Listen'**
  String get pgGroupListen;

  /// No description provided for @pgGroupLookup.
  ///
  /// In en, this message translates to:
  /// **'Look up'**
  String get pgGroupLookup;

  /// No description provided for @pgGroupOther.
  ///
  /// In en, this message translates to:
  /// **'More'**
  String get pgGroupOther;

  /// No description provided for @pgGroupServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get pgGroupServices;

  /// No description provided for @capEmail.
  ///
  /// In en, this message translates to:
  /// **'Email'**
  String get capEmail;

  /// No description provided for @capEmailHint.
  ///
  /// In en, this message translates to:
  /// **'Read, search and send email from your mailboxes, exactly as the chosen key may.'**
  String get capEmailHint;

  /// No description provided for @pgMailNoAccessTitle.
  ///
  /// In en, this message translates to:
  /// **'This key can\'t use email yet'**
  String get pgMailNoAccessTitle;

  /// No description provided for @pgMailNoAccessBody.
  ///
  /// In en, this message translates to:
  /// **'Allow it to use a mailbox under Email access in the key\'s settings, then try it here.'**
  String get pgMailNoAccessBody;

  /// No description provided for @pgMailNoMailboxTitle.
  ///
  /// In en, this message translates to:
  /// **'No mailbox for this key'**
  String get pgMailNoMailboxTitle;

  /// No description provided for @pgMailNoMailboxBody.
  ///
  /// In en, this message translates to:
  /// **'Connect a mailbox, then allow this key to use it.'**
  String get pgMailNoMailboxBody;

  /// No description provided for @pgMailKeySettings.
  ///
  /// In en, this message translates to:
  /// **'Key settings'**
  String get pgMailKeySettings;

  /// No description provided for @pgMailAsKey.
  ///
  /// In en, this message translates to:
  /// **'As key'**
  String get pgMailAsKey;

  /// No description provided for @pgMailCompose.
  ///
  /// In en, this message translates to:
  /// **'Write'**
  String get pgMailCompose;

  /// No description provided for @pgMailSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search mail'**
  String get pgMailSearchHint;

  /// No description provided for @pgMailUnreadOnly.
  ///
  /// In en, this message translates to:
  /// **'Unread'**
  String get pgMailUnreadOnly;

  /// No description provided for @pgMailEmptyFolder.
  ///
  /// In en, this message translates to:
  /// **'Nothing here.'**
  String get pgMailEmptyFolder;

  /// No description provided for @pgMailNoResults.
  ///
  /// In en, this message translates to:
  /// **'No email matches your search.'**
  String get pgMailNoResults;

  /// No description provided for @pgMailPickMessage.
  ///
  /// In en, this message translates to:
  /// **'Choose an email to read it.'**
  String get pgMailPickMessage;

  /// No description provided for @pgMailLoadMore.
  ///
  /// In en, this message translates to:
  /// **'Show more'**
  String get pgMailLoadMore;

  /// No description provided for @pgMailNoSubject.
  ///
  /// In en, this message translates to:
  /// **'(no subject)'**
  String get pgMailNoSubject;

  /// No description provided for @pgMailTo.
  ///
  /// In en, this message translates to:
  /// **'To'**
  String get pgMailTo;

  /// No description provided for @pgMailCc.
  ///
  /// In en, this message translates to:
  /// **'Cc'**
  String get pgMailCc;

  /// No description provided for @pgMailSubject.
  ///
  /// In en, this message translates to:
  /// **'Subject'**
  String get pgMailSubject;

  /// No description provided for @pgMailBody.
  ///
  /// In en, this message translates to:
  /// **'Message'**
  String get pgMailBody;

  /// No description provided for @pgMailSend.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get pgMailSend;

  /// No description provided for @pgMailSent.
  ///
  /// In en, this message translates to:
  /// **'Sent.'**
  String get pgMailSent;

  /// No description provided for @pgMailDiscard.
  ///
  /// In en, this message translates to:
  /// **'Discard'**
  String get pgMailDiscard;

  /// No description provided for @pgMailReply.
  ///
  /// In en, this message translates to:
  /// **'Reply'**
  String get pgMailReply;

  /// No description provided for @pgMailReplyAll.
  ///
  /// In en, this message translates to:
  /// **'Reply all'**
  String get pgMailReplyAll;

  /// No description provided for @pgMailReplyTo.
  ///
  /// In en, this message translates to:
  /// **'Reply to {name}'**
  String pgMailReplyTo(String name);

  /// No description provided for @pgMailMarkRead.
  ///
  /// In en, this message translates to:
  /// **'Mark as read'**
  String get pgMailMarkRead;

  /// No description provided for @pgMailMarkUnread.
  ///
  /// In en, this message translates to:
  /// **'Mark as unread'**
  String get pgMailMarkUnread;

  /// No description provided for @pgMailFlag.
  ///
  /// In en, this message translates to:
  /// **'Flag'**
  String get pgMailFlag;

  /// No description provided for @pgMailUnflag.
  ///
  /// In en, this message translates to:
  /// **'Remove flag'**
  String get pgMailUnflag;

  /// No description provided for @pgMailDelete.
  ///
  /// In en, this message translates to:
  /// **'Move to trash'**
  String get pgMailDelete;

  /// No description provided for @pgMailDeleted.
  ///
  /// In en, this message translates to:
  /// **'Moved to trash.'**
  String get pgMailDeleted;

  /// No description provided for @pgMailBack.
  ///
  /// In en, this message translates to:
  /// **'Back to the list'**
  String get pgMailBack;

  /// No description provided for @pgMailToHint.
  ///
  /// In en, this message translates to:
  /// **'name@example.com, several separated by commas'**
  String get pgMailToHint;

  /// No description provided for @pgMailNeedRecipient.
  ///
  /// In en, this message translates to:
  /// **'Add at least one recipient.'**
  String get pgMailNeedRecipient;

  /// No description provided for @pgMailNeedBody.
  ///
  /// In en, this message translates to:
  /// **'Write a message first.'**
  String get pgMailNeedBody;

  /// No description provided for @pgMailTruncated.
  ///
  /// In en, this message translates to:
  /// **'This email is long; only its beginning is shown.'**
  String get pgMailTruncated;

  /// No description provided for @pgMailAttachments.
  ///
  /// In en, this message translates to:
  /// **'{count} attachments'**
  String pgMailAttachments(String count);

  /// No description provided for @pgMailToday.
  ///
  /// In en, this message translates to:
  /// **'Today'**
  String get pgMailToday;

  /// No description provided for @pickModel.
  ///
  /// In en, this message translates to:
  /// **'Choose a model'**
  String get pickModel;

  /// No description provided for @mascotIdle.
  ///
  /// In en, this message translates to:
  /// **'Ready for requests'**
  String get mascotIdle;

  /// No description provided for @mascotAsleep.
  ///
  /// In en, this message translates to:
  /// **'Resting: no requests for a while'**
  String get mascotAsleep;

  /// No description provided for @mascotWorking.
  ///
  /// In en, this message translates to:
  /// **'Routing {count} requests'**
  String mascotWorking(String count);

  /// No description provided for @mascotStressed.
  ///
  /// In en, this message translates to:
  /// **'Very busy: {count} requests at once'**
  String mascotStressed(String count);

  /// No description provided for @presetsTitle.
  ///
  /// In en, this message translates to:
  /// **'Presets'**
  String get presetsTitle;

  /// No description provided for @presetSave.
  ///
  /// In en, this message translates to:
  /// **'Save as preset'**
  String get presetSave;

  /// No description provided for @presetName.
  ///
  /// In en, this message translates to:
  /// **'Preset name'**
  String get presetName;

  /// No description provided for @presetNameHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. Smart models'**
  String get presetNameHint;

  /// No description provided for @presetDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete preset \"{name}\"?'**
  String presetDelete(String name);

  /// No description provided for @presetApplyHint.
  ///
  /// In en, this message translates to:
  /// **'Tap to add, long-press to delete'**
  String get presetApplyHint;

  /// No description provided for @modelsAny.
  ///
  /// In en, this message translates to:
  /// **'Any model. Choose some to limit this to them.'**
  String get modelsAny;

  /// No description provided for @modelsClear.
  ///
  /// In en, this message translates to:
  /// **'Clear'**
  String get modelsClear;

  /// No description provided for @pickModels.
  ///
  /// In en, this message translates to:
  /// **'Choose models'**
  String get pickModels;

  /// No description provided for @pickModelNone.
  ///
  /// In en, this message translates to:
  /// **'No model matches.'**
  String get pickModelNone;

  /// No description provided for @pickModelsCount.
  ///
  /// In en, this message translates to:
  /// **'{count} chosen'**
  String pickModelsCount(String count);

  /// No description provided for @pickModelContext.
  ///
  /// In en, this message translates to:
  /// **'{tokens} context'**
  String pickModelContext(String tokens);

  /// No description provided for @pickModelReasoning.
  ///
  /// In en, this message translates to:
  /// **'Thinks before answering'**
  String get pickModelReasoning;

  /// No description provided for @done.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get done;

  /// No description provided for @privacyModelTitle.
  ///
  /// In en, this message translates to:
  /// **'AI privacy filter'**
  String get privacyModelTitle;

  /// No description provided for @privacyModelHint.
  ///
  /// In en, this message translates to:
  /// **'OpenAI\'s open privacy filter runs on this server and finds names, addresses, account numbers and more that rules miss. No provider sees the text. Offering it downloads about 1 GB once; it loads when used and frees its memory (about 2 GB) after 15 minutes without requests.'**
  String get privacyModelHint;

  /// No description provided for @privacyModelDownloading.
  ///
  /// In en, this message translates to:
  /// **'Downloading … {percent} %'**
  String privacyModelDownloading(String percent);

  /// No description provided for @privacyModelLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading …'**
  String get privacyModelLoading;

  /// No description provided for @privacyModelReady.
  ///
  /// In en, this message translates to:
  /// **'Ready and loaded.'**
  String get privacyModelReady;

  /// No description provided for @privacyModelIdle.
  ///
  /// In en, this message translates to:
  /// **'Ready. Loads when the next message needs it.'**
  String get privacyModelIdle;

  /// No description provided for @privacyModelError.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load: {error}'**
  String privacyModelError(String error);

  /// No description provided for @pgVoiceLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading voices…'**
  String get pgVoiceLoading;

  /// No description provided for @pgSetUp.
  ///
  /// In en, this message translates to:
  /// **'Set up'**
  String get pgSetUp;

  /// No description provided for @pgNotSetUpTitle.
  ///
  /// In en, this message translates to:
  /// **'{kind} isn\'t set up yet'**
  String pgNotSetUpTitle(String kind);

  /// No description provided for @pgConnectOpenMeteo.
  ///
  /// In en, this message translates to:
  /// **'Connect Open-Meteo'**
  String get pgConnectOpenMeteo;

  /// No description provided for @pgConnectOpenMeteoHint.
  ///
  /// In en, this message translates to:
  /// **'Free and no key needed. It takes a second.'**
  String get pgConnectOpenMeteoHint;

  /// No description provided for @pgOtherProviders.
  ///
  /// In en, this message translates to:
  /// **'Other weather services'**
  String get pgOtherProviders;

  /// No description provided for @pgNoFreeModels.
  ///
  /// In en, this message translates to:
  /// **'You have no free model for this, so Free only finds nothing here.'**
  String get pgNoFreeModels;

  /// No description provided for @pgNoFreeModelsLocked.
  ///
  /// In en, this message translates to:
  /// **'You have no free model for this, and this key only allows free models.'**
  String get pgNoFreeModelsLocked;

  /// No description provided for @pgAllowPaid.
  ///
  /// In en, this message translates to:
  /// **'Allow paid models'**
  String get pgAllowPaid;

  /// No description provided for @pgUseAuto.
  ///
  /// In en, this message translates to:
  /// **'Use auto'**
  String get pgUseAuto;

  /// No description provided for @pgProblemNoFreeTitle.
  ///
  /// In en, this message translates to:
  /// **'No free model could take this'**
  String get pgProblemNoFreeTitle;

  /// No description provided for @pgProblemNoFreeBody.
  ///
  /// In en, this message translates to:
  /// **'Your free models for this are busy, past their limits or missing. Allow paid models, or try again in a minute.'**
  String get pgProblemNoFreeBody;

  /// No description provided for @pgProblemNoFreeBodyLocked.
  ///
  /// In en, this message translates to:
  /// **'This key only allows free models, and none could take this right now. Connect a free provider for it, or use a key that may use paid models.'**
  String get pgProblemNoFreeBodyLocked;

  /// No description provided for @pgProblemNoModelTitle.
  ///
  /// In en, this message translates to:
  /// **'No model can take this right now'**
  String get pgProblemNoModelTitle;

  /// No description provided for @pgProblemFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'Every model that tried failed'**
  String get pgProblemFailedTitle;

  /// No description provided for @pgProblemNotAllowedTitle.
  ///
  /// In en, this message translates to:
  /// **'This key can\'t use that model'**
  String get pgProblemNotAllowedTitle;

  /// No description provided for @pgProblemLimitTitle.
  ///
  /// In en, this message translates to:
  /// **'This key reached a limit'**
  String get pgProblemLimitTitle;

  /// No description provided for @pgProblemTitle.
  ///
  /// In en, this message translates to:
  /// **'That didn\'t work'**
  String get pgProblemTitle;

  /// No description provided for @pgCheckTopic.
  ///
  /// In en, this message translates to:
  /// **'Off-topic'**
  String get pgCheckTopic;

  /// No description provided for @pgTopicPolicy.
  ///
  /// In en, this message translates to:
  /// **'Allowed topics'**
  String get pgTopicPolicy;

  /// No description provided for @pgTopicPolicyHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. Only questions about our product and orders.'**
  String get pgTopicPolicyHint;

  /// No description provided for @pgDecide.
  ///
  /// In en, this message translates to:
  /// **'Decide'**
  String get pgDecide;

  /// No description provided for @pgDecideHint.
  ///
  /// In en, this message translates to:
  /// **'Describe a situation, ask a question and list the options. A System One model picks one in a split second and says how sure it is.'**
  String get pgDecideHint;

  /// No description provided for @pgDecideRun.
  ///
  /// In en, this message translates to:
  /// **'Decide'**
  String get pgDecideRun;

  /// No description provided for @pgYes.
  ///
  /// In en, this message translates to:
  /// **'Yes'**
  String get pgYes;

  /// No description provided for @pgNo.
  ///
  /// In en, this message translates to:
  /// **'No'**
  String get pgNo;

  /// No description provided for @pgDecideQuestion.
  ///
  /// In en, this message translates to:
  /// **'Question'**
  String get pgDecideQuestion;

  /// No description provided for @pgDecideQuestionHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. What does the customer want?'**
  String get pgDecideQuestionHint;

  /// No description provided for @pgDecideOptions.
  ///
  /// In en, this message translates to:
  /// **'Options, one per line'**
  String get pgDecideOptions;

  /// No description provided for @pgDecideOptionsHint.
  ///
  /// In en, this message translates to:
  /// **'Leave empty for a yes-or-no question.'**
  String get pgDecideOptionsHint;

  /// No description provided for @categoryWeather.
  ///
  /// In en, this message translates to:
  /// **'Weather'**
  String get categoryWeather;

  /// No description provided for @capWeather.
  ///
  /// In en, this message translates to:
  /// **'Weather'**
  String get capWeather;

  /// No description provided for @capWeatherHint.
  ///
  /// In en, this message translates to:
  /// **'Current weather and forecasts for any place, from the weather services you connect.'**
  String get capWeatherHint;

  /// No description provided for @unitCall.
  ///
  /// In en, this message translates to:
  /// **'per call'**
  String get unitCall;

  /// No description provided for @pgWeatherHint.
  ///
  /// In en, this message translates to:
  /// **'Look up the weather for a place name or coordinates such as 52.52, 13.41. The answer has the same shape whichever service replies.'**
  String get pgWeatherHint;

  /// No description provided for @pgWeatherRun.
  ///
  /// In en, this message translates to:
  /// **'Get weather'**
  String get pgWeatherRun;

  /// No description provided for @pgWeatherMetric.
  ///
  /// In en, this message translates to:
  /// **'°C, km/h'**
  String get pgWeatherMetric;

  /// No description provided for @pgWeatherImperial.
  ///
  /// In en, this message translates to:
  /// **'°F, mph'**
  String get pgWeatherImperial;

  /// No description provided for @pgWeatherHourly.
  ///
  /// In en, this message translates to:
  /// **'Next hours'**
  String get pgWeatherHourly;

  /// No description provided for @pgWeatherNow.
  ///
  /// In en, this message translates to:
  /// **'Feels like {feels} · humidity {humidity}% · wind {wind}'**
  String pgWeatherNow(String feels, String humidity, String wind);

  /// No description provided for @priorityTitle.
  ///
  /// In en, this message translates to:
  /// **'Priority'**
  String get priorityTitle;

  /// No description provided for @priorityMenuHeading.
  ///
  /// In en, this message translates to:
  /// **'When your models are busy'**
  String get priorityMenuHeading;

  /// No description provided for @priorityHigh.
  ///
  /// In en, this message translates to:
  /// **'High'**
  String get priorityHigh;

  /// No description provided for @priorityNormal.
  ///
  /// In en, this message translates to:
  /// **'Normal'**
  String get priorityNormal;

  /// No description provided for @priorityLow.
  ///
  /// In en, this message translates to:
  /// **'Low'**
  String get priorityLow;

  /// No description provided for @priorityHighHint.
  ///
  /// In en, this message translates to:
  /// **'Goes first.'**
  String get priorityHighHint;

  /// No description provided for @priorityNormalHint.
  ///
  /// In en, this message translates to:
  /// **'Takes its turn. The default.'**
  String get priorityNormalHint;

  /// No description provided for @priorityLowHint.
  ///
  /// In en, this message translates to:
  /// **'Lets the others go first.'**
  String get priorityLowHint;

  /// No description provided for @priorityHighLabel.
  ///
  /// In en, this message translates to:
  /// **'High priority'**
  String get priorityHighLabel;

  /// No description provided for @priorityNormalLabel.
  ///
  /// In en, this message translates to:
  /// **'Normal priority'**
  String get priorityNormalLabel;

  /// No description provided for @priorityLowLabel.
  ///
  /// In en, this message translates to:
  /// **'Low priority'**
  String get priorityLowLabel;

  /// No description provided for @routingGroups.
  ///
  /// In en, this message translates to:
  /// **'Routing groups'**
  String get routingGroups;

  /// No description provided for @createRoutingGroup.
  ///
  /// In en, this message translates to:
  /// **'Create group'**
  String get createRoutingGroup;

  /// No description provided for @routingGroupName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get routingGroupName;

  /// No description provided for @routingGroupAccounts.
  ///
  /// In en, this message translates to:
  /// **'Connections'**
  String get routingGroupAccounts;

  /// No description provided for @routingGroupFallback.
  ///
  /// In en, this message translates to:
  /// **'Fallback group'**
  String get routingGroupFallback;

  /// No description provided for @routingGroupNoKeyDefault.
  ///
  /// In en, this message translates to:
  /// **'None: the key routes normally'**
  String get routingGroupNoKeyDefault;

  /// No description provided for @routingGroupDefault.
  ///
  /// In en, this message translates to:
  /// **'Default routing group'**
  String get routingGroupDefault;

  /// No description provided for @navGroups.
  ///
  /// In en, this message translates to:
  /// **'Routing groups'**
  String get navGroups;

  /// No description provided for @routingGroupsDescription.
  ///
  /// In en, this message translates to:
  /// **'Use one model name across your subscriptions.'**
  String get routingGroupsDescription;

  /// No description provided for @routingGroupOptionHelp.
  ///
  /// In en, this message translates to:
  /// **'About {option}'**
  String routingGroupOptionHelp(String option);

  /// No description provided for @routingGroupFallbackHelp.
  ///
  /// In en, this message translates to:
  /// **'Choose a backup group. If none of the models in this group can take a request, NeoRouter can try the backup group.'**
  String get routingGroupFallbackHelp;

  /// No description provided for @routingGroupOutsideHelp.
  ///
  /// In en, this message translates to:
  /// **'Turn this on to let NeoRouter try connections outside your selected groups when it has run out of options. Your key’s permissions and spending settings still apply.'**
  String get routingGroupOutsideHelp;

  /// No description provided for @routingGroupsHelpSwitch.
  ///
  /// In en, this message translates to:
  /// **'For example, choose two subscriptions and pick one under “Use first”. NeoRouter can use the other if the first is busy or has reached its limit.'**
  String get routingGroupsHelpSwitch;

  /// No description provided for @routingGroupsHelpSubagents.
  ///
  /// In en, this message translates to:
  /// **'Choose “Same group” to share these connections, or pick another group for your app’s helpers. Your app needs to send subagent requests separately. See “Use in app” after saving.'**
  String get routingGroupsHelpSubagents;

  /// No description provided for @routingGroupsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No routing groups yet'**
  String get routingGroupsEmptyTitle;

  /// No description provided for @routingGroupUsesStyle.
  ///
  /// In en, this message translates to:
  /// **'Style: {name}'**
  String routingGroupUsesStyle(String name);

  /// No description provided for @routingGroupAtLeast.
  ///
  /// In en, this message translates to:
  /// **'At least {percent} % intelligence'**
  String routingGroupAtLeast(String percent);

  /// No description provided for @routingGroupFallsBackTo.
  ///
  /// In en, this message translates to:
  /// **'Then {name}'**
  String routingGroupFallsBackTo(String name);

  /// No description provided for @routingGroupPlanUsed.
  ///
  /// In en, this message translates to:
  /// **'{percent} % used'**
  String routingGroupPlanUsed(String percent);

  /// No description provided for @routingGroupAccountsHint.
  ///
  /// In en, this message translates to:
  /// **'Choose the subscriptions and connections this group can use.'**
  String get routingGroupAccountsHint;

  /// No description provided for @routingGroupOtherAccounts.
  ///
  /// In en, this message translates to:
  /// **'Other accounts'**
  String get routingGroupOtherAccounts;

  /// No description provided for @routingGroupSearchAccounts.
  ///
  /// In en, this message translates to:
  /// **'Search accounts'**
  String get routingGroupSearchAccounts;

  /// No description provided for @routingGroupNoAccounts.
  ///
  /// In en, this message translates to:
  /// **'No matching accounts.'**
  String get routingGroupNoAccounts;

  /// No description provided for @routingGroupModelsTitle.
  ///
  /// In en, this message translates to:
  /// **'Models'**
  String get routingGroupModelsTitle;

  /// No description provided for @routingGroupModelsHint.
  ///
  /// In en, this message translates to:
  /// **'Single models from any account, or auto tiers such as auto-free or auto-free-pool. A pattern with * takes several, e.g. groq/*.'**
  String get routingGroupModelsHint;

  /// No description provided for @routingGroupPickModels.
  ///
  /// In en, this message translates to:
  /// **'Choose models'**
  String get routingGroupPickModels;

  /// No description provided for @routingGroupPatternHint.
  ///
  /// In en, this message translates to:
  /// **'or type a pattern, e.g. groq/*'**
  String get routingGroupPatternHint;

  /// No description provided for @routingGroupAddPattern.
  ///
  /// In en, this message translates to:
  /// **'Add pattern'**
  String get routingGroupAddPattern;

  /// No description provided for @routingGroupOptions.
  ///
  /// In en, this message translates to:
  /// **'Options'**
  String get routingGroupOptions;

  /// No description provided for @routingGroupOptionsHint.
  ///
  /// In en, this message translates to:
  /// **'How the group picks among its models, and where requests go when it is full.'**
  String get routingGroupOptionsHint;

  /// No description provided for @routingGroupMinimumTitle.
  ///
  /// In en, this message translates to:
  /// **'Minimum intelligence'**
  String get routingGroupMinimumTitle;

  /// No description provided for @routingGroupMinimumOff.
  ///
  /// In en, this message translates to:
  /// **'Any model in the group may answer.'**
  String get routingGroupMinimumOff;

  /// No description provided for @routingGroupStyle.
  ///
  /// In en, this message translates to:
  /// **'Routing style'**
  String get routingGroupStyle;

  /// No description provided for @routingGroupStyleHint.
  ///
  /// In en, this message translates to:
  /// **'What counts most when the group picks a model.'**
  String get routingGroupStyleHint;

  /// No description provided for @routingGroupStyleKey.
  ///
  /// In en, this message translates to:
  /// **'The key\'s own style'**
  String get routingGroupStyleKey;

  /// No description provided for @routingGroupFallbackHint.
  ///
  /// In en, this message translates to:
  /// **'Used when every model in this group is busy or failing.'**
  String get routingGroupFallbackHint;

  /// No description provided for @routingGroupNoFallback.
  ///
  /// In en, this message translates to:
  /// **'None: wait, then any model'**
  String get routingGroupNoFallback;

  /// No description provided for @routingGroupsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No groups yet. A group sends one kind of work, such as an agent\'s helpers, to the plans you choose.'**
  String get routingGroupsEmpty;

  /// No description provided for @routingGroupNameHint.
  ///
  /// In en, this message translates to:
  /// **'Lowercase letters, digits, - and _. Cannot be changed later.'**
  String get routingGroupNameHint;

  /// No description provided for @routingGroupNameInvalid.
  ///
  /// In en, this message translates to:
  /// **'Use lowercase letters, digits, - and _ only, starting with a letter or digit.'**
  String get routingGroupNameInvalid;

  /// No description provided for @routingGroupMembersMissing.
  ///
  /// In en, this message translates to:
  /// **'Choose at least one account or model pattern.'**
  String get routingGroupMembersMissing;

  /// No description provided for @routingGroupDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this group?'**
  String get routingGroupDeleteTitle;

  /// No description provided for @routingGroupDeleteMessage.
  ///
  /// In en, this message translates to:
  /// **'Keys and apps that use pool:{name} will route normally again.'**
  String routingGroupDeleteMessage(String name);

  /// No description provided for @routingGroupPrefer.
  ///
  /// In en, this message translates to:
  /// **'Use first'**
  String get routingGroupPrefer;

  /// No description provided for @routingGroupPreferHint.
  ///
  /// In en, this message translates to:
  /// **'Switches when this connection can’t take a request.'**
  String get routingGroupPreferHint;

  /// No description provided for @routingGroupAutomatic.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get routingGroupAutomatic;

  /// No description provided for @routingGroupMore.
  ///
  /// In en, this message translates to:
  /// **'More options'**
  String get routingGroupMore;

  /// No description provided for @routingGroupSubagents.
  ///
  /// In en, this message translates to:
  /// **'Subagent requests'**
  String get routingGroupSubagents;

  /// No description provided for @routingGroupSameGroup.
  ///
  /// In en, this message translates to:
  /// **'Same group'**
  String get routingGroupSameGroup;

  /// No description provided for @routingGroupSubagentHint.
  ///
  /// In en, this message translates to:
  /// **'App setup required for separate routing.'**
  String get routingGroupSubagentHint;

  /// No description provided for @routingGroupCreateSubagent.
  ///
  /// In en, this message translates to:
  /// **'Create subagent group'**
  String get routingGroupCreateSubagent;

  /// No description provided for @routingGroupAllowOutside.
  ///
  /// In en, this message translates to:
  /// **'Try other connections as a last resort'**
  String get routingGroupAllowOutside;

  /// No description provided for @routingGroupAllowMetered.
  ///
  /// In en, this message translates to:
  /// **'Allow per-use charges'**
  String get routingGroupAllowMetered;

  /// No description provided for @routingGroupMeteredHint.
  ///
  /// In en, this message translates to:
  /// **'Includes connections set up to charge after an allowance runs out.'**
  String get routingGroupMeteredHint;

  /// No description provided for @routingGroupUseInApp.
  ///
  /// In en, this message translates to:
  /// **'Use in app'**
  String get routingGroupUseInApp;

  /// No description provided for @routingGroupAppModel.
  ///
  /// In en, this message translates to:
  /// **'Enter this as the model in your app.'**
  String get routingGroupAppModel;

  /// No description provided for @routingGroupAppSubagent.
  ///
  /// In en, this message translates to:
  /// **'If your app has a separate subagent model, use this:'**
  String get routingGroupAppSubagent;

  /// No description provided for @routingGroupAppSubagentHeader.
  ///
  /// In en, this message translates to:
  /// **'To keep one model name, send X-NeoRouter-Workload: subagent on child requests.'**
  String get routingGroupAppSubagentHeader;

  /// No description provided for @routingGroupPreviewSubagent.
  ///
  /// In en, this message translates to:
  /// **'Preview a subagent request'**
  String get routingGroupPreviewSubagent;

  /// No description provided for @routingGroupPreviewHint.
  ///
  /// In en, this message translates to:
  /// **'Uses current limits with a sample request. No provider call.'**
  String get routingGroupPreviewHint;

  /// No description provided for @routingGroupPreview.
  ///
  /// In en, this message translates to:
  /// **'Preview route'**
  String get routingGroupPreview;

  /// No description provided for @routingGroupPreviewUnavailable.
  ///
  /// In en, this message translates to:
  /// **'No model can take this request right now.'**
  String get routingGroupPreviewUnavailable;

  /// No description provided for @routingGroupPreviewModel.
  ///
  /// In en, this message translates to:
  /// **'Would use {model}'**
  String routingGroupPreviewModel(String model);

  /// No description provided for @routingGroupPrefers.
  ///
  /// In en, this message translates to:
  /// **'Prefers {name}'**
  String routingGroupPrefers(String name);

  /// No description provided for @routingGroupUsesSubagent.
  ///
  /// In en, this message translates to:
  /// **'Subagents use {name}'**
  String routingGroupUsesSubagent(String name);

  /// No description provided for @routingGroupReasonSame.
  ///
  /// In en, this message translates to:
  /// **'Kept the conversation on the same model and connection.'**
  String get routingGroupReasonSame;

  /// No description provided for @routingGroupReasonPreferred.
  ///
  /// In en, this message translates to:
  /// **'Used the preferred connection.'**
  String get routingGroupReasonPreferred;

  /// No description provided for @routingGroupReasonBusy.
  ///
  /// In en, this message translates to:
  /// **'The preferred connection was busy.'**
  String get routingGroupReasonBusy;

  /// No description provided for @routingGroupReasonAllowance.
  ///
  /// In en, this message translates to:
  /// **'The preferred connection reached a limit.'**
  String get routingGroupReasonAllowance;

  /// No description provided for @routingGroupReasonUnavailable.
  ///
  /// In en, this message translates to:
  /// **'The preferred connection couldn’t take this request.'**
  String get routingGroupReasonUnavailable;

  /// No description provided for @cachedInputTokens.
  ///
  /// In en, this message translates to:
  /// **'Cached input tokens'**
  String get cachedInputTokens;

  /// No description provided for @cacheHitRate.
  ///
  /// In en, this message translates to:
  /// **'Cache hit rate'**
  String get cacheHitRate;

  /// No description provided for @planUsageUnknown.
  ///
  /// In en, this message translates to:
  /// **'Plan usage unknown'**
  String get planUsageUnknown;

  /// No description provided for @planUsage.
  ///
  /// In en, this message translates to:
  /// **'Plan usage'**
  String get planUsage;

  /// No description provided for @flatRateBilling.
  ///
  /// In en, this message translates to:
  /// **'Flat rate / concurrency slots'**
  String get flatRateBilling;

  /// No description provided for @flatRateHint.
  ///
  /// In en, this message translates to:
  /// **'A paid subscription with no incremental charge. Fill available slots before using other sources.'**
  String get flatRateHint;

  /// No description provided for @slotPlan.
  ///
  /// In en, this message translates to:
  /// **'Subscription plan'**
  String get slotPlan;

  /// No description provided for @slotOverflowPolicy.
  ///
  /// In en, this message translates to:
  /// **'When slots are busy'**
  String get slotOverflowPolicy;

  /// No description provided for @slotOverflowAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic: overflow to a comparable free source, otherwise wait'**
  String get slotOverflowAuto;

  /// No description provided for @slotOverflowNow.
  ///
  /// In en, this message translates to:
  /// **'Overflow immediately'**
  String get slotOverflowNow;

  /// No description provided for @slotOverflowQueue.
  ///
  /// In en, this message translates to:
  /// **'Wait for a slot first'**
  String get slotOverflowQueue;

  /// No description provided for @slotMaxWait.
  ///
  /// In en, this message translates to:
  /// **'Maximum slot wait (seconds)'**
  String get slotMaxWait;

  /// No description provided for @slotCurrent.
  ///
  /// In en, this message translates to:
  /// **'Busy slots now'**
  String get slotCurrent;

  /// No description provided for @slotAverage.
  ///
  /// In en, this message translates to:
  /// **'Average busy slots'**
  String get slotAverage;

  /// No description provided for @slotPeak.
  ///
  /// In en, this message translates to:
  /// **'Peak busy slots'**
  String get slotPeak;

  /// No description provided for @slotIdle.
  ///
  /// In en, this message translates to:
  /// **'Idle capacity'**
  String get slotIdle;

  /// No description provided for @slotObserved.
  ///
  /// In en, this message translates to:
  /// **'Observed slot usage over the last 24 hours'**
  String get slotObserved;

  /// No description provided for @allowancePace.
  ///
  /// In en, this message translates to:
  /// **'Allowance pace (above 1 means ahead of schedule)'**
  String get allowancePace;

  /// No description provided for @keyExpiryTitle.
  ///
  /// In en, this message translates to:
  /// **'Expiration'**
  String get keyExpiryTitle;

  /// No description provided for @keyExpiryHint.
  ///
  /// In en, this message translates to:
  /// **'This key stops accepting new requests at the selected time. Times are shown in your local time zone.'**
  String get keyExpiryHint;

  /// No description provided for @keyExpiryNever.
  ///
  /// In en, this message translates to:
  /// **'No expiration'**
  String get keyExpiryNever;

  /// No description provided for @keyExpiryDays.
  ///
  /// In en, this message translates to:
  /// **'{days} days from now'**
  String keyExpiryDays(String days);

  /// No description provided for @keyExpiryCustom.
  ///
  /// In en, this message translates to:
  /// **'Custom date and time'**
  String get keyExpiryCustom;

  /// No description provided for @keyExpiryChange.
  ///
  /// In en, this message translates to:
  /// **'Change date and time'**
  String get keyExpiryChange;

  /// No description provided for @keyExpiryAt.
  ///
  /// In en, this message translates to:
  /// **'Expires {date}'**
  String keyExpiryAt(String date);

  /// No description provided for @keyExpiredAt.
  ///
  /// In en, this message translates to:
  /// **'Expired {date}'**
  String keyExpiredAt(String date);

  /// No description provided for @keyExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get keyExpired;

  /// No description provided for @keyExpiringSoon.
  ///
  /// In en, this message translates to:
  /// **'Expires soon'**
  String get keyExpiringSoon;

  /// No description provided for @keyExpiryInvalid.
  ///
  /// In en, this message translates to:
  /// **'Choose a date and time in the future.'**
  String get keyExpiryInvalid;

  /// No description provided for @keyExpiryRenewHint.
  ///
  /// In en, this message translates to:
  /// **'Choose a future expiry or no expiration to use this key again. Its secret stays the same.'**
  String get keyExpiryRenewHint;

  /// No description provided for @keyExpiryRenewSave.
  ///
  /// In en, this message translates to:
  /// **'Saving this change reactivates the existing key.'**
  String get keyExpiryRenewSave;

  /// No description provided for @expiredKeys.
  ///
  /// In en, this message translates to:
  /// **'Expired keys ({count})'**
  String expiredKeys(String count);

  /// No description provided for @keyRenewEdit.
  ///
  /// In en, this message translates to:
  /// **'Renew / edit'**
  String get keyRenewEdit;

  /// No description provided for @noActiveKeysTitle.
  ///
  /// In en, this message translates to:
  /// **'No active API keys'**
  String get noActiveKeysTitle;

  /// No description provided for @noActiveKeysHint.
  ///
  /// In en, this message translates to:
  /// **'Create a key or renew an expired key below.'**
  String get noActiveKeysHint;

  /// No description provided for @proxyChooseFile.
  ///
  /// In en, this message translates to:
  /// **'Load text or CSV file'**
  String get proxyChooseFile;

  /// No description provided for @proxyFileError.
  ///
  /// In en, this message translates to:
  /// **'Choose a UTF-8 text file smaller than 1 MB.'**
  String get proxyFileError;

  /// No description provided for @proxyDeleteConfirm.
  ///
  /// In en, this message translates to:
  /// **'Delete {endpoint}? Import it again to restore it.'**
  String proxyDeleteConfirm(String endpoint);

  /// No description provided for @proxyActivity.
  ///
  /// In en, this message translates to:
  /// **'Active requests: {active} · assigned: {served}'**
  String proxyActivity(String active, String served);

  /// No description provided for @proxyPrevious.
  ///
  /// In en, this message translates to:
  /// **'Previous proxies'**
  String get proxyPrevious;

  /// No description provided for @proxyNext.
  ///
  /// In en, this message translates to:
  /// **'Next proxies'**
  String get proxyNext;

  /// No description provided for @proxyPage.
  ///
  /// In en, this message translates to:
  /// **'{page} / {pages} · {count} proxies'**
  String proxyPage(String page, String pages, String count);

  /// No description provided for @proxyTitle.
  ///
  /// In en, this message translates to:
  /// **'Outbound proxies'**
  String get proxyTitle;

  /// No description provided for @proxyHint.
  ///
  /// In en, this message translates to:
  /// **'Optional proxy rotation for public provider HTTP requests, including streams. Local/private destinations and relayed or WebSocket traffic keep their existing transport. Credentials are encrypted and never shown back.'**
  String get proxyHint;

  /// No description provided for @proxyEnable.
  ///
  /// In en, this message translates to:
  /// **'Use outbound proxies'**
  String get proxyEnable;

  /// No description provided for @proxyDirect.
  ///
  /// In en, this message translates to:
  /// **'Allow direct fallback'**
  String get proxyDirect;

  /// No description provided for @proxyDirectHint.
  ///
  /// In en, this message translates to:
  /// **'If proxies cannot connect, requests may use your server’s direct connection. Turn off to require a proxy for public provider HTTP requests.'**
  String get proxyDirectHint;

  /// No description provided for @proxyImport.
  ///
  /// In en, this message translates to:
  /// **'Import proxies'**
  String get proxyImport;

  /// No description provided for @proxyFormats.
  ///
  /// In en, this message translates to:
  /// **'Paste one proxy per line: scheme://user:password@host:port, user:password@host:port, host:port, or host:port:user:password. CSV/tab-separated host, port, user, password also works. Use URL-encoding for special characters in URL credentials. Duplicate entries are skipped.'**
  String get proxyFormats;

  /// No description provided for @proxyProtocol.
  ///
  /// In en, this message translates to:
  /// **'Default protocol for entries without a scheme'**
  String get proxyProtocol;

  /// No description provided for @proxyPaste.
  ///
  /// In en, this message translates to:
  /// **'Proxy list'**
  String get proxyPaste;

  /// No description provided for @proxyImportResult.
  ///
  /// In en, this message translates to:
  /// **'Added {added}; duplicates {duplicates}; invalid lines: {lines} (kept below for correction)'**
  String proxyImportResult(String added, String duplicates, String lines);

  /// No description provided for @proxyList.
  ///
  /// In en, this message translates to:
  /// **'Configured proxies'**
  String get proxyList;

  /// No description provided for @proxyTestUrl.
  ///
  /// In en, this message translates to:
  /// **'Public test URL'**
  String get proxyTestUrl;

  /// No description provided for @proxyTestHint.
  ///
  /// In en, this message translates to:
  /// **'Tests send a GET without provider credentials. Any origin HTTP response proves connectivity.'**
  String get proxyTestHint;

  /// No description provided for @proxyEmpty.
  ///
  /// In en, this message translates to:
  /// **'No proxies configured. Import a list to get started.'**
  String get proxyEmpty;

  /// No description provided for @proxyCooling.
  ///
  /// In en, this message translates to:
  /// **'Cooling down after a connection failure'**
  String get proxyCooling;

  /// No description provided for @proxyUnmeasured.
  ///
  /// In en, this message translates to:
  /// **'Not measured yet'**
  String get proxyUnmeasured;

  /// No description provided for @proxyLatency.
  ///
  /// In en, this message translates to:
  /// **'Measured latency: {ms} ms'**
  String proxyLatency(String ms);

  /// No description provided for @proxyTest.
  ///
  /// In en, this message translates to:
  /// **'Test connection'**
  String get proxyTest;

  /// No description provided for @proxyTestOk.
  ///
  /// In en, this message translates to:
  /// **'Proxy connection succeeded.'**
  String get proxyTestOk;

  /// No description provided for @proxyTestFailed.
  ///
  /// In en, this message translates to:
  /// **'Proxy connection failed; it is cooling down.'**
  String get proxyTestFailed;

  /// No description provided for @permMailManage.
  ///
  /// In en, this message translates to:
  /// **'Add and change'**
  String get permMailManage;

  /// No description provided for @mailTitle.
  ///
  /// In en, this message translates to:
  /// **'Email'**
  String get mailTitle;

  /// No description provided for @mailAdd.
  ///
  /// In en, this message translates to:
  /// **'Add mailbox'**
  String get mailAdd;

  /// No description provided for @mailEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No mailboxes yet'**
  String get mailEmptyTitle;

  /// No description provided for @mailEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Add a mailbox with its address and an app password. Gmail, Outlook, iCloud and others are set up for you.'**
  String get mailEmptyMessage;

  /// No description provided for @mailKeysHint.
  ///
  /// In en, this message translates to:
  /// **'Keys can\'t use a mailbox until you allow it under Email access in the key\'s settings.'**
  String get mailKeysHint;

  /// No description provided for @mailOpenKeys.
  ///
  /// In en, this message translates to:
  /// **'Open API keys'**
  String get mailOpenKeys;

  /// No description provided for @mailboxesHeading.
  ///
  /// In en, this message translates to:
  /// **'Your mailboxes'**
  String get mailboxesHeading;

  /// No description provided for @extMailSummary.
  ///
  /// In en, this message translates to:
  /// **'Let your API keys read, send and sort mail in mailboxes you connect.'**
  String get extMailSummary;

  /// No description provided for @extMailStatusNone.
  ///
  /// In en, this message translates to:
  /// **'No mailbox yet'**
  String get extMailStatusNone;

  /// No description provided for @extMailStatusOne.
  ///
  /// In en, this message translates to:
  /// **'1 mailbox'**
  String get extMailStatusOne;

  /// No description provided for @extMailStatusMany.
  ///
  /// In en, this message translates to:
  /// **'{count} mailboxes'**
  String extMailStatusMany(String count);

  /// No description provided for @extSubnauticaVoiceTitle.
  ///
  /// In en, this message translates to:
  /// **'Subnautica PDA Voice'**
  String get extSubnauticaVoiceTitle;

  /// No description provided for @extSubnauticaVoiceSummary.
  ///
  /// In en, this message translates to:
  /// **'Offline Subnautica PDA text-to-speech in English and German, running locally on this server.'**
  String get extSubnauticaVoiceSummary;

  /// No description provided for @extSubnauticaVoiceStatusNone.
  ///
  /// In en, this message translates to:
  /// **'No voice installed'**
  String get extSubnauticaVoiceStatusNone;

  /// No description provided for @extSubnauticaVoiceStatusOne.
  ///
  /// In en, this message translates to:
  /// **'1 voice installed'**
  String get extSubnauticaVoiceStatusOne;

  /// No description provided for @extSubnauticaVoiceStatusMany.
  ///
  /// In en, this message translates to:
  /// **'{count} voices installed'**
  String extSubnauticaVoiceStatusMany(String count);

  /// No description provided for @extSubnauticaVoiceStatusDownloading.
  ///
  /// In en, this message translates to:
  /// **'Downloading…'**
  String get extSubnauticaVoiceStatusDownloading;

  /// No description provided for @extSubnauticaVoiceInstall.
  ///
  /// In en, this message translates to:
  /// **'Install'**
  String get extSubnauticaVoiceInstall;

  /// No description provided for @extSubnauticaVoiceRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get extSubnauticaVoiceRemove;

  /// No description provided for @extSubnauticaVoiceRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove {voice}?'**
  String extSubnauticaVoiceRemoveTitle(String voice);

  /// No description provided for @extSubnauticaVoiceRemoveMessage.
  ///
  /// In en, this message translates to:
  /// **'This deletes the downloaded voice files from this server. You can install it again any time.'**
  String get extSubnauticaVoiceRemoveMessage;

  /// No description provided for @extSubnauticaVoicePreview.
  ///
  /// In en, this message translates to:
  /// **'Preview'**
  String get extSubnauticaVoicePreview;

  /// No description provided for @extSubnauticaVoiceReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get extSubnauticaVoiceReady;

  /// No description provided for @extSubnauticaVoiceLoaded.
  ///
  /// In en, this message translates to:
  /// **'Loaded'**
  String get extSubnauticaVoiceLoaded;

  /// No description provided for @extSubnauticaVoiceNotInstalled.
  ///
  /// In en, this message translates to:
  /// **'Not installed'**
  String get extSubnauticaVoiceNotInstalled;

  /// No description provided for @extSubnauticaVoiceDownloading.
  ///
  /// In en, this message translates to:
  /// **'Downloading {percent}%'**
  String extSubnauticaVoiceDownloading(String percent);

  /// No description provided for @extSubnauticaVoiceEmptyAdmin.
  ///
  /// In en, this message translates to:
  /// **'Install English or German above to expose local speech models in /v1/audio/speech and the Playground.'**
  String get extSubnauticaVoiceEmptyAdmin;

  /// No description provided for @extSubnauticaVoiceEmptyUser.
  ///
  /// In en, this message translates to:
  /// **'No voices are installed on this server yet. Ask your admin to install one.'**
  String get extSubnauticaVoiceEmptyUser;

  /// No description provided for @navExtensions.
  ///
  /// In en, this message translates to:
  /// **'Extensions'**
  String get navExtensions;

  /// No description provided for @extensionsTitle.
  ///
  /// In en, this message translates to:
  /// **'Extensions'**
  String get extensionsTitle;

  /// No description provided for @extensionsDescription.
  ///
  /// In en, this message translates to:
  /// **'Extra features you turn on when you need them. Everything about one is set up right here, so the rest of NeoRouter stays simple.'**
  String get extensionsDescription;

  /// No description provided for @extensionsAdminHint.
  ///
  /// In en, this message translates to:
  /// **'As an admin you also decide, in each extension, who on this server may use it.'**
  String get extensionsAdminHint;

  /// No description provided for @extensionsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No extensions here'**
  String get extensionsEmptyTitle;

  /// No description provided for @extensionsEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'This server offers no extensions right now. Ask your admin if you are missing one.'**
  String get extensionsEmptyMessage;

  /// No description provided for @extensionCategoryRequests.
  ///
  /// In en, this message translates to:
  /// **'Your requests'**
  String get extensionCategoryRequests;

  /// No description provided for @extensionCategoryServices.
  ///
  /// In en, this message translates to:
  /// **'Features'**
  String get extensionCategoryServices;

  /// No description provided for @extensionCategoryLocalModels.
  ///
  /// In en, this message translates to:
  /// **'Local models'**
  String get extensionCategoryLocalModels;

  /// No description provided for @extensionOn.
  ///
  /// In en, this message translates to:
  /// **'On'**
  String get extensionOn;

  /// No description provided for @extensionTurnOn.
  ///
  /// In en, this message translates to:
  /// **'Turn on'**
  String get extensionTurnOn;

  /// No description provided for @extensionTurnOff.
  ///
  /// In en, this message translates to:
  /// **'Turn off'**
  String get extensionTurnOff;

  /// No description provided for @extensionTurnOffTitle.
  ///
  /// In en, this message translates to:
  /// **'Turn off {name}?'**
  String extensionTurnOffTitle(String name);

  /// No description provided for @extensionTurnOffMessage.
  ///
  /// In en, this message translates to:
  /// **'It stops working for your account and its API key access pauses. Nothing is deleted: when you turn it on again, everything is back as it was.'**
  String get extensionTurnOffMessage;

  /// No description provided for @extensionAvailabilityOffTitle.
  ///
  /// In en, this message translates to:
  /// **'Turn off {name} for everyone?'**
  String extensionAvailabilityOffTitle(String name);

  /// No description provided for @extensionAvailabilityOffMessage.
  ///
  /// In en, this message translates to:
  /// **'Nobody on this server can use it any more, and it disappears for everyone but admins. What people set up stays stored and comes back if you allow it again.'**
  String get extensionAvailabilityOffMessage;

  /// No description provided for @extensionAvailabilityOffConfirm.
  ///
  /// In en, this message translates to:
  /// **'Turn off for everyone'**
  String get extensionAvailabilityOffConfirm;

  /// No description provided for @extensionGone.
  ///
  /// In en, this message translates to:
  /// **'This extension is no longer available.'**
  String get extensionGone;

  /// No description provided for @extensionScopePersonal.
  ///
  /// In en, this message translates to:
  /// **'For you'**
  String get extensionScopePersonal;

  /// No description provided for @extensionScopeServer.
  ///
  /// In en, this message translates to:
  /// **'For everyone on this server'**
  String get extensionScopeServer;

  /// No description provided for @extensionForYou.
  ///
  /// In en, this message translates to:
  /// **'For you'**
  String get extensionForYou;

  /// No description provided for @extensionForSpace.
  ///
  /// In en, this message translates to:
  /// **'For {name}'**
  String extensionForSpace(String name);

  /// No description provided for @extensionForEveryone.
  ///
  /// In en, this message translates to:
  /// **'For everyone on this server'**
  String get extensionForEveryone;

  /// No description provided for @extensionOnlyAdminsSee.
  ///
  /// In en, this message translates to:
  /// **'Only admins see this'**
  String get extensionOnlyAdminsSee;

  /// No description provided for @extensionTurnOnHint.
  ///
  /// In en, this message translates to:
  /// **'It is only turned on for your account. You set it up here, and you can turn it off again at any time.'**
  String get extensionTurnOnHint;

  /// No description provided for @extensionOwnerTurnsOn.
  ///
  /// In en, this message translates to:
  /// **'This extension is off here. Only the owner of this space can turn it on.'**
  String get extensionOwnerTurnsOn;

  /// No description provided for @extensionOnForYou.
  ///
  /// In en, this message translates to:
  /// **'Turned on for your account'**
  String get extensionOnForYou;

  /// No description provided for @extensionPauseHint.
  ///
  /// In en, this message translates to:
  /// **'Turning it off pauses it. Your settings and the access of your API keys stay stored.'**
  String get extensionPauseHint;

  /// No description provided for @extensionUnavailableForYou.
  ///
  /// In en, this message translates to:
  /// **'It is turned off on this server right now. Allow it below under \"For everyone on this server\" to use it.'**
  String get extensionUnavailableForYou;

  /// No description provided for @extensionWhoMayUse.
  ///
  /// In en, this message translates to:
  /// **'Who may use it'**
  String get extensionWhoMayUse;

  /// No description provided for @extensionAvailabilityEveryone.
  ///
  /// In en, this message translates to:
  /// **'Everyone'**
  String get extensionAvailabilityEveryone;

  /// No description provided for @extensionAvailabilityAdmins.
  ///
  /// In en, this message translates to:
  /// **'Only admins'**
  String get extensionAvailabilityAdmins;

  /// No description provided for @extensionAvailabilityOff.
  ///
  /// In en, this message translates to:
  /// **'Nobody'**
  String get extensionAvailabilityOff;

  /// No description provided for @extensionAvailabilityEveryoneShort.
  ///
  /// In en, this message translates to:
  /// **'Allowed for everyone'**
  String get extensionAvailabilityEveryoneShort;

  /// No description provided for @extensionAvailabilityAdminsShort.
  ///
  /// In en, this message translates to:
  /// **'Only for admins'**
  String get extensionAvailabilityAdminsShort;

  /// No description provided for @extensionAvailabilityOffShort.
  ///
  /// In en, this message translates to:
  /// **'Off for everyone'**
  String get extensionAvailabilityOffShort;

  /// No description provided for @extensionAvailabilityEveryoneHint.
  ///
  /// In en, this message translates to:
  /// **'Everyone on this server sees it and can turn it on for their own account.'**
  String get extensionAvailabilityEveryoneHint;

  /// No description provided for @extensionAvailabilityEveryoneServerHint.
  ///
  /// In en, this message translates to:
  /// **'Everyone on this server can use it.'**
  String get extensionAvailabilityEveryoneServerHint;

  /// No description provided for @extensionAvailabilityAdminsHint.
  ///
  /// In en, this message translates to:
  /// **'Only admins see it and can use it. For everyone else it does not exist.'**
  String get extensionAvailabilityAdminsHint;

  /// No description provided for @extensionAvailabilityOffHint.
  ///
  /// In en, this message translates to:
  /// **'Nobody can use it, and only admins see it here. What people set up stays stored.'**
  String get extensionAvailabilityOffHint;

  /// No description provided for @extensionServerTurnOnHint.
  ///
  /// In en, this message translates to:
  /// **'It is turned off for your account. Turn it on to use what your admin set up.'**
  String get extensionServerTurnOnHint;

  /// No description provided for @extensionServerUseForYou.
  ///
  /// In en, this message translates to:
  /// **'Use for your account'**
  String get extensionServerUseForYou;

  /// No description provided for @extensionServerPauseHint.
  ///
  /// In en, this message translates to:
  /// **'Turned off, your requests no longer use it. Nothing changes for anyone else.'**
  String get extensionServerPauseHint;

  /// No description provided for @modelSharedByAdmin.
  ///
  /// In en, this message translates to:
  /// **'shared by your admin'**
  String get modelSharedByAdmin;

  /// No description provided for @adminExtensionsTitle.
  ///
  /// In en, this message translates to:
  /// **'Extensions'**
  String get adminExtensionsTitle;

  /// No description provided for @adminExtensionsHint.
  ///
  /// In en, this message translates to:
  /// **'Who may use an extension is set in the extension itself, on the Extensions page.'**
  String get adminExtensionsHint;

  /// No description provided for @adminExtensionsOpen.
  ///
  /// In en, this message translates to:
  /// **'Open Extensions'**
  String get adminExtensionsOpen;

  /// No description provided for @mailTest.
  ///
  /// In en, this message translates to:
  /// **'Test connection'**
  String get mailTest;

  /// No description provided for @mailTestOk.
  ///
  /// In en, this message translates to:
  /// **'Receiving and sending both work.'**
  String get mailTestOk;

  /// No description provided for @mailRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove mailbox'**
  String get mailRemove;

  /// No description provided for @mailRemoveConfirm.
  ///
  /// In en, this message translates to:
  /// **'Remove {email}? Keys that use it lose access. Nothing in the mailbox itself is deleted.'**
  String mailRemoveConfirm(String email);

  /// No description provided for @mailTestReceiveFailed.
  ///
  /// In en, this message translates to:
  /// **'Receiving failed: {error}'**
  String mailTestReceiveFailed(String error);

  /// No description provided for @mailTestSendFailed.
  ///
  /// In en, this message translates to:
  /// **'Sending failed: {error}'**
  String mailTestSendFailed(String error);

  /// No description provided for @mailStatusOk.
  ///
  /// In en, this message translates to:
  /// **'Connected'**
  String get mailStatusOk;

  /// No description provided for @mailStatusFailing.
  ///
  /// In en, this message translates to:
  /// **'Not working'**
  String get mailStatusFailing;

  /// No description provided for @mailStatusUnchecked.
  ///
  /// In en, this message translates to:
  /// **'Not checked yet'**
  String get mailStatusUnchecked;

  /// No description provided for @mailEmailInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter the mailbox\'s email address.'**
  String get mailEmailInvalid;

  /// No description provided for @mailPasswordRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the password or app password.'**
  String get mailPasswordRequired;

  /// No description provided for @mailServersRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the incoming and outgoing servers under Advanced.'**
  String get mailServersRequired;

  /// No description provided for @mailAdded.
  ///
  /// In en, this message translates to:
  /// **'{email} was added.'**
  String mailAdded(String email);

  /// No description provided for @mailFormSubtitle.
  ///
  /// In en, this message translates to:
  /// **'IMAP for reading, SMTP for sending.'**
  String get mailFormSubtitle;

  /// No description provided for @mailEmail.
  ///
  /// In en, this message translates to:
  /// **'Email address'**
  String get mailEmail;

  /// No description provided for @mailProvider.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get mailProvider;

  /// No description provided for @mailProviderOther.
  ///
  /// In en, this message translates to:
  /// **'Other (enter servers)'**
  String get mailProviderOther;

  /// No description provided for @mailPassword.
  ///
  /// In en, this message translates to:
  /// **'Password'**
  String get mailPassword;

  /// No description provided for @mailPasswordKeep.
  ///
  /// In en, this message translates to:
  /// **'Password (leave empty to keep it)'**
  String get mailPasswordKeep;

  /// No description provided for @mailAppPasswordHint.
  ///
  /// In en, this message translates to:
  /// **'{provider} needs an app password, not your normal one.'**
  String mailAppPasswordHint(String provider);

  /// No description provided for @mailAppPasswordLink.
  ///
  /// In en, this message translates to:
  /// **'How to get one'**
  String get mailAppPasswordLink;

  /// No description provided for @mailDisplayName.
  ///
  /// In en, this message translates to:
  /// **'Your name'**
  String get mailDisplayName;

  /// No description provided for @mailDisplayNameHint.
  ///
  /// In en, this message translates to:
  /// **'Shown to people you send mail to.'**
  String get mailDisplayNameHint;

  /// No description provided for @mailName.
  ///
  /// In en, this message translates to:
  /// **'Name in NeoRouter'**
  String get mailName;

  /// No description provided for @mailIncoming.
  ///
  /// In en, this message translates to:
  /// **'Incoming mail (IMAP)'**
  String get mailIncoming;

  /// No description provided for @mailOutgoing.
  ///
  /// In en, this message translates to:
  /// **'Outgoing mail (SMTP)'**
  String get mailOutgoing;

  /// No description provided for @mailUsername.
  ///
  /// In en, this message translates to:
  /// **'Username'**
  String get mailUsername;

  /// No description provided for @mailSmtpUsername.
  ///
  /// In en, this message translates to:
  /// **'Username for sending'**
  String get mailSmtpUsername;

  /// No description provided for @mailSmtpUsernameHint.
  ///
  /// In en, this message translates to:
  /// **'Only if it differs from the one above.'**
  String get mailSmtpUsernameHint;

  /// No description provided for @mailFoldersHint.
  ///
  /// In en, this message translates to:
  /// **'Folders are found on their own. Set them only if the wrong ones are used.'**
  String get mailFoldersHint;

  /// No description provided for @mailSentFolder.
  ///
  /// In en, this message translates to:
  /// **'Sent'**
  String get mailSentFolder;

  /// No description provided for @mailDraftsFolder.
  ///
  /// In en, this message translates to:
  /// **'Drafts'**
  String get mailDraftsFolder;

  /// No description provided for @mailTrashFolder.
  ///
  /// In en, this message translates to:
  /// **'Trash'**
  String get mailTrashFolder;

  /// No description provided for @mailServer.
  ///
  /// In en, this message translates to:
  /// **'Server'**
  String get mailServer;

  /// No description provided for @mailPort.
  ///
  /// In en, this message translates to:
  /// **'Port'**
  String get mailPort;

  /// No description provided for @mailSecurity.
  ///
  /// In en, this message translates to:
  /// **'Security'**
  String get mailSecurity;

  /// No description provided for @mailSecurityTls.
  ///
  /// In en, this message translates to:
  /// **'SSL/TLS'**
  String get mailSecurityTls;

  /// No description provided for @mailSecurityStartTls.
  ///
  /// In en, this message translates to:
  /// **'STARTTLS'**
  String get mailSecurityStartTls;

  /// No description provided for @mailSecurityNone.
  ///
  /// In en, this message translates to:
  /// **'None'**
  String get mailSecurityNone;

  /// No description provided for @mailReceiving.
  ///
  /// In en, this message translates to:
  /// **'Receiving'**
  String get mailReceiving;

  /// No description provided for @mailSending.
  ///
  /// In en, this message translates to:
  /// **'Sending'**
  String get mailSending;

  /// No description provided for @mailTestHalfOk.
  ///
  /// In en, this message translates to:
  /// **'{part} works.'**
  String mailTestHalfOk(String part);

  /// No description provided for @mailTestHalfFailed.
  ///
  /// In en, this message translates to:
  /// **'{part} failed: {error}'**
  String mailTestHalfFailed(String part, String error);

  /// No description provided for @mailPermRead.
  ///
  /// In en, this message translates to:
  /// **'Read'**
  String get mailPermRead;

  /// No description provided for @mailPermSend.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get mailPermSend;

  /// No description provided for @mailPermOrganize.
  ///
  /// In en, this message translates to:
  /// **'Organize'**
  String get mailPermOrganize;

  /// No description provided for @mailPermDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get mailPermDelete;

  /// No description provided for @mailKeySection.
  ///
  /// In en, this message translates to:
  /// **'Email access'**
  String get mailKeySection;

  /// No description provided for @mailKeyNone.
  ///
  /// In en, this message translates to:
  /// **'None'**
  String get mailKeyNone;

  /// No description provided for @mailKeyAll.
  ///
  /// In en, this message translates to:
  /// **'All mailboxes'**
  String get mailKeyAll;

  /// No description provided for @mailKeySome.
  ///
  /// In en, this message translates to:
  /// **'Only some'**
  String get mailKeySome;

  /// No description provided for @mailKeyNoneHint.
  ///
  /// In en, this message translates to:
  /// **'This key can\'t reach any mailbox.'**
  String get mailKeyNoneHint;

  /// No description provided for @mailKeyPermissionsHint.
  ///
  /// In en, this message translates to:
  /// **'Read lists, searches and opens mail. Send sends and replies. Organize marks, moves and saves drafts. Delete moves mail to Trash or removes it.'**
  String get mailKeyPermissionsHint;

  /// No description provided for @mailKeyNoMailboxes.
  ///
  /// In en, this message translates to:
  /// **'Add a mailbox under Email to let keys read and send mail.'**
  String get mailKeyNoMailboxes;

  /// No description provided for @privacyScore.
  ///
  /// In en, this message translates to:
  /// **'Privacy score'**
  String get privacyScore;

  /// No description provided for @privacyUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get privacyUnknown;

  /// No description provided for @privacyBreakdownTitle.
  ///
  /// In en, this message translates to:
  /// **'Privacy classification'**
  String get privacyBreakdownTitle;

  /// No description provided for @privacyGateLocal.
  ///
  /// In en, this message translates to:
  /// **'Runs locally'**
  String get privacyGateLocal;

  /// No description provided for @privacyGateTraining.
  ///
  /// In en, this message translates to:
  /// **'Training on prompts'**
  String get privacyGateTraining;

  /// No description provided for @privacyGateNoTraining.
  ///
  /// In en, this message translates to:
  /// **'Does not train'**
  String get privacyGateNoTraining;

  /// No description provided for @privacyGateMayTrain.
  ///
  /// In en, this message translates to:
  /// **'May train on prompts'**
  String get privacyGateMayTrain;

  /// No description provided for @privacyGateRetention.
  ///
  /// In en, this message translates to:
  /// **'Data retention'**
  String get privacyGateRetention;

  /// No description provided for @privacyRetentionZero.
  ///
  /// In en, this message translates to:
  /// **'Zero data retention (ZDR)'**
  String get privacyRetentionZero;

  /// No description provided for @privacyRetentionSafety.
  ///
  /// In en, this message translates to:
  /// **'Safety retention only (abuse)'**
  String get privacyRetentionSafety;

  /// No description provided for @privacyRetentionBounded.
  ///
  /// In en, this message translates to:
  /// **'Bounded retention'**
  String get privacyRetentionBounded;

  /// No description provided for @privacyRetentionDays.
  ///
  /// In en, this message translates to:
  /// **'Retained up to {days} days'**
  String privacyRetentionDays(String days);

  /// No description provided for @privacyRetentionUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown retention period'**
  String get privacyRetentionUnknown;

  /// No description provided for @privacyGateRoute.
  ///
  /// In en, this message translates to:
  /// **'Routing path'**
  String get privacyGateRoute;

  /// No description provided for @privacyRouteDirect.
  ///
  /// In en, this message translates to:
  /// **'Direct to provider'**
  String get privacyRouteDirect;

  /// No description provided for @privacyRouteIntermediary.
  ///
  /// In en, this message translates to:
  /// **'Via aggregator or relay'**
  String get privacyRouteIntermediary;

  /// No description provided for @privacyGateCompliance.
  ///
  /// In en, this message translates to:
  /// **'Compliance'**
  String get privacyGateCompliance;

  /// No description provided for @privacyGateSource.
  ///
  /// In en, this message translates to:
  /// **'Source'**
  String get privacyGateSource;

  /// No description provided for @privacySourceLocal.
  ///
  /// In en, this message translates to:
  /// **'Local runtime'**
  String get privacySourceLocal;

  /// No description provided for @privacySourceManual.
  ///
  /// In en, this message translates to:
  /// **'Manual model override'**
  String get privacySourceManual;

  /// No description provided for @privacySourceAccountOverride.
  ///
  /// In en, this message translates to:
  /// **'Provider setting'**
  String get privacySourceAccountOverride;

  /// No description provided for @privacySourceOpenRouterZdr.
  ///
  /// In en, this message translates to:
  /// **'OpenRouter ZDR API'**
  String get privacySourceOpenRouterZdr;

  /// No description provided for @privacySourceProviderPolicy.
  ///
  /// In en, this message translates to:
  /// **'Provider policy'**
  String get privacySourceProviderPolicy;

  /// No description provided for @privacySourcePool.
  ///
  /// In en, this message translates to:
  /// **'Pool partner'**
  String get privacySourcePool;

  /// No description provided for @privacySourceUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unverified'**
  String get privacySourceUnknown;

  /// No description provided for @privacyModelLabel.
  ///
  /// In en, this message translates to:
  /// **'Privacy model'**
  String get privacyModelLabel;

  /// No description provided for @privacyModelAuto.
  ///
  /// In en, this message translates to:
  /// **'Auto (provider default)'**
  String get privacyModelAuto;

  /// No description provided for @privacyModelLocal.
  ///
  /// In en, this message translates to:
  /// **'Local / Self-hosted (10/10)'**
  String get privacyModelLocal;

  /// No description provided for @privacyModelZdr.
  ///
  /// In en, this message translates to:
  /// **'Zero Data Retention (8–9/10)'**
  String get privacyModelZdr;

  /// No description provided for @privacyModelBounded.
  ///
  /// In en, this message translates to:
  /// **'No training, bounded retention (5–6/10)'**
  String get privacyModelBounded;

  /// No description provided for @privacyModelNoTraining.
  ///
  /// In en, this message translates to:
  /// **'No training, unknown retention (3–4/10)'**
  String get privacyModelNoTraining;

  /// No description provided for @privacyModelTrains.
  ///
  /// In en, this message translates to:
  /// **'May train on prompts (0/10)'**
  String get privacyModelTrains;

  /// No description provided for @privacyModelUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown / Unverified (—)'**
  String get privacyModelUnknown;

  /// No description provided for @privacyScoreOverride.
  ///
  /// In en, this message translates to:
  /// **'Privacy score override (0–10)'**
  String get privacyScoreOverride;

  /// No description provided for @keyMinPrivacyTitle.
  ///
  /// In en, this message translates to:
  /// **'Minimum privacy score'**
  String get keyMinPrivacyTitle;

  /// No description provided for @keyMinPrivacyAny.
  ///
  /// In en, this message translates to:
  /// **'Any (no minimum)'**
  String get keyMinPrivacyAny;

  /// No description provided for @keyMinPrivacyBadge.
  ///
  /// In en, this message translates to:
  /// **'Privacy ≥ {score}/10'**
  String keyMinPrivacyBadge(String score);

  /// No description provided for @reasonBelowMinPrivacy.
  ///
  /// In en, this message translates to:
  /// **'Below key minimum privacy score'**
  String get reasonBelowMinPrivacy;

  /// No description provided for @censorshipTitle.
  ///
  /// In en, this message translates to:
  /// **'Censorship'**
  String get censorshipTitle;

  /// No description provided for @censorshipStrict.
  ///
  /// In en, this message translates to:
  /// **'Strict'**
  String get censorshipStrict;

  /// No description provided for @censorshipStandard.
  ///
  /// In en, this message translates to:
  /// **'Standard'**
  String get censorshipStandard;

  /// No description provided for @censorshipRelaxed.
  ///
  /// In en, this message translates to:
  /// **'Relaxed'**
  String get censorshipRelaxed;

  /// No description provided for @censorshipUncensored.
  ///
  /// In en, this message translates to:
  /// **'Uncensored'**
  String get censorshipUncensored;

  /// No description provided for @censorshipGuess.
  ///
  /// In en, this message translates to:
  /// **'{level} (a guess: nothing rated this model)'**
  String censorshipGuess(String level);

  /// No description provided for @censorshipFromName.
  ///
  /// In en, this message translates to:
  /// **'{level} (from the model name)'**
  String censorshipFromName(String level);

  /// No description provided for @censorshipFromListing.
  ///
  /// In en, this message translates to:
  /// **'{level} (from the provider)'**
  String censorshipFromListing(String level);

  /// No description provided for @censorshipFromManual.
  ///
  /// In en, this message translates to:
  /// **'{level} (set by you)'**
  String censorshipFromManual(String level);

  /// No description provided for @censorshipOverride.
  ///
  /// In en, this message translates to:
  /// **'Censorship'**
  String get censorshipOverride;

  /// No description provided for @censorshipOverrideAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get censorshipOverrideAuto;

  /// No description provided for @keyCensorshipMin.
  ///
  /// In en, this message translates to:
  /// **'Censorship at least'**
  String get keyCensorshipMin;

  /// No description provided for @keyCensorshipMax.
  ///
  /// In en, this message translates to:
  /// **'Censorship at most'**
  String get keyCensorshipMax;

  /// No description provided for @keyCensorshipAny.
  ///
  /// In en, this message translates to:
  /// **'Any'**
  String get keyCensorshipAny;

  /// No description provided for @keyCensorshipHint.
  ///
  /// In en, this message translates to:
  /// **'Strict models refuse the most, uncensored ones almost nothing. Models nobody rated count as standard.'**
  String get keyCensorshipHint;

  /// No description provided for @reasonCensorship.
  ///
  /// In en, this message translates to:
  /// **'Outside the key\'s censorship range'**
  String get reasonCensorship;

  /// No description provided for @privacyViewPolicy.
  ///
  /// In en, this message translates to:
  /// **'View privacy policy'**
  String get privacyViewPolicy;

  /// No description provided for @privacyTapForDetails.
  ///
  /// In en, this message translates to:
  /// **'Tap for breakdown'**
  String get privacyTapForDetails;

  /// No description provided for @privacyModelCustomHint.
  ///
  /// In en, this message translates to:
  /// **'Custom endpoints default to Unknown (0/10) until you pick their privacy model.'**
  String get privacyModelCustomHint;

  /// No description provided for @keyMinPrivacyHintBasic.
  ///
  /// In en, this message translates to:
  /// **'Blocks models that train on prompts or have an unknown policy.'**
  String get keyMinPrivacyHintBasic;

  /// No description provided for @keyMinPrivacyHintNoTrain.
  ///
  /// In en, this message translates to:
  /// **'Blocks training/unknown models and enforces OpenRouter no-data-collection.'**
  String get keyMinPrivacyHintNoTrain;

  /// No description provided for @keyMinPrivacyHintZdr.
  ///
  /// In en, this message translates to:
  /// **'Requires Zero Data Retention (ZDR) or equivalent. Enforces OpenRouter ZDR.'**
  String get keyMinPrivacyHintZdr;

  /// No description provided for @keyMinPrivacyHintLocal.
  ///
  /// In en, this message translates to:
  /// **'Allows only local / self-hosted models (10/10).'**
  String get keyMinPrivacyHintLocal;

  /// No description provided for @privacyPerModel.
  ///
  /// In en, this message translates to:
  /// **'Per model'**
  String get privacyPerModel;

  /// No description provided for @privacySourceProviderApi.
  ///
  /// In en, this message translates to:
  /// **'Provider API'**
  String get privacySourceProviderApi;

  /// No description provided for @privacySourcePerModel.
  ///
  /// In en, this message translates to:
  /// **'Varies per model'**
  String get privacySourcePerModel;

  /// No description provided for @privacyLabelShort.
  ///
  /// In en, this message translates to:
  /// **'Privacy'**
  String get privacyLabelShort;

  /// No description provided for @privacyCensorshipLabelShort.
  ///
  /// In en, this message translates to:
  /// **'Privacy | Censorship'**
  String get privacyCensorshipLabelShort;

  /// No description provided for @navSandboxes.
  ///
  /// In en, this message translates to:
  /// **'Sandboxes'**
  String get navSandboxes;

  /// No description provided for @categorySandbox.
  ///
  /// In en, this message translates to:
  /// **'Sandboxes'**
  String get categorySandbox;

  /// No description provided for @permSandboxesManage.
  ///
  /// In en, this message translates to:
  /// **'Stop sandboxes and edit rules'**
  String get permSandboxesManage;

  /// No description provided for @keySandboxesLabel.
  ///
  /// In en, this message translates to:
  /// **'Sandboxes'**
  String get keySandboxesLabel;

  /// No description provided for @keySandboxesHint.
  ///
  /// In en, this message translates to:
  /// **'Let this key start cloud sandboxes, run commands and read or write files over HTTP and MCP.'**
  String get keySandboxesHint;

  /// No description provided for @sandboxesTitle.
  ///
  /// In en, this message translates to:
  /// **'Sandboxes'**
  String get sandboxesTitle;

  /// No description provided for @sandboxesDescription.
  ///
  /// In en, this message translates to:
  /// **'Route isolated cloud sandboxes across your providers with one key and automatic idle cleanup.'**
  String get sandboxesDescription;

  /// No description provided for @sandboxesConnectProvider.
  ///
  /// In en, this message translates to:
  /// **'Connect provider'**
  String get sandboxesConnectProvider;

  /// No description provided for @sandboxesEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No sandbox providers connected'**
  String get sandboxesEmptyTitle;

  /// No description provided for @sandboxesEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Connect Freestyle or Daytona under Providers to start routing cloud sandboxes across your allowances.'**
  String get sandboxesEmptyMessage;

  /// No description provided for @sandboxesNextLabel.
  ///
  /// In en, this message translates to:
  /// **'Next sandbox runs on'**
  String get sandboxesNextLabel;

  /// No description provided for @sandboxesNoReadyProvider.
  ///
  /// In en, this message translates to:
  /// **'No provider ready'**
  String get sandboxesNoReadyProvider;

  /// No description provided for @sandboxesNoReadyProviderHint.
  ///
  /// In en, this message translates to:
  /// **'Connected providers are disabled or out of allowance.'**
  String get sandboxesNoReadyProviderHint;

  /// No description provided for @sandboxesActiveSlots.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get sandboxesActiveSlots;

  /// No description provided for @sandboxesProvidersTitle.
  ///
  /// In en, this message translates to:
  /// **'Providers & allowances'**
  String get sandboxesProvidersTitle;

  /// No description provided for @sandboxesRunningTitle.
  ///
  /// In en, this message translates to:
  /// **'Running sandboxes'**
  String get sandboxesRunningTitle;

  /// No description provided for @sandboxesNoneRunning.
  ///
  /// In en, this message translates to:
  /// **'No sandboxes are running right now.'**
  String get sandboxesNoneRunning;

  /// No description provided for @sandboxesRulesTitle.
  ///
  /// In en, this message translates to:
  /// **'Safety rules'**
  String get sandboxesRulesTitle;

  /// No description provided for @sandboxesPeriodMonthly.
  ///
  /// In en, this message translates to:
  /// **'Resets monthly'**
  String get sandboxesPeriodMonthly;

  /// No description provided for @sandboxesPeriodOneTime.
  ///
  /// In en, this message translates to:
  /// **'One-time credit'**
  String get sandboxesPeriodOneTime;

  /// No description provided for @sandboxesLeftVcpuHours.
  ///
  /// In en, this message translates to:
  /// **'{remaining} / {total} vCPU-h left'**
  String sandboxesLeftVcpuHours(String remaining, String total);

  /// No description provided for @sandboxesLeftCreditUsd.
  ///
  /// In en, this message translates to:
  /// **'{remaining} / {total} left'**
  String sandboxesLeftCreditUsd(String remaining, String total);

  /// No description provided for @sandboxesLeftBalance.
  ///
  /// In en, this message translates to:
  /// **'{remaining} left'**
  String sandboxesLeftBalance(String remaining);

  /// No description provided for @sandboxesReportedBy.
  ///
  /// In en, this message translates to:
  /// **'Reported by {provider}, {when}'**
  String sandboxesReportedBy(String provider, String when);

  /// No description provided for @sandboxesEstimated.
  ///
  /// In en, this message translates to:
  /// **'Estimated from the sandboxes started here'**
  String get sandboxesEstimated;

  /// No description provided for @sandboxesStopsInMinutes.
  ///
  /// In en, this message translates to:
  /// **'Auto-stops in {minutes}m'**
  String sandboxesStopsInMinutes(String minutes);

  /// No description provided for @sandboxesStop.
  ///
  /// In en, this message translates to:
  /// **'Stop'**
  String get sandboxesStop;

  /// No description provided for @sandboxesStopped.
  ///
  /// In en, this message translates to:
  /// **'Sandbox stopped.'**
  String get sandboxesStopped;

  /// No description provided for @sandboxesStopConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Stop sandbox?'**
  String get sandboxesStopConfirmTitle;

  /// No description provided for @sandboxesStopConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'This stops and deletes the running sandbox on {provider}. Unsaved files inside it will be lost.'**
  String sandboxesStopConfirmBody(String provider);

  /// No description provided for @sandboxesIdleTimeoutLabel.
  ///
  /// In en, this message translates to:
  /// **'Automatic idle cleanup'**
  String get sandboxesIdleTimeoutLabel;

  /// No description provided for @sandboxesIdleTimeoutHint.
  ///
  /// In en, this message translates to:
  /// **'Unused sandboxes stop automatically after this much inactivity.'**
  String get sandboxesIdleTimeoutHint;

  /// No description provided for @sandboxesMinutesShort.
  ///
  /// In en, this message translates to:
  /// **'{minutes} min'**
  String sandboxesMinutesShort(String minutes);

  /// No description provided for @sandboxesMaxConcurrentLabel.
  ///
  /// In en, this message translates to:
  /// **'Max running at once'**
  String get sandboxesMaxConcurrentLabel;

  /// No description provided for @sandboxesMaxConcurrentHint.
  ///
  /// In en, this message translates to:
  /// **'Total active sandboxes allowed across all router keys.'**
  String get sandboxesMaxConcurrentHint;

  /// No description provided for @sandboxesRulesSaved.
  ///
  /// In en, this message translates to:
  /// **'Sandbox rules saved.'**
  String get sandboxesRulesSaved;

  /// No description provided for @sandboxesIncreaseLimit.
  ///
  /// In en, this message translates to:
  /// **'Increase limit'**
  String get sandboxesIncreaseLimit;

  /// No description provided for @sandboxesDecreaseLimit.
  ///
  /// In en, this message translates to:
  /// **'Decrease limit'**
  String get sandboxesDecreaseLimit;

  /// No description provided for @sandboxesSmartTitle.
  ///
  /// In en, this message translates to:
  /// **'Smart auto-stop'**
  String get sandboxesSmartTitle;

  /// No description provided for @sandboxesSmartSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Learns each key’s pause cadence to stop idle sandboxes early without cutting active agents short.'**
  String get sandboxesSmartSubtitle;

  /// No description provided for @sandboxesModeSmart.
  ///
  /// In en, this message translates to:
  /// **'Smart (learning)'**
  String get sandboxesModeSmart;

  /// No description provided for @sandboxesModeFixed.
  ///
  /// In en, this message translates to:
  /// **'Fixed timer'**
  String get sandboxesModeFixed;

  /// No description provided for @sandboxesCeilingLabel.
  ///
  /// In en, this message translates to:
  /// **'Safety ceiling'**
  String get sandboxesCeilingLabel;

  /// No description provided for @sandboxesCeilingHint.
  ///
  /// In en, this message translates to:
  /// **'Smart auto-stop never waits longer than this.'**
  String get sandboxesCeilingHint;

  /// No description provided for @sandboxesLearnedBadge.
  ///
  /// In en, this message translates to:
  /// **'Learned · {duration}'**
  String sandboxesLearnedBadge(String duration);

  /// No description provided for @sandboxesWarmingBadge.
  ///
  /// In en, this message translates to:
  /// **'Learning cadence'**
  String get sandboxesWarmingBadge;

  /// No description provided for @sandboxesSavedHours.
  ///
  /// In en, this message translates to:
  /// **'{hours} vCPU-h saved'**
  String sandboxesSavedHours(String hours);

  /// No description provided for @sandboxesPausesObserved.
  ///
  /// In en, this message translates to:
  /// **'{count} pauses observed'**
  String sandboxesPausesObserved(String count);

  /// No description provided for @sandboxesCardRequired.
  ///
  /// In en, this message translates to:
  /// **'Card required'**
  String get sandboxesCardRequired;

  /// No description provided for @sandboxesNoCard.
  ///
  /// In en, this message translates to:
  /// **'No card'**
  String get sandboxesNoCard;

  /// No description provided for @galleryFilterSandboxes.
  ///
  /// In en, this message translates to:
  /// **'Sandboxes'**
  String get galleryFilterSandboxes;

  /// No description provided for @gallerySandboxAll.
  ///
  /// In en, this message translates to:
  /// **'All sandboxes'**
  String get gallerySandboxAll;

  /// No description provided for @gallerySandboxNoCard.
  ///
  /// In en, this message translates to:
  /// **'No card'**
  String get gallerySandboxNoCard;

  /// No description provided for @gallerySandboxPaid.
  ///
  /// In en, this message translates to:
  /// **'Paid / self-hosted'**
  String get gallerySandboxPaid;

  /// No description provided for @keyPresetsTitle.
  ///
  /// In en, this message translates to:
  /// **'Quick presets'**
  String get keyPresetsTitle;

  /// No description provided for @keyPresetFreeChat.
  ///
  /// In en, this message translates to:
  /// **'Free chat'**
  String get keyPresetFreeChat;

  /// No description provided for @keyPresetCodingAgent.
  ///
  /// In en, this message translates to:
  /// **'Coding agent'**
  String get keyPresetCodingAgent;

  /// No description provided for @keyPresetAssistant.
  ///
  /// In en, this message translates to:
  /// **'Assistant'**
  String get keyPresetAssistant;

  /// No description provided for @keyPresetFullAccess.
  ///
  /// In en, this message translates to:
  /// **'Full access'**
  String get keyPresetFullAccess;

  /// No description provided for @keySectionServices.
  ///
  /// In en, this message translates to:
  /// **'Services & billing'**
  String get keySectionServices;

  /// No description provided for @keyServiceLlm.
  ///
  /// In en, this message translates to:
  /// **'LLM models'**
  String get keyServiceLlm;

  /// No description provided for @keyServiceLlmHint.
  ///
  /// In en, this message translates to:
  /// **'Chat completions and embeddings.'**
  String get keyServiceLlmHint;

  /// No description provided for @keyServiceMedia.
  ///
  /// In en, this message translates to:
  /// **'Media'**
  String get keyServiceMedia;

  /// No description provided for @keyServiceMediaHint.
  ///
  /// In en, this message translates to:
  /// **'Images, speech, transcription and video.'**
  String get keyServiceMediaHint;

  /// No description provided for @keyServiceSearch.
  ///
  /// In en, this message translates to:
  /// **'Web search'**
  String get keyServiceSearch;

  /// No description provided for @keyServiceSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Live web search results for models and agents.'**
  String get keyServiceSearchHint;

  /// No description provided for @keyServiceWeather.
  ///
  /// In en, this message translates to:
  /// **'Weather'**
  String get keyServiceWeather;

  /// No description provided for @keyServiceWeatherHint.
  ///
  /// In en, this message translates to:
  /// **'Current weather and forecasts.'**
  String get keyServiceWeatherHint;

  /// No description provided for @keyServiceOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get keyServiceOff;

  /// No description provided for @keyPickOneService.
  ///
  /// In en, this message translates to:
  /// **'Turn on at least one service.'**
  String get keyPickOneService;

  /// No description provided for @keyServiceNeedsTier.
  ///
  /// In en, this message translates to:
  /// **'Pick at least one tier (Free, Prepaid or Paid) for every enabled service.'**
  String get keyServiceNeedsTier;

  /// No description provided for @assistTitle.
  ///
  /// In en, this message translates to:
  /// **'Assistant'**
  String get assistTitle;

  /// No description provided for @assistSubtitle.
  ///
  /// In en, this message translates to:
  /// **'/ neorouter'**
  String get assistSubtitle;

  /// No description provided for @assistMorning.
  ///
  /// In en, this message translates to:
  /// **'Good morning'**
  String get assistMorning;

  /// No description provided for @assistAfternoon.
  ///
  /// In en, this message translates to:
  /// **'Good afternoon'**
  String get assistAfternoon;

  /// No description provided for @assistEvening.
  ///
  /// In en, this message translates to:
  /// **'Good evening'**
  String get assistEvening;

  /// No description provided for @assistIntro.
  ///
  /// In en, this message translates to:
  /// **'Ask about NeoRouter or your setup. I can also set things up for you: every change waits for your OK.'**
  String get assistIntro;

  /// No description provided for @assistPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Ask or tell me what to set up…'**
  String get assistPlaceholder;

  /// No description provided for @assistStatus.
  ///
  /// In en, this message translates to:
  /// **'auto:smart · changes need your OK'**
  String get assistStatus;

  /// No description provided for @assistSendHint.
  ///
  /// In en, this message translates to:
  /// **'↵ to send'**
  String get assistSendHint;

  /// No description provided for @assistOpen.
  ///
  /// In en, this message translates to:
  /// **'Assistant'**
  String get assistOpen;

  /// No description provided for @assistNewChat.
  ///
  /// In en, this message translates to:
  /// **'New chat'**
  String get assistNewChat;

  /// No description provided for @assistThinking.
  ///
  /// In en, this message translates to:
  /// **'Thinking…'**
  String get assistThinking;

  /// No description provided for @assistSteps.
  ///
  /// In en, this message translates to:
  /// **'{count} steps'**
  String assistSteps(String count);

  /// No description provided for @assistWaiting.
  ///
  /// In en, this message translates to:
  /// **'Waiting for your OK:'**
  String get assistWaiting;

  /// No description provided for @assistAllow.
  ///
  /// In en, this message translates to:
  /// **'Allow once'**
  String get assistAllow;

  /// No description provided for @assistNotNow.
  ///
  /// In en, this message translates to:
  /// **'Not now'**
  String get assistNotNow;

  /// No description provided for @assistCopied.
  ///
  /// In en, this message translates to:
  /// **'Copied'**
  String get assistCopied;

  /// No description provided for @assistFailed.
  ///
  /// In en, this message translates to:
  /// **'Something went wrong. Please try again.'**
  String get assistFailed;

  /// No description provided for @assistMessage.
  ///
  /// In en, this message translates to:
  /// **'Message'**
  String get assistMessage;

  /// No description provided for @assistSend.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get assistSend;

  /// No description provided for @assistShownOnce.
  ///
  /// In en, this message translates to:
  /// **'Shown once and no longer visible. Create a new key if you lost it.'**
  String get assistShownOnce;

  /// No description provided for @assistStepDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get assistStepDone;

  /// No description provided for @assistStepRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get assistStepRunning;

  /// No description provided for @assistStepFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get assistStepFailed;

  /// No description provided for @assistStepNeedsOk.
  ///
  /// In en, this message translates to:
  /// **'Needs OK'**
  String get assistStepNeedsOk;

  /// No description provided for @assistApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get assistApproved;

  /// No description provided for @assistDeclined.
  ///
  /// In en, this message translates to:
  /// **'Declined'**
  String get assistDeclined;

  /// No description provided for @assistStopped.
  ///
  /// In en, this message translates to:
  /// **'Stopped.'**
  String get assistStopped;

  /// No description provided for @assistLimit.
  ///
  /// In en, this message translates to:
  /// **'That took too many steps. Ask again in smaller parts.'**
  String get assistLimit;

  /// No description provided for @keyAssistant.
  ///
  /// In en, this message translates to:
  /// **'Used by the assistant'**
  String get keyAssistant;

  /// No description provided for @assistStartProvider.
  ///
  /// In en, this message translates to:
  /// **'Which providers should I add?'**
  String get assistStartProvider;

  /// No description provided for @assistStartProviderHint.
  ///
  /// In en, this message translates to:
  /// **'Free, private or fast: based on what you have'**
  String get assistStartProviderHint;

  /// No description provided for @assistStartKey.
  ///
  /// In en, this message translates to:
  /// **'Make a key for an app'**
  String get assistStartKey;

  /// No description provided for @assistStartKeyHint.
  ///
  /// In en, this message translates to:
  /// **'Cursor, Open WebUI, your scripts'**
  String get assistStartKeyHint;

  /// No description provided for @assistStartBest.
  ///
  /// In en, this message translates to:
  /// **'Which models work best for me?'**
  String get assistStartBest;

  /// No description provided for @assistStartBestHint.
  ///
  /// In en, this message translates to:
  /// **'From your own usage data'**
  String get assistStartBestHint;

  /// No description provided for @assistStartFailed.
  ///
  /// In en, this message translates to:
  /// **'Why did requests fail?'**
  String get assistStartFailed;

  /// No description provided for @assistStartFailedHint.
  ///
  /// In en, this message translates to:
  /// **'Errors grouped by cause'**
  String get assistStartFailedHint;

  /// No description provided for @festiveThemesTitle.
  ///
  /// In en, this message translates to:
  /// **'Festive themes'**
  String get festiveThemesTitle;

  /// No description provided for @festiveThemesHint.
  ///
  /// In en, this message translates to:
  /// **'Show subtle seasonal effects during holidays and winter.'**
  String get festiveThemesHint;

  /// No description provided for @navServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get navServices;

  /// No description provided for @serviceModelsHint.
  ///
  /// In en, this message translates to:
  /// **'Chat, images, speech, video and embeddings'**
  String get serviceModelsHint;

  /// No description provided for @serviceSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Finds current pages for you and your models'**
  String get serviceSearchHint;

  /// No description provided for @serviceWeatherHint.
  ///
  /// In en, this message translates to:
  /// **'Current weather and forecasts for any place'**
  String get serviceWeatherHint;

  /// No description provided for @serviceFilterHint.
  ///
  /// In en, this message translates to:
  /// **'Search…'**
  String get serviceFilterHint;

  /// No description provided for @modelsTabAll.
  ///
  /// In en, this message translates to:
  /// **'All models'**
  String get modelsTabAll;

  /// No description provided for @connectionsAddAnother.
  ///
  /// In en, this message translates to:
  /// **'Add another'**
  String get connectionsAddAnother;

  /// No description provided for @connectionsSeeAll.
  ///
  /// In en, this message translates to:
  /// **'See all providers'**
  String get connectionsSeeAll;

  /// No description provided for @connectionsConnectNamed.
  ///
  /// In en, this message translates to:
  /// **'Connect {name}'**
  String connectionsConnectNamed(String name);

  /// No description provided for @connectionsNoneHere.
  ///
  /// In en, this message translates to:
  /// **'Nothing connected here yet.'**
  String get connectionsNoneHere;

  /// No description provided for @keyUseTitle.
  ///
  /// In en, this message translates to:
  /// **'What this key may use'**
  String get keyUseTitle;

  /// No description provided for @keyCostTitle.
  ///
  /// In en, this message translates to:
  /// **'What it may cost'**
  String get keyCostTitle;

  /// No description provided for @keyCostHint.
  ///
  /// In en, this message translates to:
  /// **'Counts for everything this key uses, not only models.'**
  String get keyCostHint;

  /// No description provided for @extShieldSummary.
  ///
  /// In en, this message translates to:
  /// **'Hides private data such as email addresses, card numbers and passwords before a request leaves your server.'**
  String get extShieldSummary;

  /// No description provided for @extCompressionSummary.
  ///
  /// In en, this message translates to:
  /// **'Makes prompts smaller before they are sent, so requests use fewer tokens.'**
  String get extCompressionSummary;

  /// No description provided for @extWeatherSummary.
  ///
  /// In en, this message translates to:
  /// **'Current weather and forecasts for your API keys and the Playground.'**
  String get extWeatherSummary;

  /// No description provided for @extWeatherConnect.
  ///
  /// In en, this message translates to:
  /// **'Weather services'**
  String get extWeatherConnect;

  /// No description provided for @extWeatherConnectHint.
  ///
  /// In en, this message translates to:
  /// **'Connect one to get answers. Open-Meteo needs no key.'**
  String get extWeatherConnectHint;

  /// No description provided for @extBenchmarksSummary.
  ///
  /// In en, this message translates to:
  /// **'Measured model performance, with two models side by side.'**
  String get extBenchmarksSummary;

  /// No description provided for @extBenchmarksOpen.
  ///
  /// In en, this message translates to:
  /// **'Open Benchmarks'**
  String get extBenchmarksOpen;

  /// No description provided for @extPrivacyFilterSummary.
  ///
  /// In en, this message translates to:
  /// **'Finds names, addresses and account numbers on this server, so the privacy shield can hide them too.'**
  String get extPrivacyFilterSummary;

  /// No description provided for @extPrivacyFilterUse.
  ///
  /// In en, this message translates to:
  /// **'Used by the privacy shield'**
  String get extPrivacyFilterUse;

  /// No description provided for @extPrivacyFilterUseHint.
  ///
  /// In en, this message translates to:
  /// **'Turn on AI detection there.'**
  String get extPrivacyFilterUseHint;

  /// No description provided for @extSandboxesSummary.
  ///
  /// In en, this message translates to:
  /// **'Route isolated cloud sandboxes across your providers over HTTP and MCP with Smart Auto-Stop.'**
  String get extSandboxesSummary;

  /// No description provided for @extSandboxesOpen.
  ///
  /// In en, this message translates to:
  /// **'Open Sandboxes'**
  String get extSandboxesOpen;

  /// No description provided for @extSandboxesRunning.
  ///
  /// In en, this message translates to:
  /// **'{count} running'**
  String extSandboxesRunning(String count);

  /// No description provided for @capSandbox.
  ///
  /// In en, this message translates to:
  /// **'Sandboxes'**
  String get capSandbox;

  /// No description provided for @capSandboxHint.
  ///
  /// In en, this message translates to:
  /// **'Start a cloud sandbox as one of your keys, run shell commands and inspect files.'**
  String get capSandboxHint;

  /// No description provided for @pgSandboxStart.
  ///
  /// In en, this message translates to:
  /// **'Start sandbox'**
  String get pgSandboxStart;

  /// No description provided for @pgSandboxStarting.
  ///
  /// In en, this message translates to:
  /// **'Starting…'**
  String get pgSandboxStarting;

  /// No description provided for @pgSandboxProviderAuto.
  ///
  /// In en, this message translates to:
  /// **'Auto (best allowance)'**
  String get pgSandboxProviderAuto;

  /// No description provided for @pgSandboxNoAccessTitle.
  ///
  /// In en, this message translates to:
  /// **'This key cannot use sandboxes'**
  String get pgSandboxNoAccessTitle;

  /// No description provided for @pgSandboxNoAccessMessage.
  ///
  /// In en, this message translates to:
  /// **'Turn on Sandboxes for this key under API keys, or pick another key above.'**
  String get pgSandboxNoAccessMessage;

  /// No description provided for @pgSandboxCommandHint.
  ///
  /// In en, this message translates to:
  /// **'Run a shell command (e.g. uname -a)…'**
  String get pgSandboxCommandHint;

  /// No description provided for @pgSandboxRun.
  ///
  /// In en, this message translates to:
  /// **'Run'**
  String get pgSandboxRun;

  /// No description provided for @pgSandboxTerminal.
  ///
  /// In en, this message translates to:
  /// **'Terminal'**
  String get pgSandboxTerminal;

  /// No description provided for @pgSandboxFiles.
  ///
  /// In en, this message translates to:
  /// **'Files'**
  String get pgSandboxFiles;

  /// No description provided for @pgSandboxFilePath.
  ///
  /// In en, this message translates to:
  /// **'File path'**
  String get pgSandboxFilePath;

  /// No description provided for @pgSandboxFileContent.
  ///
  /// In en, this message translates to:
  /// **'File contents'**
  String get pgSandboxFileContent;

  /// No description provided for @pgSandboxRead.
  ///
  /// In en, this message translates to:
  /// **'Read'**
  String get pgSandboxRead;

  /// No description provided for @pgSandboxWrite.
  ///
  /// In en, this message translates to:
  /// **'Write'**
  String get pgSandboxWrite;

  /// No description provided for @pgSandboxFileWritten.
  ///
  /// In en, this message translates to:
  /// **'Saved {path}'**
  String pgSandboxFileWritten(String path);

  /// No description provided for @pgSandboxEmptyOutput.
  ///
  /// In en, this message translates to:
  /// **'(no output)'**
  String get pgSandboxEmptyOutput;

  /// No description provided for @pgSandboxStarted.
  ///
  /// In en, this message translates to:
  /// **'Sandbox ready on {provider}'**
  String pgSandboxStarted(String provider);

  /// No description provided for @pgSandboxClear.
  ///
  /// In en, this message translates to:
  /// **'Clear'**
  String get pgSandboxClear;
}

class _AppL10nDelegate extends LocalizationsDelegate<AppL10n> {
  const _AppL10nDelegate();

  @override
  Future<AppL10n> load(Locale locale) {
    return SynchronousFuture<AppL10n>(lookupAppL10n(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['de', 'en'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppL10nDelegate old) => false;
}

AppL10n lookupAppL10n(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'de':
      return AppL10nDe();
    case 'en':
      return AppL10nEn();
  }

  throw FlutterError(
    'AppL10n.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
