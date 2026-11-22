import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/chat_models.dart';
import '../../../shared/widgets.dart';
import '../application/deal_controller.dart';
import 'widgets/chat_widgets.dart';
import 'widgets/deal_actions.dart';
import 'widgets/deal_banner.dart';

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
  bool _dealBusy = false;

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

  Future<void> _onDealAction(ChatDetail chat, DealAction action) async {
    setState(() => _dealBusy = true);
    try {
      await runDealAction(
        context,
        ref,
        chat: chat,
        action: action,
        userId: ref.read(currentUserProvider)?.id,
        balance: ref.read(pointsProvider).value?.balance,
      );
    } finally {
      if (mounted) setState(() => _dealBusy = false);
    }
  }

  /// System messages announce deal changes made by the other member, so the
  /// deal shown in the banner and the own balance are reloaded.
  void _refreshDealOn(ChatMessage message) {
    if (!message.isSystem) return;
    ref.invalidate(chatDetailProvider(widget.chatId));
    if (AppConfig.enablePoints) ref.invalidate(pointsProvider);
  }

  @override
  Widget build(BuildContext context) {
    ref.listen(chatLiveMessagesProvider(widget.chatId), (previous, next) {
      final message = next.value;
      if (message != null && !_live.any((item) => item.id == message.id)) {
        setState(() => _live.add(message));
        _refreshDealOn(message);
      }
    });
    ref.listen(chatMessagesProvider(widget.chatId), (previous, next) {
      final before = previous?.value?.where((m) => m.isSystem).length;
      final after = next.value?.where((m) => m.isSystem).length;
      if (before != null && after != null && after > before) {
        ref.invalidate(chatDetailProvider(widget.chatId));
        if (AppConfig.enablePoints) ref.invalidate(pointsProvider);
      }
    });
    final balance = AppConfig.enablePoints
        ? ref.watch(pointsProvider).value?.balance
        : null;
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
            ChatHeader(chat: chat),
            if (AppConfig.enablePoints)
              DealBanner(
                chat: chat,
                userId: userId,
                balance: balance,
                busy: _dealBusy,
                onAction: (action) => _onDealAction(chat, action),
              ),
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
                    itemBuilder: (context, index) => MessageBubble(
                      message: merged[index],
                      mine: merged[index].senderId == userId,
                      senderName: _senderName(chat, merged[index]),
                    ),
                  );
                },
              ),
            ),
            if (chat.isActive)
              ChatComposer(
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
