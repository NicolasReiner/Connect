import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/chat_models.dart';
import '../../../shared/widgets.dart';

class ChatScreen extends ConsumerStatefulWidget {
  const ChatScreen({super.key, required this.chatId});

  final String chatId;

  @override
  ConsumerState<ChatScreen> createState() => _ChatScreenState();
}

class _ChatScreenState extends ConsumerState<ChatScreen> {
  final _composer = TextEditingController();
  final List<ChatMessage> _live = [];
  Timer? _poll;
  bool _sending = false;

  @override
  void initState() {
    super.initState();
    _poll = Timer.periodic(AppConfig.messagePollInterval, (_) {
      if (mounted) ref.invalidate(chatMessagesProvider(widget.chatId));
    });
  }

  @override
  void dispose() {
    _poll?.cancel();
    _composer.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final body = _composer.text.trim();
    if (body.isEmpty || _sending) return;
    setState(() => _sending = true);
    try {
      await ref.read(chatRepositoryProvider).send(widget.chatId, body);
      _composer.clear();
      ref.invalidate(chatMessagesProvider(widget.chatId));
      ref.invalidate(chatsProvider);
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  Future<void> _leave() async {
    final confirmed = await showConfirmDialog(
      context,
      title: AppConfig.actionLeaveChat,
      body: AppConfig.chatLeaveConfirm,
      confirmLabel: AppConfig.actionLeaveChat,
      destructive: true,
    );
    if (!confirmed) return;
    try {
      await ref.read(chatRepositoryProvider).leave(widget.chatId);
      ref.invalidate(chatsProvider);
      ref.invalidate(chatDetailProvider(widget.chatId));
      if (mounted) {
        showMessage(context, AppConfig.chatLeft);
        context.go('/chats');
      }
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    ref.listen(chatLiveMessagesProvider(widget.chatId), (previous, next) {
      final message = next.value;
      if (message != null && !_live.any((item) => item.id == message.id)) {
        setState(() => _live.add(message));
      }
    });
    final detail = ref.watch(chatDetailProvider(widget.chatId));
    final messages = ref.watch(chatMessagesProvider(widget.chatId));
    final userId = ref.watch(currentUserProvider)?.id;
    return Scaffold(
      appBar: AppBar(
        title: const Text(AppConfig.chatTitle),
        actions: [
          PopupMenuButton<String>(
            onSelected: (value) {
              if (value == 'leave') _leave();
            },
            itemBuilder: (context) => const [
              PopupMenuItem(
                value: 'leave',
                child: Text(AppConfig.actionLeaveChat),
              ),
            ],
          ),
        ],
      ),
      body: AsyncValueWidget<ChatDetail>(
        value: detail,
        onRetry: () => ref.invalidate(chatDetailProvider(widget.chatId)),
        builder: (chat) => Column(
          children: [
            _ChatHeader(chat: chat),
            if (!chat.isActive)
              Container(
                width: double.infinity,
                padding: const EdgeInsets.all(AppConfig.spaceSm),
                color: Theme.of(context).colorScheme.surfaceContainerHighest,
                child: Text(
                  chat.status == 'completed'
                      ? AppConfig.chatCompletedBanner
                      : AppConfig.chatClosedBanner,
                  style: Theme.of(context).textTheme.bodySmall,
                  textAlign: TextAlign.center,
                ),
              ),
            Expanded(
              child: AsyncValueWidget<List<ChatMessage>>(
                value: messages,
                onRetry: () =>
                    ref.invalidate(chatMessagesProvider(widget.chatId)),
                builder: (loaded) {
                  final merged =
                      <String, ChatMessage>{
                          for (final message in [..._live, ...loaded])
                            message.id: message,
                        }.values.toList()
                        ..sort((a, b) => b.createdAt.compareTo(a.createdAt));
                  if (merged.isEmpty) {
                    return const EmptyState(
                      title: AppConfig.chatTitle,
                      body: AppConfig.chatEmptyMessages,
                      icon: Icons.chat_bubble_outline,
                    );
                  }
                  return ListView.builder(
                    reverse: true,
                    padding: const EdgeInsets.all(AppConfig.spaceMd),
                    itemCount: merged.length,
                    itemBuilder: (context, index) => _MessageBubble(
                      message: merged[index],
                      mine: merged[index].senderId == userId,
                      senderName: _senderName(chat, merged[index]),
                    ),
                  );
                },
              ),
            ),
            if (chat.isActive)
              _Composer(
                controller: _composer,
                sending: _sending,
                onSend: _send,
              ),
          ],
        ),
      ),
    );
  }

  String? _senderName(ChatDetail chat, ChatMessage message) {
    if (message.senderId == null) return null;
    for (final participant in chat.participants) {
      if (participant.userId == message.senderId) {
        return participant.displayName;
      }
    }
    return null;
  }
}

class _ChatHeader extends StatelessWidget {
  const _ChatHeader({required this.chat});

  final ChatDetail chat;

  @override
  Widget build(BuildContext context) {
    final names = chat.participants
        .where((participant) => !participant.left)
        .map((participant) => participant.displayName)
        .join(AppConfig.listSeparator);
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(AppConfig.spaceMd),
      color: Theme.of(context).colorScheme.surface,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(names, style: Theme.of(context).textTheme.titleSmall),
          const SizedBox(height: AppConfig.spaceXs),
          Text(
            '${AppConfig.chatRequestContext}: ${chat.requestText}',
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ],
      ),
    );
  }
}

class _MessageBubble extends StatelessWidget {
  const _MessageBubble({
    required this.message,
    required this.mine,
    this.senderName,
  });

