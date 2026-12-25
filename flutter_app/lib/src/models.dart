// Typed views over the NeoRouter management API payloads.

double? _double(Object? value) => value is num ? value.toDouble() : null;
int? _int(Object? value) => value is num ? value.toInt() : null;
bool? _bool(Object? value) => value is bool ? value : null;
List<String> _strings(Object? value) => value is List ? value.map((item) => '$item').toList() : const <String>[];
Map<String, dynamic> _map(Object? value) => value is Map ? Map<String, dynamic>.from(value) : <String, dynamic>{};

class AppUser {
  AppUser(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get username => raw['username'] as String;
  String get email => raw['email'] as String? ?? '';
  /// False while the address waits for its confirmation link.
  bool get emailVerified => raw['emailVerified'] != false;
  String get displayName => raw['displayName'] as String? ?? username;
  bool get isAdmin => raw['role'] == 'admin';
  bool get disabled => raw['disabled'] == true;
  bool get mustChangePassword => raw['mustChangePassword'] == true;
  String get role => raw['role'] as String? ?? 'user';

  /// Admin list only: the owner whose team this account is in.
  TeamUser? get teamOwner => TeamUser.from(raw['teamOwner']);
}

/// Another account as teammates see it: name only, nothing private.
class TeamUser {
  TeamUser(this.raw);
  final Map<String, dynamic> raw;

  static TeamUser? from(Object? value) => value is Map ? TeamUser(Map<String, dynamic>.from(value)) : null;

  String get id => raw['id'] as String;
  String get username => raw['username'] as String;
  String get displayName => raw['displayName'] as String? ?? username;
}

class TeamMember {
  TeamMember(this.raw);
  final Map<String, dynamic> raw;

  TeamUser get user => TeamUser(_map(raw['user']));
  List<String> get permissions => _strings(raw['permissions']);
  String? get joinedAt => raw['joinedAt'] as String?;
}

class TeamInvite {
  TeamInvite(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get label => raw['label'] as String? ?? '';
  List<String> get permissions => _strings(raw['permissions']);
  bool get singleUse => raw['singleUse'] == true;
  int get useCount => _int(raw['useCount']) ?? 0;
  String? get expiresAt => raw['expiresAt'] as String?;
  String get status => raw['status'] as String? ?? 'active';
  bool get active => status == 'active';
}

/// The Team page in one payload: whose team this account is in, its own
/// members and links, and the permission catalog.
class TeamSummary {
  TeamSummary(this.raw);
  final Map<String, dynamic> raw;

  Map<String, dynamic>? get _memberOf => raw['memberOf'] is Map ? _map(raw['memberOf']) : null;
  TeamUser? get owner => TeamUser.from(_memberOf?['owner']);
  List<String> get grantedToMe => _strings(_memberOf?['permissions']);
  List<TeamMember> get members => (raw['members'] as List? ?? const <Object>[]).map((item) => TeamMember(_map(item))).toList();
  List<TeamInvite> get invites => (raw['invites'] as List? ?? const <Object>[]).map((item) => TeamInvite(_map(item))).toList();
  List<String> get permissions => _strings(raw['permissions']);
  Map<String, List<String>> get presets => _map(raw['presets']).map((key, value) => MapEntry(key, _strings(value)));
}

class ProviderField {
  ProviderField(this.raw);
  final Map<String, dynamic> raw;

