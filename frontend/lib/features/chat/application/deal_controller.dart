import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/dto/chat_models.dart';
import '../../../data/dto/deal_models.dart';
import '../../../data/repositories/deal_repository.dart';

/// Everything a chat member can do with the chat's deal.
enum DealAction {
  offer,
  counterOffer,
  accept,
  declineOffer,
  withdraw,
  complete,
  declineJob,
}

/// The actions [userId] may take in [chat], in display order. Only the
/// counterpart answers an offer, only the offerer withdraws it, only the
/// requester completes and only the target declines the job.
List<DealAction> dealActionsFor(ChatDetail chat, String? userId) {
  final role = chat.roleOf(userId);
  if (!chat.isActive || role == null) return const [];
  final deal = chat.deal;
  final actions = <DealAction>[];
  if (deal == null || !deal.isLive) {
    actions.add(DealAction.offer);
  } else if (deal.isOffered && deal.offeredBy == userId) {
    actions.add(DealAction.withdraw);
  } else if (deal.isOffered) {
    actions.addAll([
      DealAction.accept,
      DealAction.declineOffer,
      DealAction.counterOffer,
    ]);
  }
  if (role == 'requester') actions.add(DealAction.complete);
  if (role == 'target') actions.add(DealAction.declineJob);
  return actions;
}

/// Whether accepting [deal] would fail because the requester [userId] lacks
/// points. The target accepting never spends their own points.
bool cannotAfford(ChatDetail chat, String? userId, int? balance) {
  final deal = chat.deal;
  if (deal == null || balance == null) return false;
  return chat.roleOf(userId) == 'requester' && balance < deal.amount;
}

/// Validates the amount typed into the offer form; null means valid.
String? validateOfferAmount(String? input) {
  final amount = int.tryParse(input?.trim() ?? '');
  if (amount == null || amount < 1 || amount > AppConfig.maxOffer) {
    return AppConfig.offerAmountInvalid;
  }
  return null;
}

/// Validates the optional offer note; null means valid.
String? validateOfferNote(String? input) {
  final length = input?.trim().runes.length ?? 0;
  return length > AppConfig.maxOfferNoteLength
      ? AppConfig.offerNoteTooLong
      : null;
}

/// Runs deal actions for one chat and refreshes everything they change.
class DealController {
  DealController(this._repository, this.chatId, this._onChanged);

  final DealRepository _repository;
  final String chatId;
  final void Function() _onChanged;

  Future<DealEvent> offer(int amount, String note) =>
      _run(_repository.offer(chatId, amount, note.trim()));

  Future<DealEvent> accept(Deal deal) => _run(_repository.accept(deal.id));

  Future<DealEvent> declineOffer(Deal deal) =>
      _run(_repository.decline(deal.id));

  Future<DealEvent> withdraw(Deal deal) => _run(_repository.withdraw(deal.id));

  Future<DealEvent> complete() => _run(_repository.complete(chatId));

  Future<DealEvent> declineJob() => _run(_repository.declineJob(chatId));

  Future<DealEvent> _run(Future<DealEvent> action) async {
    final event = await action;
    _onChanged();
    return event;
  }
}

final dealControllerProvider = Provider.family<DealController, String>((
  ref,
  chatId,
) {
  return DealController(ref.watch(dealRepositoryProvider), chatId, () {
    ref.invalidate(chatDetailProvider(chatId));
    ref.invalidate(chatMessagesProvider(chatId));
    ref.invalidate(chatsProvider);
    ref.invalidate(pointsProvider);
  });
});