  final ChatMessage message;
  final bool mine;
  final String? senderName;

  @override
  Widget build(BuildContext context) {
    if (message.isSystem) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: AppConfig.spaceSm),
        child: Column(
          children: [
            Text(
              AppConfig.chatSystemMessage,
              style: Theme.of(context).textTheme.labelSmall,
            ),
            const SizedBox(height: AppConfig.spaceXs),
            Container(
              padding: const EdgeInsets.all(AppConfig.spaceMd),
              decoration: BoxDecoration(
                color: Theme.of(context).colorScheme.surfaceContainerHighest,
                borderRadius: BorderRadius.circular(AppConfig.radiusMd),
              ),
              child: Text(
                message.body,
                textAlign: TextAlign.center,
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ),
          ],
        ),
      );
    }
    return Align(
      alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 420),
        margin: const EdgeInsets.only(bottom: AppConfig.spaceSm),
        padding: const EdgeInsets.all(AppConfig.spaceMd),
        decoration: BoxDecoration(
          color: mine ? AppConfig.ownBubble : AppConfig.otherBubble,
          borderRadius: BorderRadius.circular(AppConfig.radiusMd),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (!mine && senderName != null) ...[
              Text(senderName!, style: Theme.of(context).textTheme.labelSmall),
              const SizedBox(height: AppConfig.spaceXs),
            ],
            Text(message.body),
            const SizedBox(height: AppConfig.spaceXs),
            Text(
              AppConfig.formatTime(message.createdAt),
              style: Theme.of(context).textTheme.labelSmall,
            ),
          ],
        ),
      ),
    );
  }
}

class _Composer extends StatelessWidget {
  const _Composer({
    required this.controller,
    required this.sending,
    required this.onSend,
  });

  final TextEditingController controller;
  final bool sending;
  final VoidCallback onSend;

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      top: false,
      child: Container(
        padding: const EdgeInsets.all(AppConfig.spaceSm),
        decoration: BoxDecoration(
          color: Theme.of(context).colorScheme.surface,
          border: Border(
            top: BorderSide(color: Theme.of(context).dividerColor),
          ),
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            Expanded(
              child: TextField(
                controller: controller,
                minLines: 1,
                maxLines: 4,
                textCapitalization: TextCapitalization.sentences,
                decoration: const InputDecoration(
                  hintText: AppConfig.chatComposerHint,
                  border: InputBorder.none,
                  filled: false,
                ),
                onSubmitted: (_) => onSend(),
              ),
            ),
            IconButton.filled(
              tooltip: AppConfig.actionSend,
              onPressed: sending ? null : onSend,
              icon: sending
                  ? const SizedBox(
                      width: AppConfig.iconSm,
                      height: AppConfig.iconSm,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.send),
            ),
          ],
        ),
      ),
    );
  }
}