  String get key => raw['key'] as String;
  String get label => raw['label'] as String;
  bool get required => raw['required'] != false;
  String? get placeholder => raw['placeholder'] as String?;
}

class ProviderDefinition {
  ProviderDefinition(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get label => raw['label'] as String;
  String get description => raw['description'] as String? ?? '';
  String get category => raw['category'] as String;
  String? get website => raw['website'] as String?;
  String? get keyUrl => raw['keyUrl'] as String?;
  String get baseUrl => raw['baseUrl'] as String? ?? '';
  bool get editableBaseUrl => raw['editableBaseUrl'] == true;
  bool get keyOptional => raw['keyOptional'] == true;
  // How the connection is made when it is not an API key (e.g. codex_device).
  String? get connect => raw['connect'] as String?;
  List<ProviderField> get fields => (raw['fields'] as List? ?? const <Object>[]).map((item) => ProviderField(_map(item))).toList();
  Map<String, dynamic> get billing => _map(raw['billing']);
  String get defaultBillingMode => billing['defaultMode'] as String? ?? 'paid';
  bool get freeTierAvailable => billing['freeTierAvailable'] == true;
  bool get hasAlwaysFreeModels => billing['hasAlwaysFreeModels'] == true;
  /// Only some models are free (a partial free tier or ":free" models).
  bool get freeTierPartial => billing['freeTierPartial'] == true;
  bool get planAvailable => billing['planAvailable'] == true;
  String? get planNote => billing['planNote'] as String?;
  String get billingNote => billing['note'] as String? ?? '';
  String? get billingSource => billing['source'] as String?;
  String? get billingCheckedAt => billing['checkedAt'] as String?;
  Map<String, dynamic> get sandbox => _map(raw['sandbox']);
  String get sandboxEngine => sandbox['engine'] as String? ?? '';
  String get sandboxIsolation => sandbox['isolation'] as String? ?? '';
  String get sandboxPeriod => sandbox['period'] as String? ?? '';
  bool get sandboxCardRequired => sandbox['cardRequired'] == true;

  /// How using it is paid for, in one word: free, free_models, plan or payg.
  String get costKind {
    if (category == 'plan') return 'plan';
    if (freeTierAvailable && !freeTierPartial) return 'free';
    if (freeTierAvailable || hasAlwaysFreeModels) return 'free_models';
    return 'payg';
  }
}

class ProviderAccount {
  ProviderAccount(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get definitionId => raw['definitionId'] as String;
  String get providerLabel => raw['providerLabel'] as String? ?? definitionId;
  /// Accounts with the same key are one provider (two Groq keys: one Groq).
  String get providerKey => raw['providerKey'] as String? ?? definitionId;
  String get providerName => raw['providerName'] as String? ?? providerLabel;
  String? get category => raw['category'] as String?;
  String get slug => raw['slug'] as String;
  String get label => raw['label'] as String;
  String? get baseUrl => raw['baseUrl'] as String?;
  String? get keyPreview => raw['keyPreview'] as String?;
  String get billingMode => raw['billingMode'] as String;
  String get billingState => raw['billingState'] as String? ?? 'unknown';
  String? get billingMessage => raw['billingMessage'] as String?;
  bool get billingVerifiable => raw['billingVerifiable'] == true;
  /// The person's call for all its models: auto, free or paid.
  String get classification => raw['classification'] as String? ?? 'auto';
  bool get enabled => raw['enabled'] == true;
  String get status => raw['status'] as String? ?? 'unknown';
  String? get statusMessage => raw['statusMessage'] as String?;
  String? get lastValidatedAt => raw['lastValidatedAt'] as String?;
  String? get lastSyncedAt => raw['lastSyncedAt'] as String?;
  int get modelCount => _int(_map(raw['models'])['total']) ?? 0;
  int get freeModelCount => _int(_map(raw['models'])['free']) ?? 0;
  /// The pools its free models are shared in.
  List<String> get sharedInPools => _strings(raw['sharedInPools']);
  /// Whether this connection's service category allows pool sharing.
  bool get poolShareable => raw['poolShareable'] != false;
  /// "Free models only" can be chosen (the provider or its listing has free models).
  bool get freeAvailable => raw['freeAvailable'] == true;
  bool get freeTierAll => raw['freeTierAll'] == true;
  int get enabledModelCount => _int(_map(raw['models'])['enabled']) ?? 0;
  TeamUser? get createdBy => TeamUser.from(raw['createdBy']);
  PrivacyScoreInfo? get privacy => PrivacyScoreInfo.from(raw['privacy']);
  String get privacyModel => (_map(raw['options'])['privacyModel'] as String?) ?? '';
}

class PrivacyScoreInfo {
  PrivacyScoreInfo(this.raw);
  final Map<String, dynamic> raw;

  static PrivacyScoreInfo? from(Object? value) => value is Map ? PrivacyScoreInfo(Map<String, dynamic>.from(value)) : null;

  int? get score => _int(raw['score']);
  int get effectiveScore => score ?? 0;
  String get source => raw['source'] as String? ?? 'unknown';
  Map<String, dynamic> get gates => _map(raw['gates']);
  bool get local => gates['local'] == true;
  bool get perModel => gates['perModel'] == true || source == 'per_model';
  bool? get noTraining => _bool(gates['noTraining']);
  String get retention => gates['retention'] as String? ?? 'unknown';
  int? get retentionDays => _int(gates['retentionDays']);
  bool get directProvider => gates['directProvider'] == true;
  List<String> get compliance => _strings(gates['compliance']);
  String? get jurisdiction => gates['jurisdiction'] as String?;
  bool get freeTierApplied => gates['freeTierApplied'] == true;
  String? get policyUrl => gates['policyUrl'] as String?;
  String? get notes => gates['notes'] as String?;
}

class CatalogModel {
  CatalogModel(this.raw);
  final Map<String, dynamic> raw;

  int get ref => _int(raw['ref'])!;
  String get id => raw['id'] as String;
  String get modelId => raw['modelId'] as String;
  String get name => raw['name'] as String? ?? modelId;
  String get providerSlug => raw['providerSlug'] as String;
  /// The model itself, whichever provider serves it ("beam" on Kilo and Ollama).
  String get canonicalId => raw['canonicalId'] as String? ?? modelId;
  /// The provider, whichever of its accounts serves this copy.
  String get providerKey => raw['providerKey'] as String? ?? providerSlug;
  String get providerName => raw['providerName'] as String? ?? providerSlug;
  /// Live models: the WebSocket protocols that reach them.
  List<String> get liveProtocols => _strings(raw['liveProtocols']);
  String get definitionId => raw['definitionId'] as String;
  String get accountId => raw['accountId'] as String;
  /// Offered by a pool partner (providerName is the partner).
  bool get fromPool => definitionId == 'neorouter_peer';
  bool get enabled => raw['enabled'] == true;
  bool get isFree => raw['isFree'] == true;
  bool get isPlan => raw['isPlan'] == true;
  String? get freeReason => raw['freeReason'] as String?;
  int? get contextWindow => _int(raw['contextWindow']);
  bool? get tools => _bool(raw['tools']);
  bool? get vision => _bool(raw['vision']);
  bool? get reasoning => _bool(raw['reasoning']);
  double? get priceIn => _double(raw['priceIn']);
  double? get priceOut => _double(raw['priceOut']);
  String get capability => raw['capability'] as String? ?? 'chat';

