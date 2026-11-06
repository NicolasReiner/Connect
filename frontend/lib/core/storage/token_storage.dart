import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../../core/config/app_config.dart';

abstract class TokenStorage {
  Future<String?> readAccessToken();

  Future<String?> readRefreshToken();

  Future<void> saveTokens({
    required String accessToken,
    required String refreshToken,
  });

  Future<void> clear();

  Future<bool> readOnboardingComplete();

  Future<void> saveOnboardingComplete(bool value);
}

/// Secure token persistence. Tokens never touch SharedPreferences.
class SecureTokenStorage implements TokenStorage {
  SecureTokenStorage({FlutterSecureStorage? storage})
    : _storage = storage ?? const FlutterSecureStorage();

  final FlutterSecureStorage _storage;

  @override
  Future<String?> readAccessToken() =>
      _storage.read(key: AppConfig.tokenKeyAccess);

  @override
  Future<String?> readRefreshToken() =>
      _storage.read(key: AppConfig.tokenKeyRefresh);

  @override
  Future<void> saveTokens({
    required String accessToken,
    required String refreshToken,
  }) async {
    await _storage.write(key: AppConfig.tokenKeyAccess, value: accessToken);
    await _storage.write(key: AppConfig.tokenKeyRefresh, value: refreshToken);
  }

  @override
  Future<void> clear() async {
    await _storage.delete(key: AppConfig.tokenKeyAccess);
    await _storage.delete(key: AppConfig.tokenKeyRefresh);
  }

  @override
  Future<bool> readOnboardingComplete() async =>
      await _storage.read(key: AppConfig.tokenKeyOnboarding) == 'true';

  @override
  Future<void> saveOnboardingComplete(bool value) => _storage.write(
    key: AppConfig.tokenKeyOnboarding,
    value: value.toString(),
  );
}
