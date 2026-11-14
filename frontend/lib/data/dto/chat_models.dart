import 'deal_models.dart';
import 'json_helpers.dart';

class ChatParticipant {
  const ChatParticipant({
    required this.userId,
    required this.displayName,
    required this.role,
    required this.left,
    this.headline,
    this.avatarUrl,
  });

  factory ChatParticipant.fromJson(Map<String, dynamic> json) =>
      ChatParticipant(
        userId: jsonString(json['user_id']),
        displayName: jsonString(json['display_name']),
        headline: jsonStringOrNull(json['headline']),
        avatarUrl: jsonStringOrNull(json['avatar_url']),
        role: jsonString(json['role']),
        left: jsonBool(json['left']),
      );

  final String userId;
  final String displayName;
  final String? headline;
  final String? avatarUrl;
  final String role;
  final bool left;
}

class ChatSummary {
  const ChatSummary({
    required this.id,
    required this.status,
    required this.requestText,
    required this.participants,
    required this.lastMessage,
    required this.lastActivityAt,
    required this.unread,
  });

  factory ChatSummary.fromJson(Map<String, dynamic> json) => ChatSummary(
    id: jsonString(json['id']),
    status: jsonString(json['status']),
    requestText: jsonString(json['request_text']),
    participants: jsonList(json['participants'])
        .whereType<Map>()
        .map((item) => ChatParticipant.fromJson(item.cast<String, dynamic>()))
        .toList(growable: false),
    lastMessage: jsonString(json['last_message']),
    lastActivityAt: jsonDate(json['last_activity_at']),
    unread: jsonInt(json['unread']),
  );

  final String id;
  final String status;
  final String requestText;
  final List<ChatParticipant> participants;
  final String lastMessage;
  final DateTime lastActivityAt;
  final int unread;

  bool get isActive => status == 'active';
}

class ChatDetail {
  const ChatDetail({
    required this.id,
    required this.status,
    required this.requestText,
    required this.participants,
    required this.createdAt,
    required this.lastActivityAt,
    this.closedAt,
    this.deal,
  });

  factory ChatDetail.fromJson(Map<String, dynamic> json) => ChatDetail(
    id: jsonString(json['id']),
    status: jsonString(json['status']),
    requestText: jsonString(json['request_text']),
    participants: jsonList(json['participants'])
        .whereType<Map>()
        .map((item) => ChatParticipant.fromJson(item.cast<String, dynamic>()))
        .toList(growable: false),
    createdAt: jsonDate(json['created_at']),
    closedAt: jsonDateOrNull(json['closed_at']),
    lastActivityAt: jsonDate(json['last_activity_at']),
    deal: json['deal'] is Map
        ? Deal.fromJson((json['deal'] as Map).cast<String, dynamic>())
        : null,
  );

  final String id;
  final String status;
  final String requestText;
  final List<ChatParticipant> participants;
  final DateTime createdAt;
  final DateTime? closedAt;
  final DateTime lastActivityAt;

  /// The chat's most recent offer or deal, if any.
  final Deal? deal;

  bool get isActive => status == 'active';

  /// The role ('requester' or 'target') of [userId], if still a member.
  String? roleOf(String? userId) {
    for (final participant in participants) {
      if (participant.userId == userId && !participant.left) {
        return participant.role;
      }
    }
    return null;
  }
}

class ChatMessage {
  const ChatMessage({
    required this.id,
    required this.type,
    required this.body,
    required this.createdAt,
    this.senderId,
  });

  factory ChatMessage.fromJson(Map<String, dynamic> json) => ChatMessage(
    id: jsonString(json['id']),
    senderId: jsonStringOrNull(json['sender_id']),
    type: jsonString(json['type'], 'text'),
    body: jsonString(json['body']),
    createdAt: jsonDate(json['created_at']),
  );

  final String id;
  final String? senderId;
  final String type;
  final String body;
  final DateTime createdAt;

  bool get isSystem => type == 'system';
}

class AppNotification {
  const AppNotification({
    required this.id,
    required this.type,
    required this.entityType,
    required this.entityId,
    required this.payload,
    required this.read,
    required this.createdAt,
  });

  factory AppNotification.fromJson(Map<String, dynamic> json) =>
      AppNotification(
        id: jsonString(json['id']),
        type: jsonString(json['type']),
        entityType: jsonString(json['entity_type']),
        entityId: jsonString(json['entity_id']),
        payload: jsonStringMap(json['payload']),
        read: jsonBool(json['read']),
        createdAt: jsonDate(json['created_at']),
      );

  final String id;
  final String type;
  final String entityType;
  final String entityId;
  final Map<String, String> payload;
  final bool read;
  final DateTime createdAt;
}

class NotificationPage {
  const NotificationPage({
    required this.items,
    required this.unread,
    this.nextCursor,
  });

  factory NotificationPage.fromJson(Map<String, dynamic> json) =>
      NotificationPage(
        items: jsonList(json['items'])
            .whereType<Map>()
            .map(
              (item) => AppNotification.fromJson(item.cast<String, dynamic>()),
            )
            .toList(growable: false),
        unread: jsonInt(json['unread']),
        nextCursor: jsonStringOrNull(json['next_cursor']),
      );

  final List<AppNotification> items;
  final int unread;
  final String? nextCursor;
}