  /// Media models: USD per image, second (video), minute (audio in) or
  /// million characters (speech).
  String? get priceUnit => raw['priceUnit'] as String?;
  double? get unitPrice => _double(raw['unitPrice']);
  String? get priceSource => raw['priceSource'] as String?;
  double? get intelligence => _double(raw['intelligence']);
  String? get intelligenceSource => raw['intelligenceSource'] as String?;
  int? get privacyScore => _int(raw['privacyScore']);
  PrivacyScoreInfo? get privacy => PrivacyScoreInfo.from(raw['privacy']);
  double get reliability => _double(raw['reliability']) ?? 0;
  double get speedScore => _double(raw['speedScore']) ?? 0;
  double get costScore => _double(raw['costScore']) ?? 0;
  Map<String, dynamic> get stats => _map(raw['stats']);
  Map<String, dynamic> get availability => _map(raw['availability']);
  Map<String, dynamic> get overrides => _map(raw['overrides']);
  bool get available => availability['available'] != false;
  String? get unavailableReason => availability['reason'] as String?;
  int? get unavailableUntil => _int(availability['until']);
  double get penalty => _double(stats['penalty']) ?? 0;
  double? get latencyMs => _double(stats['latencyMs']);
  double? get ttftMs => _double(stats['ttftMs']);
  double? get tps => _double(stats['tps']);
  int get samples => _int(stats['samples']) ?? 0;
  String? get lastError => stats['lastError'] as String?;
}

class RouterKey {
  RouterKey(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get name => raw['name'] as String;
  String get prefix => raw['prefix'] as String;
  String get mode => raw['mode'] as String;
  bool get allowFree => raw['allowFree'] != false;
  bool get allowPlan => raw['allowPlan'] != false;
  bool get allowPaid => raw['allowPaid'] == true || (raw['allowPaid'] == null && mode != 'free_only');
  double? get budgetUsd => _double(raw['budgetUsd']);
  String get budgetPeriod => raw['budgetPeriod'] as String? ?? 'total';
  double get spentUsd => _double(raw['spentUsd']) ?? 0;
  double? get remainingUsd => _double(raw['remainingUsd']);
  String? get periodResetsAt => raw['periodResetsAt'] as String?;
  // Budget pacing: ahead, on_track, tight or over (none for one-time budgets).
  String? get paceState => (raw['pacing'] as Map?)?['state'] as String?;
  double? get paceForecast => _double((raw['pacing'] as Map?)?['forecast']);
  int? get rpmLimit => _int(raw['rpmLimit']);
  int? get concurrentLimit => _int(raw['concurrentLimit']);
  // Who goes first when models are busy: high, normal or low.
  String get priority => raw['priority'] as String? ?? 'normal';
  int? get tokenLimit => _int(raw['tokenLimit']);
  double? get maxPricePerMillion => _double(raw['maxPricePerMillion']);
  int? get minPrivacyScore => _int(raw['minPrivacyScore']);
  /// Whether the key may also use pool partners' free models.
  bool get usesPool => raw['poolAccess'] == 'pool';
  String get tokenPeriod => raw['tokenPeriod'] as String? ?? 'monthly';
  int? get tokensUsed => _int(raw['tokensUsed']);
  String? get tokenResetsAt => raw['tokenResetsAt'] as String?;
  List<String> get allowedModels => _strings(raw['allowedModels']);
  String get profile => raw['profile'] as String? ?? 'balanced';
  String? get expiresAt => raw['expiresAt'] as String?;
  bool get expired => raw['expired'] == true || (expiresAt != null && !(DateTime.tryParse(expiresAt!)?.isAfter(DateTime.now()) ?? true));
  bool get revoked => raw['revoked'] == true;
  String? get lastUsedAt => raw['lastUsedAt'] as String?;
  TeamUser? get createdBy => TeamUser.from(raw['createdBy']);
  // Set when an app received the key through "Connect with NeoRouter".
  String? get appName => (raw['app'] as Map?)?['name'] as String?;
  String? get appOrigin => (raw['app'] as Map?)?['origin'] as String?;
  bool get isConnectedApp => appName != null;
  /// Which mailboxes the key may use and how; null when it has no email access.
  MailAccess? get mailAccess => MailAccess.from(raw['mailAccess']);
  /// Whether the key may start and use cloud sandboxes.
  bool get allowSandboxes => raw['allowSandboxes'] == true;
  /// Per-service access and billing tier rules (llm, media, search, weather, sandbox).
  Map<String, ServiceTierAccess>? get serviceAccess {
    final value = raw['serviceAccess'];
    if (value is! Map || value.isEmpty) return null;
    return <String, ServiceTierAccess>{
      for (final entry in value.entries)
        if (entry.value is Map) '${entry.key}': ServiceTierAccess.fromMap(Map<String, dynamic>.from(entry.value as Map)),
    };
  }
}

/// Access and billing tiers for one NeoRouter service group on a router key.
class ServiceTierAccess {
  const ServiceTierAccess({
    required this.enabled,
    this.allowFree = true,
    this.allowPlan = true,
    this.allowPaid = false,
  });

