import 'package:flutter/material.dart';

import '../../../../core/config/app_config.dart';
import '../../../../data/dto/chat_models.dart';
import '../../application/deal_controller.dart';

/// Shows the chat's current price agreement and exactly the deal actions the
/// viewer may take. All decisions are made by the caller via [onAction].
class DealBanner extends StatelessWidget {
  const DealBanner({
    super.key,
    required this.chat,
    required this.userId,
    required this.onAction,
    this.balance,
    this.busy = false,
  });

  final ChatDetail chat;
  final String? userId;
  final int? balance;
  final bool busy;
  final ValueChanged<DealAction> onAction;

  @override
  Widget build(BuildContext context) {
    final actions = dealActionsFor(chat, userId);
    final deal = chat.deal;
    if (actions.isEmpty && deal == null) return const SizedBox.shrink();
    final theme = Theme.of(context);
    final shortfall =
        actions.contains(DealAction.accept) &&
        cannotAfford(chat, userId, balance);
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(AppConfig.spaceMd),
      color: theme.colorScheme.surfaceContainerLow,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(_headline(), style: theme.textTheme.titleSmall),
          if (deal != null && deal.note.isNotEmpty) ...[
            const SizedBox(height: AppConfig.spaceXs),
            Text(deal.note, style: theme.textTheme.bodySmall),
          ],
          if (shortfall) ...[
            const SizedBox(height: AppConfig.spaceXs),
            Text(
              AppConfig.pointsShortfall(balance ?? 0),
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.error,
              ),
            ),
          ],
          if (actions.isNotEmpty) ...[
            const SizedBox(height: AppConfig.spaceSm),
            Wrap(
              spacing: AppConfig.spaceSm,
              runSpacing: AppConfig.spaceSm,
              children: [
                for (final action in actions)
                  _button(
                    action,
                    disabled:
                        busy || (action == DealAction.accept && shortfall),
                  ),
              ],
            ),
          ],
        ],
      ),
    );
  }

  String _headline() {
    final deal = chat.deal;
    if (deal == null) return AppConfig.dealNone;
    final amount = AppConfig.pointsAmount(deal.amount);
    if (deal.isOffered) {
      final label = deal.offeredBy == userId
          ? AppConfig.dealOwnOffer
          : AppConfig.dealIncomingOffer;
      return '$label: $amount';
    }
    return '${AppConfig.dealStatusLabel(deal.status)}: $amount';
  }

  Widget _button(DealAction action, {required bool disabled}) {
    final onPressed = disabled ? null : () => onAction(action);
    final label = Text(_label(action));
    switch (action) {
      case DealAction.accept:
      case DealAction.offer:
      case DealAction.complete:
        return FilledButton(onPressed: onPressed, child: label);
      case DealAction.declineJob:
        return TextButton(onPressed: onPressed, child: label);
      default:
        return OutlinedButton(onPressed: onPressed, child: label);
    }
  }

  static String _label(DealAction action) {
    switch (action) {
      case DealAction.offer:
        return AppConfig.actionOffer;
      case DealAction.counterOffer:
        return AppConfig.actionCounterOffer;
      case DealAction.accept:
        return AppConfig.actionAcceptOffer;
      case DealAction.declineOffer:
        return AppConfig.actionDeclineOffer;
      case DealAction.withdraw:
        return AppConfig.actionWithdrawOffer;
      case DealAction.complete:
        return AppConfig.actionCompleteJob;
      case DealAction.declineJob:
        return AppConfig.actionDeclineJob;
    }
  }
}
