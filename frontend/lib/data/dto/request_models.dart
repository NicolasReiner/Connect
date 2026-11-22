import 'account_models.dart';
import 'json_helpers.dart';

class RequestSummary {
  const RequestSummary({
    required this.id,
    required this.status,
    required this.text,
    required this.createdAt,
    this.expiresAt,
  });

  factory RequestSummary.fromJson(Map<String, dynamic> json) => RequestSummary(
    id: jsonString(json['id']),
    status: jsonString(json['status']),
    text: jsonString(json['text']),
    createdAt: jsonDate(json['created_at']),
    expiresAt: jsonDateOrNull(json['expires_at']),
  );

  final String id;
  final String status;
  final String text;
  final DateTime createdAt;
  final DateTime? expiresAt;
}

class RequestDetail {
  const RequestDetail({
    required this.id,
    required this.status,
    required this.text,
    required this.matchedSkills,
    required this.createdAt,
    required this.attempts,
    this.mutualContact,
    this.target,
    this.introStatus,
    this.chatId,
    this.expiresAt,
    this.clarification,
  });

  factory RequestDetail.fromJson(Map<String, dynamic> json) => RequestDetail(
    id: jsonString(json['id']),
    status: jsonString(json['status']),
    text: jsonString(json['text']),
    matchedSkills: jsonStrings(json['matched_skills']),
    clarification: jsonStringOrNull(json['clarification']),
    mutualContact: json['mutual_contact'] is Map
        ? Person.fromJson(jsonMap(json['mutual_contact']))
        : null,
    target: json['target'] is Map
        ? Person.fromJson(jsonMap(json['target']))
        : null,
    introStatus: jsonStringOrNull(json['intro_status']),
    chatId: jsonStringOrNull(json['chat_id']),
    expiresAt: jsonDateOrNull(json['expires_at']),
    createdAt: jsonDate(json['created_at']),
    attempts: jsonInt(json['attempts']),
  );

  final String id;
  final String status;
  final String text;
  final List<String> matchedSkills;
  final String? clarification;
  final Person? mutualContact;
  final Person? target;
  final String? introStatus;
  final String? chatId;
  final DateTime? expiresAt;
  final DateTime createdAt;
  final int attempts;

  bool get isOpen => const {
    'SUBMITTED',
    'MATCHING',
    'WAITING_FOR_INTRO',
    'CHAT_ACTIVE',
  }.contains(status);

  bool get isWaitingForIntro => status == 'WAITING_FOR_INTRO';

  bool get isChatActive => status == 'CHAT_ACTIVE';

  bool get isRematchable =>
      const {'NO_MATCH', 'INTRO_DECLINED', 'EXPIRED'}.contains(status);

  bool get targetVisible => target != null;

  bool get canChat => chatId != null && isChatActive;
}

class IntroInboxItem {
  const IntroInboxItem({
    required this.id,
    required this.status,
    required this.requesterName,
    required this.targetName,
    required this.requestText,
    required this.createdAt,
    required this.expiresAt,
  });

  factory IntroInboxItem.fromJson(Map<String, dynamic> json) => IntroInboxItem(
    id: jsonString(json['id']),
    status: jsonString(json['status']),
    requesterName: jsonString(json['requester_name']),
    targetName: jsonString(json['target_name']),
    requestText: jsonString(json['request_text']),
    createdAt: jsonDate(json['created_at']),
    expiresAt: jsonDate(json['expires_at']),
  );

  final String id;
  final String status;
  final String requesterName;
  final String targetName;
  final String requestText;
  final DateTime createdAt;
  final DateTime expiresAt;

  bool get isPending => status == 'PENDING';
}

class IntroDetail {
  const IntroDetail({
    required this.id,
    required this.status,
    required this.requestId,
    required this.requestText,
    required this.matchedSkills,
    required this.expiresAt,
    required this.createdAt,
    this.requester,
    this.target,
    this.contact,
    this.reasons = const [],
    this.declineReason,
    this.chatId,
    this.decidedAt,
  });

  factory IntroDetail.fromJson(Map<String, dynamic> json) {
    final request = jsonMap(json['request']);
    return IntroDetail(
      id: jsonString(json['id']),
      status: jsonString(json['status']),
      requestId: jsonString(request['id']),
      requestText: jsonString(request['text']),
      matchedSkills: jsonStrings(request['matched_skills']),
      requester: json['requester'] is Map
          ? Person.fromJson(jsonMap(json['requester']))
          : null,
      target: json['target'] is Map
          ? Person.fromJson(jsonMap(json['target']))
          : null,
      contact: json['contact'] is Map
          ? Person.fromJson(jsonMap(json['contact']))
          : null,
      reasons: jsonStrings(json['reasons']),
      declineReason: jsonStringOrNull(json['decline_reason']),
      chatId: jsonStringOrNull(json['chat_id']),
      expiresAt: jsonDate(json['expires_at']),
      decidedAt: jsonDateOrNull(json['decided_at']),
      createdAt: jsonDate(json['created_at']),
    );
  }

  final String id;
  final String status;
  final String requestId;
  final String requestText;
  final List<String> matchedSkills;
  final Person? requester;
  final Person? target;
  final Person? contact;
  final List<String> reasons;
  final String? declineReason;
  final String? chatId;
  final DateTime expiresAt;
  final DateTime? decidedAt;
  final DateTime createdAt;

  bool get isPending => status == 'PENDING';

  bool get isApproved => status == 'APPROVED';
}

class IntroDecision {
  const IntroDecision({
    required this.id,
    required this.status,
    required this.alreadyDecided,
    this.chatId,
    this.decidedAt,
  });

  factory IntroDecision.fromJson(Map<String, dynamic> json) => IntroDecision(
    id: jsonString(json['id']),
    status: jsonString(json['status']),
    alreadyDecided: jsonBool(json['already_decided']),
    chatId: jsonStringOrNull(json['chat_id']),
    decidedAt: jsonDateOrNull(json['decided_at']),
  );

  final String id;
  final String status;
  final bool alreadyDecided;
  final String? chatId;
  final DateTime? decidedAt;
}