  final bool enabled;
  final bool allowFree;
  final bool allowPlan;
  final bool allowPaid;

  factory ServiceTierAccess.fromMap(Map<String, dynamic> map) => ServiceTierAccess(
    enabled: map['enabled'] == true,
    allowFree: map['allowFree'] == true,
    allowPlan: map['allowPlan'] == true,
    allowPaid: map['allowPaid'] == true,
  );

  ServiceTierAccess copyWith({bool? enabled, bool? allowFree, bool? allowPlan, bool? allowPaid}) => ServiceTierAccess(
    enabled: enabled ?? this.enabled,
    allowFree: allowFree ?? this.allowFree,
    allowPlan: allowPlan ?? this.allowPlan,
    allowPaid: allowPaid ?? this.allowPaid,
  );

  Map<String, Object> toJson() => <String, Object>{
    'enabled': enabled,
    'allowFree': allowFree,
    'allowPlan': allowPlan,
    'allowPaid': allowPaid,
  };
}

/// An app asking for a key ("Connect with NeoRouter").
class ConnectRequest {
  ConnectRequest(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get name => raw['name'] as String;
  bool get isDevice => raw['kind'] == 'device';
  String? get host => (raw['redirect'] as Map?)?['host'] as String?;
  bool get secure => (raw['redirect'] as Map?)?['secure'] != false;
  List<String> get scopes => _strings(raw['scopes']);
}

class RoutingWeights {
  RoutingWeights({required this.intelligence, required this.speed, required this.reliability, required this.cost});

  factory RoutingWeights.fromJson(Map<String, dynamic> raw) => RoutingWeights(
    intelligence: _double(raw['intelligence']) ?? 0,
    speed: _double(raw['speed']) ?? 0,
    reliability: _double(raw['reliability']) ?? 0,
    cost: _double(raw['cost']) ?? 0,
  );

  double intelligence;
  double speed;
  double reliability;
  double cost;

  Map<String, double> toJson() => <String, double>{'intelligence': intelligence, 'speed': speed, 'reliability': reliability, 'cost': cost};

  RoutingWeights copy() => RoutingWeights(intelligence: intelligence, speed: speed, reliability: reliability, cost: cost);
}

class RoutingProfile {
  RoutingProfile(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get name => raw['name'] as String;
  bool get preset => raw['preset'] == true;
  /// The readable name used in model ids ("auto:paid-first").
  String get slug => raw['slug'] as String? ?? id;
  RoutingWeights get weights => RoutingWeights.fromJson(_map(raw['weights']));
  Map<String, dynamic> get constraints => _map(raw['constraints']);
  TeamUser? get createdBy => TeamUser.from(raw['createdBy']);
}

class RequestLog {
  RequestLog(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  DateTime get createdAt => DateTime.fromMillisecondsSinceEpoch(_int(raw['createdAt']) ?? 0);
  String? get keyName => raw['keyName'] as String?;
  String get apiFormat => raw['apiFormat'] as String? ?? '';
  String get requestedModel => raw['requestedModel'] as String? ?? '';
  String? get model => raw['model'] as String?;
  String get capability => raw['capability'] as String? ?? 'chat';
  /// The kind of task routing recognised (chat only).
  String? get task => raw['task'] as String?;
  bool get success => raw['status'] == 'success';
  int? get httpStatus => _int(raw['httpStatus']);
  String? get errorCode => raw['errorCode'] as String?;
  String? get errorMessage => raw['errorMessage'] as String?;
  String? get routingGroup => raw['routingGroup'] as String?;
  int get cachedInputTokens => _int(raw['cachedInputTokens']) ?? 0;
  int get inputTokens => _int(raw['inputTokens']) ?? 0;
  int get outputTokens => _int(raw['outputTokens']) ?? 0;
  double get costUsd => _double(raw['costUsd']) ?? 0;
  bool get isFree => raw['isFree'] == true;
  int? get latencyMs => _int(raw['latencyMs']);
  int? get ttftMs => _int(raw['ttftMs']);
  int get attempts => _int(raw['attempts']) ?? 1;
  /// How long the request waited for a model to free up first.
  int get queuedMs => _int(raw['queuedMs']) ?? 0;
  bool get stream => raw['stream'] == true;
  List<Map<String, dynamic>> get trail => (raw['trail'] as List? ?? const <Object>[]).map(_map).toList();
  /// Why the request stayed off the pool (very sensitive content), or null.
  String? get keptPrivate => raw['keptPrivate'] as String?;
}

/// Give and take with one partner (requests and tokens).
class PoolTraffic {
  PoolTraffic(this.raw);
  final Map<String, dynamic> raw;

  int get givenRequests => _int(_map(raw['given'])['requests']) ?? 0;
  int get takenRequests => _int(_map(raw['taken'])['requests']) ?? 0;
  int get givenTokens => _int(_map(raw['given'])['tokens']) ?? 0;
  int get takenTokens => _int(_map(raw['taken'])['tokens']) ?? 0;
}

class PoolPartner {
  PoolPartner(this.raw);
  final Map<String, dynamic> raw;

