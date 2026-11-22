import 'package:connect/core/config/app_config.dart';
import 'package:connect/data/dto/chat_models.dart';
import 'package:connect/data/dto/deal_models.dart';
import 'package:connect/data/repositories/deal_repository.dart';
import 'package:connect/features/chat/application/deal_controller.dart';
import 'package:flutter_test/flutter_test.dart';

const requester = 'user-1';
const target = 'user-2';

ChatDetail chatWith({Deal? deal, String status = 'active'}) => ChatDetail(
  id: 'chat-1',
  status: status,
  requestText: 'Hilfe',
  participants: const [
    ChatParticipant(
      userId: requester,
      displayName: 'Alex',
      role: 'requester',
      left: false,
    ),
    ChatParticipant(
      userId: target,
      displayName: 'Sam',
      role: 'target',
      left: false,
    ),
  ],
  createdAt: DateTime.utc(2026, 11, 14),
  lastActivityAt: DateTime.utc(2026, 11, 14),
  deal: deal,
);

Deal dealOf(String status, {String offeredBy = target, int amount = 60}) =>
    Deal(
      id: 'deal-1',
      chatId: 'chat-1',
      offeredBy: offeredBy,
      amount: amount,
      note: '',
      status: status,
      createdAt: DateTime.utc(2026, 11, 14),
    );

class FakeDealRepository implements DealRepository {
  final calls = <String>[];

  DealEvent _event(String call) {
    calls.add(call);
    return DealEvent(
      chatId: 'chat-1',
      chatStatus: 'active',
      message: ChatMessage(
        id: 'm-1',
        type: 'system',
        body: call,
        createdAt: DateTime.utc(2026, 11, 14),
      ),
    );
  }

  @override
  Future<DealEvent> accept(String dealId) async => _event('accept $dealId');

  @override
  Future<DealEvent> complete(String chatId) async => _event('complete $chatId');

  @override
  Future<DealEvent> decline(String dealId) async => _event('decline $dealId');

  @override
  Future<DealEvent> declineJob(String chatId) async =>
      _event('declineJob $chatId');

  @override
  Future<DealEvent> offer(String chatId, int amount, String note) async =>
      _event('offer $chatId $amount "$note"');

  @override
  Future<DealEvent> withdraw(String dealId) async => _event('withdraw $dealId');

  @override
  Future<PointsOverview> points() async =>
      const PointsOverview(balance: 100, reserved: 0, transactions: []);
}

void main() {
  group('dealActionsFor', () {
    final cases = <String, (ChatDetail, String?, List<DealAction>)>{
      'requester without deal can offer and complete': (
        chatWith(),
        requester,
        [DealAction.offer, DealAction.complete],
      ),
      'target without deal can offer and decline the job': (
        chatWith(),
        target,
        [DealAction.offer, DealAction.declineJob],
      ),
      'counterpart answers an open offer': (
        chatWith(deal: dealOf('OFFERED')),
        requester,
        [
          DealAction.accept,
          DealAction.declineOffer,
          DealAction.counterOffer,
          DealAction.complete,
        ],
      ),
      'offerer can only withdraw an open offer': (
        chatWith(deal: dealOf('OFFERED')),
        target,
        [DealAction.withdraw, DealAction.declineJob],
      ),
      'accepted deal allows no new offer': (
        chatWith(deal: dealOf('ACCEPTED')),
        requester,
        [DealAction.complete],
      ),
      'declined offer allows a new offer': (
        chatWith(deal: dealOf('DECLINED')),
        target,
        [DealAction.offer, DealAction.declineJob],
      ),
      'closed chat offers nothing': (
        chatWith(deal: dealOf('COMPLETED'), status: 'completed'),
        requester,
        [],
      ),
      'non-member gets nothing': (chatWith(), 'stranger', []),
    };
    cases.forEach((name, input) {
      test(name, () {
        expect(dealActionsFor(input.$1, input.$2), input.$3);
      });
    });
  });

  test('cannotAfford only applies to the paying requester', () {
    final chat = chatWith(deal: dealOf('OFFERED', amount: 60));

    expect(cannotAfford(chat, requester, 59), isTrue);
    expect(cannotAfford(chat, requester, 60), isFalse);
    expect(cannotAfford(chat, target, 0), isFalse);
    expect(cannotAfford(chat, requester, null), isFalse);
    expect(cannotAfford(chatWith(), requester, 0), isFalse);
  });

  test('validateOfferAmount accepts whole numbers in range', () {
    expect(validateOfferAmount('1'), isNull);
    expect(validateOfferAmount(' ${AppConfig.maxOffer} '), isNull);
    for (final invalid in [
      '',
      '0',
      '-3',
      '2.5',
      'abc',
      '${AppConfig.maxOffer + 1}',
    ]) {
      expect(validateOfferAmount(invalid), AppConfig.offerAmountInvalid);
    }
  });

  test('validateOfferNote limits the trimmed length', () {
    expect(validateOfferNote(null), isNull);
    expect(validateOfferNote('x' * AppConfig.maxOfferNoteLength), isNull);
    expect(
      validateOfferNote('x' * (AppConfig.maxOfferNoteLength + 1)),
      AppConfig.offerNoteTooLong,
    );
  });

  test(
    'DealController calls the repository and refreshes afterwards',
    () async {
      final repository = FakeDealRepository();
      var refreshed = 0;
      final controller = DealController(
        repository,
        'chat-1',
        () => refreshed++,
      );
      final deal = dealOf('OFFERED');

      await controller.offer(25, '  danke  ');
      await controller.accept(deal);
      await controller.declineOffer(deal);
      await controller.withdraw(deal);
      await controller.complete();
      await controller.declineJob();

      expect(repository.calls, [
        'offer chat-1 25 "danke"',
        'accept deal-1',
        'decline deal-1',
        'withdraw deal-1',
        'complete chat-1',
        'declineJob chat-1',
      ]);
      expect(refreshed, 6);
    },
  );
}
