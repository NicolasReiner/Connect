import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:connect/core/config/app_config.dart';
import 'package:connect/data/dto/request_models.dart';
import 'package:connect/features/requests/presentation/request_status_screen.dart';

RequestDetail _detail({required String status, String? clarification}) => RequestDetail(
  id: 'req-1',
  status: status,
  text: 'Ich suche jemanden.',
  matchedSkills: const [],
  createdAt: DateTime.utc(2026, 1, 1),
  attempts: 1,
  clarification: clarification,
);

void main() {
  testWidgets('a keyword-less request shows the system clarifying question', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: RequestStatusView(
            detail: _detail(
              status: 'NO_MATCH',
              clarification: 'Was genau suchst du?',
            ),
          ),
        ),
      ),
    );

    expect(find.text('Was genau suchst du?'), findsOneWidget);
    expect(find.text(AppConfig.requestNoMatchBody), findsNothing);
  });

  testWidgets('a matched request without keywords shows the default body', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: RequestStatusView(detail: _detail(status: 'NO_MATCH')),
        ),
      ),
    );

    expect(find.text(AppConfig.requestNoMatchBody), findsOneWidget);
  });
}