  String get memberId => raw['memberId'] as String;
  String get name => raw['name'] as String? ?? '';
  bool get isHost => raw['isHost'] == true;
  String? get linkId => raw['linkId'] as String?;
  /// connecting, online, offline or paused.
  String get state => raw['state'] as String? ?? 'connecting';
  String? get problem => raw['problem'] as String?;
  /// Reached through the pool's host (it has no public address); relayDown: not connected to the host now.
  bool get viaHost => raw['viaHost'] == true;
  bool get relayDown => raw['relayDown'] == true;
  int get models => _int(raw['models']) ?? 0;
  /// new, balanced, giving_more or taking_more.
  String get balance => _map(raw['balance'])['state'] as String? ?? 'new';
  PoolTraffic get week => PoolTraffic(_map(_map(raw['balance'])['week']));
  PoolTraffic get today => PoolTraffic(_map(raw['today']));
  /// What this partner may use of ours today (automatic unless fixed).
  int get capRequests => _int(_map(raw['caps'])['requestsPerDay']) ?? 0;
  int get capTokens => _int(_map(raw['caps'])['tokensPerDay']) ?? 0;
  int get capConcurrent => _int(_map(raw['caps'])['concurrent']) ?? 0;
}

class ShareableAccount {
  ShareableAccount(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get label => raw['label'] as String? ?? '';
  String get definitionId => raw['definitionId'] as String? ?? '';
  int get freeModels => _int(raw['freeModels']) ?? 0;
  /// Subscription and pay-as-you-go models: shared only at a level the owner picks.
  int get planModels => _int(raw['planModels']) ?? 0;
  int get paidModels => _int(raw['paidModels']) ?? 0;
  /// How many kinds (free, subscription, paid) it has models of.
  int get kinds => <int>[freeModels, planModels, paidModels].where((count) => count > 0).length;
  /// The provider reports a balance: partner use spends it instead of being billed.
  bool get hasBalance => raw['hasBalance'] == true;
}

/// The limits the owner fixed for a pool; null means automatic.
class PoolShare {
  PoolShare(this.raw);
  final Map<String, dynamic> raw;

  int? get requestsPerDay => _int(raw['requestsPerDay']);
  int? get tokensPerDay => _int(raw['tokensPerDay']);
  int? get concurrent => _int(raw['concurrent']);
  double? get reserve => _double(raw['reserve']);
}

/// One pool this person is in.
class PoolInfo {
  PoolInfo(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get name => raw['name'] as String? ?? '';
  bool get isHost => raw['isHost'] == true;
  bool get paused => raw['paused'] == true;
  String get selfName => raw['selfName'] as String? ?? '';
  /// Host: passes traffic for members without a public address. Member: our host offers that.
  bool get relayOffered => _map(raw['relay'])['offered'] == true;
  /// We take part through the host (no public address of our own), and whether that connection is up.
  bool get viaHost => _map(raw['relay'])['viaHost'] == true;
  bool get relayConnected => _map(raw['relay'])['connected'] == true;
  List<PoolPartner> get partners => (raw['partners'] as List? ?? const <Object>[]).map((item) => PoolPartner(_map(item))).toList();
  int get onlinePartners => partners.where((partner) => partner.state == 'online').length;
  List<String> get sharedAccountIds => _strings(raw['sharedAccountIds']);
  /// Which kinds of models (free, plan, paid) each shared connection gives this pool.
  Map<String, Set<String>> get shareKinds => _map(raw['shareKinds']).map((key, value) => MapEntry(key, _strings(value).toSet()));
  List<Map<String, dynamic>> get invites => (raw['invites'] as List? ?? const <Object>[]).map(_map).toList();
  PoolShare get share => PoolShare(_map(raw['share']));
}

/// All pools of a space, with what can be shared and the privacy setting.
class PoolsSummary {
  PoolsSummary(this.raw);
  final Map<String, dynamic> raw;

  List<PoolInfo> get pools => (raw['pools'] as List? ?? const <Object>[]).map((item) => PoolInfo(_map(item))).toList();
  bool get inPool => pools.isNotEmpty;
  PoolInfo? pool(String? id) => pools.where((item) => item.id == id).firstOrNull;
  /// The pool just created or joined, when the server says.
  String? get createdId => raw['poolId'] as String?;
  List<ShareableAccount> get shareable => (raw['shareable'] as List? ?? const <Object>[]).map((item) => ShareableAccount(_map(item))).toList();
  /// Connections with free models: what the ordinary sharing picker offers.
  List<ShareableAccount> get shareableFree => shareable.where((account) => account.freeModels > 0).toList();
  bool get keepSensitivePrivate => _map(raw['privacy'])['keepSensitivePrivate'] != false;
  int get maxPools => _int(raw['maxPools']) ?? 10;
}

/// Admin → Local models: this machine, what is installed and what could be.
class LocalModelsOverview {
  LocalModelsOverview(this.raw);
  final Map<String, dynamic> raw;

