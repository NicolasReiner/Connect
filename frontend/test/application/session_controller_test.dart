import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:platform/application/providers.dart';
import 'package:platform/application/session_controller.dart';
import 'package:platform/data/api/api_client.dart';
import 'package:platform/data/dto/auth_models.dart';
import 'package:platform/data/dto/request_models.dart';
import 'package:platform/data/repositories/request_repository.dart';

import '../support/fakes.dart';

class _CountingRequestRepository extends Fake implements RequestRepository {
  int listCalls = 0;

  @override
  Future<List<RequestSummary>> list() async {
    listCalls++;
    return const [];
  }
}

final _otherUser = User(
  id: 'user-2',
  email: 'mia@demo.connect',
  displayName: 'Mia Demo',
  status: 'active',
  locale: 'de',
  createdAt: DateTime.utc(2026, 1, 1),
);

void main() {
  late FakeTokenStorage storage;
  late FakeAuthRepository auth;
  late ApiClient client;
  late _CountingRequestRepository requests;
  late ProviderContainer container;

  Future<void> settle() => Future<void>.delayed(Duration.zero);

  setUp(() async {
    storage = FakeTokenStorage();
    auth = FakeAuthRepository();
    client = ApiClient();
    requests = _CountingRequestRepository();
    container = ProviderContainer(
      overrides: [
        tokenStorageProvider.overrideWithValue(storage),
        authRepositoryProvider.overrideWithValue(auth),
        apiClientProvider.overrideWithValue(client),
        requestRepositoryProvider.overrideWithValue(requests),
      ],
    );
    container.read(sessionProvider);
    await settle();
  });

  tearDown(() => container.dispose());

  SessionController controller() => container.read(sessionProvider.notifier);

  group('account switch', () {
    test('per-user data is refetched when another user logs in', () async {
      await controller().login(email: 'alex@demo.connect', password: 'x');
      final sub = container.listen(requestsProvider, (_, _) {});
      await container.read(requestsProvider.future);
      expect(requests.listCalls, 1);

      await controller().logout();
      auth.loginResult = authResult(user: _otherUser);
      await controller().login(email: 'mia@demo.connect', password: 'x');
      await container.read(requestsProvider.future);

      expect(container.read(sessionUserIdProvider), 'user-2');
      expect(requests.listCalls, greaterThanOrEqualTo(2));
      sub.close();
    });

    test('refreshing the same user keeps cached data', () async {
      await controller().login(email: 'alex@demo.connect', password: 'x');
      await container.read(requestsProvider.future);

      await controller().refreshUser();
      await container.read(requestsProvider.future);

      expect(requests.listCalls, 1);
    });
  });

  group('access token renewal', () {
    test('is wired into the API client', () {
      expect(client.onUnauthorized, isNotNull);
    });

    test('stores and applies the renewed tokens', () async {
      await controller().login(email: 'alex@demo.connect', password: 'x');
      auth.refreshResult = authResult(
        accessToken: 'renewed-access',
        refreshToken: 'renewed-refresh',
      );

      final token = await controller().renewAccessToken();

      expect(token, 'renewed-access');
      expect(client.accessToken, 'renewed-access');
      expect(storage.refreshToken, 'renewed-refresh');
      expect(container.read(sessionProvider).isAuthenticated, isTrue);
    });

    test('concurrent 401s share one refresh call', () async {
      await controller().login(email: 'alex@demo.connect', password: 'x');

      final results = await Future.wait([
        controller().renewAccessToken(),
        controller().renewAccessToken(),
        controller().renewAccessToken(),
      ]);

      expect(auth.refreshCalls, 1);
      expect(results.toSet(), {'access-token'});
    });

    test('a dead refresh token ends the session', () async {
      await controller().login(email: 'alex@demo.connect', password: 'x');
      auth.refreshError = const ApiException(message: 'x', statusCode: 401);

      final token = await controller().renewAccessToken();

      expect(token, isNull);
      expect(
        container.read(sessionProvider).status,
        SessionStatus.unauthenticated,
      );
      expect(storage.accessToken, isNull);
      expect(client.accessToken, isNull);
    });

    test('does nothing while logged out', () async {
      storage.refreshToken = 'stale';

      final token = await controller().renewAccessToken();

      expect(token, isNull);
      expect(auth.refreshCalls, 0);
    });
  });
}
