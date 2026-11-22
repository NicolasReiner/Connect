import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/request_models.dart';
import '../../../shared/widgets.dart';

class RequestStatusScreen extends ConsumerWidget {
  const RequestStatusScreen({super.key, required this.requestId});

  final String requestId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final detail = ref.watch(requestDetailProvider(requestId));
    return Scaffold(
      appBar: AppBar(title: const Text(AppConfig.requestStatusTitle)),
      body: AsyncValueWidget<RequestDetail>(
        value: detail,
        onRetry: () => ref.invalidate(requestDetailProvider(requestId)),
        builder: (data) => RequestStatusView(
          detail: data,
          onChat: data.canChat
              ? () => context.go('/chats/${data.chatId}')
              : null,
          onCancel: () => _cancel(context, ref, data),
          onRematch: () => _rematch(context, ref, data),
          onComplete: () => _complete(context, ref, data),
        ),
      ),
    );
  }

  Future<void> _cancel(
    BuildContext context,
    WidgetRef ref,
    RequestDetail detail,
  ) async {
    final confirmed = await showConfirmDialog(
      context,
      title: AppConfig.actionWithdraw,
      body: AppConfig.requestActionCancelConfirm,
      confirmLabel: AppConfig.actionWithdraw,
      destructive: true,
    );
    if (!confirmed) return;
    try {
      await ref.read(requestRepositoryProvider).cancel(detail.id);
      ref.invalidate(requestsProvider);
      ref.invalidate(requestDetailProvider(detail.id));
      if (context.mounted) {
        showMessage(context, AppConfig.requestCancelSuccess);
        context.go('/');
      }
    } on ApiException catch (error) {
      if (context.mounted) {
        showMessage(context, error.message, isError: true);
      }
    }
  }

  Future<void> _rematch(
    BuildContext context,
    WidgetRef ref,
    RequestDetail detail,
  ) async {
    try {
      await ref.read(requestRepositoryProvider).rematch(detail.id);
      ref.invalidate(requestsProvider);
      ref.invalidate(requestDetailProvider(detail.id));
      if (context.mounted) {
        showMessage(context, AppConfig.requestRematchSuccess);
      }
    } on ApiException catch (error) {
      if (context.mounted) {
        showMessage(context, error.message, isError: true);
      }
    }
  }

  Future<void> _complete(
    BuildContext context,
    WidgetRef ref,
    RequestDetail detail,
  ) async {
    try {
      await ref.read(requestRepositoryProvider).complete(detail.id);
      ref.invalidate(requestsProvider);
      ref.invalidate(requestDetailProvider(detail.id));
      if (context.mounted) {
        showMessage(context, AppConfig.requestCompleteSuccess);
        context.go('/');
      }
    } on ApiException catch (error) {
      if (context.mounted) {
        showMessage(context, error.message, isError: true);
      }
    }
  }
}

/// Pure presentation of a request. Target data is never rendered while the
/// intro is still waiting for approval, even if a DTO accidentally contains it.
class RequestStatusView extends StatelessWidget {
  const RequestStatusView({
    super.key,
    required this.detail,
    this.onChat,
    this.onCancel,
    this.onRematch,
    this.onComplete,
  });

  final RequestDetail detail;
  final VoidCallback? onChat;
  final VoidCallback? onCancel;
  final VoidCallback? onRematch;
  final VoidCallback? onComplete;

