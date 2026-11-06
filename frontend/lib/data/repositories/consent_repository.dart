import '../api/api_client.dart';
import '../dto/account_models.dart';

abstract class ConsentRepository {
  Future<ConsentOverview> status();

  Future<Consent> grant(String type);

  Future<void> revoke(String type);
}

class ApiConsentRepository implements ConsentRepository {
  ApiConsentRepository(this._client);

  final ApiClient _client;

  @override
  Future<ConsentOverview> status() async =>
      ConsentOverview.fromJson(await _client.getObject('/me/consents'));

  @override
  Future<Consent> grant(String type) async {
    final json = await _client.postObject(
      '/me/consents',
      body: {'type': type, 'source': 'app'},
    );
    return Consent.fromJson(json);
  }

  @override
  Future<void> revoke(String type) async {
    await _client.delete('/me/consents/$type');
  }
}
