import 'dart:async';
import 'dart:convert';

import 'package:web_socket_channel/web_socket_channel.dart';

import '../../core/config/app_config.dart';
import '../api/api_client.dart';
import '../dto/chat_models.dart';
import '../dto/page_result.dart';

abstract class ChatRepository {
  Future<List<ChatSummary>> list();

  Future<ChatDetail> get(String chatId);

  Future<List<ChatMessage>> messages(String chatId, {String? cursor});

  Future<ChatMessage> send(String chatId, String body);

  Future<void> leave(String chatId);

  Stream<ChatMessage> liveMessages(String chatId);
}

class ApiChatRepository implements ChatRepository {
  ApiChatRepository(this._client);

  final ApiClient _client;

  @override
  Future<List<ChatSummary>> list() async {
    final items = await _client.getList('/chats');
    return items
        .whereType<Map>()
        .map((item) => ChatSummary.fromJson(item.cast<String, dynamic>()))
        .toList(growable: false);
  }

  @override
  Future<ChatDetail> get(String chatId) async =>
      ChatDetail.fromJson(await _client.getObject('/chats/$chatId'));

  @override
  Future<List<ChatMessage>> messages(String chatId, {String? cursor}) async {
    final json = await _client.getObject(
      '/chats/$chatId/messages',
      query: {
        'limit': 100,
        if (cursor != null && cursor.isNotEmpty) 'cursor': cursor,
      },
    );
    return PageResult<ChatMessage>.fromJson(json, ChatMessage.fromJson).items;
  }

  @override
  Future<ChatMessage> send(String chatId, String body) async {
    final json = await _client.postObject(
      '/chats/$chatId/messages',
      body: {'body': body},
    );
    return ChatMessage.fromJson(json);
  }

  @override
  Future<void> leave(String chatId) async {
    await _client.postObject('/chats/$chatId/leave');
  }

  @override
  Stream<ChatMessage> liveMessages(String chatId) {
    final token = _client.accessToken;
    if (!AppConfig.enableWebSockets || token == null || token.isEmpty) {
      return const Stream.empty();
    }
    final controller = StreamController<ChatMessage>();
    final uri = Uri.parse('${AppConfig.wsBaseUrl}/chats/$chatId/ws')
        .replace(queryParameters: {'ticket': token});
    final channel = WebSocketChannel.connect(uri);
    late final StreamSubscription<dynamic> subscription;
    subscription = channel.stream.listen(
      (event) {
        try {
          final decoded = jsonDecode(event.toString());
          if (decoded is Map && decoded['type'] == 'message.created') {
            final message = decoded['message'];
            if (message is Map) {
              controller.add(
                ChatMessage.fromJson(message.cast<String, dynamic>()),
              );
            }
          }
        } on FormatException {
          // Ignore malformed frames; REST polling remains the fallback.
        }
      },
      onError: controller.addError,
      onDone: controller.close,
      cancelOnError: false,
    );
    controller.onCancel = () async {
      await subscription.cancel();
      await channel.sink.close();
    };
    return controller.stream;
  }
}