  bool get _targetMayBeShown =>
      detail.status == 'CHAT_ACTIVE' ||
      detail.status == 'COMPLETED' ||
      detail.status == 'CLOSED_BY_TARGET';

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(AppConfig.spaceMd),
      child: ConstrainedBody(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    AppConfig.statusLabel(detail.status),
                    style: Theme.of(context).textTheme.headlineSmall,
                  ),
                ),
                StatusChip(status: detail.status),
              ],
            ),
            const SizedBox(height: AppConfig.spaceSm),
            Text(_statusBody()),
            const SizedBox(height: AppConfig.spaceLg),
            SectionCard(
              title: AppConfig.requestYourRequest,
              child: Text(detail.text),
            ),
            if (detail.matchedSkills.isNotEmpty) ...[
              const SizedBox(height: AppConfig.spaceMd),
              SectionCard(
                title: AppConfig.requestMatchedSkills,
                child: Wrap(
                  spacing: AppConfig.spaceSm,
                  runSpacing: AppConfig.spaceSm,
                  children: [
                    for (final skill in detail.matchedSkills)
                      Chip(label: Text(skill)),
                  ],
                ),
              ),
            ],
            if (detail.mutualContact != null) ...[
              const SizedBox(height: AppConfig.spaceMd),
              SectionCard(
                title: AppConfig.requestContactTitle,
                child: PersonTile(
                  name: detail.mutualContact!.displayName,
                  headline: detail.mutualContact!.headline,
                  avatarUrl: detail.mutualContact!.avatarUrl,
                ),
              ),
              const SizedBox(height: AppConfig.spaceXs),
              Text(
                '${detail.mutualContact!.displayName} ${AppConfig.requestContactPending}',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
            const SizedBox(height: AppConfig.spaceMd),
            if (_targetMayBeShown && detail.target != null)
              SectionCard(
                title: AppConfig.requestTargetTitle,
                child: PersonTile(
                  name: detail.target!.displayName,
                  headline: detail.target!.headline,
                  avatarUrl: detail.target!.avatarUrl,
                ),
              )
            else
              SectionCard(
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(
                      Icons.lock_outline,
                      color: Theme.of(context).colorScheme.primary,
                    ),
                    const SizedBox(width: AppConfig.spaceMd),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            AppConfig.requestTargetHiddenTitle,
                            style: Theme.of(context).textTheme.titleSmall,
                          ),
                          const SizedBox(height: AppConfig.spaceXs),
                          Text(AppConfig.requestTargetHiddenBody),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            if (detail.expiresAt != null) ...[
              const SizedBox(height: AppConfig.spaceMd),
              LabelValue(
                label: AppConfig.requestExpires,
                value: AppConfig.formatDateTime(detail.expiresAt!),
              ),
            ],
            LabelValue(
              label: AppConfig.requestAttempts,
              value: AppConfig.requestAttempt(
                detail.attempts,
                AppConfig.maxRequestAttempts,
              ),
            ),
            const SizedBox(height: AppConfig.spaceLg),
            if (onChat != null)
              FilledButton.icon(
                onPressed: onChat,
                icon: const Icon(Icons.chat_bubble_outline),
                label: const Text(AppConfig.actionOpenChat),
              ),
            if (detail.isChatActive && onComplete != null) ...[
              const SizedBox(height: AppConfig.spaceSm),
              OutlinedButton(
                onPressed: onComplete,
                child: const Text(AppConfig.actionComplete),
              ),
            ],
            if (detail.isRematchable && onRematch != null) ...[
              const SizedBox(height: AppConfig.spaceSm),
              if (detail.attempts >= AppConfig.maxRequestAttempts)
                Text(
                  AppConfig.requestRematchLimit,
                  style: Theme.of(context).textTheme.bodySmall,
                )
              else
                FilledButton(
                  onPressed: onRematch,
                  child: const Text(AppConfig.actionRematch),
                ),
            ],
            if (detail.isOpen && onCancel != null) ...[
              const SizedBox(height: AppConfig.spaceSm),
              TextButton(
                onPressed: onCancel,
                child: const Text(AppConfig.actionWithdraw),
              ),
            ],
          ],
        ),
      ),
    );
  }

  String _statusBody() {
    switch (detail.status) {
      case 'SUBMITTED':
      case 'MATCHING':
        return AppConfig.requestMatchingBody;
      case 'WAITING_FOR_INTRO':
        return AppConfig.requestWaitingBody;
      case 'NO_MATCH':
        return detail.clarification ?? AppConfig.requestNoMatchBody;
      case 'INTRO_DECLINED':
        return AppConfig.requestDeclinedBody;
      case 'EXPIRED':
        return AppConfig.requestExpiredBody;
      case 'CHAT_ACTIVE':
        return AppConfig.requestChatReady;
      case 'COMPLETED':
        return AppConfig.requestCompletedBody;
      case 'CANCELLED':
        return AppConfig.requestCancelledBody;
      case 'CLOSED_BY_TARGET':
        return AppConfig.requestClosedByTargetBody;
      default:
        return AppConfig.requestMatchingBody;
    }
  }
}
