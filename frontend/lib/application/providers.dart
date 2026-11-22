import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/storage/token_storage.dart';
import '../../data/api/api_client.dart';
import '../../data/dto/account_models.dart';
import '../../data/dto/auth_models.dart';
import '../../data/dto/chat_models.dart';
import '../../data/dto/deal_models.dart';
import '../../data/dto/request_models.dart';
import '../../data/repositories/auth_repository.dart';
import '../../data/repositories/chat_repository.dart';
import '../../data/repositories/consent_repository.dart';
import '../../data/repositories/deal_repository.dart';
import '../../data/repositories/intro_repository.dart';
import '../../data/repositories/network_repository.dart';
import '../../data/repositories/notification_repository.dart';
import '../../data/repositories/privacy_repository.dart';
import '../../data/repositories/profile_repository.dart';
import '../../data/repositories/request_repository.dart';
import 'session_controller.dart';
import 'speech_controller.dart';

final tokenStorageProvider = Provider<TokenStorage>((ref) {
  return SecureTokenStorage();
});

final apiClientProvider = Provider<ApiClient>((ref) {
  final client = ApiClient();
  ref.onDispose(() => client.accessToken = null);
  return client;
});

final authRepositoryProvider = Provider<AuthRepository>((ref) {
  return ApiAuthRepository(ref.watch(apiClientProvider));
});

final profileRepositoryProvider = Provider<ProfileRepository>((ref) {
  return ApiProfileRepository(ref.watch(apiClientProvider));
});

final consentRepositoryProvider = Provider<ConsentRepository>((ref) {
  return ApiConsentRepository(ref.watch(apiClientProvider));
});

final networkRepositoryProvider = Provider<NetworkRepository>((ref) {
  return ApiNetworkRepository(ref.watch(apiClientProvider));
});

final requestRepositoryProvider = Provider<RequestRepository>((ref) {
  return ApiRequestRepository(ref.watch(apiClientProvider));
});

final introRepositoryProvider = Provider<IntroRepository>((ref) {
  return ApiIntroRepository(ref.watch(apiClientProvider));
});

final chatRepositoryProvider = Provider<ChatRepository>((ref) {
  return ApiChatRepository(ref.watch(apiClientProvider));
});

final dealRepositoryProvider = Provider<DealRepository>((ref) {
  return ApiDealRepository(ref.watch(apiClientProvider));
});

final notificationRepositoryProvider = Provider<NotificationRepository>((ref) {
  return ApiNotificationRepository(ref.watch(apiClientProvider));
});

final privacyRepositoryProvider = Provider<PrivacyRepository>((ref) {
  return ApiPrivacyRepository(ref.watch(apiClientProvider));
});

final sessionProvider = NotifierProvider<SessionController, SessionState>(
  SessionController.new,
);

/// ID of the signed-in user. Every provider that caches per-user data watches
/// this, so logging out and in as someone else discards the old user's data.
final sessionUserIdProvider = Provider<String?>((ref) {
  return ref.watch(sessionProvider.select((session) => session.user?.id));
});

final profileProvider = FutureProvider<Profile>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(profileRepositoryProvider).getProfile();
});

final skillsProvider = FutureProvider<SkillsSnapshot>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(profileRepositoryProvider).getSkills();
});

final consentsProvider = FutureProvider<ConsentOverview>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(consentRepositoryProvider).status();
});

final communitiesProvider = FutureProvider<List<Community>>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(networkRepositoryProvider).listCommunities();
});

final connectionsProvider = FutureProvider<List<Connection>>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(networkRepositoryProvider).listConnections();
});

final requestsProvider = FutureProvider<List<RequestSummary>>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(requestRepositoryProvider).list();
});

final introInboxProvider = FutureProvider<List<IntroInboxItem>>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(introRepositoryProvider).inbox();
});

final chatsProvider = FutureProvider<List<ChatSummary>>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(chatRepositoryProvider).list();
});

final pointsProvider = FutureProvider<PointsOverview>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(dealRepositoryProvider).points();
});

final notificationsProvider = FutureProvider<NotificationPage>((ref) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(notificationRepositoryProvider).list();
});

final requestDetailProvider = FutureProvider.family<RequestDetail, String>((
  ref,
  requestId,
) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(requestRepositoryProvider).get(requestId);
});

final introDetailProvider = FutureProvider.family<IntroDetail, String>((
  ref,
  introId,
) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(introRepositoryProvider).get(introId);
});

final chatDetailProvider = FutureProvider.family<ChatDetail, String>((
  ref,
  chatId,
) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(chatRepositoryProvider).get(chatId);
});

final chatMessagesProvider = FutureProvider.family<List<ChatMessage>, String>((
  ref,
  chatId,
) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(chatRepositoryProvider).messages(chatId);
});

final chatLiveMessagesProvider = StreamProvider.family<ChatMessage, String>((
  ref,
  chatId,
) {
  ref.watch(sessionUserIdProvider);
  return ref.watch(chatRepositoryProvider).liveMessages(chatId);
});

final skillSearchProvider = FutureProvider.family<List<Skill>, String>((
  ref,
  query,
) {
  if (query.trim().length < 2) {
    return const <Skill>[];
  }
  return ref.watch(profileRepositoryProvider).searchSkills(query.trim());
});

final memberSearchProvider =
    FutureProvider.family<List<Person>, ({String communityId, String query})>((
      ref,
      search,
    ) {
      ref.watch(sessionUserIdProvider);
      return ref
          .watch(profileRepositoryProvider)
          .searchMembers(search.communityId, search.query);
    });

final unreadNotificationsProvider = FutureProvider<int>((ref) async {
  final page = await ref.watch(notificationsProvider.future);
  return page.unread;
});

final speechControllerProvider =
    NotifierProvider<SpeechController, SpeechState>(SpeechController.new);

final currentUserProvider = Provider<User?>((ref) {
  return ref.watch(sessionProvider).user;
});
