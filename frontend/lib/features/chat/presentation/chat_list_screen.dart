import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/dto/chat_models.dart';
import '../../../shared/widgets.dart';

class ChatListScreen extends ConsumerWidget {
  const ChatListScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final chats = ref.watch(chatsProvider);
    return Scaffold(
      appBar: AppBar(title: const Text(AppConfig.chatsTitle)),
      body: RefreshIndicator(
        onRefresh: () async => ref.invalidate(chatsProvider),
        child: AsyncValueWidget<List<ChatSummary>>(
          value: chats,
          onRetry: () => ref.invalidate(chatsProvider),
          empty: (items) => items.isEmpty,
          builder: (items) {
            if (items.isEmpty) {
              return const EmptyState(
                title: AppConfig.chatsTitle,
                body: AppConfig.chatsEmpty,
                icon: Icons.forum_outlined,
              );
            }
            return ListView.builder(
              padding: const EdgeInsets.all(AppConfig.spaceMd),
              itemCount: items.length,
              itemBuilder: (context, index) => _ChatCard(chat: items[index]),
            );
          },
        ),
      ),
    );
  }
}

class _ChatCard extends StatelessWidget {
  const _ChatCard({required this.chat});

  final ChatSummary chat;

  @override
  Widget build(BuildContext context) {
    final names = chat.participants
        .where((participant) => !participant.left)
        .map((participant) => participant.displayName)
        .join(AppConfig.listSeparator);
    return Card(
      margin: const EdgeInsets.only(bottom: AppConfig.spaceSm),
      child: ListTile(
        leading: PersonAvatar(
          name: chat.participants.isEmpty
              ? AppConfig.chatTitle
              : chat.participants.first.displayName,
        ),
        title: Text(
          names.isEmpty ? AppConfig.chatTitle : names,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
        ),
        subtitle: Text(
          chat.lastMessage.isEmpty ? chat.requestText : chat.lastMessage,
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
        ),
        isThreeLine: chat.lastMessage.isEmpty,
        trailing: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            if (chat.unread > 0)
              Badge(label: Text('${chat.unread}'))
            else
              StatusChip(status: chat.status),
            const SizedBox(height: AppConfig.spaceXs),
            Text(
              AppConfig.formatDate(chat.lastActivityAt),
              style: Theme.of(context).textTheme.labelSmall,
            ),
          ],
        ),
        onTap: () => context.go('/chats/${chat.id}'),
      ),
    );
  }
}
