import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:platform/app.dart';
import 'package:platform/application/providers.dart';
import 'package:platform/core/config/app_config.dart';

import 'support/fakes.dart';

void main() {
  late FakeAuthRepository auth;

  Future<void> pumpApp(WidgetTester tester) async {
    auth = FakeAuthRepository();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          tokenStorageProvider.overrideWithValue(FakeTokenStorage()),
          authRepositoryProvider.overrideWithValue(auth),
        ],
        child: const ConnectApp(),
      ),
    );
    await tester.pumpAndSettle();
  }

  testWidgets('without a stored session the app opens the login screen', (
    tester,
  ) async {
    await pumpApp(tester);

    expect(find.text(AppConfig.loginTitle), findsOneWidget);
    expect(find.text(AppConfig.loginButton), findsOneWidget);
  });

  testWidgets('login screen fits a narrow phone without overflow', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(320, 640);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    await pumpApp(tester);

    expect(tester.takeException(), isNull);
    expect(find.text(AppConfig.platformTagline), findsOneWidget);
  });

  testWidgets('submitting an empty login form validates locally', (
    tester,
  ) async {
    await pumpApp(tester);

    await tester.tap(find.widgetWithText(FilledButton, AppConfig.loginButton));
    await tester.pumpAndSettle();

    expect(find.text(AppConfig.authEmailRequired), findsOneWidget);
    expect(find.text(AppConfig.authPasswordRequired), findsOneWidget);
    expect(auth.loginCalls, 0);
  });
}
