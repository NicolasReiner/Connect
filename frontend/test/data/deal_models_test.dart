import 'package:connect/data/dto/chat_models.dart';
import 'package:connect/data/dto/deal_models.dart';
import 'package:flutter_test/flutter_test.dart';

Map<String, dynamic> dealJson({String status = 'OFFERED'}) => {
  'id': 'deal-1',
  'chat_id': 'chat-1',
  'offered_by': 'user-2',
  'amount': 60,
  'note': 'bis Freitag',
  'status': status,
  'created_at': '2026-11-14T12:00:00Z',
};

void main() {
  test('Deal parses all fields and derives its state', () {
    final deal = Deal.fromJson(dealJson());

    expect(deal.id, 'deal-1');
    expect(deal.offeredBy, 'user-2');
    expect(deal.amount, 60);
    expect(deal.note, 'bis Freitag');
    expect(deal.isOffered, isTrue);
    expect(deal.isLive, isTrue);
    expect(Deal.fromJson(dealJson(status: 'ACCEPTED')).isAccepted, isTrue);
    expect(Deal.fromJson(dealJson(status: 'COMPLETED')).isLive, isFalse);
  });

  test('DealEvent parses deal, chat status and system message', () {
    final event = DealEvent.fromJson({
      'chat_id': 'chat-1',
      'chat_status': 'completed',
      'deal': dealJson(status: 'COMPLETED'),
      'message': {
        'id': 'm-1',
        'type': 'system',
        'body': 'Auftrag abgeschlossen',
        'created_at': '2026-11-14T12:00:00Z',
      },
    });

    expect(event.chatStatus, 'completed');
    expect(event.deal?.status, 'COMPLETED');
    expect(event.message.isSystem, isTrue);
  });

  test('DealEvent without deal keeps it null', () {
    final event = DealEvent.fromJson({
      'chat_id': 'chat-1',
      'chat_status': 'completed',
      'deal': null,
      'message': <String, dynamic>{},
    });

    expect(event.deal, isNull);
  });

  test('PointsOverview parses account and ledger', () {
    final points = PointsOverview.fromJson({
      'account': {'balance': 40, 'reserved': 60},
      'transactions': [
        {
          'id': 't-1',
          'deal_id': 'deal-1',
          'kind': 'RESERVE',
          'amount': -60,
          'created_at': '2026-11-14T12:00:00Z',
        },
      ],
    });

    expect(points.balance, 40);
    expect(points.reserved, 60);
    expect(points.transactions.single.amount, -60);
    expect(points.transactions.single.dealId, 'deal-1');
  });

  test('ChatDetail parses its deal and resolves roles of present members', () {
    final chat = ChatDetail.fromJson({
      'id': 'chat-1',
      'status': 'active',
      'request_text': 'Hilfe',
      'participants': [
        {'user_id': 'user-1', 'display_name': 'Alex', 'role': 'requester'},
        {
          'user_id': 'user-2',
          'display_name': 'Sam',
          'role': 'target',
          'left': true,
        },
      ],
      'created_at': '2026-11-14T12:00:00Z',
      'last_activity_at': '2026-11-14T12:00:00Z',
      'deal': dealJson(),
    });

    expect(chat.deal?.amount, 60);
    expect(chat.roleOf('user-1'), 'requester');
    expect(chat.roleOf('user-2'), isNull);
    expect(chat.roleOf('stranger'), isNull);
  });
}
