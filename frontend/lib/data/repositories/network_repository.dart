import '../api/api_client.dart';
import '../dto/account_models.dart';

abstract class NetworkRepository {
  Future<List<Community>> listCommunities();

  Future<Community> joinCommunity(String inviteCode);

  Future<List<Connection>> listConnections();

  Future<ConnectionResult> inviteConnection({
    required String targetId,
    required String communityId,
  });

  Future<ConnectionResult> acceptConnection(String connectionId);

  Future<ConnectionResult> declineConnection(String connectionId);

  Future<void> deleteConnection(String connectionId);

  Future<void> blockUser(String userId);

  Future<void> unblockUser(String userId);

  Future<ReportResult> report({
    required String communityId,
    required String targetType,
    required String targetId,
    required String reason,
  });
}

class ApiNetworkRepository implements NetworkRepository {
  ApiNetworkRepository(this._client);

  final ApiClient _client;

  @override
  Future<List<Community>> listCommunities() async {
    final items = await _client.getList('/communities');
    return items
        .whereType<Map>()
        .map((item) => Community.fromJson(item.cast<String, dynamic>()))
        .toList(growable: false);
  }

  @override
  Future<Community> joinCommunity(String inviteCode) async {
    final json = await _client.postObject(
      '/communities/join',
      body: {'invite_code': inviteCode},
    );
    return Community.fromJson(json);
  }

  @override
  Future<List<Connection>> listConnections() async {
    final items = await _client.getList('/connections');
    return items
        .whereType<Map>()
        .map((item) => Connection.fromJson(item.cast<String, dynamic>()))
        .toList(growable: false);
  }

  @override
  Future<ConnectionResult> inviteConnection({
    required String targetId,
    required String communityId,
  }) async {
    final json = await _client.postObject(
      '/connections/invitations',
      body: {'target_id': targetId, 'community_id': communityId},
    );
    return ConnectionResult.fromJson(json);
  }

  @override
  Future<ConnectionResult> acceptConnection(String connectionId) async {
    final json = await _client.postObject('/connections/$connectionId/accept');
    return ConnectionResult.fromJson(json);
  }

  @override
  Future<ConnectionResult> declineConnection(String connectionId) async {
    final json = await _client.postObject('/connections/$connectionId/decline');
    return ConnectionResult.fromJson(json);
  }

  @override
  Future<void> deleteConnection(String connectionId) async {
    await _client.delete('/connections/$connectionId');
  }

  @override
  Future<void> blockUser(String userId) async {
    await _client.postObject('/blocks', body: {'user_id': userId});
  }

  @override
  Future<void> unblockUser(String userId) async {
    await _client.delete('/blocks/$userId');
  }

  @override
  Future<ReportResult> report({
    required String communityId,
    required String targetType,
    required String targetId,
    required String reason,
  }) async {
    final json = await _client.postObject(
      '/reports',
      body: {
        'community_id': communityId,
        'target_type': targetType,
        'target_id': targetId,
        'reason': reason,
      },
    );
    return ReportResult.fromJson(json);
  }
}
