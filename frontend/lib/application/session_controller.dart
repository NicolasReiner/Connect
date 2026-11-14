import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/config/app_config.dart';
import '../../data/api/api_client.dart';
import '../../data/dto/auth_models.dart';
import 'providers.dart';

enum SessionStatus { restoring, unauthenticated, authenticated }

class SessionState {
  const SessionState({
    required this.status,
    this.user,
    this.onboardingComplete = false,
    this.busy = false,
    this.error,
  });

  const SessionState.restoring()
    : status = SessionStatus.restoring,
      user = null,
      onboardingComplete = false,
      busy = false,
      error = null;

  final SessionStatus status;
  final User? user;
  final bool onboardingComplete;
  final bool busy;
  final String? error;

  bool get isAuthenticated => status == SessionStatus.authenticated;

  bool get isRestoring => status == SessionStatus.restoring;

  SessionState copyWith({
    SessionStatus? status,
    User? user,
    bool? onboardingComplete,
    bool? busy,
    String? error,
    bool clearError = false,
  }) => SessionState(
    status: status ?? this.status,
    user: user ?? this.user,
    onboardingComplete: onboardingComplete ?? this.onboardingComplete,
    busy: busy ?? this.busy,
    error: clearError ? null : (error ?? this.error),
  );
}

class SessionController extends Notifier<SessionState> {
  Future<String?>? _renewing;

  @override
  SessionState build() {
    ref.read(apiClientProvider).onUnauthorized = renewAccessToken;
    Future<void>.microtask(_restore);
    return const SessionState.restoring();
  }

  /// Renews the access token with the stored refresh token. Concurrent 401s
  /// share one refresh call, because the backend rotates (revokes) the
  /// refresh token on every use and a second parallel call would fail.
  Future<String?> renewAccessToken() {
    return _renewing ??= _renew().whenComplete(() => _renewing = null);
  }

  Future<String?> _renew() async {
    if (!state.isAuthenticated) {
      // A screen still fetching right after logout must not wipe a session
      // that is being set up concurrently.
      return null;
    }
    final refreshToken = await ref
        .read(tokenStorageProvider)
        .readRefreshToken();
    if (refreshToken == null || refreshToken.isEmpty) {
      return null;
    }
    final renewed = await _tryRefresh(refreshToken);
    if (!renewed) {
      await _clearLocalSession();
      return null;
    }
    return ref.read(apiClientProvider).accessToken;
  }

  Future<void> _restore() async {
    final storage = ref.read(tokenStorageProvider);
    final client = ref.read(apiClientProvider);
    final access = await storage.readAccessToken();
    final refreshToken = await storage.readRefreshToken();
    if (access == null || access.isEmpty) {
      _setUnauthenticated();
      return;
    }
    client.accessToken = access;
    final onboarding = await storage.readOnboardingComplete();
    try {
      final user = await ref.read(authRepositoryProvider).me();
      state = SessionState(
        status: SessionStatus.authenticated,
        user: user,
        onboardingComplete: onboarding,
      );
    } on ApiException catch (error) {
      if (error.isUnauthorized && refreshToken != null) {
        final restored = await _tryRefresh(refreshToken);
        if (restored) {
          state = state.copyWith(onboardingComplete: onboarding);
          return;
        }
      }
      await storage.clear();
      client.accessToken = null;
      _setUnauthenticated(error.message);
    }
  }

  Future<bool> _tryRefresh(String refreshToken) async {
    try {
      final result = await ref
          .read(authRepositoryProvider)
          .refresh(refreshToken);
      await _persistSession(result);
      state = SessionState(
        status: SessionStatus.authenticated,
        user: result.user,
        onboardingComplete: state.onboardingComplete,
      );
      return true;
    } on ApiException {
      return false;
    }
  }

  Future<AuthResult> login({
    required String email,
    required String password,
  }) async {
    state = state.copyWith(busy: true, clearError: true);
    try {
      final result = await ref
          .read(authRepositoryProvider)
          .login(email: email.trim(), password: password);
      if (result.hasSession) {
        await _activate(result);
      } else {
        _setUnauthenticated();
      }
      return result;
    } on ApiException catch (error) {
      _setUnauthenticated(error.message);
      rethrow;
    }
  }

  Future<AuthResult> register({
    required String email,
    required String password,
    required String displayName,
  }) async {
    state = state.copyWith(busy: true, clearError: true);
    try {
      final result = await ref
          .read(authRepositoryProvider)
          .register(
            email: email.trim(),
            password: password,
            displayName: displayName.trim(),
          );
      if (result.hasSession) {
        await _activate(result);
      } else {
        _setUnauthenticated();
      }
      return result;
    } on ApiException catch (error) {
      _setUnauthenticated(error.message);
      rethrow;
    }
  }

  Future<AuthResult> verifyEmail(String token) async {
    state = state.copyWith(busy: true, clearError: true);
    try {
      final result = await ref
          .read(authRepositoryProvider)
          .verifyEmail(token.trim());
      if (result.hasSession) {
        await _activate(result);
      } else {
        _setUnauthenticated();
      }
      return result;
    } on ApiException catch (error) {
      state = state.copyWith(busy: false, error: error.message);
      rethrow;
    }
  }

  Future<void> refreshUser() async {
    try {
      final user = await ref.read(authRepositoryProvider).me();
      state = state.copyWith(user: user);
    } on ApiException {
      // Keep the last known user; individual screens surface their own errors.
    }
  }

  Future<void> setOnboardingComplete(bool complete) async {
    await ref.read(tokenStorageProvider).saveOnboardingComplete(complete);
    state = state.copyWith(onboardingComplete: complete);
  }

  Future<void> logout() async {
    state = state.copyWith(busy: true);
    final storage = ref.read(tokenStorageProvider);
    final refreshToken = await storage.readRefreshToken();
    if (refreshToken != null && refreshToken.isNotEmpty) {
      try {
        await ref.read(authRepositoryProvider).logout(refreshToken);
      } on ApiException {
        // Local logout must succeed even if the server session is gone.
      }
    }
    await _clearLocalSession();
  }

  Future<void> deleteAccount() async {
    state = state.copyWith(busy: true);
    await ref.read(privacyRepositoryProvider).deleteAccount();
    await _clearLocalSession();
  }

  Future<void> _activate(AuthResult result) async {
    await _persistSession(result);
    final onboarding = await ref
        .read(tokenStorageProvider)
        .readOnboardingComplete();
    state = SessionState(
      status: SessionStatus.authenticated,
      user: result.user,
      onboardingComplete: onboarding,
    );
  }

  Future<void> _persistSession(AuthResult result) async {
    final access = result.accessToken;
    final refreshToken = result.refreshToken;
    if (access == null || refreshToken == null) {
      return;
    }
    await ref
        .read(tokenStorageProvider)
        .saveTokens(accessToken: access, refreshToken: refreshToken);
    ref.read(apiClientProvider).accessToken = access;
  }

  Future<void> _clearLocalSession() async {
    await ref.read(tokenStorageProvider).clear();
    ref.read(apiClientProvider).accessToken = null;
    _setUnauthenticated();
  }

  void _setUnauthenticated([String? error]) {
    state = SessionState(
      status: SessionStatus.unauthenticated,
      user: null,
      onboardingComplete: state.onboardingComplete,
      error: error,
    );
  }
}

extension SessionErrorText on Object {
  String get friendlyMessage => this is ApiException
      ? (this as ApiException).message
      : AppConfig.errorGeneric;
}
