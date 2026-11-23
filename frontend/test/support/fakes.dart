import 'package:connect/core/storage/token_storage.dart';
import 'package:connect/data/dto/account_models.dart';
import 'package:connect/data/dto/auth_models.dart';
import 'package:connect/data/dto/request_models.dart';
import 'package:connect/data/repositories/auth_repository.dart';
import 'package:connect/data/repositories/consent_repository.dart';
import 'package:connect/data/repositories/intro_repository.dart';
import 'package:speech_to_text/speech_to_text.dart';

final demoUser = User(
  id: 'user-1',
  email: 'alex@demo.connect',
  displayName: 'Alex Demo',
  status: 'active',
  locale: 'de',
  emailVerifiedAt: DateTime.utc(2026, 1, 1),
  createdAt: DateTime.utc(2026, 1, 1),
);

AuthResult authResult({
  String accessToken = 'access-token',
  String refreshToken = 'refresh-token',
  User? user,
}) => AuthResult(
  accessToken: accessToken,
  refreshToken: refreshToken,
  tokenType: 'Bearer',
  accessExpiresAt: DateTime.utc(2026, 1, 1, 0, 15),
  refreshExpiresAt: DateTime.utc(2026, 1, 8),
  user: user ?? demoUser,
);

class FakeTokenStorage implements TokenStorage {
  FakeTokenStorage({
    this.accessToken,
    this.refreshToken,
    this.onboardingComplete = false,
  });

  String? accessToken;
  String? refreshToken;
  bool onboardingComplete;
  int clearCount = 0;

  @override
  Future<void> clear() async {
    accessToken = null;
    refreshToken = null;
    clearCount++;
  }

  @override
  Future<String?> readAccessToken() async => accessToken;

  @override
  Future<bool> readOnboardingComplete() async => onboardingComplete;

  @override
  Future<String?> readRefreshToken() async => refreshToken;

  @override
  Future<void> saveOnboardingComplete(bool value) async {
    onboardingComplete = value;
  }

  @override
  Future<void> saveTokens({
    required String accessToken,
    required String refreshToken,
  }) async {
    this.accessToken = accessToken;
    this.refreshToken = refreshToken;
  }
}

class FakeAuthRepository implements AuthRepository {
  FakeAuthRepository({this.loginResult, this.meResult});

  AuthResult? loginResult;
  User? meResult;
  String? logoutToken;
  int loginCalls = 0;

  @override
  Future<AuthResult> login({
    required String email,
    required String password,
  }) async {
    loginCalls++;
    return loginResult ?? authResult();
  }

  @override
  Future<void> logout(String refreshToken) async {
    logoutToken = refreshToken;
  }

  @override
  Future<User> me() async => meResult ?? demoUser;

  int refreshCalls = 0;
  Object? refreshError;
  AuthResult? refreshResult;

  @override
  Future<AuthResult> refresh(String refreshToken) async {
    refreshCalls++;
    // Yield so concurrent callers overlap like real network calls.
    await Future<void>.delayed(Duration.zero);
    final error = refreshError;
    if (error != null) {
      throw error;
    }
    return refreshResult ?? authResult();
  }

  @override
  Future<AuthResult> register({
    required String email,
    required String password,
    required String displayName,
  }) async => loginResult ?? authResult();

  @override
  Future<AuthResult> verifyEmail(String token) async =>
      loginResult ?? authResult();

  @override
  Future<String?> requestPasswordReset(String email) async => null;

  @override
  Future<void> confirmPasswordReset({
    required String token,
    required String newPassword,
  }) async {}

  @override
  Future<User> updateDisplayName(String displayName) async => demoUser;
}

class FakeConsentRepository implements ConsentRepository {
  FakeConsentRepository(this.overview);

  ConsentOverview overview;
  final List<String> granted = [];
  final List<String> revoked = [];

  @override
  Future<Consent> grant(String type) async {
    granted.add(type);
    return Consent(
      type: type,
      required: Consent.requiredTypes.contains(type),
      active: true,
      policyVersion: overview.policyVersion,
      grantedAt: DateTime.utc(2026, 1, 1),
    );
  }

  @override
  Future<void> revoke(String type) async {
    revoked.add(type);
  }

  @override
  Future<ConsentOverview> status() async => overview;
}

class FakeSpeechToText extends SpeechToText {
  FakeSpeechToText() : super.withMethodChannel();

  bool initializeResult = true;

  /// Like the real plugin, a failed start throws instead of returning false.
  bool listenFails = false;
  bool listenInvoked = false;
  bool stopInvoked = false;
  SpeechResultListener? resultListener;
  SpeechErrorListener? capturedErrorListener;

  @override
  Future<bool> initialize({
    SpeechErrorListener? onError,
    SpeechStatusListener? onStatus,
    dynamic debugLogging = false,
    Duration finalTimeout = SpeechToText.defaultFinalTimeout,
    List<SpeechConfigOption>? options,
  }) async {
    capturedErrorListener = onError;
    return initializeResult;
  }

  @override
  Future listen({
    SpeechResultListener? onResult,
    @Deprecated('Use SpeechListenOptions.listenFor instead')
    Duration? listenFor,
    @Deprecated('Use SpeechListenOptions.pauseFor instead') Duration? pauseFor,
    @Deprecated('Use SpeechListenOptions.localeId instead') String? localeId,
    SpeechSoundLevelChange? onSoundLevelChange,
    @Deprecated('Use SpeechListenOptions.cancelOnError instead')
    cancelOnError = false,
    @Deprecated('Use SpeechListenOptions.partialResults instead')
    partialResults = true,
    @Deprecated('Use SpeechListenOptions.onDevice instead') onDevice = false,
    @Deprecated('Use SpeechListenOptions.listenMode instead')
    ListenMode listenMode = ListenMode.confirmation,
    @Deprecated('Use SpeechListenOptions.sampleRate instead') sampleRate = 0,
    SpeechListenOptions? listenOptions,
  }) async {
    resultListener = onResult;
    listenInvoked = true;
    if (listenFails) {
      throw ListenFailedException('listen failed');
    }
    // The Android plugin completes listen() with null, not a bool.
    return null;
  }

  @override
  Future<void> stop() async {
    stopInvoked = true;
  }

  @override
  Future<void> cancel() async {}
}

class FakeIntroRepository implements IntroRepository {
  FakeIntroRepository({required this.detail});

  final IntroDetail detail;
  final List<String> approved = [];
  final List<String> declined = [];

  @override
  Future<IntroDecision> approve(String introId) async {
    approved.add(introId);
    return IntroDecision(
      id: introId,
      status: 'APPROVED',
      alreadyDecided: false,
      decidedAt: DateTime.utc(2026, 1, 1),
    );
  }

  @override
  Future<IntroDecision> decline(String introId, {String? reason}) async {
    declined.add(introId);
    return IntroDecision(
      id: introId,
      status: 'DECLINED',
      alreadyDecided: false,
      decidedAt: DateTime.utc(2026, 1, 1),
    );
  }

  @override
  Future<IntroDetail> get(String introId) async => detail;

  @override
  Future<List<IntroInboxItem>> inbox({String? status}) async => const [];
}
