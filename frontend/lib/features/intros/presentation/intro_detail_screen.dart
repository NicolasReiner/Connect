import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/request_models.dart';
import '../../../shared/widgets.dart';

class IntroDetailScreen extends ConsumerStatefulWidget {
  const IntroDetailScreen({super.key, required this.introId});

  final String introId;

  @override
  ConsumerState<IntroDetailScreen> createState() => _IntroDetailScreenState();
}

class _IntroDetailScreenState extends ConsumerState<IntroDetailScreen> {
  bool _busy = false;

  Future<void> _approve(IntroDetail detail) async {
    setState(() => _busy = true);
    try {
      final decision = await ref
          .read(introRepositoryProvider)
          .approve(detail.id);
      ref.invalidate(introInboxProvider);
      ref.invalidate(introDetailProvider(detail.id));
      ref.invalidate(chatsProvider);
      ref.invalidate(requestsProvider);
      if (!mounted) return;
      showMessage(context, AppConfig.introApproved);
      final chatId = decision.chatId ?? detail.chatId;
      if (chatId != null && chatId.isNotEmpty) {
        context.go('/chats/$chatId');
      }
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _decline(IntroDetail detail) async {
    final reason = await _askDeclineReason();
    if (reason == null) return;
    setState(() => _busy = true);
    try {
      await ref
          .read(introRepositoryProvider)
          .decline(detail.id, reason: reason);
      ref.invalidate(introInboxProvider);
      ref.invalidate(introDetailProvider(detail.id));
      ref.invalidate(requestsProvider);
      if (mounted) showMessage(context, AppConfig.introDeclined);
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<String?> _askDeclineReason() {
    final controller = TextEditingController();
    return showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text(AppConfig.introDeclineDialogTitle),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const Text(AppConfig.introDeclineDialogBody),
            const SizedBox(height: AppConfig.spaceMd),
            TextField(
              controller: controller,
              maxLines: 3,
              decoration: const InputDecoration(
                labelText: AppConfig.introDeclineReason,
              ),
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text(AppConfig.actionCancel),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(controller.text),
            child: const Text(AppConfig.actionDecline),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final detail = ref.watch(introDetailProvider(widget.introId));
    return Scaffold(
      appBar: AppBar(title: const Text(AppConfig.introDetailTitle)),
      body: AsyncValueWidget<IntroDetail>(
        value: detail,
        onRetry: () => ref.invalidate(introDetailProvider(widget.introId)),
        builder: (data) => IntroDetailView(
          detail: data,
          busy: _busy,
          onApprove: () => _approve(data),
          onDecline: () => _decline(data),
          onChat: data.chatId == null
              ? null
              : () => context.go('/chats/${data.chatId}'),
        ),
      ),
    );
  }
}

class IntroDetailView extends StatelessWidget {
  const IntroDetailView({
    super.key,
    required this.detail,
    this.busy = false,
    this.onApprove,
    this.onDecline,
    this.onChat,
  });

  final IntroDetail detail;
  final bool busy;
  final VoidCallback? onApprove;
  final VoidCallback? onDecline;
  final VoidCallback? onChat;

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
            Text(_statusText()),
            const SizedBox(height: AppConfig.spaceLg),
            SectionCard(
              title: AppConfig.introRequestText,
              child: Text(detail.requestText),
            ),
            if (detail.requester != null) ...[
              const SizedBox(height: AppConfig.spaceMd),
              SectionCard(
                title: AppConfig.introRequester,
                child: PersonTile(
                  name: detail.requester!.displayName,
                  headline: detail.requester!.headline,
                  avatarUrl: detail.requester!.avatarUrl,
                ),
              ),
            ],
            if (detail.target != null) ...[
              const SizedBox(height: AppConfig.spaceMd),
              SectionCard(
                title: AppConfig.introTargetPerson,
                child: PersonTile(
                  name: detail.target!.displayName,
                  headline: detail.target!.headline,
                  avatarUrl: detail.target!.avatarUrl,
                ),
              ),
            ],
            if (detail.matchedSkills.isNotEmpty) ...[
              const SizedBox(height: AppConfig.spaceMd),
              SectionCard(
                title: AppConfig.introMatchedSkills,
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
            if (detail.reasons.isNotEmpty) ...[
              const SizedBox(height: AppConfig.spaceMd),
              SectionCard(
                title: AppConfig.introReasons,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (final reason in detail.reasons)
                      Padding(
                        padding: const EdgeInsets.only(
                          bottom: AppConfig.spaceXs,
                        ),
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Icon(
                              Icons.circle,
                              size: AppConfig.spaceXs,
                              color: Theme.of(context).colorScheme.primary,
                            ),
                            Expanded(child: Text(reason)),
                          ],
                        ),
                      ),
                  ],
                ),
              ),
            ],
            const SizedBox(height: AppConfig.spaceMd),
            LabelValue(
              label: AppConfig.introExpires,
              value: AppConfig.formatDateTime(detail.expiresAt),
            ),
            if (detail.isPending) ...[
              const SizedBox(height: AppConfig.spaceSm),
              Text(
                AppConfig.introApprovalNote,
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const SizedBox(height: AppConfig.spaceLg),
              FilledButton(
                onPressed: busy ? null : onApprove,
                child: busy
                    ? const SizedBox(
                        width: AppConfig.iconMd,
                        height: AppConfig.iconMd,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Text(AppConfig.actionApprove),
              ),
              const SizedBox(height: AppConfig.spaceSm),
              OutlinedButton(
                onPressed: busy ? null : onDecline,
                child: const Text(AppConfig.actionDecline),
              ),
            ] else ...[
              const SizedBox(height: AppConfig.spaceLg),
              if (detail.isApproved && onChat != null)
                FilledButton.icon(
                  onPressed: onChat,
                  icon: const Icon(Icons.chat_bubble_outline),
                  label: const Text(AppConfig.actionOpenChat),
                ),
            ],
          ],
        ),
      ),
    );
  }

  String _statusText() {
    switch (detail.status) {
      case 'PENDING':
        return AppConfig.introDecisionPending;
      case 'APPROVED':
        return AppConfig.introDecisionApproved;
      case 'DECLINED':
        return AppConfig.introDecisionDeclined;
      case 'EXPIRED':
        return AppConfig.introDecisionExpired;
      default:
        return AppConfig.introNoLongerAvailable;
    }
  }
}
