import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:connect/core/config/app_config.dart';
import 'package:connect/data/dto/request_models.dart';
import 'package:connect/features/intros/presentation/intro_detail_screen.dart';

IntroDetail _intro(String status, {String? chatId}) => IntroDetail.fromJson({
  'id': 'intro-1',
  'status': status,
  'request': {'id': 'req-1', 'text': 'Wer hilft beim UI-Design?'},
  'requester': {'id': 'u-1', 'display_name': 'Alex Rivera'},
  'target': {'id': 'u-2', 'display_name': 'Sam Lang'},
  'contact': {'id': 'u-3', 'display_name': 'Mia Klein'},
  'chat_id': ?chatId,
  'expires_at': '2026-11-12T12:00:00Z',
  'created_at': '2026-11-09T12:00:00Z',
});

Future<void> _pump(WidgetTester tester, IntroDetail detail) =>
    tester.pumpWidget(
      MaterialApp(
        home: Scaffold(body: IntroDetailView(detail: detail)),
      ),
    );

void main() {
  setUpAll(() async {
    await initializeDateFormatting(AppConfig.locale);
  });

  testWidgets('pending intro tells the contact they stay out of the chat', (
    tester,
  ) async {
    await _pump(tester, _intro('PENDING'));

    expect(find.text(AppConfig.introApprovalNote), findsOneWidget);
    expect(find.text(AppConfig.actionApprove), findsOneWidget);
  });

  testWidgets('approved intro offers the contact no way into the chat', (
    tester,
  ) async {
    await _pump(tester, _intro('APPROVED', chatId: 'chat-1'));

    expect(find.text(AppConfig.actionOpenChat), findsNothing);
    expect(find.text(AppConfig.actionApprove), findsNothing);
  });
}
