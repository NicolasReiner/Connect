import 'package:flutter/material.dart';

import '../../../../core/config/app_config.dart';
import '../../../../data/dto/chat_models.dart';

class ChatHeader extends StatelessWidget {
  const ChatHeader({super.key, required this.chat});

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

class MessageBubble extends StatelessWidget {
  const MessageBubble({
    super.key,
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

class ChatComposer extends StatelessWidget {
  const ChatComposer({
    super.key,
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
