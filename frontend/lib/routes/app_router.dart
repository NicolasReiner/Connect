import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../application/providers.dart';
import '../application/session_controller.dart';
import '../core/config/app_config.dart';
import '../features/auth/presentation/forgot_password_screen.dart';
import '../features/auth/presentation/login_screen.dart';
import '../features/auth/presentation/register_screen.dart';
import '../features/auth/presentation/splash_screen.dart';
import '../features/auth/presentation/verify_email_screen.dart';
import '../features/chat/presentation/chat_list_screen.dart';
import '../features/chat/presentation/chat_screen.dart';
import '../features/home/presentation/home_screen.dart';
import '../features/intros/presentation/intro_detail_screen.dart';
import '../features/intros/presentation/intro_inbox_screen.dart';
import '../features/network/presentation/network_screen.dart';
import '../features/notifications/presentation/notifications_screen.dart';
import '../features/onboarding/presentation/onboarding_consent_screen.dart';
import '../features/onboarding/presentation/onboarding_profile_screen.dart';
import '../features/onboarding/presentation/onboarding_skills_screen.dart';
import '../features/profile/presentation/profile_screen.dart';
import '../features/requests/presentation/request_status_screen.dart';
import '../features/settings/presentation/settings_screen.dart';

class _RouterRefreshNotifier extends ChangeNotifier {
  void refresh() => notifyListeners();
}

final _routerRefreshProvider = Provider<_RouterRefreshNotifier>((ref) {
  final notifier = _RouterRefreshNotifier();
  ref.listen<SessionState>(sessionProvider, (_, _) => notifier.refresh());
  ref.onDispose(notifier.dispose);
  return notifier;
});

final routerProvider = Provider<GoRouter>((ref) {
  final refresh = ref.watch(_routerRefreshProvider);
  final router = GoRouter(
    initialLocation: '/splash',
    refreshListenable: refresh,
    redirect: (context, state) {
      final session = ref.read(sessionProvider);
      final path = state.matchedLocation;
      final authRoute =
          path == '/login' ||
          path == '/register' ||
          path == '/forgot-password' ||
          path == '/verify-email';
      if (session.isRestoring) {
        return path == '/splash' ? null : '/splash';
      }
      if (!session.isAuthenticated) {
        if (path == '/splash') return '/login';
        return authRoute ? null : '/login';
      }
      if (authRoute || path == '/splash') return '/';
      return null;
    },
    routes: [
      GoRoute(
        path: '/splash',
        builder: (context, state) => const SplashScreen(),
      ),
      GoRoute(path: '/login', builder: (context, state) => const LoginScreen()),
      GoRoute(
        path: '/register',
        builder: (context, state) => const RegisterScreen(),
      ),
      GoRoute(
        path: '/verify-email',
        builder: (context, state) =>
            VerifyEmailScreen(initialToken: state.uri.queryParameters['token']),
      ),
      GoRoute(
        path: '/forgot-password',
        builder: (context, state) => const ForgotPasswordScreen(),
      ),
      GoRoute(
        path: '/onboarding/profile',
        builder: (context, state) => const OnboardingProfileScreen(),
      ),
      GoRoute(
        path: '/onboarding/skills',
        builder: (context, state) => const OnboardingSkillsScreen(),
      ),
      GoRoute(
        path: '/onboarding/consent',
        builder: (context, state) => const OnboardingConsentScreen(),
      ),
      GoRoute(
        path: '/onboarding/network',
        builder: (context, state) => const NetworkScreen(isOnboarding: true),
      ),
      ShellRoute(
        builder: (context, state, child) => MainShell(child: child),
        routes: [
          GoRoute(path: '/', builder: (context, state) => const HomeScreen()),
          GoRoute(
            path: '/requests/:id',
            builder: (context, state) => RequestStatusScreen(
              requestId: state.pathParameters['id'] ?? '',
            ),
          ),
          GoRoute(
            path: '/intros',
            builder: (context, state) => const IntroInboxScreen(),
          ),
          GoRoute(
            path: '/intros/:id',
            builder: (context, state) =>
                IntroDetailScreen(introId: state.pathParameters['id'] ?? ''),
          ),
          GoRoute(
            path: '/chats',
            builder: (context, state) => const ChatListScreen(),
          ),
          GoRoute(
            path: '/chats/:id',
            builder: (context, state) =>
                ChatScreen(chatId: state.pathParameters['id'] ?? ''),
          ),
          GoRoute(
            path: '/notifications',
            builder: (context, state) => const NotificationsScreen(),
          ),
          GoRoute(
            path: '/profile',
            builder: (context, state) => const ProfileScreen(),
          ),
          GoRoute(
            path: '/profile/edit',
            builder: (context, state) => const ProfileEditScreen(),
          ),
          GoRoute(
            path: '/profile/skills',
            builder: (context, state) =>
                const OnboardingSkillsScreen(isOnboarding: false),
          ),
          GoRoute(
            path: '/settings',
            builder: (context, state) => const SettingsScreen(),
          ),
          GoRoute(
            path: '/network',
            builder: (context, state) => const NetworkScreen(),
          ),
        ],
      ),
    ],
    errorBuilder: (context, state) => Scaffold(
      appBar: AppBar(),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(AppConfig.spaceLg),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(Icons.explore_off_outlined, size: AppConfig.iconLg),
              const SizedBox(height: AppConfig.spaceMd),
              const Text(AppConfig.notFound),
              const SizedBox(height: AppConfig.spaceMd),
              FilledButton(
                onPressed: () => context.go('/'),
                child: const Text(AppConfig.navHome),
              ),
            ],
          ),
        ),
      ),
    ),
  );
  ref.onDispose(router.dispose);
  return router;
});

class MainShell extends ConsumerWidget {
  const MainShell({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final path = GoRouterState.of(context).matchedLocation;
    final unread = ref.watch(unreadNotificationsProvider).value ?? 0;
    final index = path.startsWith('/intros')
        ? 1
        : path.startsWith('/chats')
        ? 2
        : path.startsWith('/notifications')
        ? 3
        : path.startsWith('/profile') ||
              path.startsWith('/settings') ||
              path.startsWith('/network')
        ? 4
        : 0;
    return Scaffold(
      body: child,
      bottomNavigationBar: NavigationBar(
        selectedIndex: index,
        onDestinationSelected: (value) {
          switch (value) {
            case 0:
              context.go('/');
            case 1:
              context.go('/intros');
            case 2:
              context.go('/chats');
            case 3:
              context.go('/notifications');
            case 4:
              context.go('/profile');
          }
        },
        destinations: [
          const NavigationDestination(
            icon: Icon(Icons.search_outlined),
            selectedIcon: Icon(Icons.search),
            label: AppConfig.navHome,
          ),
          const NavigationDestination(
            icon: Icon(Icons.mark_email_unread_outlined),
            selectedIcon: Icon(Icons.mark_email_unread),
            label: AppConfig.navIntros,
          ),
          const NavigationDestination(
            icon: Icon(Icons.forum_outlined),
            selectedIcon: Icon(Icons.forum),
            label: AppConfig.navChats,
          ),
          NavigationDestination(
            icon: Badge(
              isLabelVisible: unread > 0,
              label: Text('$unread'),
              child: const Icon(Icons.notifications_none),
            ),
            selectedIcon: const Icon(Icons.notifications),
            label: AppConfig.navNotifications,
          ),
          const NavigationDestination(
            icon: Icon(Icons.person_outline),
            selectedIcon: Icon(Icons.person),
            label: AppConfig.navProfile,
          ),
        ],
      ),
    );
  }
}