  Map<String, dynamic> get _system => _map(raw['system']);
  String get cpuName => '${_map(_system['cpu'])['name'] ?? ''}';
  int get cpuCores => _int(_map(_system['cpu'])['cores']) ?? 0;
  int get memoryMb => _int(_system['memoryMb']) ?? 0;
  bool get memoryLimited => _system['memoryLimited'] == true;
  /// Graphics a model can run on, or null (then it runs on the processor).
  ({String name, String type, int memoryMb})? get gpu {
    final gpu = _system['gpu'];
    if (gpu is! Map) return null;
    return (name: '${gpu['name']}', type: '${gpu['type']}', memoryMb: _int(gpu['memoryMb']) ?? 0);
  }

  int? get diskFreeMb => _int(_map(_system['disk'])['freeMb']);
  /// Taken by local models (and kept for the privacy filter while it is on).
  int get memoryUsedMb => _int(_map(raw['memory'])['usedMb']) ?? 0;
  /// What everything else uses on average; null until it has been measured.
  int? get memoryOthersMb => _int(_map(raw['memory'])['othersMb']);
  /// What models may use beside everything else.
  int get memoryRoomMb => _int(_map(raw['memory'])['roomMb']) ?? 0;
  /// The privacy filter: enabled, status (off · downloading · loading · ready · idle · error), progress, memoryMb.
  Map<String, dynamic> get privacyFilter => _map(raw['privacyFilter']);
  bool get _privacyFilterBusy => const <String>{'downloading', 'loading'}.contains(privacyFilter['status']);
  /// Text, safety and embedding models need llama.cpp, which runs on macOS and Linux.
  bool get textModelsSupported => _map(_map(raw['engines'])['llama_cpp'])['ok'] == true;
  bool get everyoneMayUse => raw['access'] == 'everyone';
  /// A first set for this machine, offered while nothing is installed.
  List<({String id, String name, int downloadMb})> get starter => ((raw['starter'] as List?) ?? const <Object>[])
      .map((item) => _map(item))
      .map((item) => (id: '${item['id']}', name: '${item['name']}', downloadMb: _int(item['downloadMb']) ?? 0))
      .toList();
  List<LocalModel> get installed => ((raw['installed'] as List?) ?? const <Object>[]).map((item) => LocalModel(_map(item))).toList();
  List<LocalCatalogModel> get catalog => ((raw['catalog'] as List?) ?? const <Object>[]).map((item) => LocalCatalogModel(_map(item))).toList();
  /// Something is changing (a download, a start): worth checking again soon.
  bool get busy => _privacyFilterBusy || installed.any((model) => model.busy);
}

/// Text in the dashboard's language, from a server value with en and de.
String localizedText(Object? value, String languageCode) {
  final map = _map(value);
  return '${map[languageCode] ?? map['en'] ?? ''}';
}

class LocalModel {
  LocalModel(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get name => raw['name'] as String? ?? id;
  String get kind => raw['kind'] as String? ?? 'chat';
  /// downloading · download_failed · stopped · starting · running · restarting · failed
  String get state => raw['state'] as String? ?? 'stopped';
  bool get enabled => raw['enabled'] == true;
  bool get busy => const <String>{'downloading', 'starting', 'restarting'}.contains(state);
  bool get installedFiles => state != 'downloading' && state != 'download_failed';
  String? get phase => _map(raw['progress'])['phase'] as String?;
  int get doneBytes => _int(_map(raw['progress'])['doneBytes']) ?? 0;
  int get totalBytes => _int(_map(raw['progress'])['totalBytes']) ?? 0;
  /// Download time left at the current speed, once it is known.
  int? get secondsLeft => _int(_map(raw['progress'])['secondsLeft']);
  String? get problemCode => _map(raw['problem'])['code'] as String?;
  String? get problemMessage => _map(raw['problem'])['message'] as String?;
  bool? get onGpu => raw['gpu'] as bool?;
  int? get memoryMb => _int(raw['memoryMb']);
  /// memoryMb is what it really used while running here (not an estimate).
  bool get memoryMeasured => raw['memoryMeasured'] == true;
}

class LocalCatalogModel {
  LocalCatalogModel(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get name => raw['name'] as String? ?? id;
  String get kind => raw['kind'] as String? ?? 'chat';
  Object? get summary => raw['summary'];
  bool get recommended => raw['recommended'] == true;
  bool get installed => raw['installed'] == true;
  /// great · good · slow · too_big · unsupported
  String get rating => raw['rating'] as String? ?? 'unsupported';
  bool get runs => rating != 'too_big' && rating != 'unsupported';
  bool get diskOk => raw['diskOk'] != false;
  int get downloadMb => _int(raw['downloadMb']) ?? 0;
  int get memoryMb => _int(raw['memoryMb']) ?? 0;
  /// memoryMb is what it really used while it ran here (not an estimate).
  bool get measured => raw['measured'] == true;
  String get license => raw['license'] as String? ?? '';
  /// 'many', or the two-letter languages it speaks.
  Object? get languages => raw['languages'];
  bool get vision => _map(raw['features'])['vision'] == true;
  bool get tools => _map(raw['features'])['tools'] == true;
}


/// A key's email access: every mailbox with one set of permissions ("all"),
/// or only the listed mailboxes ("selected").
class MailAccess {
  MailAccess({required this.mode, this.permissions = const <String>{}, this.mailboxes = const <String, Set<String>>{}});

