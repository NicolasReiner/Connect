import '../api/api_client.dart';
import '../dto/auth_models.dart';

abstract class AuthRepository {
  Future<AuthResult> login({required String email, required String password});

  Future<AuthResult> register({
    required String email,
    required String password,
    required String displayName,
  });

  Future<AuthResult> verifyEmail(String token);

  Future<String?> requestPasswordReset(String email);

  Future<void> confirmPasswordReset({
    required String token,
    required String newPassword,
  });

  Future<AuthResult> refresh(String refreshToken);

  Future<void> logout(String refreshToken);

  Future<User> me();

  Future<User> updateDisplayName(String displayName);
}

class ApiAuthRepository implements AuthRepository {
  ApiAuthRepository(this._client);

  final ApiClient _client;

  @override
  Future<AuthResult> login({
    required String email,
    required String password,
  }) async {
    final json = await _client.postObject(
      '/auth/login',
      body: {'email': email, 'password': password},
    );
    return AuthResult.fromJson(json);
  }

  @override
  Future<AuthResult> register({
    required String email,
    required String password,
    required String displayName,
  }) async {
    final json = await _client.postObject(
      '/auth/register',
      body: {'email': email, 'password': password, 'display_name': displayName},
    );
    return AuthResult.fromJson(json);
  }

  @override
  Future<AuthResult> verifyEmail(String token) async {
    final json = await _client.postObject(
      '/auth/verify-email',
      body: {'token': token},
    );
    return AuthResult.fromJson(json);
  }

  @override
  Future<String?> requestPasswordReset(String email) async {
    final json = await _client.postObject(
      '/auth/password-reset/request',
      body: {'email': email},
    );
    final token = json['dev_token'];
    return token is String && token.isNotEmpty ? token : null;
  }

  @override
  Future<void> confirmPasswordReset({
    required String token,
    required String newPassword,
  }) async {
    await _client.postObject(
      '/auth/password-reset/confirm',
      body: {'token': token, 'new_password': newPassword},
    );
  }

  @override
  Future<AuthResult> refresh(String refreshToken) async {
    final json = await _client.postObject(
      '/auth/refresh',
      body: {'refresh_token': refreshToken},
    );
    return AuthResult.fromJson(json);
  }

  @override
  Future<void> logout(String refreshToken) async {
    await _client.postObject(
      '/auth/logout',
      body: {'refresh_token': refreshToken},
    );
  }

  @override
  Future<User> me() async => User.fromJson(await _client.getObject('/me'));

  @override
  Future<User> updateDisplayName(String displayName) async {
    final json = await _client.patchObject(
      '/me',
      body: {'display_name': displayName},
    );
    return User.fromJson(json);
  }
}
