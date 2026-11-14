import '../api/api_client.dart';
import '../dto/page_result.dart';
import '../dto/request_models.dart';

abstract class IntroRepository {
  Future<List<IntroInboxItem>> inbox({String? status});

  Future<IntroDetail> get(String introId);

  Future<IntroDecision> approve(String introId);

  Future<IntroDecision> decline(String introId, {String? reason});
}

class ApiIntroRepository implements IntroRepository {
  ApiIntroRepository(this._client);

  final ApiClient _client;

  @override
  Future<List<IntroInboxItem>> inbox({String? status}) async {
    final json = await _client.getObject(
      '/intro-requests',
      query: {
        'box': 'incoming',
        if (status != null && status.isNotEmpty) 'status': status,
      },
    );
    return PageResult<IntroInboxItem>.fromJson(
      json,
      IntroInboxItem.fromJson,
    ).items;
  }

  @override
  Future<IntroDetail> get(String introId) async =>
      IntroDetail.fromJson(await _client.getObject('/intro-requests/$introId'));

  @override
  Future<IntroDecision> approve(String introId) async {
    final json = await _client.postObject('/intro-requests/$introId/approve');
    return IntroDecision.fromJson(json);
  }

  @override
  Future<IntroDecision> decline(String introId, {String? reason}) async {
    final json = await _client.postObject(
      '/intro-requests/$introId/decline',
      body: {'reason': reason ?? ''},
    );
    return IntroDecision.fromJson(json);
  }
}