  final String mode;
  final Set<String> permissions;
  final Map<String, Set<String>> mailboxes;

  static const List<String> allPermissions = <String>['read', 'send', 'organize', 'delete'];

  static MailAccess? from(Object? raw) {
    if (raw is! Map) return null;
    final mode = raw['mode'] as String?;
    if (mode != 'all' && mode != 'selected') return null;
    return MailAccess(
      mode: mode!,
      permissions: <String>{for (final item in (raw['permissions'] as List?) ?? const <Object>[]) '$item'},
      mailboxes: <String, Set<String>>{
        for (final item in ((raw['mailboxes'] as List?) ?? const <Object>[]).whereType<Map>())
          '${item['id']}': <String>{for (final p in (item['permissions'] as List?) ?? const <Object>[]) '$p'},
      },
    );
  }

  Map<String, Object> toJson() => mode == 'all'
      ? <String, Object>{'mode': mode, 'permissions': <String>[for (final p in allPermissions) if (permissions.contains(p)) p]}
      : <String, Object>{
          'mode': mode,
          'mailboxes': <Map<String, Object>>[
            for (final entry in mailboxes.entries)
              if (entry.value.isNotEmpty)
                <String, Object>{'id': entry.key, 'permissions': <String>[for (final p in allPermissions) if (entry.value.contains(p)) p]},
          ],
        };
}

/// A connected IMAP/SMTP mailbox. The password never comes back.
class Mailbox {
  Mailbox(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get name => raw['name'] as String? ?? emailAddress;
  String get emailAddress => raw['emailAddress'] as String? ?? '';
  String get displayName => raw['displayName'] as String? ?? '';
  String get preset => raw['preset'] as String? ?? 'custom';
  String get username => raw['username'] as String? ?? '';
  String get imapHost => raw['imapHost'] as String? ?? '';
  int get imapPort => (raw['imapPort'] as num?)?.toInt() ?? 993;
  String get imapSecurity => raw['imapSecurity'] as String? ?? 'tls';
  String get smtpHost => raw['smtpHost'] as String? ?? '';
  int get smtpPort => (raw['smtpPort'] as num?)?.toInt() ?? 465;
  String get smtpSecurity => raw['smtpSecurity'] as String? ?? 'tls';
  String? get smtpUsername => raw['smtpUsername'] as String?;
  String? get sentFolder => raw['sentFolder'] as String?;
  String? get trashFolder => raw['trashFolder'] as String?;
  String? get draftsFolder => raw['draftsFolder'] as String?;
  bool get enabled => raw['enabled'] != false;
  String? get lastCheckedAt => raw['lastCheckedAt'] as String?;
  String? get lastError => raw['lastError'] as String?;
}

/// An email provider whose server settings the setup fills in.
class MailPreset {
  MailPreset(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String;
  String get name => raw['name'] as String;
  String get imapHost => raw['imapHost'] as String? ?? '';
  int get imapPort => (raw['imapPort'] as num?)?.toInt() ?? 993;
  String get imapSecurity => raw['imapSecurity'] as String? ?? 'tls';
  String get smtpHost => raw['smtpHost'] as String? ?? '';
  int get smtpPort => (raw['smtpPort'] as num?)?.toInt() ?? 465;
  String get smtpSecurity => raw['smtpSecurity'] as String? ?? 'tls';
  List<String> get domains => <String>[for (final item in (raw['domains'] as List?) ?? const <Object>[]) '$item'];
  String? get appPasswordUrl => raw['appPasswordUrl'] as String?;
  bool get isCustom => id == 'custom';

  /// The preset an address's domain belongs to, or null.
  static MailPreset? forAddress(List<MailPreset> presets, String address) {
    final at = address.lastIndexOf('@');
    if (at < 0) return null;
    final domain = address.substring(at + 1).toLowerCase().trim();
    for (final preset in presets) {
      if (preset.domains.contains(domain)) return preset;
    }
    return null;
  }
}

/// Overview returned by GET /api/v1/sandboxes/overview.
class SandboxOverview {
  SandboxOverview(this.raw);
  final Map<String, dynamic> raw;

  SandboxNextProvider? get next => raw['next'] is Map ? SandboxNextProvider(Map<String, dynamic>.from(raw['next'] as Map)) : null;
  List<SandboxProviderStatus> get providers => <SandboxProviderStatus>[
    for (final item in (raw['providers'] as List?) ?? const <Object>[])
      if (item is Map) SandboxProviderStatus(Map<String, dynamic>.from(item)),
  ];
  List<SandboxInstanceInfo> get running => <SandboxInstanceInfo>[
    for (final item in (raw['running'] as List?) ?? const <Object>[])
      if (item is Map) SandboxInstanceInfo(Map<String, dynamic>.from(item)),
  ];
  SandboxRules get rules => SandboxRules(_map(raw['rules']));
  SandboxLearning get learning => SandboxLearning(_map(raw['learning']));
}

class SandboxNextProvider {
  SandboxNextProvider(this.raw);
  final Map<String, dynamic> raw;

