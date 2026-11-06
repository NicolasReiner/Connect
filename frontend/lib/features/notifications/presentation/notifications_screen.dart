import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/chat_models.dart';
import '../../../shared/widgets.dart';

class NotificationsScreen extends ConsumerStatefulWidget {
  const NotificationsScreen({super.key});

  @override
  ConsumerState<NotificationsScreen> createState() =>
      _NotificationsScreenState();
}

class _NotificationsScreenState extends ConsumerState<NotificationsScreen> {
  bool _busy = false;

  Future<void> _open(AppNotification notification) async {
    try {
      if (!notification.read) {
        await ref
            .read(notificationRepositoryProvider)
            .markRead(notification.id);
        ref.invalidate(notificationsProvider);
      }
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    }
    if (!mounted) return;
    switch (notification.entityType) {
      case 'chat':
        context.go('/chats/${notification.entityId}');
        break;
      case 'intro_request':
        context.go('/intros/${notification.entityId}');
        break;
      default:
        break;
    }
  }

  Future<void> _markAll(List<AppNotification> items) async {
    setState(() => _busy = true);
    final repository = ref.read(notificationRepositoryProvider);
    try {
      for (final item in items.where((item) => !item.read)) {
        await repository.markRead(item.id);
      }
      ref.invalidate(notificationsProvider);
      if (mounted) showMessage(context, AppConfig.notificationsMarkedRead);
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final page = ref.watch(notificationsProvider);
    return Scaffold(
      appBar: AppBar(
        title: const Text(AppConfig.notificationsTitle),
        actions: [
          page.maybeWhen(
            data: (data) => data.items.any((item) => !item.read)
                ? IconButton(
                    tooltip: AppConfig.actionMarkAllRead,
                    onPressed: _busy ? null : () => _markAll(data.items),
                    icon: const Icon(Icons.done_all),
                  )
                : const SizedBox.shrink(),
            orElse: () => const SizedBox.shrink(),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () async => ref.invalidate(notificationsProvider),
        child: AsyncValueWidget<NotificationPage>(
          value: page,
          onRetry: () => ref.invalidate(notificationsProvider),
          empty: (data) => data.items.isEmpty,
          builder: (data) {
            if (data.items.isEmpty) {
              return const EmptyState(
                title: AppConfig.notificationsTitle,
                body: AppConfig.notificationsEmpty,
                icon: Icons.notifications_none,
              );
            }
            return ListView.builder(
              padding: const EdgeInsets.all(AppConfig.spaceMd),
              itemCount: data.items.length,
              itemBuilder: (context, index) {
                final notification = data.items[index];
                return Card(
                  margin: const EdgeInsets.only(bottom: AppConfig.spaceSm),
                  child: ListTile(
                    leading: Icon(
                      _iconFor(notification.type),
                      color: notification.read
                          ? AppConfig.textSecondary
                          : Theme.of(context).colorScheme.primary,
                    ),
                    title: Text(AppConfig.notificationLabel(notification.type)),
                    subtitle: Text(
                      _subtitle(notification),
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                    ),
                    trailing: notification.read
                        ? null
                        : const Icon(Icons.circle, size: AppConfig.spaceSm),
                    onTap: () => _open(notification),
                  ),
                );
              },
            );
          },
        ),
      ),
    );
  }

  IconData _iconFor(String type) {
    switch (type) {
      case 'intro_created':
        return Icons.mark_email_unread_outlined;
      case 'intro_approved':
        return Icons.check_circle_outline;
      case 'intro_declined':
        return Icons.cancel_outlined;
      case 'intro_expired':
        return Icons.timer_off_outlined;
      case 'chat_started':
        return Icons.forum_outlined;
      case 'chat_closed':
        return Icons.lock_outline;
      case 'consent_revoked':
        return Icons.privacy_tip_outlined;
      default:
        return Icons.notifications_none;
    }
  }

  String _subtitle(AppNotification notification) {
    final text =
        notification.payload['request_text'] ??
        notification.payload['requester_name'] ??
        AppConfig.formatDateTime(notification.createdAt);
    return text;
  }
}
