import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/config/app_config.dart';
import '../../../../data/api/api_client.dart';
import '../../../../data/dto/chat_models.dart';
import '../../../../shared/widgets.dart';
import '../../application/deal_controller.dart';
import 'offer_sheet.dart';

/// Asks for whatever input or confirmation [action] needs and runs it.
/// Closing actions are confirmed first because they cannot be undone.
Future<void> runDealAction(
  BuildContext context,
  WidgetRef ref, {
  required ChatDetail chat,
  required DealAction action,
  required String? userId,
  int? balance,
}) async {
  final controller = ref.read(dealControllerProvider(chat.id));
  final deal = chat.deal;
  try {
    switch (action) {
      case DealAction.offer:
      case DealAction.counterOffer:
        final draft = await showOfferSheet(
          context,
          title: action == DealAction.offer
              ? AppConfig.actionOffer
              : AppConfig.actionCounterOffer,
          balance: chat.roleOf(userId) == 'requester' ? balance : null,
        );
        if (draft != null) await controller.offer(draft.amount, draft.note);
      case DealAction.accept:
        if (deal != null) await controller.accept(deal);
      case DealAction.declineOffer:
        if (deal != null) await controller.declineOffer(deal);
      case DealAction.withdraw:
        if (deal != null) await controller.withdraw(deal);
      case DealAction.complete:
        final paying = deal?.isAccepted ?? false;
        if (await _confirm(
          context,
          AppConfig.actionCompleteJob,
          paying ? AppConfig.completeJobConfirm : AppConfig.completeChatConfirm,
        )) {
          await controller.complete();
        }
      case DealAction.declineJob:
        if (await _confirm(
          context,
          AppConfig.actionDeclineJob,
          AppConfig.declineJobConfirm,
          destructive: true,
        )) {
          await controller.declineJob();
        }
    }
  } on ApiException catch (error) {
    if (context.mounted) showMessage(context, error.message, isError: true);
  }
}

Future<bool> _confirm(
  BuildContext context,
  String title,
  String body, {
  bool destructive = false,
}) {
  if (!context.mounted) return Future.value(false);
  return showConfirmDialog(
    context,
    title: title,
    body: body,
    confirmLabel: title,
    destructive: destructive,
  );
}
