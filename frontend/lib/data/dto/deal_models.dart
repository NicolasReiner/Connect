import 'chat_models.dart';
import 'json_helpers.dart';

/// A price in virtual points proposed inside a chat.
class Deal {
  const Deal({
    required this.id,
    required this.chatId,
    required this.amount,
    required this.note,
    required this.status,
    required this.createdAt,
    this.offeredBy,
    this.decidedAt,
    this.completedAt,
  });

  factory Deal.fromJson(Map<String, dynamic> json) => Deal(
    id: jsonString(json['id']),
    chatId: jsonString(json['chat_id']),
    offeredBy: jsonStringOrNull(json['offered_by']),
    amount: jsonInt(json['amount']),
    note: jsonString(json['note']),
    status: jsonString(json['status']),
    createdAt: jsonDate(json['created_at']),
    decidedAt: jsonDateOrNull(json['decided_at']),
    completedAt: jsonDateOrNull(json['completed_at']),
  );

  static const offered = 'OFFERED';
  static const accepted = 'ACCEPTED';

  final String id;
  final String chatId;
  final String? offeredBy;
  final int amount;
  final String note;
  final String status;
  final DateTime createdAt;
  final DateTime? decidedAt;
  final DateTime? completedAt;

  bool get isOffered => status == offered;

  bool get isAccepted => status == accepted;

  /// Whether the deal still blocks a new offer in its chat.
  bool get isLive => isOffered || isAccepted;
}

/// The result of one deal action: new deal state, chat status and the system
/// message the server wrote into the chat.
class DealEvent {
  const DealEvent({
    required this.chatId,
    required this.chatStatus,
    required this.message,
    this.deal,
  });

  factory DealEvent.fromJson(Map<String, dynamic> json) {
    final deal = json['deal'];
    final message = json['message'];
    return DealEvent(
      chatId: jsonString(json['chat_id']),
      chatStatus: jsonString(json['chat_status']),
      deal: deal is Map ? Deal.fromJson(deal.cast<String, dynamic>()) : null,
      message: ChatMessage.fromJson(
        message is Map ? message.cast<String, dynamic>() : const {},
      ),
    );
  }

  final String chatId;
  final String chatStatus;
  final Deal? deal;
  final ChatMessage message;
}

/// One ledger entry of the caller's points account.
class PointTransaction {
  const PointTransaction({
    required this.id,
    required this.kind,
    required this.amount,
    required this.createdAt,
    this.dealId,
  });

  factory PointTransaction.fromJson(Map<String, dynamic> json) =>
      PointTransaction(
        id: jsonString(json['id']),
        dealId: jsonStringOrNull(json['deal_id']),
        kind: jsonString(json['kind']),
        amount: jsonInt(json['amount']),
        createdAt: jsonDate(json['created_at']),
      );

  final String id;
  final String? dealId;
  final String kind;
  final int amount;
  final DateTime createdAt;
}

/// The caller's balance and recent bookings.
class PointsOverview {
  const PointsOverview({
    required this.balance,
    required this.reserved,
    required this.transactions,
  });

  factory PointsOverview.fromJson(Map<String, dynamic> json) {
    final account = json['account'];
    final map = account is Map ? account.cast<String, dynamic>() : const {};
    return PointsOverview(
      balance: jsonInt(map['balance']),
      reserved: jsonInt(map['reserved']),
      transactions: jsonList(json['transactions'])
          .whereType<Map>()
          .map(
            (item) => PointTransaction.fromJson(item.cast<String, dynamic>()),
          )
          .toList(growable: false),
    );
  }

  final int balance;
  final int reserved;
  final List<PointTransaction> transactions;
}
