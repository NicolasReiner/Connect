import 'package:connect/core/config/app_config.dart';
import 'package:connect/features/chat/application/deal_controller.dart';
import 'package:connect/features/chat/presentation/widgets/deal_banner.dart';
import 'package:connect/features/chat/presentation/widgets/offer_sheet.dart';
import 'package:connect/data/dto/chat_models.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'deal_controller_test.dart' show chatWith, dealOf, requester, target;

Future<List<DealAction>> pumpBanner(
  WidgetTester tester,
  ChatDetail chat,
  String userId, {
  int? balance,
}) async {
  final tapped = <DealAction>[];
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: DealBanner(
          chat: chat,
          userId: userId,
          balance: balance,
          onAction: tapped.add,
        ),
      ),
    ),
  );
  return tapped;
}

void main() {
  testWidgets('incoming offer shows amount and lets the requester accept', (
    tester,
  ) async {
    final tapped = await pumpBanner(
      tester,
      chatWith(deal: dealOf('OFFERED', amount: 60)),
      requester,
      balance: 100,
    );

    expect(
      find.text(
        '${AppConfig.dealIncomingOffer}: ${AppConfig.pointsAmount(60)}',
      ),
      findsOneWidget,
    );
    await tester.tap(find.text(AppConfig.actionAcceptOffer));
    await tester.tap(find.text(AppConfig.actionDeclineOffer));
    expect(tapped, [DealAction.accept, DealAction.declineOffer]);
  });

  testWidgets('accept is disabled when the requester lacks points', (
    tester,
  ) async {
    final tapped = await pumpBanner(
      tester,
      chatWith(deal: dealOf('OFFERED', amount: 60)),
      requester,
      balance: 10,
    );

    expect(find.text(AppConfig.pointsShortfall(10)), findsOneWidget);
    await tester.tap(find.text(AppConfig.actionAcceptOffer));
    expect(tapped, isEmpty);
  });

  testWidgets('target sees decline job, never complete', (tester) async {
    await pumpBanner(tester, chatWith(deal: dealOf('ACCEPTED')), target);

    expect(find.text(AppConfig.actionDeclineJob), findsOneWidget);
    expect(find.text(AppConfig.actionCompleteJob), findsNothing);
    expect(find.text(AppConfig.actionOffer), findsNothing);
  });

  testWidgets('closed chat without deal renders nothing', (tester) async {
    await pumpBanner(tester, chatWith(status: 'closed'), requester);

    expect(find.byType(FilledButton), findsNothing);
    expect(find.text(AppConfig.dealNone), findsNothing);
  });

  testWidgets('completed deal stays visible without actions', (tester) async {
    await pumpBanner(
      tester,
      chatWith(deal: dealOf('COMPLETED', amount: 60), status: 'completed'),
      requester,
    );

    expect(
      find.text(
        '${AppConfig.dealCompletedLabel}: ${AppConfig.pointsAmount(60)}',
      ),
      findsOneWidget,
    );
    expect(find.byType(FilledButton), findsNothing);
  });

  testWidgets('offer sheet validates and returns the draft', (tester) async {
    OfferDraft? result;
    await tester.pumpWidget(
      MaterialApp(
        home: Builder(
          builder: (context) => TextButton(
            onPressed: () async {
              result = await showOfferSheet(
                context,
                title: 'Preis',
                balance: 80,
              );
            },
            child: const Text('open'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('open'));
    await tester.pumpAndSettle();

    await tester.tap(find.text(AppConfig.offerSubmit));
    await tester.pump();
    expect(find.text(AppConfig.offerAmountInvalid), findsOneWidget);

    await tester.enterText(find.byType(TextFormField).first, '45');
    await tester.enterText(find.byType(TextFormField).last, 'bis Freitag');
    await tester.tap(find.text(AppConfig.offerSubmit));
    await tester.pumpAndSettle();

    expect(result?.amount, 45);
    expect(result?.note, 'bis Freitag');
  });
}