  String get accountId => raw['accountId'] as String? ?? '';
  String get slug => raw['slug'] as String? ?? '';
  String get label => raw['label'] as String? ?? slug;
  String get providerLabel => raw['providerLabel'] as String? ?? label;
  bool get isFree => raw['isFree'] == true;
  String get period => raw['period'] as String? ?? '';
  String get reason => raw['reason'] as String? ?? '';
}

class SandboxAllowanceInfo {
  SandboxAllowanceInfo(this.raw);
  final Map<String, dynamic> raw;

  String get metric => raw['metric'] as String? ?? '';
  String get period => raw['period'] as String? ?? '';
  double get total => _double(raw['total']) ?? 0;
  double get used => _double(raw['used']) ?? 0;
  double get remaining => _double(raw['remaining']) ?? 0;
  double get remainingRatio => (_double(raw['remainingRatio']) ?? 0).clamp(0.0, 1.0);
  double get estimatedHours => _double(raw['estimatedHours']) ?? 0;
  int? get resetsAt => _int(raw['resetsAt']);
  bool get hardStop => raw['hardStop'] == true;
  bool get exhausted => raw['exhausted'] == true;
  double get hourlyCostUsd => _double(raw['hourlyCostUsd']) ?? 0;
  String? get note => raw['note'] as String?;
}

class SandboxProviderStatus {
  SandboxProviderStatus(this.raw);
  final Map<String, dynamic> raw;

  String get accountId => raw['accountId'] as String? ?? '';
  String get definitionId => raw['definitionId'] as String? ?? '';
  String get slug => raw['slug'] as String? ?? '';
  String get label => raw['label'] as String? ?? slug;
  String get providerLabel => raw['providerLabel'] as String? ?? label;
  String get billingMode => raw['billingMode'] as String? ?? 'free_tier';
  bool get isFree => raw['isFree'] == true;
  bool get enabled => raw['enabled'] == true;
  String get status => raw['status'] as String? ?? 'unknown';
  int get activeCount => _int(raw['activeCount']) ?? 0;
  int get maxConcurrent => _int(raw['maxConcurrent']) ?? 0;
  SandboxAllowanceInfo get allowance => SandboxAllowanceInfo(_map(raw['allowance']));
  bool get eligible => raw['eligible'] == true;
  String? get skipReason => raw['skipReason'] as String?;
}

class SandboxInstanceInfo {
  SandboxInstanceInfo(this.raw);
  final Map<String, dynamic> raw;

  String get id => raw['id'] as String? ?? '';
  String get status => raw['status'] as String? ?? '';
  String get provider => raw['provider'] as String? ?? '';
  String get providerLabel => raw['provider_label'] as String? ?? provider;
  String get keyName => raw['key_name'] as String? ?? '';
  String get image => raw['image'] as String? ?? '';
  double get vcpus => _double(raw['vcpus']) ?? 0;
  int get memoryMib => _int(raw['memory_mib']) ?? 0;
  int get idleTimeoutSeconds => _int(raw['idle_timeout_seconds']) ?? 600;
  int get createdAt => _int(raw['created_at']) ?? 0;
  int get lastActivityAt => _int(raw['last_activity_at']) ?? 0;
  int get idleExpiresAt => _int(raw['idle_expires_at']) ?? 0;
  bool get isFree => raw['is_free'] == true;
  int get commandCount => _int(raw['command_count']) ?? 0;
  String get autoStopMode => raw['autostop_mode'] as String? ?? 'smart';
  String get autoStopReason => raw['autostop_reason'] as String? ?? '';
  double get accruedVcpuHours => _double(raw['accrued_vcpu_hours']) ?? 0;
  double get accruedCostUsd => _double(raw['accrued_cost_usd']) ?? 0;
}

class SandboxRules {
  SandboxRules(this.raw);
  final Map<String, dynamic> raw;

  String get autoStopMode => raw['autoStopMode'] as String? ?? 'smart';
  bool get isSmart => autoStopMode != 'fixed';
  int get maxConcurrent => _int(raw['maxConcurrent']) ?? 3;
  int get idleTimeoutSec => _int(raw['idleTimeoutSec']) ?? 600;
  int get maxLifetimeSec => _int(raw['maxLifetimeSec']) ?? 7200;
}

class SandboxLearning {
  SandboxLearning(this.raw);
  final Map<String, dynamic> raw;

  String get mode => raw['mode'] as String? ?? 'smart';
  String get confidence => raw['confidence'] as String? ?? 'warming_up';
  int get totalSamples => _int(raw['totalSamples']) ?? 0;
  int get totalSessions => _int(raw['totalSessions']) ?? 0;
  int get learnedIdleSec => _int(raw['learnedIdleSec']) ?? 360;
  int get p95GapSec => _int(raw['p95GapSec']) ?? 0;
  double get avgCommandsPerSession => _double(raw['avgCommandsPerSession']) ?? 0;
  double get estimatedSavedVcpuHours => _double(raw['estimatedSavedVcpuHours']) ?? 0;
  int get profileCount => _int(raw['profileCount']) ?? 0;
  String get summary => raw['summary'] as String? ?? '';
}

