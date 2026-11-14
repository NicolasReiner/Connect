import '../api/api_client.dart';
import '../dto/page_result.dart';
import '../dto/request_models.dart';

abstract class RequestRepository {
  Future<RequestDetail> create({
    required String communityId,
    required String text,
  });

  Future<List<RequestSummary>> list();

  Future<RequestDetail> get(String requestId);

  Future<void> cancel(String requestId);

  Future<RequestDetail> rematch(String requestId);

  Future<void> complete(String requestId);
}

class ApiRequestRepository implements RequestRepository {
  ApiRequestRepository(this._client);

  final ApiClient _client;

  @override
  Future<RequestDetail> create({
    required String communityId,
    required String text,
  }) async {
    final json = await _client.postObject(
      '/requests',
      body: {'community_id': communityId, 'text': text},
    );
    return RequestDetail.fromJson(json);
  }

  @override
  Future<List<RequestSummary>> list() async {
    final json = await _client.getObject('/requests');
    return PageResult<RequestSummary>.fromJson(
      json,
      RequestSummary.fromJson,
    ).items;
  }

  @override
  Future<RequestDetail> get(String requestId) async =>
      RequestDetail.fromJson(await _client.getObject('/requests/$requestId'));

  @override
  Future<void> cancel(String requestId) async {
    await _client.postObject('/requests/$requestId/cancel');
  }

  @override
  Future<RequestDetail> rematch(String requestId) async {
    final json = await _client.postObject('/requests/$requestId/rematch');
    return RequestDetail.fromJson(json);
  }

  @override
  Future<void> complete(String requestId) async {
    await _client.postObject('/requests/$requestId/complete');
  }
}
