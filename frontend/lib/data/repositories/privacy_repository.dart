import '../api/api_client.dart';

abstract class PrivacyRepository {
  Future<Map<String, dynamic>> exportData();

  Future<void> deleteAccount();
}

class ApiPrivacyRepository implements PrivacyRepository {
  ApiPrivacyRepository(this._client);

  final ApiClient _client;

  @override
  Future<Map<String, dynamic>> exportData() async =>
      _client.getObject('/me/export');

  @override
  Future<void> deleteAccount() async {
    await _client.delete('/me');
  }
}
