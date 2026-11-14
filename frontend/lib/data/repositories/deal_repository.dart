import '../api/api_client.dart';
import '../dto/deal_models.dart';

abstract class DealRepository {
  Future<PointsOverview> points();

  Future<DealEvent> offer(String chatId, int amount, String note);

  Future<DealEvent> accept(String dealId);

  Future<DealEvent> decline(String dealId);

  Future<DealEvent> withdraw(String dealId);

  Future<DealEvent> complete(String chatId);

  Future<DealEvent> declineJob(String chatId);
}

class ApiDealRepository implements DealRepository {
  ApiDealRepository(this._client);

  final ApiClient _client;

  @override
  Future<PointsOverview> points() async =>
      PointsOverview.fromJson(await _client.getObject('/me/points'));

  @override
  Future<DealEvent> offer(String chatId, int amount, String note) =>
      _post('/chats/$chatId/offers', {'amount': amount, 'note': note});

  @override
  Future<DealEvent> accept(String dealId) => _post('/deals/$dealId/accept');

  @override
  Future<DealEvent> decline(String dealId) => _post('/deals/$dealId/decline');

  @override
  Future<DealEvent> withdraw(String dealId) => _post('/deals/$dealId/withdraw');

  @override
  Future<DealEvent> complete(String chatId) => _post('/chats/$chatId/complete');

  @override
  Future<DealEvent> declineJob(String chatId) =>
      _post('/chats/$chatId/decline-job');

  Future<DealEvent> _post(String path, [Object? body]) async =>
      DealEvent.fromJson(await _client.postObject(path, body: body));
}
