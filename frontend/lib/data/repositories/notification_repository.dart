import '../api/api_client.dart';
import '../dto/chat_models.dart';

abstract class NotificationRepository {
  Future<NotificationPage> list();

  Future<void> markRead(String notificationId);
}

class ApiNotificationRepository implements NotificationRepository {
  ApiNotificationRepository(this._client);

  final ApiClient _client;

  @override
  Future<NotificationPage> list() async =>
      NotificationPage.fromJson(await _client.getObject('/notifications'));

  @override
  Future<void> markRead(String notificationId) async {
    await _client.postObject('/notifications/$notificationId/read');
  }
}
